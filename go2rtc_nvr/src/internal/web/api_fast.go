package web

import (
	"net/http"
	"slices"
	"strings"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/nvr"
)

// listFast lists the fast timelapses of all cameras, the latest first, each with
// a picture from its middle.
func (s *Server) listFast(w http.ResponseWriter, r *http.Request) error {
	type run struct {
		nvr.FastTimelapse
		CameraID string `json:"camera_id"`
		Picture  string `json:"picture,omitempty"`
	}
	out := []run{}
	for _, cam := range s.cfg.Snapshot().Cameras {
		if !cam.Enabled || !from(r).allows(cam.ID, config.LevelView) {
			continue
		}
		for _, f := range s.store.FastTimelapses(cam.ID) {
			one := run{FastTimelapse: f, CameraID: cam.ID}
			if names, err := s.store.FastPictures(cam.ID, f.ID); err == nil && len(names) > 0 {
				one.Picture = names[len(names)/2]
			}
			out = append(out, one)
		}
	}
	slices.SortStableFunc(out, func(a, b run) int { return b.From.Compare(a.From) })
	return ok(w, map[string]any{"runs": out})
}

// startFast begins a fast timelapse, at once or later. It ends by itself.
func (s *Server) startFast(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		From    time.Time `json:"from"` // zero is now
		Seconds int       `json:"seconds"`
		Minutes int       `json:"minutes"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	run, err := s.mgr.StartFast(r.PathValue("id"), in.From, in.Seconds, in.Minutes)
	if err != nil {
		return err
	}
	what := "fast_on"
	if run.Planned {
		what = "fast_plan"
	}
	s.did(r, what, s.cameraName(r.PathValue("id")))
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
