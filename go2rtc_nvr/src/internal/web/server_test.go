package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/nvr"
)

func TestHandleBulkDeleteRecordings(t *testing.T) {
	dir := t.TempDir()
	store, err := nvr.NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	for _, id := range []string{"c1", "c2", "c3"} {
		relDir := filepath.Join("cam1", "2026-12-20")
		absDir := filepath.Join(store.BaseDir(), relDir)
		if err := os.MkdirAll(absDir, 0o755); err != nil {
			t.Fatal(err)
		}
		relVideo := filepath.Join(relDir, id+".mp4")
		if err := os.WriteFile(filepath.Join(store.BaseDir(), relVideo), []byte("mp4"), 0o644); err != nil {
			t.Fatal(err)
		}
		store.Add(nvr.Recording{
			ID:        id,
			CameraID:  "cam1",
			Trigger:   "motion",
			StartTime: time.Now(),
			SizeBytes: 3,
			RelVideo:  relVideo,
		})
	}

	cfg := config.DefaultConfig()
	mgr := nvr.NewManager(cfg, store)
	srv := NewServer(cfg, store, mgr)

	body, _ := json.Marshal(map[string]any{"ids": []string{"c1", "c3", "missing"}})
	req := httptest.NewRequest(http.MethodPost, "/api/recordings/bulk-delete", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Deleted int `json:"deleted"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Deleted != 2 {
		t.Fatalf("expected deleted=2, got %d", resp.Deleted)
	}
	rem := store.List(nvr.RecordingFilter{})
	if len(rem) != 1 || rem[0].ID != "c2" {
		t.Fatalf("expected only c2 remaining, got %+v", rem)
	}
}
