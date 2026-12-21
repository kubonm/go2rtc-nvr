package motion

import "math"

const (
	minGOPWin = 15
	maxGOPWin = 45
)

// BitrateDetector detects motion in zero-decode fMP4 streams by comparing a
// full-GOP rolling average of P-frame sizes against an adaptive quiet EMA.
// Averaging across a full GOP eliminates false triggers from periodic
// intra-GOP encoder rate-control spikes.
type BitrateDetector struct {
	sensitivity float64
	minBytes    int
	consecutive int // kept for config compatibility; used as sustained-frames guard

	gopLen     int
	curGop     int
	seenGops   int
	samples    int
	ema        float64
	last       int
	winAvg     float64
	win        []int
	overCount  int
}

func NewBitrateDetector(sensitivity float64, minBytes, consecutive int) *BitrateDetector {
	if sensitivity <= 1.05 {
		sensitivity = 1.85
	}
	if minBytes <= 0 {
		minBytes = 900
	}
	if consecutive <= 0 {
		consecutive = 5
	}
	return &BitrateDetector{
		sensitivity: sensitivity,
		minBytes:    minBytes,
		consecutive: consecutive,
		gopLen:      30,
		win:         make([]int, 0, maxGOPWin),
	}
}

func (d *BitrateDetector) UpdateParams(sensitivity float64, minBytes, consecutive int) {
	if sensitivity > 1.05 {
		d.sensitivity = sensitivity
	}
	if minBytes > 0 {
		d.minBytes = minBytes
	}
	if consecutive > 0 {
		d.consecutive = consecutive
	}
}

func (d *BitrateDetector) Reset() {
	d.gopLen = 30
	d.curGop = 0
	d.seenGops = 0
	d.samples = 0
	d.ema = 0
	d.last = 0
	d.winAvg = 0
	d.win = d.win[:0]
	d.overCount = 0
}

// OnKeyframe notifies the detector of a video IDR keyframe boundary so it
// learns the camera's true GOP length automatically.
func (d *BitrateDetector) OnKeyframe() {
	if d.curGop >= minGOPWin && d.curGop <= maxGOPWin {
		d.gopLen = d.curGop
	} else if d.curGop > maxGOPWin {
		d.gopLen = maxGOPWin
	}
	if d.curGop > 0 {
		d.seenGops++
	}
	d.curGop = 0
}

// Observe feeds a non-keyframe (P-frame) video mdat byte size.
// Returns (motionTriggered, ratioScore).
func (d *BitrateDetector) Observe(frameBytes int) (bool, float64) {
	d.last = frameBytes
	d.curGop++
	d.samples++

	d.win = append(d.win, frameBytes)
	targetWin := d.gopLen
	if targetWin < minGOPWin {
		targetWin = minGOPWin
	}
	if targetWin > maxGOPWin {
		targetWin = maxGOPWin
	}
	for len(d.win) > targetWin {
		d.win = d.win[1:]
	}

	var sum int64
	for _, v := range d.win {
		sum += int64(v)
	}
	d.winAvg = float64(sum) / float64(len(d.win))

	if d.samples == 1 {
		d.ema = d.winAvg
		return false, 0
	}

	// Warm up baseline across at least 2 GOP cycles (min 60 frames) so slow GOP
	// encoder variance settles before any motion trigger can fire.
	warmup := targetWin * 2
	if warmup < 60 {
		warmup = 60
	}
	if d.samples <= warmup || (d.seenGops < 2 && d.samples < 90) {
		d.ema = d.ema*0.88 + d.winAvg*0.12
		return false, 0
	}

	base := math.Max(d.ema, float64(d.minBytes))
	ratio := d.winAvg / base
	threshold := base * d.sensitivity

	if d.winAvg >= threshold {
		d.overCount++
		// Freeze baseline adaptation nearly completely during motion.
		d.ema = d.ema*0.998 + d.winAvg*0.002
	} else {
		d.overCount = 0
		if ratio < 1.35 {
			d.ema = d.ema*0.98 + d.winAvg*0.02
		} else {
			d.ema = d.ema*0.992 + d.winAvg*0.008
		}
	}

	needed := d.consecutive
	if needed > 15 {
		needed = 15
	}
	return d.overCount >= needed, ratio
}

func (d *BitrateDetector) LastBytes() int {
	return int(math.Round(d.winAvg))
}

func (d *BitrateDetector) BaselineBytes() float64 {
	return d.ema
}

func (d *BitrateDetector) ThresholdBytes() float64 {
	return math.Max(float64(d.minBytes), d.ema*d.sensitivity)
}
