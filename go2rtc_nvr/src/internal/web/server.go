package web

import (
	"bufio"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/fmp4"
	"go2rtc-nvr/internal/nvr"
)

//go:embed static/*
var staticFS embed.FS

var wsUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Server struct {
	cfg   *config.Config
	store *nvr.Store
	mgr   *nvr.Manager
	mux   *http.ServeMux
}

func NewServer(cfg *config.Config, store *nvr.Store, mgr *nvr.Manager) *Server {
	s := &Server{
		cfg:   cfg,
		store: store,
		mgr:   mgr,
		mux:   http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/events", s.handleEvents)

	// Multi-server management
	s.mux.HandleFunc("GET /api/servers", s.handleListServers)
	s.mux.HandleFunc("POST /api/servers", s.handleCreateServer)
	s.mux.HandleFunc("PUT /api/servers/{id}", s.handleUpdateServer)
	s.mux.HandleFunc("DELETE /api/servers/{id}", s.handleDeleteServer)
	s.mux.HandleFunc("POST /api/servers/{id}/test", s.handleTestServer)
	s.mux.HandleFunc("POST /api/servers/{id}/discover", s.handleDiscoverServer)
	s.mux.HandleFunc("GET /api/servers/{id}/streams", s.handleServerStreams)

	// Cameras
	s.mux.HandleFunc("GET /api/cameras", s.handleListCameras)
	s.mux.HandleFunc("POST /api/cameras", s.handleCreateCamera)
	s.mux.HandleFunc("PUT /api/cameras/{id}", s.handleUpdateCamera)
	s.mux.HandleFunc("DELETE /api/cameras/{id}", s.handleDeleteCamera)
	s.mux.HandleFunc("POST /api/cameras/{id}/enable", s.handleEnableCamera)
	s.mux.HandleFunc("POST /api/cameras/{id}/record", s.handleManualRecord)
	s.mux.HandleFunc("GET /api/cameras/{id}/ws", s.handleCameraWS)
	s.mux.HandleFunc("GET /api/cameras/{id}/snapshot.jpg", s.handleCameraSnapshot)

	// Recordings
	s.mux.HandleFunc("GET /api/recordings", s.handleListRecordings)
	s.mux.HandleFunc("GET /api/recordings/{id}/video.mp4", s.handleRecordingVideo)
	s.mux.HandleFunc("GET /api/recordings/{id}/thumb.jpg", s.handleRecordingThumb)
	s.mux.HandleFunc("DELETE /api/recordings/{id}", s.handleDeleteRecording)
	s.mux.HandleFunc("POST /api/recordings/bulk-delete", s.handleBulkDeleteRecordings)

	// Global config & storage
	s.mux.HandleFunc("GET /api/config", s.handleGetConfig)
	s.mux.HandleFunc("PUT /api/config", s.handleUpdateConfig)
	s.mux.HandleFunc("GET /api/storage/locations", s.handleStorageLocations)
	s.mux.HandleFunc("POST /api/storage/test", s.handleStorageTest)
	s.mux.HandleFunc("POST /api/storage/rotate", s.handleStorageRotate)
	s.mux.HandleFunc("POST /api/go2rtc/discover", s.handleDiscoverAll)

	sub, _ := fs.Sub(staticFS, "static")
	s.mux.Handle("GET /", http.FileServer(http.FS(sub)))
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

type serverDTO struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	URL         string `json:"url"`
	Username    string `json:"username,omitempty"`
	HasPassword bool   `json:"has_password"`
	InsecureTLS bool   `json:"insecure_tls,omitempty"`
	CameraCount int    `json:"camera_count"`
}

func toServerDTOs(snap config.Snapshot) []serverDTO {
	counts := make(map[string]int)
	for _, c := range snap.Cameras {
		counts[c.ServerID]++
	}
	out := make([]serverDTO, 0, len(snap.Servers))
	for _, srv := range snap.Servers {
		out = append(out, serverDTO{
			ID:          srv.ID,
			Name:        srv.Name,
			URL:         srv.URL,
			Username:    srv.Username,
			HasPassword: srv.Password != "",
			InsecureTLS: srv.InsecureTLS,
			CameraCount: counts[srv.ID],
		})
	}
	return out
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	snap := s.cfg.Snapshot()
	freeBytes, totalBytes, _ := nvr.DiskSpace(snap.DataDir)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":             true,
		"server_name":    snap.ServerName,
		"data_dir":       snap.DataDir,
		"free_bytes":     freeBytes,
		"total_bytes":    totalBytes,
		"max_storage_gb": snap.Defaults.MaxStorageGB,
		"retention_days": snap.Defaults.RetentionDays,
		"servers":        toServerDTOs(snap),
		"stats":          s.store.Stats(),
		"mem_mb":         float64(ms.Alloc) / (1024 * 1024),
		"sys_mb":         float64(ms.Sys) / (1024 * 1024),
		"goroutines":     runtime.NumGoroutine(),
		"server_time":    time.Now(),
	})
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeErr(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := s.mgr.SubscribeEvents()
	defer s.mgr.UnsubscribeEvents(ch)

	for _, st := range s.mgr.Statuses() {
		stCopy := st
		b, _ := json.Marshal(nvr.Event{Type: "camera_status", CameraID: st.ID, Camera: &stCopy})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
	}
	flusher.Flush()

	ping := time.NewTicker(15 * time.Second)
	defer ping.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case ev, ok := <-ch:
			if !ok {
				return
			}
			b, err := json.Marshal(ev)
			if err != nil {
				continue
			}
			_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
			flusher.Flush()
		case <-ping.C:
			_, _ = fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		}
	}
}

