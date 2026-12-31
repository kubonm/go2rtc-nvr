package web

import (
	"context"
	"errors"
	"fmt"
	"log"
	"maps"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"sync"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/nvr"
)

// supervisor is the address all Home Assistant ingress requests come from.
var supervisor = netip.MustParseAddr("172.30.32.2")

func peer(r *http.Request) netip.Addr {
	addr, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return netip.Addr{}
	}
	return addr.Addr().Unmap()
}

// IngressOnly admits only requests that came through the Home Assistant sidebar,
// where the user is already signed in, and programs on the same machine.
func IngressOnly(next http.Handler) http.Handler {
	var once sync.Once
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ip := peer(r); ip == supervisor || ip.IsLoopback() {
			next.ServeHTTP(w, r)
			return
		}
		once.Do(func() {
			log.Printf("[web] direct access from %s rejected, see the add-on option ingress_only", r.RemoteAddr)
		})
		if !strings.Contains(r.Header.Get("Accept"), "text/html") {
			_ = writeJSON(w, http.StatusForbidden, map[string]string{"error": "available only through Home Assistant"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(ingressOnlyPage))
	})
}

const ingressOnlyPage = `<!DOCTYPE html>
<html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>NVR (go2rtc)</title></head>
<body style="font:16px/1.5 system-ui,sans-serif;max-width:34em;margin:15vh auto;padding:0 1em">
<h1>NVR (go2rtc)</h1>
<p>Open the NVR in the Home Assistant sidebar. Direct access can be allowed by turning off <b>ingress_only</b> in the add-on configuration.</p>
<p lang="sk">NVR otvorte v bočnom paneli Home Assistanta. Priamy prístup povolíte vypnutím voľby <b>ingress_only</b> v nastaveniach doplnku.</p>
<p lang="cs">NVR otevřete v postranním panelu Home Assistanta. Přímý přístup povolíte vypnutím volby <b>ingress_only</b> v nastavení doplňku.</p>
<p lang="de">Öffnen Sie das NVR in der Seitenleiste von Home Assistant. Direkter Zugriff wird möglich, wenn Sie <b>ingress_only</b> in der Konfiguration des Add-ons ausschalten.</p>
</body></html>`

// --- Rights ---

// The Supervisor sets these headers itself and drops them from the request of
// the browser. The groups are sent since version 2026.10.4.
const (
	headerUserID     = "X-Remote-User-Id"
	headerUserName   = "X-Remote-User-Name"
	headerUserTitle  = "X-Remote-User-Display-Name"
	headerUserGroups = "X-Remote-User-Groups"
	adminGroup       = "system-admin"
)

var errNotAllowed = statusError{http.StatusForbidden, errors.New("your account is not allowed to do this")}

// access is what the sender of a request may do.
type access struct {
	user config.User // the zero value may do nothing
	// The Supervisor is too old to tell administrators from other users.
	unknown bool
}

func (a access) admin() bool { return a.user.Admin }

func (a access) allows(cameraID string, need config.Level) bool {
	return a.user.CameraLevel(cameraID).Allows(need)
}

func (a access) equal(b access) bool {
	return a.user.Admin == b.user.Admin && a.user.Level == b.user.Level && maps.Equal(a.user.Cameras, b.user.Cameras)
}

// access finds out the rights of a request: from the session where the NVR has
// a login of its own, otherwise from Home Assistant. Only the Supervisor is
// believed who the user is. Everybody else comes from this machine, or the owner
// turned the protection off.
func (s *Server) access(r *http.Request) access {
	admin := access{user: config.User{Admin: true}}
	if s.login != nil {
		id, _, signedIn := s.login.session(r)
		if !signedIn {
			return access{}
		}
		if id == ownerID {
			admin.user.Name = ownerName
			return admin
		}
		user, _ := s.cfg.User(id)
		return access{user: user}
	}
	if !s.homeAssistant || peer(r) != supervisor {
		return admin
	}

	id, name := r.Header.Get(headerUserID), r.Header.Get(headerUserTitle)
	if name == "" {
		name = r.Header.Get(headerUserName)
	}
	groups := r.Header.Get(headerUserGroups)
	for group := range strings.SplitSeq(groups, ",") {
		if strings.TrimSpace(group) == adminGroup {
			admin.user.ID, admin.user.Name = id, name
			return admin
		}
	}
	a := access{unknown: groups == ""}
	if id != "" {
		a.user, _ = s.cfg.User(id)
	}
	a.user.Name = name
	return a
}

type accessKey struct{}

// from returns the rights found by check.
func from(r *http.Request) access {
	a, _ := r.Context().Value(accessKey{}).(access)
	return a
}

// check lets in only requests whose rights pass the test. What exists but is
// hidden from the user looks like something that does not exist.
func (s *Server) check(next http.Handler, test func(access, *http.Request) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a := s.access(r)
		apiFunc(func(w http.ResponseWriter, r *http.Request) error {
			if err := test(a, r); err != nil {
				return err
			}
			next.ServeHTTP(w, r)
			return nil
		}).ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), accessKey{}, a)))
	})
}

func (s *Server) adminOnly(next http.Handler) http.Handler {
	return s.check(next, func(a access, _ *http.Request) error {
		if !a.admin() {
			return errNotAllowed
		}
		return nil
	})
}

// anyCamera admits users who see at least one camera. The handler has to leave
// out the others.
func (s *Server) anyCamera(next http.Handler) http.Handler {
	return s.check(next, func(a access, _ *http.Request) error {
		if !a.user.Sees() {
			return errNotAllowed
		}
		return nil
	})
}

