package web

import (
	"net/http"
	"strconv"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/nvr"
)

// Deleted clips that can still be restored. Whoever may delete the recordings of
// a camera sees them and may bring them back.

func (s *Server) listBin(w http.ResponseWriter, r *http.Request) error {
	out := []nvr.Recording{}
	for _, rec := range s.store.Bin() {
		if from(r).allows(rec.CameraID, config.LevelDelete) {
			out = append(out, rec)
		}
	}
	return ok(w, map[string]any{"recordings": out})
}

func (s *Server) binThumb(w http.ResponseWriter, r *http.Request) {
	path, rec, found := s.store.BinThumb(r.PathValue("id"))
	if !found || !rec.HasThumb || !from(r).allows(rec.CameraID, config.LevelDelete) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=86400")
	http.ServeFile(w, r, path)
}

func (s *Server) restoreFromBin(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		IDs []string `json:"ids"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	var ids []string
	for _, id := range in.IDs {
		if _, rec, found := s.store.BinThumb(id); found && from(r).allows(rec.CameraID, config.LevelDelete) {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return config.ErrNotFound
	}
	n, err := s.store.Restore(ids...)
	if n > 0 {
		s.did(r, "restored", strconv.Itoa(n))
	}
	resp := map[string]any{"restored": n}
	if err != nil {
		resp["error"] = err.Error()
	}
	return ok(w, resp)
}

func (s *Server) emptyBin(w http.ResponseWriter, r *http.Request) error {
	freed := s.store.EmptyBin(func(rec nvr.Recording) bool { return from(r).allows(rec.CameraID, config.LevelDelete) })
	return ok(w, map[string]any{"freed_bytes": freed})
}
