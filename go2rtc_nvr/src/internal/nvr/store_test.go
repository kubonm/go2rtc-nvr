package nvr

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"go2rtc-nvr/internal/safefile"
	"go2rtc-nvr/internal/testmedia"
)

func newStore(t *testing.T) *Store {
	t.Helper()
	s, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func addClip(t *testing.T, s *Store, camera string, start time.Time, size int) Recording {
	t.Helper()
	stem := fmt.Sprintf("%s/%s/%s_motion", camera, start.Format(dateLayout), start.Format(stampLayout))
	rec := Recording{
		ID: encodeID(stem), Stem: stem, CameraID: camera, Trigger: "motion",
		StartTime: start, DurationSec: 60, SizeBytes: int64(size),
	}
	path := stemPath(s.BaseDir(), stem, extVideo)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeMeta(s.BaseDir(), &rec); err != nil {
		t.Fatal(err)
	}
	s.Add(rec)
	return rec
}

func TestRetentionByQuotaAndAge(t *testing.T) {
	s := newStore(t)
	now := time.Now()
	const mb = 1 << 20
	addClip(t, s, "a", now.AddDate(0, 0, -5), mb)
	addClip(t, s, "a", now.Add(-3*time.Hour), mb)
	addClip(t, s, "b", now.Add(-2*time.Hour), mb)
	newest := addClip(t, s, "a", now.Add(-time.Hour), mb)

	if n := s.EnforceRetention(Limits{}); n != 0 {
		t.Fatalf("no limits, but %d clips deleted", n)
	}
	if n := s.EnforceRetention(Limits{Days: 3}); n != 1 {
		t.Fatalf("age limit deleted %d clips, want 1", n)
	}
	if n := s.EnforceRetention(Limits{Bytes: 1.5 * mb}); n != 2 {
		t.Fatalf("quota deleted %d clips, want 2", n)
	}
	left := s.List(RecordingFilter{})
	if len(left) != 1 || left[0].ID != newest.ID {
		t.Fatalf("wrong clips left: %+v", left)
	}
	if st := s.Stats(); st.TotalBytes != mb || st.TotalRecordings != 1 {
		t.Errorf("stats = %+v", st)
	}
	if _, err := os.Stat(filepath.Join(s.BaseDir(), "b")); err == nil {
		entries, _ := os.ReadDir(filepath.Join(s.BaseDir(), "b"))
		if len(entries) != 0 {
			t.Errorf("empty day folder was not removed")
		}
	}
}

func TestListFilters(t *testing.T) {
	s := newStore(t)
	noon := time.Date(2026, 12, 20, 12, 0, 0, 0, time.Local)
	addClip(t, s, "a", noon, 10)
	addClip(t, s, "b", noon.Add(30*time.Second), 10)
	addClip(t, s, "a", noon.AddDate(0, 0, 1), 10)

	for name, tc := range map[string]struct {
		f    RecordingFilter
		want int
	}{
		"all":            {RecordingFilter{}, 3},
		"day":            {RecordingFilter{Date: "2026-12-20"}, 2},
		"camera":         {RecordingFilter{CameraIDs: []string{"a"}}, 2},
		"two cameras":    {RecordingFilter{CameraIDs: []string{"a", "b"}}, 3},
		"range overlaps": {RecordingFilter{From: noon.Add(50 * time.Second), To: noon.Add(time.Hour)}, 2},
		"range misses":   {RecordingFilter{From: noon.Add(5 * time.Minute), To: noon.Add(time.Hour)}, 0},
		"limit":          {RecordingFilter{Limit: 1}, 1},
	} {
		if got := len(s.List(tc.f)); got != tc.want {
			t.Errorf("%s: %d clips, want %d", name, got, tc.want)
		}
	}
	if d := s.Dates(); len(d) != 2 || d[0] != "2026-12-21" {
		t.Errorf("dates = %v", d)
	}
}

func TestReopenFindsClips(t *testing.T) {
	s := newStore(t)
	rec := addClip(t, s, "a", time.Now().Add(-time.Hour), 123)
	again, err := NewStore(filepath.Dir(s.BaseDir()))
	if err != nil {
		t.Fatal(err)
	}
	path, got, ok := again.VideoPath(rec.ID)
	if !ok || got.SizeBytes != 123 || !got.StartTime.Equal(rec.StartTime) {
		t.Fatalf("clip not found again: %+v", got)
	}
	if _, err := os.Stat(path); err != nil {
		t.Error(err)
	}
}

func TestRecoverInterruptedClip(t *testing.T) {
	dir := t.TempDir()
	day := filepath.Join(dir, "recordings", "cam1", "2026-12-20")
	if err := os.MkdirAll(day, 0o755); err != nil {
		t.Fatal(err)
	}
	media := testmedia.Init()
	for n := range 51 {
		media = append(media, testmedia.Frame(n, 500)...)
	}
	torn := append(media, testmedia.Frame(51, 500)[:200]...)
	for name, data := range map[string][]byte{
		"20261220_101500_motion.mp4.tmp":   torn,
		"20261220_111500_continuous.mp4":   media, // crashed before the metadata
		"20261220_121500_manual.mp4.tmp":   testmedia.Init(),
		"holiday.mp4":                      media,
		"20261220_131500_unknown.mp4.tmp":  media,
		"20261220_141500_motion.other.tmp": media,
	} {
		if err := os.WriteFile(filepath.Join(day, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	s, err := NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if n := s.RecoverInterrupted(); n != 2 {
		t.Fatalf("recovered %d clips, want 2", n)
	}
	clips := s.List(RecordingFilter{})
	got := clips[1]
	if got.Trigger != "motion" || got.DurationSec != 2.04 || got.StartTime.Local().Hour() != 10 {
		t.Errorf("unexpected recovered clip: %+v", got)
	}
	for _, clip := range clips {
		path, _, _ := s.VideoPath(clip.ID)
		if !isIndexed(path) {
			t.Errorf("%s has no seek index", clip.ID)
		}
	}
	if _, err := os.Stat(filepath.Join(day, "holiday.mp4")); err != nil {
		t.Error("foreign file was touched")
	}
	if _, err := os.Stat(filepath.Join(day, "20261220_121500_manual.mp4.tmp")); err == nil {
		t.Error("clip without media should be removed")
	}
	if n := s.RecoverInterrupted(); n != 0 {
		t.Errorf("second run recovered %d clips", n)
	}
}

func TestClipFromOldDirIsNotListed(t *testing.T) {
	s := newStore(t)
	old := s.BaseDir()
	if err := s.SetDataDir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	s.addFrom(old, Recording{Stem: "a/2026-12-20/x"})
	if n := s.Stats().TotalRecordings; n != 0 {
		t.Errorf("%d clips listed, want 0", n)
	}
}

func TestLockedClipsStay(t *testing.T) {
	s := newStore(t)
	now := time.Now()
	const mb = 1 << 20
	old := addClip(t, s, "a", now.AddDate(0, 0, -9), mb)
	addClip(t, s, "a", now.AddDate(0, 0, -8), mb)
	recent := addClip(t, s, "a", now.Add(-time.Hour), mb)
	if _, err := s.SetMarks(old.ID, Marks{Locked: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	// A locked clip neither gets deleted nor pushes out the others.
	if n := s.EnforceRetention(Limits{Days: 3, Bytes: mb}); n != 1 {
		t.Errorf("%d clips deleted, want 1", n)
	}
	if n, err := s.Delete(old.ID, recent.ID); n != 1 || !errors.Is(err, ErrLocked) {
		t.Errorf("Delete = %d, %v", n, err)
	}

	again, err := NewStore(filepath.Dir(s.BaseDir()))
	if err != nil {
		t.Fatal(err)
	}
	if clips := again.List(RecordingFilter{Locked: true}); len(clips) != 1 || clips[0].ID != old.ID {
		t.Fatalf("lock is lost after a restart: %+v", clips)
	}
	if st := again.Stats(); st.LockedBytes != mb {
		t.Errorf("stats = %+v", st)
	}
	if _, err := again.SetMarks(old.ID, Marks{Locked: ptr(false)}); err != nil {
		t.Fatal(err)
	}
	if n, err := again.Delete(old.ID); n != 1 || err != nil {
		t.Errorf("Delete after unlock = %d, %v", n, err)
	}
}

func TestLowDiskSpace(t *testing.T) {
	s := newStore(t)
	now := time.Now()
	const mb = 1 << 20
	addClip(t, s, "a", now.AddDate(0, 0, -5), mb)
	addClip(t, s, "a", now.AddDate(0, 0, -4), mb)
	addClip(t, s, "a", now.AddDate(0, 0, -3), mb)
	addClip(t, s, "a", now.Add(-time.Hour), mb)
	if n := s.EnforceRetention(Limits{Need: 1.5 * mb}); n != 2 {
		t.Errorf("%d clips deleted, want the 2 oldest", n)
	}
	if n := s.EnforceRetention(Limits{Need: 100 * mb}); n != 1 {
		t.Errorf("%d clips deleted, want 1: the last day must stay", n)
	}

	const gb = 1 << 30
	for total, want := range map[uint64]uint64{4 * gb: 4 * gb / 10, 32 * gb: gb, 100 * gb: 2 * gb, 4000 * gb: 10 * gb} {
		if got := Reserve(total); got != want {
			t.Errorf("Reserve(%d GB) = %d MB", total/gb, got>>20)
		}
	}
}

func TestSpaceGuardStopsUselessDeleting(t *testing.T) {
	const mb = 1 << 20
	now := time.Now()
	var g spaceGuard
	if g.result(100*mb, 200*mb, 105*mb, now) || g.result(100*mb, 50*mb, 0, now) || g.result(0, 50*mb, 50*mb, now) {
		t.Error("paused although deleting helped or did not happen")
	}
	if g.allow(50*mb, now) != 50*mb {
		t.Error("must not be paused")
	}
	if !g.result(100*mb, 200*mb, 199*mb, now) {
		t.Error("deleting into a recycle bin was not noticed")
	}
	if g.allow(199*mb, now.Add(59*time.Minute)) != 0 || g.allow(199*mb, now.Add(61*time.Minute)) == 0 {
		t.Error("the pause must last an hour")
	}
}

func TestNoNewClipOnFullDisk(t *testing.T) {
	s := newStore(t)
	s.full.Store(true)
	if _, err := startClip(s, nil, clipParams{}, nil, nil); !errors.Is(err, ErrDiskFull) {
		t.Errorf("err = %v", err)
	}
}

func TestClearKeepsLocked(t *testing.T) {
	s, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for i, cam := range []string{"a", "a", "b", "b"} {
		stem := cam + "/2026-01-01/clip" + string(rune('0'+i))
		if err := os.MkdirAll(filepath.Dir(stemPath(s.BaseDir(), stem, extVideo)), 0o755); err != nil {
			t.Fatal(err)
		}
		rec := Recording{CameraID: cam, Trigger: triggerMotion, StartTime: now.Add(time.Duration(i) * time.Minute), SizeBytes: 10, Stem: stem}
		if err := os.WriteFile(stemPath(s.BaseDir(), stem, extVideo), make([]byte, 10), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := writeMeta(s.BaseDir(), &rec); err != nil {
			t.Fatal(err)
		}
		s.Add(rec)
	}
	foreign := filepath.Join(s.BaseDir(), "a", "2026-01-01", "notes.txt")
	if err := os.WriteFile(foreign, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	locked := s.List(RecordingFilter{CameraIDs: []string{"b"}})[0].ID
	if _, err := s.SetMarks(locked, Marks{Locked: ptr(true), FalseAlarm: ptr(true)}); err != nil {
		t.Fatal(err)
	}

	if n, err := s.Clear("a"); n != 2 || err != nil {
		t.Errorf("Clear(a) = %d, %v", n, err)
	}
	if refs := s.Cameras(); len(refs) != 1 || refs[0].Clips != 1 || refs[0].Bytes != 10 || refs[0].Locked != 1 || !slices.Equal(refs[0].Kinds, []string{"motion"}) {
		t.Errorf("cameras = %+v", refs)
	}
	if n, err := s.Clear(""); n != 1 || err != nil {
		t.Errorf("Clear() = %d, %v", n, err)
	}
	left := s.List(RecordingFilter{False: true})
	if len(left) != 1 || left[0].ID != locked || !left[0].Locked {
		t.Errorf("left = %+v", left)
	}
	if _, err := os.Stat(foreign); err != nil {
		t.Errorf("a file that is not a recording was deleted: %v", err)
	}
}

// A clip whose metadata were cut off by a full disk must not disappear.
func TestDamagedMetadata(t *testing.T) {
	t.Parallel()
	s := newStore(t)
	rec := addVideo(t, s, time.Now().Add(-time.Hour).Truncate(time.Second), 4)
	meta := stemPath(s.BaseDir(), rec.Stem, extMeta)
	if err := os.WriteFile(meta, []byte(`{"id": "yard`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(meta+safefile.Temp, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	again, err := NewStore(filepath.Dir(s.BaseDir()))
	if err != nil {
		t.Fatal(err)
	}
	if n := again.RecoverInterrupted(); n != 1 {
		t.Fatalf("recovered %d clips, want 1", n)
	}
	list := again.List(RecordingFilter{})
	if len(list) != 1 || list[0].ID != rec.ID || list[0].DurationSec <= 0 || list[0].SizeBytes == 0 {
		t.Errorf("clips = %+v", list)
	}
	if _, err := readMeta(s.BaseDir(), rec.Stem); err != nil {
		t.Errorf("the metadata were not written again: %v", err)
	}
}
