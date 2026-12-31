package nvr

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/motion"
	"go2rtc-nvr/internal/vision"
)

// When no picture taken during a clip shows anybody, the video itself is looked at.
func TestLookBetweenThePictures(t *testing.T) {
	with, without := everything, everything
	with.Inside, without.Inside = true, false
	cat := thing(vision.Animal, 0.5, 0.4, "")
	seen := eyes{"cat": {cat}, "car": {thing(vision.Vehicle, 0.9, 0, "red")}}
	where := motion.Map(slices.Repeat([]uint16{0x1ff0}, 9))
	for _, c := range []struct {
		name, thumb string
		inside      []string
		seconds     float64
		what        config.Recognition
		slow        bool
		want        []string
		looks       int
		better      string
	}{
		{"between", "yard", []string{"yard", "cat", "cat"}, 30, with, false, []string{vision.Animal}, 2, "cat"},
		{"nobody", "yard", []string{"yard", "yard", "yard", "yard", "yard"}, 30, with, false, nil, 4, ""},
		{"known already", "cat", []string{"cat"}, 30, with, false, []string{vision.Animal}, 0, ""},
		{"a short clip", "yard", []string{"yard", "yard", "yard", "yard"}, 7, with, false, nil, 2, ""},
		{"turned off", "yard", []string{"cat"}, 30, without, false, nil, 0, ""},
		{"a slow computer", "yard", []string{"cat"}, 30, with, true, nil, 0, ""},
		{"no ffmpeg", "yard", nil, 30, with, false, nil, 1, ""},
	} {
		r := newTestEyes(t, c.what, seen)
		if c.slow {
			r.eyes = func(p []byte) ([]vision.Thing, error) {
				time.Sleep(quickLook + 20*time.Millisecond)
				return seen.see(p)
			}
		}
		r.closer = func([]byte, float64, float64, float64, float64) ([]vision.Thing, error) { return nil, nil }
		looks := 0
		r.exactly = func(_ context.Context, video string, second float64) ([]byte, error) {
			if looks++; looks > len(c.inside) {
				return nil, errors.New("no program")
			}
			if video != "clip.part" || second < 5 || second >= c.seconds {
				t.Errorf("%s: %s at %v s", c.name, video, second)
			}
			return []byte(c.inside[looks-1]), nil
		}
		w := &CameraWorker{look: r, cfg: config.EffectiveCamera{Camera: config.Camera{ID: "yard"}}}
		w.cfg.PreBufferSeconds = 6
		rec := Recording{CameraID: "yard", Trigger: triggerMotion, StartTime: time.Now(), DurationSec: c.seconds, MotionMap: where}
		better := w.recognize(t.Context(), &rec, []shot{{jpeg: []byte(c.thumb), where: where}}, "clip.part", &announcer{w: w, id: "yard"})
		if !slices.Equal(rec.Things, c.want) || looks != c.looks || string(better) != c.better {
			t.Errorf("%s: %v after %d looks, thumbnail %q", c.name, rec.Things, looks, better)
		}
	}
}
