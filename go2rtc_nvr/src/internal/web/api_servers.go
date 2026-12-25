package web

import (
	"net/http"

	"go2rtc-nvr/internal/config"
)

// serverDTO is a server as shown to clients: without its password.
type serverDTO struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	URL         string `json:"url"`
	Username    string `json:"username,omitempty"`
	HasPassword bool   `json:"has_password"`
	InsecureTLS bool   `json:"insecure_tls,omitempty"`
	CameraCount int    `json:"camera_count"`
}

func serverList(d config.Data) []serverDTO {
	cameras := make(map[string]int)
	for _, c := range d.Cameras {
		cameras[c.ServerID]++
	}
	out := make([]serverDTO, 0, len(d.Servers))
	for _, srv := range d.Servers {
		out = append(out, serverDTO{
			ID:          srv.ID,
			Name:        srv.Name,
			URL:         srv.URL,
			Username:    srv.Username,
			HasPassword: srv.Password != "",
			InsecureTLS: srv.InsecureTLS,
			CameraCount: cameras[srv.ID],
		})
	}
	return out
}

func (s *Server) listServers(w http.ResponseWriter, r *http.Request) error {
	return ok(w, map[string]any{"servers": serverList(s.cfg.Snapshot())})
}

func (s *Server) createServer(w http.ResponseWriter, r *http.Request) error {
	var srv config.Server
	if err := readJSON(r, &srv); err != nil {
		return err
	}
	err := s.cfg.Update(func(d *config.Data) (err error) {
		srv, err = d.AddServer(srv)
		return err
	})
	if err != nil {
		return err
	}
	s.did(r, "server_new", srv.Name)
	resp := map[string]any{"id": srv.ID, "added": 0}
	if r.URL.Query().Get("discover") == "1" {
		added, err := s.mgr.Discover(r.Context(), srv.ID, false)
		if err != nil {
			resp["discover_error"] = err.Error() // the server itself was added
		}
		resp["added"] = added
	}
	resp["servers"] = serverList(s.cfg.Snapshot())
	return writeJSON(w, http.StatusCreated, resp)
}

func (s *Server) updateServer(w http.ResponseWriter, r *http.Request) error {
	var patch config.ServerPatch
	if err := readJSON(r, &patch); err != nil {
		return err
	}
	if err := s.cfg.UpdateServer(r.PathValue("id"), patch.Apply); err != nil {
		return err
	}
	if srv, err := s.cfg.Server(r.PathValue("id")); err == nil {
		s.did(r, "server", srv.Name)
	}
	s.mgr.SyncCameras()
	return s.listServers(w, r)
}

func (s *Server) deleteServer(w http.ResponseWriter, r *http.Request) error {
	withCameras := r.URL.Query().Get("delete_cameras") != "0"
	old, _ := s.cfg.Server(r.PathValue("id"))
	err := s.cfg.Update(func(d *config.Data) error { return d.RemoveServer(r.PathValue("id"), withCameras) })
	if err != nil {
		return err
	}
	s.did(r, "server_gone", old.Name)
	s.mgr.SyncCameras()
	return s.listServers(w, r)
}

func (s *Server) testServer(w http.ResponseWriter, r *http.Request) error {
	srv, err := s.cfg.Server(r.PathValue("id"))
	if err != nil {
		return err
	}
	info, err := s.client.Info(r.Context(), srv)
	if err != nil {
		return badGateway(err)
	}
	streams, err := s.client.Streams(r.Context(), srv)
	if err != nil {
		return badGateway(err)
	}
	return ok(w, map[string]any{
		"ok":           true,
		"version":      info.Version,
		"host":         info.Host,
		"stream_count": len(streams),
	})
}

func (s *Server) serverStreams(w http.ResponseWriter, r *http.Request) error {
	srv, err := s.cfg.Server(r.PathValue("id"))
	if err != nil {
		return err
	}
	streams, err := s.client.Streams(r.Context(), srv)
	if err != nil {
		return badGateway(err)
	}
	return ok(w, map[string]any{"streams": streams})
}

func (s *Server) discoverServer(w http.ResponseWriter, r *http.Request) error {
	added, err := s.mgr.Discover(r.Context(), r.PathValue("id"), false)
	return s.discovered(w, added, err)
}

func (s *Server) discoverAll(w http.ResponseWriter, r *http.Request) error {
	added, err := s.mgr.DiscoverAll(r.Context(), false)
	return s.discovered(w, added, err)
}

func (s *Server) discovered(w http.ResponseWriter, added int, err error) error {
	if err != nil {
		return badGateway(err) // unknown IDs still map to 404
	}
	return ok(w, map[string]any{
		"added":   added,
		"cameras": s.mgr.Statuses(),
		"servers": serverList(s.cfg.Snapshot()),
	})
}
