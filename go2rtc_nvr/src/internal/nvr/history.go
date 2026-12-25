package nvr

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

// Kinds of history entries.
const (
	HistoryStarted  = "started"  // the NVR started
	HistoryOffline  = "offline"  // a camera was unreachable
	HistorySnapshot = "snapshot" // go2rtc gave no snapshots for motion detection
	HistoryRecord   = "record"   // a clip could not be written
	HistoryDiskFull = "disk_full"
	HistoryDeleted  = "deleted"
	HistoryNotify   = "notify"  // a message could not be sent
	HistoryChanged  = "changed" // a user changed something
)

const (
	historyLimit = 300
	// A camera that keeps dropping out makes one entry, not hundreds.
	historyMerge = 2 * time.Minute
	// Short hiccups are not worth remembering.
	historyShortest = 5 * time.Second
	// Clicks of a user that belong together make one entry.
	historyRepeat = 10 * time.Minute
	historyDelay  = 10 * time.Second // collects changes, to spare an SD card
)

// HistoryEntry is one thing worth knowing about later. Entries with Open set
// have not ended yet.
type HistoryEntry struct {
	Kind       string    `json:"kind"`
	Start      time.Time `json:"start"`
	End        time.Time `json:"end,omitzero"`
	Open       bool      `json:"open,omitempty"`
	CameraID   string    `json:"camera_id,omitempty"`
	CameraName string    `json:"camera_name,omitempty"`
	Text       string    `json:"text,omitempty"`
	Reason     string    `json:"reason,omitempty"` // of deleting: "limits", "low_space" or "user"
	User       string    `json:"user,omitempty"`   // who did it, if it is known
	What       string    `json:"what,omitempty"`   // was changed, see changed
	Count      int       `json:"count,omitempty"`
	Bytes      int64     `json:"bytes,omitempty"`
}

// History remembers outages, errors and deletions. A nil History ignores
// everything.
type History struct {
	mu      sync.Mutex
	path    string // "" keeps it in memory only
	entries []HistoryEntry
	timer   *time.Timer
}

// OpenHistory reads the history of earlier runs. A damaged file starts a new one.
func OpenHistory(path string) *History {
	h := &History{path: path}
	if path == "" {
		return h
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return h
	}
	if err := json.Unmarshal(raw, &h.entries); err != nil {
		log.Printf("[history] starting a new one: %v", err)
		h.entries = nil
	}
	// What went on when the NVR stopped has no known end.
	for i := range h.entries {
		h.entries[i].Open = false
	}
	return h
}

// List returns the newest entries first.
func (h *History) List() []HistoryEntry {
	out := []HistoryEntry{}
	if h == nil {
		return out
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, e := range slices.Backward(h.entries) {
		if e.Open && time.Since(e.Start) < historyShortest {
			continue
		}
		out = append(out, e)
	}
	return out
}

func (h *History) add(e HistoryEntry) {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.addLocked(e)
}

func (h *History) addLocked(e HistoryEntry) {
	if e.Start.IsZero() {
		e.Start = time.Now()
	}
	h.entries = append(h.entries, e)
	if extra := len(h.entries) - historyLimit; extra > 0 {
		h.entries = slices.Delete(h.entries, 0, extra)
	}
	h.saveLaterLocked()
}

// lastLocked finds the newest entry of this kind and camera.
func (h *History) lastLocked(kind, cameraID string) *HistoryEntry {
	for i := len(h.entries) - 1; i >= 0; i-- {
		if e := &h.entries[i]; e.Kind == kind && e.CameraID == cameraID {
			return e
		}
	}
	return nil
}

// begin opens an entry that lasts until end. It continues a recent one.
func (h *History) begin(kind, cameraID, cameraName, text string) {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	last := h.lastLocked(kind, cameraID)
	switch {
	case last != nil && last.Open:
		if text != "" {
			last.Text = text
		}
	case last != nil && time.Since(last.End) < historyMerge:
		last.Open, last.End = true, time.Time{}
		last.Count = max(last.Count, 1) + 1
		h.saveLaterLocked()
	default:
		h.addLocked(HistoryEntry{Kind: kind, CameraID: cameraID, CameraName: cameraName, Text: text, Open: true})
	}
}

func (h *History) end(kind, cameraID string) {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	last := h.lastLocked(kind, cameraID)
	if last == nil || !last.Open {
		return
	}
	last.Open, last.End = false, time.Now()
	if last.Count == 0 && last.End.Sub(last.Start) < historyShortest {
		*last = HistoryEntry{} // marked for removal
		h.entries = slices.DeleteFunc(h.entries, func(e HistoryEntry) bool { return e.Kind == "" })
	}
	h.saveLaterLocked()
}

// failed records an error of a camera; repeating it only raises the count.
func (h *History) failed(kind, cameraID, cameraName, text string) {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	now := time.Now()
	if last := h.lastLocked(kind, cameraID); last != nil && last.Text == text &&
		now.Sub(last.Start) < 24*time.Hour && now.Sub(later(last.Start, last.End)) < 10*time.Minute {
		last.End, last.Count = now, max(last.Count, 1)+1
		h.saveLaterLocked()
		return
	}
	h.addLocked(HistoryEntry{Kind: kind, CameraID: cameraID, CameraName: cameraName, Text: text})
}

// changed records who changed what. Name is the camera, server or user that it
// was about. Doing the same again shortly after only raises the count.
func (h *History) changed(user, what, name string) {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	now := time.Now()
	for i := len(h.entries) - 1; i >= 0; i-- {
		e := &h.entries[i]
		if now.Sub(later(e.Start, e.End)) > historyRepeat {
			break
		}
		if e.Kind == HistoryChanged && e.User == user && e.What == what && e.Text == name {
			e.End, e.Count = now, max(e.Count, 1)+1
			h.saveLaterLocked()
			return
		}
	}
	h.addLocked(HistoryEntry{Kind: HistoryChanged, User: user, What: what, Text: name})
}

// deleted sums up what was deleted for one reason during a day, or by one user
// within a while.
func (h *History) deleted(reason, user string, count int, bytes int64) {
	if h == nil || count == 0 {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	now := time.Now()
	today := now.Format(dateLayout)
	for i := len(h.entries) - 1; i >= 0; i-- {
		e := &h.entries[i]
		if e.Start.Local().Format(dateLayout) != today {
			break
		}
		if e.Kind == HistoryDeleted && e.Reason == reason && e.User == user &&
			(reason != "user" || now.Sub(later(e.Start, e.End)) < historyRepeat) {
			e.End, e.Count, e.Bytes = now, e.Count+count, e.Bytes+bytes
			h.saveLaterLocked()
			return
		}
	}
	h.addLocked(HistoryEntry{Kind: HistoryDeleted, Reason: reason, User: user, Count: count, Bytes: bytes})
}

func (h *History) saveLaterLocked() {
	if h.path != "" && h.timer == nil {
		h.timer = time.AfterFunc(historyDelay, h.Save)
	}
}

// Save writes pending changes now.
func (h *History) Save() {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.timer == nil {
		return
	}
	h.timer.Stop()
	h.timer = nil
	raw, err := json.Marshal(h.entries)
	if err == nil {
		err = os.MkdirAll(filepath.Dir(h.path), 0o755)
	}
	if err == nil {
		err = os.WriteFile(h.path+".tmp", raw, 0o600)
	}
	if err == nil {
		err = os.Rename(h.path+".tmp", h.path)
	}
	if err != nil {
		log.Printf("[history] cannot save: %v", err)
	}
}

func later(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}
