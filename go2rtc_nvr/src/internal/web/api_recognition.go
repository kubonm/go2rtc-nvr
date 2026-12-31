package web

import (
	"fmt"
	"net/http"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/nvr"
)

// correct learns that clips do not show what they were marked with.
func (s *Server) correct(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		IDs  []string `json:"ids"`
		Kind string   `json:"kind"`
		Is   string   `json:"is"` // what is there instead, may be left out
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	if len(in.IDs) == 0 || in.Kind == "" {
		return fmt.Errorf("ids and kind are required: %w", config.ErrInvalid)
	}
	for _, id := range in.IDs {
		if err := s.requireClip(from(r), id, config.LevelControl); err != nil {
			return err
		}
	}
	changed, lesson, err := s.mgr.Correct(nvr.Correction{IDs: in.IDs, Kind: in.Kind, Is: in.Is, By: nvr.ByUser})
	if err != nil {
		return err
	}
	s.mgr.Publish(nvr.Event{Type: nvr.EventRecordingSaved}) // to load them again
	return ok(w, map[string]any{"changed": changed, "lesson": lesson})
}

// addMark marks clips with something that was missed, or takes such a mark back.
func (s *Server) addMark(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		IDs   []string `json:"ids"`
		Kind  string   `json:"kind"`
		Shows bool     `json:"shows"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	if len(in.IDs) == 0 {
		return fmt.Errorf("ids are required: %w", config.ErrInvalid)
	}
	for _, id := range in.IDs {
		if err := s.requireClip(from(r), id, config.LevelControl); err != nil {
			return err
		}
	}
	changed, err := s.mgr.Add(in.IDs, in.Kind, in.Shows)
	if err != nil {
		return err
	}
	s.mgr.Publish(nvr.Event{Type: nvr.EventRecordingSaved}) // to load them again
	return ok(w, map[string]any{"changed": changed})
}

// forget takes one lesson back, or all of them, which only an administrator may.
func (s *Server) forget(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	if id != "" && !from(r).admin() {
		cam, _, found := s.mgr.LessonCamera(id)
		if !found {
			return config.ErrNotFound
		}
		if err := from(r).require(cam, config.LevelControl); err != nil {
			return err
		}
	}
	s.mgr.Uncorrect(id)
	s.mgr.Publish(nvr.Event{Type: nvr.EventRecordingSaved})
	return ok(w, map[string]any{"lessons": s.mgr.Lessons()})
}

// learning tells what was marked, what of it was wrong and what was learned.
func (s *Server) learning(w http.ResponseWriter, _ *http.Request) error { return ok(w, s.learned()) }

func (s *Server) learned() map[string]any {
	cameras, days := s.mgr.Learning(time.Now())
	return map[string]any{"cameras": cameras, "days": days}
}

// similar lists clips with an animal that looks like the one in this clip.
func (s *Server) similar(w http.ResponseWriter, r *http.Request) error {
	list := []nvr.Recording{}
	if ids, none := s.narrow(from(r), nil); !none {
		var err error
		if list, err = s.store.Similar(r.PathValue("id"), ids); err != nil {
			return err
		}
	}
	return ok(w, map[string]any{"recordings": list})
}
