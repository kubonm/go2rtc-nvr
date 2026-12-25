package nvr

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestHistory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	h := OpenHistory(path)

	h.begin(HistoryOffline, "a", "A", "timeout")
	h.end(HistoryOffline, "a")
	if n := len(h.List()); n != 0 {
		t.Errorf("a short hiccup should not be listed, got %d entries", n)
	}

	// Dropping out again and again is one entry.
	h.begin(HistoryOffline, "a", "A", "timeout")
	h.entries[0].Start = time.Now().Add(-time.Hour)
	h.end(HistoryOffline, "a")
	h.begin(HistoryOffline, "a", "A", "refused")
	h.begin(HistoryOffline, "b", "B", "refused")
	h.entries[1].Start = time.Now().Add(-time.Minute)
	if l := h.List(); len(l) != 2 || l[1].Count != 2 || !l[1].Open || l[0].CameraID != "b" {
		t.Errorf("list = %+v", l)
	}

	for range 3 {
		h.failed(HistoryRecord, "a", "A", "no space")
		h.deleted("limits", "", 2, 100)
	}
	h.deleted("user", "", 5, 500)
	l := h.List()
	if len(l) != 5 || l[2].Count != 3 || l[1].Count != 6 || l[1].Bytes != 300 || l[0].Reason != "user" {
		t.Errorf("list = %+v", l)
	}

	h.Save()
	again := OpenHistory(path).List()
	if len(again) != 5 || again[4].Open || again[4].Text != "timeout" {
		t.Errorf("after a restart = %+v", again)
	}

	if err := os.WriteFile(path, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if l := OpenHistory(path).List(); len(l) != 0 {
		t.Errorf("damaged file = %+v", l)
	}
	var none *History
	none.begin(HistoryOffline, "a", "A", "")
	none.end(HistoryOffline, "a")
	none.Save()
}
