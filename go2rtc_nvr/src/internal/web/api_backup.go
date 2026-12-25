package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go2rtc-nvr/internal/config"
)

// backup offers the settings as a file; "secrets=1" adds the passwords.
func (s *Server) backup(w http.ResponseWriter, r *http.Request) error {
	b := s.cfg.Snapshot().Backup(r.URL.Query().Get("secrets") == "1")
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", "nvr-settings-"+time.Now().Format("2006-01-02")+".json"))
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(b)
	return nil
}

func (s *Server) restoreBackup(w http.ResponseWriter, r *http.Request) error {
	var b config.Backup
	if err := readJSON(r, &b); err != nil {
		return err
	}
	if err := s.cfg.Update(func(d *config.Data) error { return d.Restore(b) }); err != nil {
		return err
	}
	s.did(r, "backup", "")
	s.mgr.SyncCameras()
	s.mgr.RequestRetention()
	s.mgr.ScanFolders()
	return ok(w, map[string]int{"cameras": len(b.Cameras), "servers": len(b.Servers), "users": len(b.Users), "folders": len(b.Folders)})
}
