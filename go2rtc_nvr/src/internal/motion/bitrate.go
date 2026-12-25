// Package motion detects motion without decoding video, plus a cheap comparison
// of snapshots.
package motion

import "math"

const (
	// Encoders repeat a pattern of large and small P-frames every 2, 3, 4 or 6
	// frames. An average over 12 frames cancels all of them out and still reacts
	// within about a second.
	window = 12

	warmupFrames = 60

	// The first P-frames after a keyframe repair its quality and are often
	// several times larger than the others.
	settleFrames = 2

	// A single frame counts at most this many times the usual size. Otherwise one
	// oversized frame would look like motion for as long as it is in the window.
	maxFrame = 4

	// How quickly the picture of a quiet scene adapts, per frame.
	rateQuiet = 0.01
	// Some cameras send next to nothing for a few seconds. Learning that level
	// quickly would turn the return to normal into an alarm.
	rateSilent = 0.002
	rateRaised = 0.003
	rateMotion = 0.001 // only absorbs permanent changes, such as night mode

	// How far a camera's own noise may move the threshold.
	noiseFactor = 10
	minRise     = 0.5
	maxRise     = 2
)

// BitrateDetector finds motion in the sizes of compressed P-frames: a moving
// object costs the encoder extra bytes. It learns the usual size and how much it
// fluctuates, so a calm camera gets a fine threshold and one watching a tree in
// the wind a coarse one.
type BitrateDetector struct {
	sensitivity float64
	minBytes    float64
	consecutive int // frames above the threshold needed to trigger

	recent  [window]float64
	next    int // write position in recent
	samples int
	sum     float64

	sinceKey int
	gop      int
	average  float64
	baseline float64
	noise    float64 // how far average usually rises above baseline
	over     int
}

func NewBitrateDetector(sensitivity float64, minBytes, consecutive int) *BitrateDetector {
	d := &BitrateDetector{sensitivity: 1.85, minBytes: 900, consecutive: 5}
	d.UpdateParams(sensitivity, minBytes, consecutive)
	return d
}

// UpdateParams changes the settings and keeps what was learned. Values that
// make no sense are ignored.
func (d *BitrateDetector) UpdateParams(sensitivity float64, minBytes, consecutive int) {
	if sensitivity > 1 {
		d.sensitivity = max(sensitivity, 1.05)
	}
	if minBytes > 0 {
		d.minBytes = float64(minBytes)
	}
	if consecutive > 0 {
		d.consecutive = min(consecutive, 15)
	}
}

// Reset forgets everything learned, for a new stream.
func (d *BitrateDetector) Reset() {
	*d = BitrateDetector{sensitivity: d.sensitivity, minBytes: d.minBytes, consecutive: d.consecutive}
}

// OnKeyframe marks the start of a new group of pictures.
func (d *BitrateDetector) OnKeyframe() {
	d.gop, d.sinceKey = d.sinceKey, 0
}

// Observe takes the size of the next P-frame. It returns whether something moves
// and how the current size compares to a quiet scene (1 = as usual).
func (d *BitrateDetector) Observe(frameBytes int) (moving bool, ratio float64) {
	d.sinceKey++
	if d.sinceKey <= settleFrames && d.gop > 4*settleFrames {
		return d.moving(), d.ratio()
	}

	size := float64(frameBytes)
	if d.samples > warmupFrames {
		size = min(size, maxFrame*max(d.baseline, d.minBytes))
	}
	d.sum += size - d.recent[d.next]
	d.recent[d.next] = size
	d.next = (d.next + 1) % window
	d.samples++
	d.average = d.sum / float64(min(d.samples, window))

	if d.samples < window {
		d.baseline = d.average
		return false, 0
	}
	above := max(d.average-d.baseline, 0)
	if d.samples <= warmupFrames {
		d.baseline += (d.average - d.baseline) * 0.1
		d.noise += (above - d.noise) * 0.1
		return false, 0
	}

	threshold := d.ThresholdBytes()
	switch {
	case d.average >= threshold:
		d.over++
		d.baseline += (d.average - d.baseline) * rateMotion
		return d.moving(), d.ratio()
	case d.average < d.baseline/2:
		d.baseline += (d.average - d.baseline) * rateSilent
	case d.average > (d.baseline+threshold)/2: // possibly the onset of motion
		d.baseline += (d.average - d.baseline) * rateRaised
	default:
		d.baseline += (d.average - d.baseline) * rateQuiet
	}
	d.noise += (above - d.noise) * rateQuiet
	d.over = 0
	return false, d.ratio()
}

func (d *BitrateDetector) moving() bool { return d.over >= d.consecutive }

func (d *BitrateDetector) ratio() float64 {
	if d.samples <= warmupFrames {
		return 0
	}
	return d.average / max(d.baseline, d.minBytes)
}

// AverageBytes is the mean P-frame size over the current window.
func (d *BitrateDetector) AverageBytes() int { return int(math.Round(d.average)) }

// BaselineBytes is the usual P-frame size of a quiet scene.
func (d *BitrateDetector) BaselineBytes() float64 { return d.baseline }

// NoiseRise is how far the noise of the camera alone lifts the threshold,
// relative to the usual frame size.
func (d *BitrateDetector) NoiseRise() float64 {
	return d.noise * noiseFactor / max(d.baseline, d.minBytes)
}

// SensitivityAbove returns the lowest sensitivity setting with which frames of
// the given ratio to a quiet scene no longer count as motion. It is the inverse
// of ThresholdBytes.
func SensitivityAbove(ratio, noiseRise float64) float64 {
	rise := ratio - 1
	if noiseRise >= rise {
		return 1 + rise/maxRise
	}
	return 1 + rise/minRise
}

// ThresholdRatio is the ratio at which a sensitivity setting triggers.
func ThresholdRatio(sensitivity, noiseRise float64) float64 {
	rise := sensitivity - 1
	return 1 + min(max(noiseRise, rise*minRise), rise*maxRise)
}

// ThresholdBytes is the average size that counts as motion. The sensitivity sets
// the rise for a camera with ordinary noise.
func (d *BitrateDetector) ThresholdBytes() float64 {
	return max(d.baseline, d.minBytes) * ThresholdRatio(d.sensitivity, d.NoiseRise())
}
