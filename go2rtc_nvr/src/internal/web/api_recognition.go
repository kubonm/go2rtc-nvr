package web

import (
	"fmt"
	"net/http"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/nvr"
)

// correct learns that clips do not show what they were marked with.
func (s *Server) correct(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		IDs  []string `json:"ids"`
		Kind string   `json:"kind"`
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
	changed, lesson, err := s.mgr.Correct(in.IDs, in.Kind)
	if err != nil {
		return err
	}
	s.mgr.Publish(nvr.Event{Type: nvr.EventRecordingSaved}) // to load them again
	return ok(w, map[string]any{"changed": changed, "lesson": lesson})
}

// forget takes one lesson back, or all of them, which only an administrator may.
func (s *Server) forget(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	if id != "" && !from(r).admin() {
		cam, found := s.mgr.LessonCamera(id)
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