func (a access) require(cameraID string, need config.Level) error {
	switch {
	case a.allows(cameraID, need):
		return nil
	case a.allows(cameraID, config.LevelLive):
		return errNotAllowed
	}
	return config.ErrNotFound
}

// camera requires a level for the camera with the {id} of the path.
func (s *Server) camera(need config.Level, next http.Handler) http.Handler {
	return s.check(next, func(a access, r *http.Request) error { return a.require(r.PathValue("id"), need) })
}

// clip requires a level for the camera of the recording with this {id}.
func (s *Server) clip(need config.Level, next http.Handler) http.Handler {
	return s.check(next, func(a access, r *http.Request) error { return s.requireClip(a, r.PathValue("id"), need) })
}

func (s *Server) requireClip(a access, id string, need config.Level) error {
	if a.admin() {
		return nil
	}
	_, rec, found := s.store.VideoPath(id)
	if !found {
		return config.ErrNotFound
	}
	return a.require(rec.CameraID, need)
}

// status hides from ordinary users where the cameras are. Error messages often
// contain addresses, too.
func (a access) status(st nvr.CameraStatus) nvr.CameraStatus {
	if !a.admin() {
		st.ServerID, st.ServerName, st.LastError = "", "", ""
		if st.Fast != nil {
			fast := *st.Fast // others get the same event
			fast.Error = ""
			st.Fast = &fast
		}
	}
	return st
}

// explain does the same for errors of go2rtc.
func (a access) explain(err error) error {
	if !a.admin() {
		return errors.New("the camera is not available")
	}
	return err
}

func (a access) statuses(all []nvr.CameraStatus) []nvr.CameraStatus {
	out := make([]nvr.CameraStatus, 0, len(all))
	for _, st := range all {
		if a.allows(st.ID, config.LevelLive) {
			out = append(out, a.status(st))
		}
	}
	return out
}

// narrow reduces a camera filter to recordings the user may watch. An empty
// filter means all cameras, so none tells that nothing is left.
func (s *Server) narrow(a access, ids []string) (seen []string, none bool) {
	if a.admin() {
		return ids, false
	}
	if len(ids) == 0 {
		for _, c := range s.store.Cameras() { // including removed cameras
			ids = append(ids, c.ID)
		}
	}
	for _, id := range ids {
		if a.allows(id, config.LevelView) {
			seen = append(seen, id)
		}
	}
	return seen, len(seen) == 0
}

// --- API ---

// me tells the page who is looking at it. It is the only API for users without
// any rights.
func (s *Server) me(w http.ResponseWriter, r *http.Request) error {
	a := from(r)
	return ok(w, map[string]any{
		"name":           a.user.Name,
		"admin":          a.user.Admin,
		"level":          a.user.Level,
		"cameras":        a.user.Cameras,
		"sees":           a.user.Sees(),
		"seen":           s.seen.of(a.user.ID),
		"login":          s.login != nil,
		"old_supervisor": a.unknown,
		"server_name":    s.cfg.Snapshot().ServerName,
		"debugging":      s.debugging(),
		"recognizing":    s.recognizing(),
	})
}

// recognizing tells whether anything is looked for at some camera.
func (s *Server) recognizing() bool {
	d := s.cfg.Snapshot()
	return d.Defaults.Recognition.Enabled || slices.ContainsFunc(d.Cameras, func(c config.Camera) bool { return c.Enabled && c.Recognize == config.SoundOn })
}

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) error {
	users, codes := []config.User{}, []string{}
	snap := s.cfg.Snapshot()
	if snap.Login.Code != "" {
		codes = append(codes, ownerID)
	}
	for _, u := range snap.Users {
		if u.Code != "" {
			codes = append(codes, u.ID)
		}
		u.Hash, u.Code = "", ""
		users = append(users, u)
	}
	return ok(w, map[string]any{"users": users, "codes": codes, "home_assistant": s.homeAssistant, "direct": s.direct})
}

// updateUser changes the rights of a user or adds one. Outside of Home Assistant
// a user signs in with the name, so a new one also needs a password.
func (s *Server) updateUser(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		config.User
		Password string `json:"password"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	u := in.User
	u.ID, u.Hash, u.Code = r.PathValue("id"), "", ""
	if s.login != nil {
		old, exists := s.cfg.User(u.ID)
		if accountID(u.Name) != u.ID || !validAccount(u.Name) {
			return fmt.Errorf("user name %q: %w", u.Name, config.ErrInvalid)
		}
		if u.Hash, u.Code = old.Hash, old.Code; in.Password != "" || !exists {
			u.Code = "" // the way back in for somebody who has lost the phone
			var err error
			if u.Hash, err = newHash(in.Password); err != nil {
				return err
			}
		}
	}
	if err := s.cfg.Update(func(d *config.Data) error { return d.SetUser(u) }); err != nil {
		return err
	}
	s.did(r, "user", u.Name)
	return s.listUsers(w, r)
}

func (s *Server) deleteUser(w http.ResponseWriter, r *http.Request) error {
	old, _ := s.cfg.User(r.PathValue("id"))
	if err := s.cfg.Update(func(d *config.Data) error { return d.RemoveUser(r.PathValue("id")) }); err != nil {
		return err
	}
	s.did(r, "user_gone", old.Name)
	return s.listUsers(w, r)
}
