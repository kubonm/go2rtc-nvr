package web

import (
	"net/http"
	"strings"
)

// startFast begins a fast timelapse, which ends by itself.
func (s *Server) startFast(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Seconds int `json:"seconds"`
		Minutes int `json:"minutes"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	run, err := s.mgr.StartFast(r.PathValue("id"), in.Seconds, in.Minutes)
	if err != nil {
		return err
	}
	s.did(r, "fast_on", s.cameraName(r.PathValue("id")))
	return writeJSON(w, http.StatusCreated, run)
}

func (s *Server) fastPictures(w http.ResponseWriter, r *http.Request) error {
	names, err := s.store.FastPictures(r.PathValue("id"), r.PathValue("run"))
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"pictures": names})
}

func (s *Server) stopFast(w http.ResponseWriter, r *http.Request) error {
	if err := s.mgr.StopFast(r.PathValue("id"), r.PathValue("run")); err != nil {
		return err
	}
	return ok(w, map[string]any{"ok": true})
}

func (s *Server) deleteFast(w http.ResponseWriter, r *http.Request) error {
	if err := s.mgr.DeleteFast(r.PathValue("id"), r.PathValue("run")); err != nil {
		return err
	}
	s.did(r, "fast_gone", s.cameraName(r.PathValue("id")))
	return ok(w, map[string]any{"ok": true})
}

func (s *Server) fastPicture(w http.ResponseWriter, r *http.Request) {
	name, found := s.store.FastPath(r.PathValue("id"), r.PathValue("run"), strings.TrimSuffix(r.PathValue("picture"), ".jpg"))
	if !found {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=604800, immutable")
	http.ServeFile(w, r, name)
}
