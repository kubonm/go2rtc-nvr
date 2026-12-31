package nvr

import (
	"testing"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/motion"
)

func ptr[T any](v T) *T { return &v }

func clip(size, ratio float64, wrong bool, where motion.Map) Recording {
	return Recording{Trigger: triggerMotion, FalseAlarm: wrong, MotionSize: size, MotionRatio: ratio, MotionMap: where}
}

func camera(mode string) config.EffectiveCamera {
	return config.EffectiveCamera{Camera: config.Camera{MotionMode: mode, BitrateSensitivity: 1.85}}
}

var (
	leftEdge = motion.Map{3, 3, 3, 0, 0, 0, 0, 0, 0}
	middle   = motion.Map{0, 0, 0, 0x7e0, 0x7e0, 0x7e0, 0, 0, 0}
)

func repeat(n int, r Recording) (out []Recording) {
	for range n {
		out = append(out, r)
	}
	return out
}

func TestTuneSuggestsSize(t *testing.T) {
	clips := append(repeat(10, clip(8, 3, false, middle)), clip(1.5, 2, true, middle), clip(2, 2, true, middle), clip(0, 0, true, nil))
	cam := camera(config.ModeHybrid)
	got := tune(cam, 0, clips, false)
	if got.Marked != 2 || got.Others != 10 || got.Unmeasured != 1 || len(got.Suggestions) != 1 {
		t.Fatalf("tuning = %+v", got)
	}
	s := got.Suggestions[0]
	if s.Kind != "size" || s.Value <= 2 || s.Value > 3 || s.Removes != 2 || s.Loses != 0 {
		t.Errorf("suggestion = %+v", s)
	}
	// Once applied, there is nothing left to suggest.
	cam.MinMotionPercent = s.Value
	if got := tune(cam, 0, clips, false); got.Marked != 0 || len(got.Suggestions) != 0 {
		t.Errorf("after applying: %+v", got)
	}
}

func TestTuneKeepsRealMotion(t *testing.T) {
	// The false alarm looks larger than everything else.
	clips := append(repeat(10, clip(4, 2, false, middle)), clip(9, 4, true, middle))
	for _, mode := range []string{config.ModeHybrid, config.ModeBitrate} {
		if got := tune(camera(mode), 0, clips, false); got.Marked != 1 || len(got.Suggestions) != 0 {
			t.Errorf("%s: %+v", mode, got)
		}
	}
	if got := tune(camera(config.ModeContinuous), 0, clips, false); len(got.Suggestions) != 0 {
		t.Errorf("continuous recording: %+v", got)
	}
}

func TestTuneSuggestsSensitivity(t *testing.T) {
	clips := append(repeat(10, clip(0, 4, false, nil)), repeat(3, clip(0, 2.1, true, nil))...)
	cam := camera(config.ModeBitrate)
	got := tune(cam, .6, clips, false)
	if len(got.Suggestions) != 1 || got.Suggestions[0].Kind != "sensitivity" || got.Suggestions[0].Removes != 3 {
		t.Fatalf("tuning = %+v", got)
	}
	cam.BitrateSensitivity = got.Suggestions[0].Value
	if got := tune(cam, .6, clips, false); got.Marked != 0 || got.Others != 10 {
		t.Errorf("after applying %.2f: %+v", cam.BitrateSensitivity, got)
	}
}

func TestTuneSuggestsZone(t *testing.T) {
	// A tree at the left edge moves as much as people in the middle.
	clips := append(repeat(10, clip(5, 3, false, middle)), repeat(4, clip(6, 3, true, leftEdge))...)
	cam := camera(config.ModeHybrid)
	got := tune(cam, 0, clips, false)
	if len(got.Suggestions) != 1 || got.Suggestions[0].Zone == nil || got.Suggestions[0].Removes != 4 {
		t.Fatalf("tuning = %+v", got)
	}
	cam.Zones = []config.Zone{*got.Suggestions[0].Zone}
	if got := tune(cam, 0, clips, false); got.Marked != 0 || got.Others != 10 {
		t.Errorf("after applying %+v: %+v", cam.Zones, got)
	}
}

func TestTuneFromEmptyClips(t *testing.T) {
	seen := func(r Recording, things ...string) Recording {
		r.Things, r.Look = things, recognitionVersion
		return r
	}
	clips := append(repeat(30, seen(clip(6, 3, false, middle), "person")), repeat(10, seen(clip(6, 3, false, middle)))...)
	clips = append(clips, repeat(20, seen(clip(1.4, 3, false, middle)))...)
	cam := camera(config.ModeHybrid)
	got := tune(cam, 0, clips, true)
	if got.Empty != 30 || got.Shown != 30 || got.Marked != 0 || len(got.Suggestions) != 1 {
		t.Fatalf("tuning = %+v", got)
	}
	if s := got.Suggestions[0]; !s.Empty || s.Kind != "size" || s.Removes != 20 || s.Loses != 0 {
		t.Errorf("suggestion = %+v", s)
	}
	// Without recognition, or with little to learn from, there is nothing to say.
	if got := tune(cam, 0, clips, false); len(got.Suggestions) != 0 {
		t.Errorf("not recognized: %+v", got)
	}
	if got := tune(cam, 0, clips[15:], true); len(got.Suggestions) != 0 {
		t.Errorf("too few: %+v", got)
	}
	// What people marked says more.
	clips = append(clips, clip(3, 3, true, middle), clip(3, 3, true, middle))
	if got := tune(cam, 0, clips, true); len(got.Suggestions) != 0 && got.Suggestions[0].Empty && got.Marked == 0 {
		t.Errorf("false alarms are ignored: %+v", got)
	}
}
