package nvr

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCatalog(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	base := filepath.Join(dir, "recordings")
	long := time.Now().Add(-time.Hour).Truncate(time.Second)
	clip := func(stem string, r Recording) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(stemPath(base, stem, "")), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(stemPath(base, stem, extVideo), []byte("12345"), 0o600); err != nil {
			t.Fatal(err)
		}
		r.Stem = stem
		if err := writeMeta(base, &r); err != nil {
			t.Fatal(err)
		}
	}
	age := func(day string) { // as if nothing had changed for an hour
		if err := os.Chtimes(filepath.Join(base, "yard", day), long, long); err != nil {
			t.Fatal(err)
		}
	}
	a, b, c := "yard/2026-01-01/20260101_100000_motion", "yard/2026-01-01/20260101_110000_motion", "yard/2026-01-02/20260102_100000_motion"
	seen := Seen{Things: []string{"person"}, Marks: []Mark{{Kind: "person", Print: []byte{1, 2}}}}
	clip(a, Recording{CameraID: "yard", StartTime: long, Seen: seen})
	clip(c, Recording{CameraID: "yard", StartTime: long.Add(time.Minute)})
	age("2026-01-01")
	age("2026-01-02")

	open := func(clips, wantRead int) *Store {
		t.Helper()
		_, _, _, read, err := scan(base, readCatalog(base))
		if err != nil || read != wantRead {
			t.Errorf("%d descriptions were read, not %d (%v)", read, wantRead, err)
		}
		s, err := NewStore(dir)
		if err != nil || len(s.items) != clips {
			t.Fatalf("%d clips, want %d (%v)", len(s.items), clips, err)
		}
		return s
	}
	open(2, 2)
	s := open(2, 0)
	if _, rec, ok := s.VideoPath(encodeID(a)); !ok || rec.SizeBytes != 5 || rec.Stem != a || len(rec.Marks) != 1 || len(rec.Marks[0].Print) != 2 || !rec.StartTime.Equal(long) {
		t.Errorf("from the catalog: %+v", rec)
	}

	// A changed description, also of a folder that keeps its other clips.
	locked := true
	if _, err := s.SetMarks(encodeID(a), Marks{Locked: &locked}); err != nil {
		t.Fatal(err)
	}
	s = open(2, 1)
	if _, rec, _ := s.VideoPath(encodeID(a)); !rec.Locked {
		t.Error("the lock was forgotten")
	}

	// New and unfinished clips are found even where folders keep their times.
	age("2026-01-01")
	open(2, 1)
	clip(b, Recording{CameraID: "yard", StartTime: long})
	if err := os.WriteFile(stemPath(base, "yard/2026-01-02/20260102_120000_motion", extTemp), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	age("2026-01-01")
	age("2026-01-02")
	if s = open(3, 1); len(s.interrupted) != 1 {
		t.Errorf("unfinished: %v", s.interrupted)
	}

	if err := os.RemoveAll(filepath.Join(base, "yard", "2026-01-02")); err != nil {
		t.Fatal(err)
	}
	open(2, 0)
	if n := len(readCatalog(base).Days); n != 1 {
		t.Errorf("the catalog has %d days", n)
	}
	if err := os.WriteFile(catalogOf(base), []byte("nonsense"), 0o600); err != nil {
		t.Fatal(err)
	}
	open(2, 2)
}
