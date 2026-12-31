package web

import (
	"encoding/json"
	"net/http"
	"slices"
	"sync"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/fmp4"
	"go2rtc-nvr/internal/nvr"
)

const playedMost = 40 // reports that are kept, in memory only

// played is how well a fast playback went in a browser, see playstats.js.
type played struct {
	Time      time.Time      `json:"time"`
	Rate      float64        `json:"rate"`
	Cameras   []string       `json:"cameras"`
	Millis    int            `json:"ms"`
	Waiting   int            `json:"waiting_ms"`
	Held      int            `json:"held_ms"`  // of these, all cameras stood still
	Still     int            `json:"still_ms"` // the longest time a whole clip showed no new picture
	Waits     int            `json:"waits"`
	Why       map[string]int `json:"why"` // ms of waiting by its reason
	Light     int            `json:"light_ms"`
	Pictures  int            `json:"pictures"`
	Dropped   int            `json:"dropped"`
	LineMbits float64        `json:"line_mbit"`
	Size      string         `json:"size"`
	Whole     []string       `json:"whole"` // cameras that were played as a whole at the end
	Every     int            `json:"every"` // keyframe was played, 1 = all of them
	Cores     int            `json:"cores"`
	Browser   string         `json:"browser"`
}

type playedList struct {
	mu   sync.Mutex
	list []played
}

// debugging tells whether a computer may read, so that pages report to it.
func (s *Server) debugging() bool {
	d := s.cfg.Snapshot().Debug
	return d.Key != "" && time.Now().Before(d.Until)
}

func (s *Server) reportPlayback(w http.ResponseWriter, r *http.Request) error {
	var in played
	if err := readJSON(r, &in); err != nil {
		return err
	}
	if len(in.Cameras) > 64 || len(in.Whole) > len(in.Cameras) || len(in.Why) > 16 || len(in.Size) > 20 || len(in.Browser) > 40 {
		return config.ErrInvalid
	}
	for _, id := range slices.Concat(in.Cameras, in.Whole) {
		if err := from(r).require(id, config.LevelView); err != nil {
			return err
		}
	}
	if s.debugging() {
		in.Time = time.Now()
		s.played.mu.Lock()
		s.played.list = append(s.played.list, in)
		if n := len(s.played.list) - playedMost; n > 0 {
			s.played.list = slices.Delete(s.played.list, 0, n)
		}
		s.played.mu.Unlock()
	}
	return ok(w, map[string]any{"ok": true})
}

func mcpPlayed(s *Server, _ json.RawMessage) ([]mcpContent, error) {
	s.played.mu.Lock()
	list := slices.Clone(s.played.list)
	s.played.mu.Unlock()
	slices.Reverse(list)
	if list == nil {
		list = []played{}
	}
	return textOf(list)
}

func mcpFile(s *Server, raw json.RawMessage) ([]mcpContent, error) {
	var in struct {
		IDs []string `json:"ids"`
	}
	if err := arguments(raw, &in); err != nil {
		return nil, err
	}
	type file struct {
		ID string `json:"id"`
		*fmp4.Facts
		nvr.ReadTime
		Error string `json:"error,omitempty"`
	}
	out := []file{}
	for _, id := range in.IDs[:min(len(in.IDs), mcpPictures)] {
		one := file{ID: id}
		facts, took, err := s.store.LookInto(id)
		if one.Facts, one.ReadTime = facts, took; err != nil {
			one.Error = s.cleaner()(err.Error())
		}
		out = append(out, one)
	}
	return textOf(out)
}