func (s *Server) handleListServers(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"servers": toServerDTOs(s.cfg.Snapshot()),
	})
}

func (s *Server) handleCreateServer(w http.ResponseWriter, r *http.Request) {
	var in config.ServerConfig
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	in.URL = strings.TrimRight(strings.TrimSpace(in.URL), "/")
	if in.URL == "" {
		writeErr(w, http.StatusBadRequest, "server URL is required")
		return
	}
	if !strings.HasPrefix(in.URL, "http://") && !strings.HasPrefix(in.URL, "https://") {
		in.URL = "http://" + in.URL
	}
	if in.ID == "" {
		in.ID = config.SanitizeID(in.Name)
		if in.ID == "cam" {
			in.ID = config.SanitizeID(in.URL)
		}
	}
	if in.Name == "" {
		in.Name = in.ID
	}

	err := s.cfg.Update(func(c *config.Config) {
		used := make(map[string]bool)
		for _, existing := range c.Servers {
			used[existing.ID] = true
		}
		baseID := in.ID
		for n := 2; used[in.ID]; n++ {
			in.ID = fmt.Sprintf("%s_%d", baseID, n)
		}
		c.Servers = append(c.Servers, in)
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	added := 0
	if r.URL.Query().Get("discover") == "1" {
		added, _ = s.cfg.DiscoverFromServer(in.ID, false)
	}
	s.mgr.SyncCameras()

	writeJSON(w, http.StatusCreated, map[string]any{
		"server":  in,
		"added":   added,
		"servers": toServerDTOs(s.cfg.Snapshot()),
	})
}

func (s *Server) handleUpdateServer(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var patch config.ServerConfig
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	var found bool
	err := s.cfg.Update(func(c *config.Config) {
		for i := range c.Servers {
			if c.Servers[i].ID == id {
				found = true
				if patch.Name != "" {
					c.Servers[i].Name = patch.Name
				}
				if patch.URL != "" {
					c.Servers[i].URL = strings.TrimRight(strings.TrimSpace(patch.URL), "/")
				}
				c.Servers[i].Username = patch.Username
				if patch.Password != "" {
					c.Servers[i].Password = patch.Password
				}
				c.Servers[i].InsecureTLS = patch.InsecureTLS
				break
			}
		}
	})
	if !found {
		writeErr(w, http.StatusNotFound, "server not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.mgr.SyncCameras()
	writeJSON(w, http.StatusOK, map[string]any{
		"servers": toServerDTOs(s.cfg.Snapshot()),
	})
}

func (s *Server) handleDeleteServer(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	delCams := r.URL.Query().Get("delete_cameras") != "0"

	var found bool
	err := s.cfg.Update(func(c *config.Config) {
		for i := range c.Servers {
			if c.Servers[i].ID == id {
				found = true
				c.Servers = append(c.Servers[:i], c.Servers[i+1:]...)
				break
			}
		}
		if found && delCams {
			kept := c.Cameras[:0]
			for _, cam := range c.Cameras {
				if cam.ServerID != id {
					kept = append(kept, cam)
				}
			}
			c.Cameras = kept
		}
	})
	if !found {
		writeErr(w, http.StatusNotFound, "server not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.mgr.SyncCameras()
	writeJSON(w, http.StatusOK, map[string]any{
		"deleted": true,
		"servers": toServerDTOs(s.cfg.Snapshot()),
	})
}

func (s *Server) handleTestServer(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	srv, ok := s.cfg.ServerByID(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "server not found")
		return
	}
	info, count, err := config.TestServer(srv)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"version":      info.Version,
		"host":         info.Host,
		"stream_count": count,
	})
}

func (s *Server) handleDiscoverServer(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	added, err := s.cfg.DiscoverFromServer(id, false)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	s.mgr.SyncCameras()
	writeJSON(w, http.StatusOK, map[string]any{
		"added":   added,
		"cameras": s.mgr.Statuses(),
		"servers": toServerDTOs(s.cfg.Snapshot()),
	})
}

func (s *Server) handleServerStreams(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	srv, ok := s.cfg.ServerByID(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "server not found")
		return
	}
	streams, err := config.FetchServerStreams(srv)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"streams": streams})
}

