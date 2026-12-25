package web

import (
	"net/http"

	"go2rtc-nvr/internal/config"
)

func (s *Server) getNotify(w http.ResponseWriter, r *http.Request) error {
	n := s.cfg.Notify()
	hasToken := n.Token != ""
	n.Token = ""
	return ok(w, struct {
		config.Notify
		HasToken bool `json:"has_token"`
	}{n, hasToken})
}

// readNotify returns the settings of a form. A missing token keeps the stored
// one, but only for the same topic: it must not be sent to another server.
func (s *Server) readNotify(r *http.Request) (config.Notify, error) {
	in := struct {
		config.Notify
		Token *string `json:"token"`
	}{}
	if err := readJSON(r, &in); err != nil {
		return config.Notify{}, err
	}
	n, old := in.Notify, s.cfg.Notify()
	if in.Token != nil {
		n.Token = *in.Token
	}
	if err := n.Validate(); err != nil {
		return config.Notify{}, err
	}
	if in.Token == nil && n.URL == old.URL {
		n.Token = old.Token
	}
	return n, nil
}

func (s *Server) updateNotify(w http.ResponseWriter, r *http.Request) error {
	n, err := s.readNotify(r)
	if err != nil {
		return err
	}
	if err := s.cfg.Update(func(d *config.Data) error { d.Notify = n; return nil }); err != nil {
		return err
	}
	s.did(r, "notify", "")
	return s.getNotify(w, r)
}

func (s *Server) testNotify(w http.ResponseWriter, r *http.Request) error {
	n, err := s.readNotify(r)
	if err != nil {
		return err
	}
	n.Enabled = true
	if err := n.Validate(); err != nil {
		return err
	}
	if err := s.mgr.Notifier().Test(r.Context(), n); err != nil {
		return badGateway(err)
	}
	return ok(w, map[string]bool{"ok": true})
}
