package nvr

import (
	"math"
	"slices"
	"testing"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/vision"
)

// A clip that would repeat the end of the last one goes on instead.
func TestMotionThatComesBackSoonIsOneClip(t *testing.T) {
	t.Parallel()
	r := newRig(t, config.ModeOff, func(c *config.EffectiveCamera) { c.PreBufferSeconds = 2 })
	move := func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.triggerMotionLocked(motionHit{score: 2, ratio: 2, thumb: []byte("x")})
	}
	quiet := func() bool {
		r.mu.Lock()
		defer r.mu.Unlock()
		return !r.quietSince.IsZero() && len(r.held) > 5
	}
	eventually(t, "a clip", func() bool { move(); return r.Status().Recording })
	eventually(t, "it to be nearly over", quiet)
	if r.Status().Recording {
		t.Error("it still looks like recording")
	}
	move()
	if !r.Status().Recording {
		t.Error("it does not go on")
	}
	eventually(t, "it to be nearly over again", quiet)
	if n := len(r.clips()); n != 0 {
		t.Fatalf("%d clips too soon", n)
	}
	eventually(t, "the only clip", func() bool { return len(r.clips()) == 1 })
	first := r.clips()[0]
	// The next one repeats nothing.
	eventually(t, "another clip", func() bool { move(); return r.Status().Recording })
	r.Stop()
	if c := r.clips(); len(c) != 2 || c[0].StartTime.Before(first.EndTime) {
		t.Errorf("%d clips, the next begins at %v, the first ended at %v", len(c), c[0].StartTime, first.EndTime)
	}
}

func TestEmptyClipEndsSooner(t *testing.T) {
	t.Parallel()
	r := newRig(t, config.ModeOff, func(c *config.EffectiveCamera) { c.PreBufferSeconds = 3 })
	eventually(t, "some media", func() bool { return len(r.ring.SnapshotFromFirstKeyframe()) >= 60 })
	r.mu.Lock()
	init, frags := r.init, slices.Clone(r.ring.SnapshotFromFirstKeyframe()[:60])
	r.mu.Unlock()
	for i, f := range frags { // the test camera is faster than the clock
		f := *f
		f.WallTime = frags[0].WallTime.Add(time.Duration(i) * 40 * time.Millisecond)
		frags[i] = &f
	}
	for _, c := range []struct {
		name    string
		things  []string
		shorten bool
		ended   bool // because nothing moved
		want    float64
	}{
		{"nobody", nil, true, true, 1},
		{"somebody", []string{vision.Person}, true, true, 2.4},
		{"not wanted", nil, false, true, 2.4},
		{"the camera went away", nil, true, false, 2.4},
	} {
		done := make(chan Recording, 1)
		cr, err := startClip(r.store, init, clipParams{cameraID: "cam1", trigger: triggerMotion, shorten: c.shorten, thumb: []byte("x"),
			look: func(rec *Recording, _ []shot, _ string) []byte {
				rec.Things, rec.Look = c.things, recognitionVersion
				return nil
			},
		}, frags[:1], func(rec Recording, err error) { done <- rec })
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range frags[1:] {
			if err := cr.Write(f); err != nil {
				t.Fatal(err)
			}
		}
		if c.ended {
			cr.quiet(frags[0].WallTime.Add(time.Second - emptyEnd))
		}
		cr.Finish()
		rec := <-done
		wall := rec.EndTime.Sub(rec.StartTime).Seconds()
		if math.Abs(rec.DurationSec-c.want) > .1 || c.want == 1 && math.Abs(wall-1) > .1 {
			t.Errorf("%s: %.2f s of video, %.2f s by the clock, want %.1f", c.name, rec.DurationSec, wall, c.want)
		}
	}
}