func (s *Server) handleListCameras(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"cameras": s.mgr.Statuses(),
		"servers": toServerDTOs(s.cfg.Snapshot()),
		"stats":   s.store.Stats(),
	})
}

func (s *Server) handleCreateCamera(w http.ResponseWriter, r *http.Request) {
	var cam config.CameraConfig
	if err := json.NewDecoder(r.Body).Decode(&cam); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if cam.Stream == "" {
		writeErr(w, http.StatusBadRequest, "stream is required")
		return
	}
	if cam.ID == "" {
		cam.ID = config.SanitizeID(cam.Stream)
	}
	if cam.Name == "" {
		cam.Name = cam.ID
	}

	var dup bool
	err := s.cfg.Update(func(c *config.Config) {
		if cam.ServerID == "" && len(c.Servers) > 0 {
			cam.ServerID = c.Servers[0].ID
		}
		for _, existing := range c.Cameras {
			if existing.ID == cam.ID {
				dup = true
				return
			}
		}
		c.Cameras = append(c.Cameras, cam)
	})
	if dup {
		writeErr(w, http.StatusConflict, "camera ID already exists")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.mgr.SyncCameras()
	writeJSON(w, http.StatusCreated, cam)
}

func (s *Server) handleUpdateCamera(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var patch config.CameraConfig
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	var found bool
	var updated config.CameraConfig
	err := s.cfg.Update(func(c *config.Config) {
		for i := range c.Cameras {
			if c.Cameras[i].ID == id {
				found = true
				if patch.ServerID != "" {
					c.Cameras[i].ServerID = patch.ServerID
				}
				if patch.Name != "" {
					c.Cameras[i].Name = patch.Name
				}
				if patch.Stream != "" {
					c.Cameras[i].Stream = patch.Stream
				}
				c.Cameras[i].DetectStream = patch.DetectStream
				c.Cameras[i].Enabled = patch.Enabled
				c.Cameras[i].MotionMode = patch.MotionMode
				c.Cameras[i].PreBufferSeconds = patch.PreBufferSeconds
				c.Cameras[i].PostRecordSeconds = patch.PostRecordSeconds
				c.Cameras[i].BitrateSensitivity = patch.BitrateSensitivity
				c.Cameras[i].BitrateMinBytes = patch.BitrateMinBytes
				c.Cameras[i].BitrateConsecutive = patch.BitrateConsecutive
				c.Cameras[i].JPEGAreaPercent = patch.JPEGAreaPercent
				updated = c.Cameras[i]
				break
			}
		}
	})
	if !found {
		writeErr(w, http.StatusNotFound, "camera not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.mgr.SyncCameras()
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleDeleteCamera(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var found bool
	err := s.cfg.Update(func(c *config.Config) {
		for i := range c.Cameras {
			if c.Cameras[i].ID == id {
				found = true
				c.Cameras = append(c.Cameras[:i], c.Cameras[i+1:]...)
				break
			}
		}
	})
	if !found {
		writeErr(w, http.StatusNotFound, "camera not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.mgr.SyncCameras()
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (s *Server) handleEnableCamera(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	var found bool
	err := s.cfg.Update(func(c *config.Config) {
		for i := range c.Cameras {
			if c.Cameras[i].ID == id {
				c.Cameras[i].Enabled = body.Enabled
				found = true
				break
			}
		}
	})
	if !found {
		writeErr(w, http.StatusNotFound, "camera not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.mgr.SyncCameras()
	if worker, ok := s.mgr.GetWorker(id); ok {
		writeJSON(w, http.StatusOK, worker.Status())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"enabled": body.Enabled})
}

func (s *Server) handleManualRecord(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body struct {
		Recording bool `json:"recording"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	worker, ok := s.mgr.GetWorker(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "camera not found")
		return
	}
	if err := worker.SetManualRecording(body.Recording); err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, worker.Status())
}

func (s *Server) handleCameraWS(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	worker, ok := s.mgr.GetWorker(id)
	if !ok {
		http.Error(w, "camera not found", http.StatusNotFound)
		return
	}

	conn, err := wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	go func() {
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()

	quality := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("quality")))
	st := worker.Status()
	if quality == "sd" && st.DetectStream != "" && st.DetectStream != st.Stream {
		if srv, ok := s.cfg.ServerByID(st.ServerID); ok {
			s.proxyDirectMP4WS(r.Context(), conn, srv, st.DetectStream)
			return
		}
	}

	if sub, err := worker.SubscribeLive(); err == nil {
		defer worker.UnsubscribeLive(sub)
		s.serveLiveSub(conn, sub)
		return
	}

	srv, ok := s.cfg.ServerByID(st.ServerID)
	if !ok {
		return
	}
	stream := st.Stream
	if quality == "sd" && st.DetectStream != "" {
		stream = st.DetectStream
	}
	s.proxyDirectMP4WS(r.Context(), conn, srv, stream)
}

func (s *Server) serveLiveSub(conn *websocket.Conn, sub *nvr.LiveSub) {
	mimeMsg, _ := json.Marshal(map[string]string{
		"type":  "mime",
		"value": sub.Codecs,
	})
	_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if err := conn.WriteMessage(websocket.TextMessage, mimeMsg); err != nil {
		return
	}
	_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if err := conn.WriteMessage(websocket.BinaryMessage, sub.Init); err != nil {
		return
	}

	for pkt := range sub.C {
		_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
		if err := conn.WriteMessage(websocket.BinaryMessage, pkt); err != nil {
			return
		}
	}
}

func (s *Server) proxyDirectMP4WS(ctx context.Context, conn *websocket.Conn, srv config.ServerConfig, stream string) {
	u := fmt.Sprintf("%s/api/stream.mp4?src=%s", srv.URL, url.QueryEscape(stream))
	cli := config.HTTPClient(srv.InsecureTLS, 0)
	req, err := config.NewServerRequest(http.MethodGet, u, srv)
	if err != nil {
		return
	}
	req = req.WithContext(ctx)

	resp, err := cli.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			resp.Body.Close()
		}
		errMsg, _ := json.Marshal(map[string]string{"type": "error", "value": "stream unavailable"})
		_ = conn.WriteMessage(websocket.TextMessage, errMsg)
		return
	}
	defer resp.Body.Close()

	ct := resp.Header.Get("Content-Type")
	if ct == "" {
		ct = `video/mp4; codecs="avc1.4D0028"`
	}
	br := bufio.NewReaderSize(resp.Body, 64*1024)
	initSeg, err := fmp4.ReadInitSegment(br)
	if err != nil {
		return
	}

	mimeMsg, _ := json.Marshal(map[string]string{"type": "mime", "value": ct})
	if err := conn.WriteMessage(websocket.TextMessage, mimeMsg); err != nil {
		return
	}
	if err := conn.WriteMessage(websocket.BinaryMessage, initSeg.Raw); err != nil {
		return
	}

	for {
		name, moof, err := fmp4.ReadBox(br)
		if err != nil {
			return
		}
		if name != "moof" {
			continue
		}
		mname, mdat, err := fmp4.ReadBox(br)
		if err != nil || mname != "mdat" {
			return
		}
		pkt := make([]byte, len(moof)+len(mdat))
		copy(pkt, moof)
		copy(pkt[len(moof):], mdat)
		_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
		if err := conn.WriteMessage(websocket.BinaryMessage, pkt); err != nil {
			return
		}
	}
}

func (s *Server) handleCameraSnapshot(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	worker, ok := s.mgr.GetWorker(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "camera not found")
		return
	}
	st := worker.Status()
	srv, ok := s.cfg.ServerByID(st.ServerID)
	if !ok {
		writeErr(w, http.StatusBadGateway, "server not found")
		return
	}
	stream := st.DetectStream
	if stream == "" {
		stream = st.Stream
	}

	u := fmt.Sprintf("%s/api/frame.jpeg?src=%s", srv.URL, url.QueryEscape(stream))
	req, err := config.NewServerRequest(http.MethodGet, u, srv)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	req = req.WithContext(r.Context())

	cli := config.HTTPClient(srv.InsecureTLS, 10*time.Second)
	resp, err := cli.Do(req)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		writeErr(w, http.StatusBadGateway, fmt.Sprintf("go2rtc HTTP %d", resp.StatusCode))
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.Copy(w, io.LimitReader(resp.Body, 8*1024*1024))
}

func (s *Server) handleListRecordings(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit := 200
	if lstr := q.Get("limit"); lstr != "" {
		if v, err := strconv.Atoi(lstr); err == nil && v > 0 {
			limit = v
		}
	}
	cam := q.Get("camera")
	recs := s.store.List(nvr.RecordingFilter{
		CameraID: cam,
		Date:     q.Get("date"),
		Trigger:  q.Get("trigger"),
		Limit:    limit,
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"recordings": recs,
		"dates":      s.store.Dates(cam),
		"stats":      s.store.Stats(),
	})
}

func (s *Server) handleRecordingVideo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	path, rec, ok := s.store.VideoPath(id)
	if !ok {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "video/mp4")
	if r.URL.Query().Get("download") == "1" {
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s_%s"`, rec.CameraID, filepath.Base(path)))
	}
	http.ServeContent(w, r, filepath.Base(path), info.ModTime(), f)
}

func (s *Server) handleRecordingThumb(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	path, ok := s.store.ThumbPath(id)
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeFile(w, r, path)
}

func (s *Server) handleDeleteRecording(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.store.Delete(id); err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (s *Server) handleBulkDeleteRecordings(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDs []string `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	deleted := 0
	for _, id := range body.IDs {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if err := s.store.Delete(id); err == nil {
			deleted++
		}
	}
	writeJSON(w, http.StatusOK, map[string]int{"deleted": deleted})
}

func (s *Server) handleGetConfig(w http.ResponseWriter, r *http.Request) {
	snap := s.cfg.Snapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"server_name": snap.ServerName,
		"listen_addr": snap.ListenAddr,
		"data_dir":    snap.DataDir,
		"servers":     toServerDTOs(snap),
		"defaults":    snap.Defaults,
		"cameras":     snap.Cameras,
	})
}

func (s *Server) handleUpdateConfig(w http.ResponseWriter, r *http.Request) {
	var in config.Config
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	newDir := strings.TrimSpace(in.DataDir)
	if newDir != "" && newDir != s.cfg.Snapshot().DataDir {
		if err := s.store.SetDataDir(newDir); err != nil {
			writeErr(w, http.StatusBadRequest, fmt.Sprintf("invalid storage path: %v", err))
			return
		}
	}

	err := s.cfg.Update(func(c *config.Config) {
		if strings.TrimSpace(in.ServerName) != "" {
			c.ServerName = strings.TrimSpace(in.ServerName)
		}
		if newDir != "" {
			c.DataDir = newDir
		}
		if in.Defaults.MotionMode != "" {
			c.Defaults = in.Defaults
		}
	})
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.mgr.SyncCameras()
	go s.mgr.RunRetentionNow()
	s.handleGetConfig(w, r)
}

func (s *Server) handleStorageRotate(w http.ResponseWriter, r *http.Request) {
	deleted := s.mgr.RunRetentionNow()
	writeJSON(w, http.StatusOK, map[string]any{
		"deleted": deleted,
		"stats":   s.store.Stats(),
	})
}

func (s *Server) handleStorageLocations(w http.ResponseWriter, r *http.Request) {
	snap := s.cfg.Snapshot()
	freeBytes, totalBytes, ok := nvr.DiskSpace(snap.DataDir)
	writeJSON(w, http.StatusOK, map[string]any{
		"current_dir": snap.DataDir,
		"free_bytes":  freeBytes,
		"total_bytes": totalBytes,
		"disk_ok":     ok,
		"locations":   nvr.DiscoverStorageLocations(snap.DataDir),
	})
}

func (s *Server) handleStorageTest(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DataDir string `json:"data_dir"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	dir := strings.TrimSpace(body.DataDir)
	if dir == "" {
		writeErr(w, http.StatusBadRequest, "storage path is required")
		return
	}
	recDir := filepath.Join(dir, "recordings")
	if err := os.MkdirAll(recDir, 0o755); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	probe := filepath.Join(recDir, ".nvr_write_test")
	if err := os.WriteFile(probe, []byte("ok"), 0o644); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	_ = os.Remove(probe)
	freeBytes, totalBytes, _ := nvr.DiskSpace(dir)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"data_dir":    dir,
		"free_bytes":  freeBytes,
		"total_bytes": totalBytes,
	})
}

func (s *Server) handleDiscoverAll(w http.ResponseWriter, r *http.Request) {
	added, err := s.cfg.DiscoverAllServers(false)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	s.mgr.SyncCameras()
	writeJSON(w, http.StatusOK, map[string]any{
		"added":   added,
		"cameras": s.mgr.Statuses(),
		"servers": toServerDTOs(s.cfg.Snapshot()),
	})
}
