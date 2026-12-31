package nvr

import (
	"fmt"
	"slices"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/vision"
)

const (
	alike       = 14.0 // vision.Differ up to which two animals may be the same one
	mostSimilar = 60
)

// Similar returns clips of the given cameras, or of all without any, in which an
// animal looks like the one in a clip, the most similar first. It only compares
// numbers that the recognition left with the clips. Those from before version 2.40.0
// have none. It is of no use for people, who change their clothes, and vehicles are
// found by their colour.
func (s *Store) Similar(id string, cameras []string) ([]Recording, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rec := s.byID[id]
	if rec == nil {
		rec = s.foreignByID[id]
	}
	if rec == nil {
		return nil, fmt.Errorf("recording %q: %w", id, config.ErrNotFound)
	}
	wanted := rec.tones()
	type match struct {
		rec  *Recording
		away float64
	}
	var found []match
	for r := range s.everything() {
		if r == rec || r.SectionOf == id || (len(cameras) > 0 && !slices.Contains(cameras, r.CameraID)) {
			continue
		}
		away := alike + 1
		for _, a := range r.tones() {
			for _, b := range wanted {
				away = min(away, vision.Differ(a, b))
			}
		}
		if away <= alike {
			found = append(found, match{r, away})
		}
	}
	slices.SortStableFunc(found, func(a, b match) int {
		if a.away < b.away {
			return -1
		} else if a.away > b.away {
			return 1
		}
		return 0
	})
	out := []Recording{}
	for _, m := range found[:min(len(found), mostSimilar)] {
		r := *m.rec
		r.Marks = nil
		out = append(out, r)
	}
	return out, nil
}

// tones returns how the animals look that a clip is still marked with.
func (s *Seen) tones() (out []vision.Tone) {
	if !slices.Contains(s.Things, vision.Animal) {
		return nil
	}
	for _, m := range s.Marks {
		if m.Kind == vision.Animal && len(m.Tone) == len(vision.Tone{}) {
			out = append(out, vision.Tone(m.Tone))
		}
	}
	return out
}
