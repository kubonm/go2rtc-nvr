package web

import (
	"net/http"

	"go2rtc-nvr/internal/config"
)

func (s *Server) listCameras(w http.ResponseWriter, r *http.Request) error {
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
	if err := s.cfg.UpdateCamera(id, patch.Apply); err != nil {
		return err
	}
	s.mgr.SyncCameras()
	worker, err := s.mgr.Worker(id)
	if err != nil {
		return err
	}
	return ok(w, worker.Status())
}

func (s *Server) deleteCamera(w http.ResponseWriter, r *http.Request) error {
	if err := s.cfg.Update(func(d *config.Data) error { return d.RemoveCamera(r.PathValue("id")) }); err != nil {
		return err
	}
	s.mgr.SyncCameras()
	return ok(w, map[string]bool{"deleted": true})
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
	return ok(w, worker.Status())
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
	jpeg, err := s.client.Snapshot(r.Context(), srv, stream)
	if err != nil {
		return badGateway(err)
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(jpeg)
	return nil
}
