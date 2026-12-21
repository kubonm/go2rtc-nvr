package nvr

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestEnforceRetentionByQuota(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	// Create 3 dummy clips of 1 MB each (3 MB total), oldest first.
	t0 := time.Now().Add(-3 * time.Hour)
	for i := 0; i < 3; i++ {
		id := "cam1__2026-12-20__clip" + string(rune('1'+i))
		relStem := filepath.Join("cam1", "2026-12-20", "clip"+string(rune('1'+i)))
		absDir := filepath.Join(store.BaseDir(), "cam1", "2026-12-20")
		if err := os.MkdirAll(absDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(store.BaseDir(), relStem+".mp4"), make([]byte, 1024*1024), 0o644); err != nil {
			t.Fatal(err)
		}
		store.Add(Recording{
			ID:        id,
			CameraID:  "cam1",
			Trigger:   "motion",
			StartTime: t0.Add(time.Duration(i) * time.Hour),
			SizeBytes: 1024 * 1024,
			RelVideo:  relStem + ".mp4",
		})
	}

	// Set quota to ~1.5 MB (0.0015 GB) -> oldest 2 clips should be rotated out, leaving newest 1 clip.
	deleted := store.EnforceRetention(0, 0.0015)
	if deleted != 2 {
		t.Fatalf("expected 2 clips rotated out, got %d", deleted)
	}
	rem := store.List(RecordingFilter{})
	if len(rem) != 1 || rem[0].ID != "cam1__2026-12-20__clip3" {
		t.Fatalf("expected newest clip3 to remain, got %+v", rem)
	}
}
