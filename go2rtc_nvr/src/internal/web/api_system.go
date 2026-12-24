package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/nvr"
)

func (s *Server) health(w http.ResponseWriter, r *http.Request) error {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	snap := s.cfg.Snapshot()
	free, total, _ := nvr.DiskSpace(snap.DataDir)
	return ok(w, map[string]any{
		"ok":             true,
		"version":        s.version,
		"server_name":    snap.ServerName,
		"data_dir":       snap.DataDir,
		"free_bytes":     free,
		"total_bytes":    total,
		"reserve_bytes":  nvr.Reserve(total),
		"max_storage_gb": snap.Defaults.MaxStorageGB,
		"retention_days": snap.Defaults.RetentionDays,
		"servers":        serverList(snap),
		"stats":          s.store.Stats(),
		"mem_mb":         float64(ms.Alloc) / (1 << 20),
		"sys_mb":         float64(ms.Sys) / (1 << 20),
		"goroutines":     runtime.NumGoroutine(),
		"server_time":    time.Now(),
	})
}

// events streams camera status changes and new recordings (SSE).
func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("X-Accel-Buffering", "no")

	ch, unsubscribe := s.mgr.SubscribeEvents()
	defer unsubscribe()

	send := func(ev nvr.Event) error {
		raw, err := json.Marshal(ev)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(w, "data: %s\n\n", raw)
		return err
	}
	for _, st := range s.mgr.Statuses() {
		if send(nvr.Event{Type: nvr.EventCameraStatus, CameraID: st.ID, Camera: &st}) != nil {
			return
		}
	}
	if rc.Flush() != nil {
		return
	}

	ping := time.NewTicker(15 * time.Second)
	defer ping.Stop()
	for {
		var err error
		select {
		case <-r.Context().Done():
			return
		case ev := <-ch:
			err = send(ev)
		case <-ping.C:
			_, err = fmt.Fprint(w, ": ping\n\n")
		}
		if err != nil || rc.Flush() != nil {
			return
		}
	}
}

func (s *Server) getConfig(w http.ResponseWriter, r *http.Request) error {
	snap := s.cfg.Snapshot()
	return ok(w, map[string]any{
		"server_name": snap.ServerName,
		"listen_addr": snap.ListenAddr,
		"data_dir":    snap.DataDir,
		"servers":     serverList(snap),
		"defaults":    snap.Defaults,
		"cameras":     snap.Cameras,
	})
}

func (s *Server) updateConfig(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		ServerName string          `json:"server_name"`
		DataDir    string          `json:"data_dir"`
		Defaults   json.RawMessage `json:"defaults"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	if dir := strings.TrimSpace(in.DataDir); dir != "" && dir != s.cfg.Snapshot().DataDir {
		if err := s.mgr.SetDataDir(dir); err != nil {
			return statusError{http.StatusBadRequest, err}
		}
	}
	err := s.cfg.Update(func(d *config.Data) error {
		if name := strings.TrimSpace(in.ServerName); name != "" {
			d.ServerName = name
		}
		if len(in.Defaults) > 0 {
			// Decoding over the current values keeps fields the client left out.
			if err := json.Unmarshal(in.Defaults, &d.Defaults); err != nil {
				return statusError{http.StatusBadRequest, err}
			}
			if !config.ValidMode(d.Defaults.MotionMode) {
				return fmt.Errorf("motion mode %q: %w", d.Defaults.MotionMode, config.ErrInvalid)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.mgr.SyncCameras()
	s.mgr.RequestRetention()
	return s.getConfig(w, r)
}

func (s *Server) storageLocations(w http.ResponseWriter, r *http.Request) error {
	dir := s.cfg.Snapshot().DataDir
	free, total, diskOK := nvr.DiskSpace(dir)
	return ok(w, map[string]any{
		"current_dir": dir,
		"free_bytes":  free,
		"total_bytes": total,
		"disk_ok":     diskOK,
		"locations":   nvr.StorageLocations(dir),
	})
}

func (s *Server) testStorage(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		DataDir string `json:"data_dir"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	dir := strings.TrimSpace(in.DataDir)
	if dir == "" {
		return fmt.Errorf("storage path is required: %w", config.ErrInvalid)
	}
	if err := nvr.CheckWritable(dir); err != nil {
		return statusError{http.StatusBadRequest, err}
	}
	free, total, _ := nvr.DiskSpace(dir)
	return ok(w, map[string]any{"ok": true, "data_dir": dir, "free_bytes": free, "total_bytes": total})
}

func (s *Server) rotateStorage(w http.ResponseWriter, r *http.Request) error {
	deleted := s.mgr.RunRetention()
	return ok(w, map[string]any{"deleted": deleted, "stats": s.store.Stats()})
}
