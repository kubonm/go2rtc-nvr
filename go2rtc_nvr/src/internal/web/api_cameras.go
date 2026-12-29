package web

import (
	"net/http"
	"os"
	"slices"
	"strings"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/nvr"
)

func (s *Server) listCameras(w http.ResponseWriter, r *http.Request) error {
	if a := from(r); !a.admin() {
		// Cameras that are turned off are only for those who can turn them on.
		all, off := s.mgr.Statuses(), make(map[string]bool)
		for _, c := range all {
			off[c.ID] = !c.Enabled
		}
		return ok(w, map[string]any{
			"cameras":  a.statuses(slices.DeleteFunc(all, func(c nvr.CameraStatus) bool { return !c.Enabled })),
			"servers":  []serverDTO{},
			"recorded": slices.DeleteFunc(s.store.Cameras(), func(c nvr.CameraRef) bool { return off[c.ID] || !a.allows(c.ID, config.LevelView) }),
		})
	}
	return ok(w, map[string]any{
		"cameras":  s.mgr.Statuses(),
		"servers":  serverList(s.cfg.Snapshot()),
		"recorded": s.store.Cameras(),
	})
}

func (s *Server) createCamera(w http.ResponseWriter, r *http.Request) error {
	var cam config.Camera
	if err := readJSON(r, &cam); err != nil {
		return err
	}
	err := s.cfg.Update(func(d *config.Data) (err error) {
		cam, err = d.AddCamera(cam)
		return err
	})
	if err != nil {
		return err
	}
	s.did(r, "camera_new", cam.Name)
	s.mgr.SyncCameras()
	return writeJSON(w, http.StatusCreated, cam)
}

// orderCameras stores the order in which all users see the cameras.
func (s *Server) orderCameras(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		IDs []string `json:"ids"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	if err := s.cfg.Update(func(d *config.Data) error { d.OrderCameras(in.IDs); return nil }); err != nil {
		return err
	}
	s.mgr.SyncCameras()
	return s.listCameras(w, r)
}

func (s *Server) updateCamera(w http.ResponseWriter, r *http.Request) error {
	var patch config.CameraPatch
	if err := readJSON(r, &patch); err != nil {
		return err
	}
	return s.patchCamera(w, r, patch)
}

func (s *Server) enableCamera(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Enabled bool `json:"enabled"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	return s.patchCamera(w, r, config.CameraPatch{Enabled: &in.Enabled})
}

func (s *Server) patchCamera(w http.ResponseWriter, r *http.Request, patch config.CameraPatch) error {
	id := r.PathValue("id")
	var before config.Camera
	err := s.cfg.UpdateCamera(id, func(c *config.Camera) { before = *c; patch.Apply(c) })
	if err != nil {
		return err
	}
	s.mgr.SyncCameras()
	st, err := s.mgr.Status(id)
	if err != nil {
		return err
	}
	what := "camera"
	if patch.Enabled != nil && *patch.Enabled != before.Enabled {
		what = "camera_off"
		if *patch.Enabled {
			what = "camera_on"
		}
	}
	s.did(r, what, st.Name)
	return ok(w, st)
}

func (s *Server) deleteCamera(w http.ResponseWriter, r *http.Request) error {
	name := s.cameraName(r.PathValue("id"))
	if err := s.cfg.Update(func(d *config.Data) error { return d.RemoveCamera(r.PathValue("id")) }); err != nil {
		return err
	}
	s.did(r, "camera_gone", name)
	s.mgr.SyncCameras()
	return ok(w, map[string]bool{"deleted": true})
}

func (s *Server) cameraName(id string) string {
	for _, c := range s.cfg.Snapshot().Cameras {
		if c.ID == id {
			return c.Name
		}
	}
	return id
}

func (s *Server) recordCamera(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Recording bool `json:"recording"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	worker, err := s.mgr.Worker(r.PathValue("id"))
	if err != nil {
		return err
	}
	if err := worker.SetManualRecording(in.Recording); err != nil {
		return statusError{http.StatusConflict, err}
	}
	st, err := s.mgr.Status(r.PathValue("id"))
	if err != nil {
		return err
	}
	return ok(w, from(r).status(st))
}

func (s *Server) cameraSnapshot(w http.ResponseWriter, r *http.Request) error {
	worker, err := s.mgr.Worker(r.PathValue("id"))
	if err != nil {
		return err
	}
	st := worker.Status()
	srv, err := s.cfg.Server(st.ServerID)
	if err != nil {
		return err
	}
	stream := st.DetectStream
	if r.URL.Query().Get("quality") == "hd" {
		stream = st.Stream
	}
	jpeg, err := s.client.Snapshot(r.Context(), srv, stream, 0)
	if err != nil {
		return badGateway(from(r).explain(err))
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(jpeg)
	return nil
}

// cameraTuning suggests settings from the clips marked as false alarms.
func (s *Server) cameraTuning(w http.ResponseWriter, r *http.Request) error {
	tuning, err := s.mgr.Tuning(r.PathValue("id"))
	if err != nil {
		return err
	}
	return ok(w, tuning)
}

// lastPicture is the latest one on the disk, so go2rtc has no work with it. It is
// shown until the live picture is there.
func (s *Server) lastPicture(w http.ResponseWriter, r *http.Request) {
	name, at, found := s.store.LastPicture(r.PathValue("id"))
	if !found {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	w.Header().Set("Cache-Control", "no-store")
	http.ServeContent(w, r, "last.jpg", at, f)
}

// timelapse lists the pictures taken every hour, by their local time.
func (s *Server) timelapse(w http.ResponseWriter, r *http.Request) error {
	return ok(w, map[string]any{"pictures": s.store.Timelapse(r.PathValue("id")), "fast": s.store.FastTimelapses(r.PathValue("id"))})
}

func (s *Server) timelapsePicture(w http.ResponseWriter, r *http.Request) {
	name, found := s.store.TimelapsePath(r.PathValue("id"), strings.TrimSuffix(r.PathValue("picture"), ".jpg"))
	if !found {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=604800, immutable")
	http.ServeFile(w, r, name)
}

// cameraStream tells where the picture of a camera gets stuck.
func (s *Server) cameraStream(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	st, err := s.mgr.StreamState(r.Context(), id)
	if err != nil {
		return err
	}
	cam, err := s.mgr.Status(id)
	if err != nil {
		return err
	}
	return ok(w, struct {
		nvr.StreamState
		Camera nvr.CameraStatus `json:"camera"`
	}{st, cam})
}
