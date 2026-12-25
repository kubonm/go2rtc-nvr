package nvr

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go2rtc-nvr/internal/config"
)

func ids(list []Recording) (out []string) {
	for _, r := range list {
		out = append(out, r.ID)
	}
	return out
}

func TestBin(t *testing.T) {
	s := newStore(t)
	now := time.Now()
	a := addClip(t, s, "a", now.Add(-3*time.Hour), 1000)
	b := addClip(t, s, "a", now.Add(-2*time.Hour), 2000)
	s.AttachThumb(b.ID, []byte("picture"))

	if n, err := s.Discard(a.ID, b.ID, "unknown"); n != 2 || err != nil {
		t.Fatalf("Discard = %d, %v", n, err)
	}
	if st := s.Stats(); st.TotalRecordings != 0 || st.TotalBytes != 0 || st.BinClips != 2 || st.BinBytes != 3000 {
		t.Errorf("stats = %+v", st)
	}
	if left := s.List(RecordingFilter{}); len(left) != 0 {
		t.Errorf("still listed: %v", ids(left))
	}

	// The bin outlives a restart and does not bring its clips back as new ones.
	s, err := NewStore(filepath.Dir(s.BaseDir()))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Bin()) != 2 || len(s.List(RecordingFilter{})) != 0 || len(s.interrupted) != 0 {
		t.Fatalf("after a restart: bin %v, clips %v, interrupted %v", ids(s.Bin()), ids(s.List(RecordingFilter{})), s.interrupted)
	}

	if n, err := s.Restore(b.ID, "unknown"); n != 1 || !errors.Is(err, config.ErrNotFound) {
		t.Errorf("Restore = %d, %v", n, err)
	}
	path, rec, found := s.VideoPath(b.ID)
	if !found || rec.SizeBytes != 2000 || !rec.HasThumb || !rec.DeletedAt.IsZero() || !exists(path) {
		t.Errorf("restored = %+v, %v", rec, found)
	}
	if meta, err := readMeta(s.BaseDir(), b.Stem); err != nil || !meta.DeletedAt.IsZero() {
		t.Errorf("saved = %+v, %v", meta, err)
	}
	if thumb, ok := s.ThumbPath(b.ID); !ok || !exists(thumb) {
		t.Error("the picture was lost")
	}

	if freed := s.EmptyBin(func(Recording) bool { return true }); freed != 1000 || len(s.Bin()) != 0 {
		t.Errorf("EmptyBin = %d, left %v", freed, ids(s.Bin()))
	}
	if _, err := os.Stat(filepath.Join(binOf(s.BaseDir()), filepath.FromSlash(a.Stem)+extVideo)); err == nil {
		t.Error("the file was not deleted")
	}
}

func TestBinGivesWay(t *testing.T) {
	now := time.Now()
	for name, test := range map[string]struct {
		limits    Limits
		age       time.Duration // since deleting
		bin, left int
	}{
		"nothing to do":            {Limits{}, time.Hour, 2, 1},
		"too long in the bin":      {Limits{}, 25 * time.Hour, 0, 1},
		"quota, one is enough":     {Limits{Bytes: 2500}, time.Hour, 1, 1},
		"disk full, the bin helps": {Limits{Need: 1500}, time.Hour, 0, 1},
		"disk full, more needed":   {Limits{Need: 2500}, time.Hour, 0, 0},
	} {
		s := newStore(t)
		x, y := addClip(t, s, "a", now.Add(-50*time.Hour), 1000), addClip(t, s, "a", now.Add(-49*time.Hour), 1000)
		addClip(t, s, "a", now.Add(-48*time.Hour), 1000)
		if n, err := s.Discard(x.ID, y.ID); n != 2 || err != nil {
			t.Fatalf("Discard = %d, %v", n, err)
		}
		for _, r := range s.bin {
			r.DeletedAt = now.Add(-test.age)
		}
		s.EnforceRetention(test.limits)
		if bin, left := len(s.Bin()), len(s.List(RecordingFilter{})); bin != test.bin || left != test.left {
			t.Errorf("%s: bin %d, clips %d, want %d, %d", name, bin, left, test.bin, test.left)
		}
	}
}

func TestLockedClipsStayOutOfTheBin(t *testing.T) {
	s := newStore(t)
	rec, on := addClip(t, s, "a", time.Now(), 10), true
	if _, err := s.SetMarks(rec.ID, Marks{Locked: &on}); err != nil {
		t.Fatal(err)
	}
	if n, err := s.Discard(rec.ID); n != 0 || !errors.Is(err, ErrLocked) || len(s.Bin()) != 0 {
		t.Errorf("Discard = %d, %v", n, err)
	}
}

func TestKeptTapoClipFromTheBin(t *testing.T) {
	r := newTapoRig(t)
	at := time.Now().Add(-time.Hour).Unix()
	r.write(t, fmt.Sprintf("videos/%d-%d.mp4", at, at+30))
	if _, err := r.SetFolder("", config.Folder{ID: "garden", Path: r.dir}); err != nil {
		t.Fatal(err)
	}
	s := r.store
	foreign := s.List(RecordingFilter{})[0].ID
	kept, err := s.Keep(foreign)
	if err != nil {
		t.Fatal(err)
	}
	off := false
	if _, err := s.SetMarks(kept.ID, Marks{Locked: &off}); err != nil {
		t.Fatal(err)
	}
	if n, err := s.Discard(kept.ID); n != 1 || err != nil {
		t.Fatalf("Discard = %d, %v", n, err)
	}
	if got := s.List(RecordingFilter{}); len(got) != 1 || got[0].ID != foreign {
		t.Errorf("the original is not back: %v", ids(got))
	}
	// Kept once more, the old copy must not replace the new one.
	if _, err := s.Keep(foreign); err != nil {
		t.Fatal(err)
	}
	if n, err := s.Restore(kept.ID); n != 0 || !errors.Is(err, config.ErrConflict) {
		t.Errorf("Restore = %d, %v", n, err)
	}
}

func TestUsage(t *testing.T) {
	s := newStore(t)
	now := time.Now()
	addClip(t, s, "a", now.Add(-time.Hour), 700)
	if _, perDay := s.Usage(now); perDay != 0 {
		t.Errorf("an hour is enough for %d a day", perDay)
	}
	addClip(t, s, "b", now.Add(-48*time.Hour), 7000)
	if _, perDay := s.Usage(now); perDay != 3850 {
		t.Errorf("two days: %d a day", perDay)
	}
	addClip(t, s, "a", now.AddDate(0, 0, -30), 100_000)
	cams, perDay := s.Usage(now)
	if perDay != 1100 || len(cams) != 2 || cams[0].ID != "a" || cams[0].Bytes != 100_700 || cams[0].PerDay != 100 || cams[1].PerDay != 1000 {
		t.Errorf("a month: %d a day, %+v", perDay, cams)
	}
}
