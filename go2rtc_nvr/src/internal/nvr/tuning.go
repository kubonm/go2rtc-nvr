package nvr

import (
	"math"
	"math/bits"
	"slices"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/motion"
)

const (
	tuningWindow = 60 * 24 * time.Hour // older clips say little about the camera today

	// A suggestion may lose at most this part of the clips nobody complained about.
	maxLoss = 0.05
	// A zone cuts off a part of the picture, so it needs more evidence.
	zoneMinFalse  = 3
	zoneMinOthers = 5
	// Clips in which nothing was recognized are weaker evidence than a false alarm:
	// somebody may have been missed. So there have to be many of both kinds.
	emptyMin     = 20
	emptyRemoves = 0.2 // of them at least

	zoneCols, zoneRows = 16, 9 // of motion.Map
)

// Suggestion is a change of one setting that would have avoided false alarms.
type Suggestion struct {
	Kind    string       `json:"kind"` // "size", "sensitivity" or "zone"
	Value   float64      `json:"value,omitempty"`
	Zone    *config.Zone `json:"zone,omitempty"`
	Removes int          `json:"removes"`         // false alarms that would not be recorded
	Loses   int          `json:"loses"`           // other clips that would not be recorded
	Empty   bool         `json:"empty,omitempty"` // from clips that show nothing, not from false alarms
}

// Tuning says what can be learned from the clips marked as false alarms.
type Tuning struct {
	Marked      int          `json:"marked"` // false alarms the current settings would record again
	Others      int          `json:"others"`
	Unmeasured  int          `json:"unmeasured"` // marked, but recorded without measurements
	Empty       int          `json:"empty"`      // clips in which nothing was recognized
	Shown       int          `json:"shown"`      // clips in which something was
	Suggestions []Suggestion `json:"suggestions"`
}

// Tuning compares the false alarms of a camera with its other motion clips.
func (m *Manager) Tuning(id string) (Tuning, error) {
	w, err := m.Worker(id)
	if err != nil {
		return Tuning{}, err
	}
	w.mu.Lock()
	cfg, noise := w.cfg, w.bitrate.NoiseRise()
	w.mu.Unlock()
	clips := m.store.List(RecordingFilter{
		CameraIDs: []string{id}, Trigger: triggerMotion, From: time.Now().Add(-tuningWindow),
	})
	return tune(cfg, noise, clips, m.cfg.Recognition(id).Enabled), nil
}

func tune(cfg config.EffectiveCamera, noise float64, clips []Recording, recognized bool) Tuning {
	t := Tuning{Suggestions: []Suggestion{}}
	byBitrate := cfg.MotionMode == config.ModeBitrate
	if !byBitrate && cfg.MotionMode != config.ModeHybrid && cfg.MotionMode != config.ModeJPEG {
		return t
	}
	limit, value := cfg.MinMotionPercent, measured(cfg.MotionMode)
	if byBitrate {
		limit = motion.ThresholdRatio(cfg.BitrateSensitivity, noise)
	}

	var wrong, right, empty, shown []*Recording
	for i := range clips {
		r := &clips[i]
		avoided := value(r) < limit || (!byBitrate && !inZones(r.MotionMap, cfg.Zones))
		if recognized && !avoided && value(r) > 0 {
			if len(r.Things) > 0 || r.Locked {
				shown = append(shown, r)
			} else if r.Look > 0 {
				empty = append(empty, r)
			}
		}
		switch {
		case value(r) == 0:
			if r.FalseAlarm {
				t.Unmeasured++
			}
		case avoided:
			// The current settings already avoid it.
		case r.FalseAlarm:
			wrong = append(wrong, r)
		default:
			right = append(right, r)
		}
	}
	t.Marked, t.Others = len(wrong), len(right)
	t.Empty, t.Shown = len(empty), len(shown)
	t.suggest(cfg, noise, wrong, right)
	if len(t.Suggestions) == 0 && len(empty) >= emptyMin && len(shown) >= emptyMin {
		t.suggest(cfg, noise, empty, shown)
		t.Suggestions = slices.DeleteFunc(t.Suggestions, func(s Suggestion) bool { return float64(s.Removes) < emptyRemoves*float64(len(empty)) })
		for i := range t.Suggestions {
			t.Suggestions[i].Empty = true
		}
	}
	return t
}

