package web

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"go2rtc-nvr/internal/nvr"
)

// seenTimes remembers when each user looked at the events the last time, so that
// what is new is the same on all of their devices.
type seenTimes struct {
	path string // "" keeps it only in memory

	mu    sync.Mutex
	times map[string]time.Time // by user ID, "" is the owner
}

func openSeen(path string) *seenTimes {
	s := &seenTimes{path: path, times: make(map[string]time.Time)}
	raw, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(raw, &s.times)
	}
	if err != nil && path != "" && !os.IsNotExist(err) {
		log.Printf("[web] cannot read %s: %v", path, err)
	}
	if s.times == nil { // the file says null
		s.times = make(map[string]time.Time)
	}
	return s
}

func (s *seenTimes) of(user string) time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.times[user]
}

// mark moves the time of a user forward, never back, and returns it.
func (s *seenTimes) mark(user string, at time.Time) (last time.Time, moved bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !at.After(s.times[user]) {
		return s.times[user], false
	}
	s.times[user] = at
	if s.path != "" {
		if err := s.save(); err != nil {
			log.Printf("[web] cannot save %s: %v", s.path, err)
		}
	}
	return at, true
}

func (s *seenTimes) save() error {
	raw, err := json.Marshal(s.times)
	if err != nil {
		return err
	}
	if err := os.WriteFile(s.path+".tmp", raw, 0o600); err != nil {
		return err
	}
	return os.Rename(s.path+".tmp", s.path)
}

// markSeen notes that the user has seen the events up to now, or up to an
// earlier time that a device remembered by itself.
func (s *Server) markSeen(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		At time.Time `json:"at"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	at := time.Now().Truncate(time.Millisecond)
	if !in.At.IsZero() && in.At.Before(at) {
		at = in.At
	}
	user := from(r).user.ID
	last, moved := s.seen.mark(user, at)
	if moved {
		s.mgr.Publish(nvr.Event{Type: nvr.EventSeen, User: user, Seen: &last})
	}
	return ok(w, map[string]any{"seen": last})
}
