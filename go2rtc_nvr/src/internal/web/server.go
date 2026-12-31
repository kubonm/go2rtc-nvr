// Package web serves the REST API, live streams and the web UI.
package web

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"

	"go2rtc-nvr/internal/certs"
	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/go2rtc"
	"go2rtc-nvr/internal/nvr"
	"go2rtc-nvr/internal/recent"
)

const maxBody = 1 << 20

type Server struct {
	cfg     *config.Config
	store   *nvr.Store
	mgr     *nvr.Manager
	client  *go2rtc.Client
	version string
	login   *login // nil without a login
	seen    *seenTimes
	pairing pairing // for debugging
	played  playedList
	exports *nvr.Exports
	log     *recent.Log // may be nil

	pageErrors pageErrorList
	taught     taught

	homeAssistant bool // ingress tells who the user is
	direct        bool // the port is open also without ingress
}

func NewServer(cfg *config.Config, store *nvr.Store, mgr *nvr.Manager, client *go2rtc.Client, version string) *Server {
	return &Server{cfg: cfg, store: store, mgr: mgr, client: client, version: version, seen: openSeen(cfg.Sibling("seen.json")), exports: nvr.NewExports(store)}
}

// WithLogin asks visitors for a password. Inside Home Assistant this is not
// needed, because its ingress lets in only its own users.
func (s *Server) WithLogin() *Server {
	s.login = &login{cfg: s.cfg}
	return s
}

// WithLog lets a computer that may read see the last lines of the log.
func (s *Server) WithLog(l *recent.Log) *Server {
	s.log = l
	return s
}

// WithHTTPS lets the owner see how the certificate is doing.
func (s *Server) WithHTTPS(c *certs.Certs) *Server {
	if s.login != nil && c != nil {
		s.login.https = c.State
	}
	return s
}