// suggest adds changes that would have avoided the wrong clips and kept the right ones.
func (t *Tuning) suggest(cfg config.EffectiveCamera, noise float64, wrong, right []*Recording) {
	byBitrate, value := cfg.MotionMode == config.ModeBitrate, measured(cfg.MotionMode)
	if s, ok := raiseLimit(wrong, right, value); ok {
		s.Kind = "size"
		if byBitrate {
			s.Kind = "sensitivity"
			s.Value = math.Ceil(motion.SensitivityAbove(s.Value, noise)*100) / 100
		}
		if s.Value <= map[bool]float64{true: 20, false: 50}[byBitrate] { // what the settings accept
			t.Suggestions = append(t.Suggestions, s)
		}
	}
	if !byBitrate && len(cfg.Zones) == 0 {
		if s, ok := cutZone(wrong, right); ok {
			t.Suggestions = append(t.Suggestions, s)
		}
	}
}

// measured returns what the limit of a mode is compared with.
func measured(mode string) func(*Recording) float64 {
	if mode == config.ModeBitrate {
		return func(r *Recording) float64 { return r.MotionRatio }
	}
	return func(r *Recording) float64 { return r.MotionSize }
}

// raiseLimit finds the lowest limit that avoids most false alarms without
// losing other clips.
func raiseLimit(wrong, right []*Recording, value func(*Recording) float64) (best Suggestion, ok bool) {
	below := func(list []*Recording, limit float64) (n int) {
		for _, r := range list {
			if value(r) < limit {
				n++
			}
		}
		return n
	}
	for _, r := range wrong {
		limit := math.Ceil(value(r)*1.1*10) / 10 // the next one may be a little larger
		s := Suggestion{Value: limit, Removes: below(wrong, limit), Loses: below(right, limit)}
		if float64(s.Loses) > maxLoss*float64(len(right)) {
			continue
		}
		if s.Removes > best.Removes || (s.Removes == best.Removes && limit < best.Value) {
			best, ok = s, true
		}
	}
	return best, ok
}

// cutZone finds the largest rectangle that leaves out the place of the false
// alarms, such as a tree at the edge, and still contains the other motion.
func cutZone(wrong, right []*Recording) (best Suggestion, ok bool) {
	if len(wrong) < zoneMinFalse || len(right) < zoneMinOthers {
		return best, false
	}
	bestArea := 0
	for y0 := range zoneRows {
		for y1 := y0; y1 < zoneRows; y1++ {
			for x0 := range zoneCols {
				for x1 := x0; x1 < zoneCols; x1++ {
					area := (x1 - x0 + 1) * (y1 - y0 + 1)
					if area == zoneCols*zoneRows {
						continue
					}
					mask := uint16(1<<(x1+1) - 1<<x0)
					s := Suggestion{Kind: "zone"}
					for _, r := range wrong {
						if share(r.MotionMap, mask, y0, y1) <= .1 {
							s.Removes++
						}
					}
					if s.Removes < best.Removes || (s.Removes == best.Removes && area <= bestArea) ||
						float64(s.Removes) < .6*float64(len(wrong)) {
						continue
					}
					for _, r := range right {
						if share(r.MotionMap, mask, y0, y1) < .5 {
							s.Loses++
						}
					}
					if float64(s.Loses) > maxLoss*float64(len(right)) {
						continue
					}
					s.Zone = &config.Zone{
						X: float64(x0) / zoneCols, Y: float64(y0) / zoneRows,
						W: float64(x1-x0+1) / zoneCols, H: float64(y1-y0+1) / zoneRows,
					}
					best, bestArea, ok = s, area, true
				}
			}
		}
	}
	return best, ok
}

// share returns which part of the motion lies in the given columns and rows.
func share(m motion.Map, columns uint16, y0, y1 int) float64 {
	in, all := 0, 0
	for y, row := range m {
		all += bits.OnesCount16(row)
		if y >= y0 && y <= y1 {
			in += bits.OnesCount16(row & columns)
		}
	}
	if all == 0 {
		return 1
	}
	return float64(in) / float64(all)
}

func inZones(m motion.Map, zones []config.Zone) bool {
	if len(zones) == 0 || len(m) == 0 {
		return true
	}
	for y, row := range m {
		for x := range zoneCols {
			if row>>x&1 == 0 {
				continue
			}
			for _, z := range zones {
				if float64(x+1)/zoneCols > z.X && float64(x)/zoneCols < z.X+z.W &&
					float64(y+1)/zoneRows > z.Y && float64(y)/zoneRows < z.Y+z.H {
					return true
				}
			}
		}
	}
	return false
}
