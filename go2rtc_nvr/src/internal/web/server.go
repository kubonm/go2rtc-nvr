// Package web serves the REST API, live streams and the web UI.
package web

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/go2rtc"
	"go2rtc-nvr/internal/nvr"
)

const maxBody = 1 << 20

type Server struct {
	cfg     *config.Config
	store   *nvr.Store
	mgr     *nvr.Manager
	client  *go2rtc.Client
	version string
}

func NewServer(cfg *config.Config, store *nvr.Store, mgr *nvr.Manager, client *go2rtc.Client, version string) *Server {
	return &Server{cfg: cfg, store: store, mgr: mgr, client: client, version: version}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	api := func(pattern string, fn apiFunc) { mux.Handle(pattern, fn) }

	api("GET /api/health", s.health)
	mux.HandleFunc("GET /api/events", s.events)

	api("GET /api/servers", s.listServers)
	api("POST /api/servers", s.createServer)
	api("PUT /api/servers/{id}", s.updateServer)
	api("DELETE /api/servers/{id}", s.deleteServer)
	api("POST /api/servers/{id}/test", s.testServer)
	api("POST /api/servers/{id}/discover", s.discoverServer)
	api("GET /api/servers/{id}/streams", s.serverStreams)
	api("POST /api/go2rtc/discover", s.discoverAll)

	api("GET /api/cameras", s.listCameras)
	api("POST /api/cameras", s.createCamera)
	api("POST /api/cameras/order", s.orderCameras)
	api("PUT /api/cameras/{id}", s.updateCamera)
	api("DELETE /api/cameras/{id}", s.deleteCamera)
	api("POST /api/cameras/{id}/enable", s.enableCamera)
	api("POST /api/cameras/{id}/record", s.recordCamera)
	api("GET /api/cameras/{id}/snapshot.jpg", s.cameraSnapshot)
	mux.HandleFunc("GET /api/cameras/{id}/ws", s.cameraLive)

	api("GET /api/recordings", s.listRecordings)
	api("POST /api/recordings/bulk-delete", s.bulkDelete)
	api("PUT /api/recordings/{id}", s.updateRecording)
	api("DELETE /api/recordings/{id}", s.deleteRecording)
	mux.HandleFunc("GET /api/recordings/{id}/video.mp4", s.recordingVideo)
	mux.HandleFunc("GET /api/recordings/{id}/thumb.jpg", s.recordingThumb)

	api("GET /api/export", s.exportInfo)
	api("GET /api/export/video.mp4", s.exportVideo)

	api("GET /api/config", s.getConfig)
	api("PUT /api/config", s.updateConfig)
	api("GET /api/storage/locations", s.storageLocations)
	api("POST /api/storage/test", s.testStorage)
	api("POST /api/storage/rotate", s.rotateStorage)

	mux.Handle("GET /", staticHandler())
	return rejectCrossSite(mux)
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
	case errors.Is(err, config.ErrConflict), errors.Is(err, nvr.ErrLocked):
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
// visitor's browser, as the API itself has no login.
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
