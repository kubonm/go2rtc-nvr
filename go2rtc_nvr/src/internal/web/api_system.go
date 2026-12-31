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

var started = time.Now()

func (s *Server) health(w http.ResponseWriter, r *http.Request) error {
	snap := s.cfg.Snapshot()
	if !from(r).admin() {
		return ok(w, map[string]any{"ok": true, "version": s.version, "server_name": snap.ServerName, "server_time": time.Now()})
	}
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	free, total, _ := nvr.DiskSpace(snap.DataDir)
	return ok(w, map[string]any{
		"ok":             true,
		"version":        s.version,
		"login":          s.login != nil,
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
		"cpu_seconds":    cpuTime().Seconds(), // of one core, since the start
		"up_seconds":     time.Since(started).Seconds(),
		"catching_up":    s.mgr.CatchingUp(),
		"goroutines":     runtime.NumGoroutine(),
		"server_time":    time.Now(),
	})
}

// events streams camera status changes and new recordings (SSE). It ends when the
// rights of the visitor change, so that the page starts again with the new ones.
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
	a := from(r)
	for _, st := range a.statuses(s.mgr.Statuses()) {
		if st.Enabled && send(nvr.Event{Type: nvr.EventCameraStatus, CameraID: st.ID, Camera: &st}) != nil {
			return
		}
	}
	if rc.Flush() != nil {
		return
	}

	ping := time.NewTicker(15 * time.Second)
	defer ping.Stop()
	var recheck <-chan time.Time // the owner keeps the rights
	if !a.admin() || a.user.ID != "" {
		ticker := time.NewTicker(recheckRights)
		defer ticker.Stop()
		recheck = ticker.C
	}
	for {
		var err error
		select {
		case <-r.Context().Done():
			return
		case ev := <-ch:
			ev, concerns := a.event(ev)
			if !concerns {
				continue
			}
			err = send(ev)
		case <-recheck:
			if !s.access(r).equal(a) {
				_ = send(nvr.Event{Type: "access_changed"})
				_ = rc.Flush()
				return
			}
			continue
		case <-ping.C:
			_, err = fmt.Fprint(w, ": ping\n\n")
		}
		if err != nil || rc.Flush() != nil {
			return
		}
	}
}

// event returns what the visitor may know of an event, and whether it is for them.
func (a access) event(ev nvr.Event) (nvr.Event, bool) {
	if ev.Type == nvr.EventSeen {
		return ev, ev.User == a.user.ID
	}
	if ev.Camera != nil {
		st := a.status(*ev.Camera)
		ev.Camera = &st
		return ev, a.allows(st.ID, config.LevelLive)
	}
	if ev.Recording != nil {
		return ev, a.allows(ev.Recording.CameraID, config.LevelView)
	}
	return ev, true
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
		"lessons":     s.mgr.Lessons(),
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
	s.did(r, "settings", "")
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

// storageUsage estimates for how many days the space for recordings lasts.
func (s *Server) storageUsage(w http.ResponseWriter, _ *http.Request) error { return ok(w, s.usage()) }

func (s *Server) usage() map[string]any {
	snap := s.cfg.Snapshot()
	cameras, perDay := s.store.Usage(time.Now())
	st := s.store.Stats()
	exports := int64(0)
	for _, file := range s.exports.List() {
		exports += file.SizeBytes
	}
	resp := map[string]any{"cameras": cameras, "per_day": perDay, "exports": map[string]int64{"bytes": exports, "max_bytes": nvr.MaxExports}}
	free, total, found := nvr.DiskSpace(snap.DataDir)
	room, limit := int64(-1), ""
	if found {
		room, limit = st.TotalBytes-st.LockedBytes+st.BinBytes+max(0, int64(free)-int64(nvr.Reserve(total))), "disk"
	}
	if quota := int64(snap.Defaults.MaxStorageGB * (1 << 30)); quota > 0 && (room < 0 || quota < room) {
		room, limit = quota, "quota"
	}
	if perDay > 0 && room >= 0 {
		resp["days"], resp["limit"] = float64(room)/float64(perDay), limit
	}
	return resp
}

// clearStorage deletes all recordings that are not locked, of one camera or, for
// an empty name, of all of them. "confirm" guards against an accidental call.
func (s *Server) clearStorage(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Camera  string `json:"camera"`
		Confirm bool   `json:"confirm"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	if !in.Confirm {
		return fmt.Errorf("confirm is required: %w", config.ErrInvalid)
	}
	deleted, freed, err := s.mgr.ClearRecordings(from(r).user.Name, in.Camera)
	resp := map[string]any{"deleted": deleted, "freed_bytes": freed, "stats": s.store.Stats()}
	if err != nil {
		resp["error"] = err.Error()
	}
	return ok(w, resp)
}

func (s *Server) history(w http.ResponseWriter, r *http.Request) error {
	return ok(w, map[string]any{"entries": s.mgr.History()})
}