// WithHomeAssistant applies the rights of the Home Assistant users. With direct
// the port can be opened past Home Assistant, where these rights do not apply.
func (s *Server) WithHomeAssistant(direct bool) *Server {
	s.homeAssistant, s.direct = true, direct
	return s
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	// Every route says who may use it.
	admin := func(pattern string, fn apiFunc) { mux.Handle(pattern, s.adminOnly(fn)) }
	user := func(pattern string, fn apiFunc) { mux.Handle(pattern, s.anyCamera(fn)) }
	camera := func(need config.Level, pattern string, fn apiFunc) { mux.Handle(pattern, s.camera(need, fn)) }
	clip := func(need config.Level, pattern string, fn apiFunc) { mux.Handle(pattern, s.clip(need, fn)) }

	mux.HandleFunc("GET /api/ping", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	mux.Handle("GET /api/me", s.check(apiFunc(s.me), func(access, *http.Request) error { return nil }))
	user("GET /api/health", s.health)
	user("POST /api/seen", s.markSeen)
	mux.Handle("GET /api/events", s.anyCamera(http.HandlerFunc(s.events)))
	admin("GET /api/users", s.listUsers)
	admin("PUT /api/users/{id}", s.updateUser)
	admin("DELETE /api/users/{id}", s.deleteUser)

	admin("GET /api/notify", s.getNotify)
	admin("PUT /api/notify", s.updateNotify)
	admin("POST /api/notify/test", s.testNotify)

	admin("GET /api/folders", s.listFolders)
	admin("POST /api/folders", s.createFolder)
	admin("POST /api/folders/find", s.findFolders)
	admin("GET /api/folders/find", s.searchProgress)
	admin("POST /api/folders/make", s.makeFolder)
	admin("GET /api/go2rtc/new", s.newCameras)
	admin("PUT /api/folders/{id}", s.updateFolder)
	admin("DELETE /api/folders/{id}", s.deleteFolder)

	admin("GET /api/servers", s.listServers)
	admin("POST /api/servers", s.createServer)
	admin("PUT /api/servers/{id}", s.updateServer)
	admin("DELETE /api/servers/{id}", s.deleteServer)
	admin("POST /api/servers/{id}/test", s.testServer)
	admin("GET /api/servers/{id}/streams", s.serverStreams)
	admin("POST /api/go2rtc/discover", s.discoverAll)

	user("GET /api/cameras", s.listCameras)
	admin("POST /api/cameras", s.createCamera)
	admin("POST /api/cameras/order", s.orderCameras)
	admin("PUT /api/cameras/{id}", s.updateCamera)
	admin("DELETE /api/cameras/{id}", s.deleteCamera)
	admin("POST /api/cameras/{id}/enable", s.enableCamera)
	admin("GET /api/cameras/{id}/tuning", s.cameraTuning)
	admin("GET /api/cameras/{id}/stream", s.cameraStream)
	camera(config.LevelControl, "POST /api/cameras/{id}/record", s.recordCamera)
	camera(config.LevelLive, "GET /api/cameras/{id}/snapshot.jpg", s.cameraSnapshot)
	mux.Handle("GET /api/cameras/{id}/last.jpg", s.camera(config.LevelView, http.HandlerFunc(s.lastPicture)))
	camera(config.LevelView, "GET /api/cameras/{id}/timelapse", s.timelapse)
	mux.Handle("GET /api/cameras/{id}/timelapse/{picture}", s.camera(config.LevelView, http.HandlerFunc(s.timelapsePicture)))
	camera(config.LevelView, "GET /api/cameras/{id}/reel", s.reel)
	camera(config.LevelView, "GET /api/cameras/{id}/reel.mp4", s.reelVideo)
	user("GET /api/fast", s.listFast)
	camera(config.LevelControl, "POST /api/cameras/{id}/fast", s.startFast)
	camera(config.LevelView, "GET /api/cameras/{id}/fast/{run}", s.fastPictures)
	camera(config.LevelControl, "POST /api/cameras/{id}/fast/{run}/stop", s.stopFast)
	camera(config.LevelDelete, "DELETE /api/cameras/{id}/fast/{run}", s.deleteFast)
	mux.Handle("GET /api/cameras/{id}/fast/{run}/{picture}", s.camera(config.LevelView, http.HandlerFunc(s.fastPicture)))
	mux.Handle("GET /api/cameras/{id}/talk", s.camera(config.LevelControl, http.HandlerFunc(s.cameraTalk)))
	mux.Handle("GET /api/cameras/{id}/ws", s.camera(config.LevelLive, http.HandlerFunc(s.cameraLive)))

	user("GET /api/recordings", s.listRecordings)
	user("POST /api/recordings/bulk-delete", s.bulkDelete)
	clip(config.LevelControl, "PUT /api/recordings/{id}", s.updateRecording)
	clip(config.LevelControl, "POST /api/recordings/{id}/section", s.keepSection)
	clip(config.LevelDelete, "DELETE /api/recordings/{id}", s.deleteRecording)
	clip(config.LevelView, "GET /api/recordings/{id}/similar", s.similar)
	mux.Handle("GET /api/recordings/{id}/video.mp4", s.clip(config.LevelView, http.HandlerFunc(s.recordingVideo)))
	mux.Handle("GET /api/recordings/{id}/thumb.jpg", s.clip(config.LevelView, http.HandlerFunc(s.recordingThumb)))

	user("POST /api/recognition/lessons", s.correct)
	user("DELETE /api/recognition/lessons/{id}", s.forget)
	user("PUT /api/recognition/marks", s.addMark)
	admin("DELETE /api/recognition/lessons", s.forget)
	admin("GET /api/recognition/learning", s.learning)

	user("POST /api/playback", s.reportPlayback)
	user("POST /api/page-errors", s.reportPageError)

	user("GET /api/bin", s.listBin)
	user("POST /api/bin/restore", s.restoreFromBin)
	user("POST /api/bin/empty", s.emptyBin)
	mux.Handle("GET /api/bin/{id}/thumb.jpg", s.anyCamera(http.HandlerFunc(s.binThumb)))

	user("GET /api/export", s.exportInfo)
	user("GET /api/export/video.mp4", s.exportVideo)
	user("GET /api/exports", s.listExports)
	user("POST /api/exports", s.beginExport)
	user("POST /api/exports/make", s.makeExport)
	user("POST /api/exports/original", s.copyExport)
	user("POST /api/exports/{id}/title", s.renameExport)
	user("PUT /api/exports/{id}", s.appendExport)
	user("DELETE /api/exports/{id}", s.deleteExport)
	mux.Handle("GET /api/exports/{id}", s.anyCamera(http.HandlerFunc(s.exportFile)))
	mux.Handle("GET /api/exports/{id}/thumb.jpg", s.anyCamera(http.HandlerFunc(s.exportThumb)))

	admin("GET /api/config", s.getConfig)
	admin("PUT /api/config", s.updateConfig)
	admin("GET /api/backup", s.backup)
	admin("POST /api/backup", s.restoreBackup)
	admin("GET /api/storage/usage", s.storageUsage)
	admin("GET /api/storage/locations", s.storageLocations)
	admin("POST /api/storage/clear", s.clearStorage)
	admin("GET /api/history", s.history)
	admin("GET /api/debug", s.getDebug)
	admin("PUT /api/debug", s.updateDebug)

	mux.Handle("GET /", staticHandler())
	if s.login != nil {
		return harden(rejectCrossSite(s.login.protect(mux)))
	}
	return harden(rejectCrossSite(mux))
}

// harden keeps browsers from taking a file for something else than it is said to be,
// such as an exported one for a page, and from telling other sites the addresses here.
func harden(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

// did remembers in the history what the sender of the request changed.
func (s *Server) did(r *http.Request, what, name string) {
	s.mgr.Changed(from(r).user.Name, what, name)
}

// apiFunc is a handler that reports failures as a JSON error.
type apiFunc func(w http.ResponseWriter, r *http.Request) error

// statusError overrides the HTTP status derived from the error type.
type statusError struct {
	code int
	err  error
}

func (e statusError) Error() string { return e.err.Error() }
func (e statusError) Unwrap() error { return e.err }

func badGateway(err error) error { return statusError{http.StatusBadGateway, err} }

func (fn apiFunc) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	err := fn(w, r)
	if err == nil || r.Context().Err() != nil {
		return
	}
	code := http.StatusInternalServerError
	var se statusError
	switch {
	case errors.Is(err, config.ErrNotFound):
		code = http.StatusNotFound
	case errors.Is(err, config.ErrConflict), errors.Is(err, nvr.ErrLocked), errors.Is(err, nvr.ErrReadOnly), errors.Is(err, nvr.ErrDiskFull), errors.Is(err, nvr.ErrExportsFull):
		code = http.StatusConflict
	case errors.Is(err, config.ErrInvalid):
		code = http.StatusBadRequest
	case errors.As(err, &se):
		code = se.code
	}
	if code == http.StatusInternalServerError {
		log.Printf("[web] %s %s: %v", r.Method, r.URL.Path, err)
	}
	_ = writeJSON(w, code, map[string]string{"error": err.Error()})
}

func writeJSON(w http.ResponseWriter, code int, v any) error {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v) // the client is gone if this fails
	return nil
}

func ok(w http.ResponseWriter, v any) error { return writeJSON(w, http.StatusOK, v) }

func readJSON(r *http.Request, v any) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return statusError{http.StatusBadRequest, err}
	}
	return nil
}

// rejectCrossSite stops other web pages from controlling the NVR through a
// visitor's browser.
func rejectCrossSite(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		safe := (r.Method == http.MethodGet || r.Method == http.MethodHead) && r.Header.Get("Upgrade") == ""
		if !safe && !sameSite(r) {
			_ = writeJSON(w, http.StatusForbidden, map[string]string{"error": "cross-site request rejected"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func sameSite(r *http.Request) bool {
	// Set by Home Assistant ingress. A foreign page cannot add these headers
	// without a CORS preflight, which is never granted.
	if r.Header.Get("X-Forwarded-Prefix") != "" || r.Header.Get("X-Ingress-Path") != "" {
		return true
	}
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" {
		return site == "same-origin" || site == "none"
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true // not a browser
	}
	u, err := url.Parse(origin)
	return err == nil && (strings.EqualFold(u.Host, r.Host) || strings.EqualFold(u.Host, r.Header.Get("X-Forwarded-Host")))
}
