package nvr

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/fmp4"
	"go2rtc-nvr/internal/testmedia"
)

// addVideo records a real clip of n frames with 25 of them a second.
func addVideo(t *testing.T, s *Store, start time.Time, n int) Recording {
	t.Helper()
	stem, f, err := createTemp(s.BaseDir(), "yard", triggerMotion, start, extTemp)
	if err != nil {
		t.Fatal(err)
	}
	media := testmedia.Init()
	for i := range n {
		media = append(media, testmedia.Frame(i, 60)...)
	}
	if _, err := f.Write(media); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	index, err := fmp4.ReadIndex(f)
	if err != nil {
		t.Fatal(err)
	}
	rec := Recording{ID: encodeID(stem), Stem: stem, CameraID: "yard", Trigger: triggerMotion, StartTime: start, FalseAlarm: true, MotionSize: 7}
	if err := commitClip(s.BaseDir(), f, index, &rec, testmedia.JPEG(false)); err != nil {
		t.Fatal(err)
	}
	s.Add(rec)
	return rec
}

func TestKeepSection(t *testing.T) {
	s := newStore(t)
	start := time.Now().Add(-time.Hour).Truncate(time.Second)
	src := addVideo(t, s, start, 250) // 10 s, a keyframe every 0.4 s
	at := func(sec float64) time.Time { return start.Add(time.Duration(sec * float64(time.Second))) }

	rec, err := s.KeepSection(src.ID, at(3), at(5))
	if err != nil {
		t.Fatal(err)
	}
	// It begins at the keyframe before the third second.
	if !rec.Locked || rec.FalseAlarm || rec.SectionOf != src.ID || !rec.HasThumb || rec.MotionSize != 7 || !rec.StartTime.Equal(at(2.8)) || math.Abs(rec.DurationSec-2.2) > .001 {
		t.Errorf("section = %+v", rec)
	}
	if again, err := s.KeepSection(src.ID, at(3), at(5)); err != nil || again.ID != rec.ID {
		t.Errorf("asked for twice: %q, %v", again.ID, err)
	}
	for _, wrong := range [][2]float64{{5, 3}, {20, 30}} {
		if _, err := s.KeepSection(src.ID, at(wrong[0]), at(wrong[1])); !errors.Is(err, config.ErrInvalid) {
			t.Errorf("section %v = %v", wrong, err)
		}
	}
	if _, err := s.KeepSection("nothing", at(3), at(5)); !errors.Is(err, config.ErrNotFound) {
		t.Errorf("a section of a missing clip = %v", err)
	}

	// It does not depend on the clip and is still there after a restart.
	if n, err := s.Delete(src.ID); n != 1 || err != nil {
		t.Fatalf("Delete = %d, %v", n, err)
	}
	other, err := NewStore(filepath.Dir(s.BaseDir()))
	if err != nil {
		t.Fatal(err)
	}
	all := other.List(RecordingFilter{})
	if len(all) != 1 || all[0].ID != rec.ID || all[0].SectionOf != src.ID || !all[0].Locked {
		t.Fatalf("after a restart = %+v", all)
	}
	name, _, _ := other.VideoPath(rec.ID)
	f, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if info, _ := f.Stat(); info.Size() != rec.SizeBytes {
		t.Errorf("the file has %d bytes, not %d", info.Size(), rec.SizeBytes)
	}
	if d, err := fmp4.IndexedDuration(f); err != nil || math.Abs(d-2.2) > .001 {
		t.Errorf("duration of the file = %v, %v", d, err)
	}
}
