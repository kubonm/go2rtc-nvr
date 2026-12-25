package web

import (
	"net/http"

	"go2rtc-nvr/internal/config"
)

// Folders with recordings of Tapo cameras, which the NVR only reads.

func (s *Server) listFolders(w http.ResponseWriter, r *http.Request) error {
	return ok(w, map[string]any{"folders": s.mgr.Folders()})
}

func (s *Server) findFolders(w http.ResponseWriter, r *http.Request) error {
	return ok(w, map[string]any{"found": s.mgr.FindFolders()})
}

func (s *Server) createFolder(w http.ResponseWriter, r *http.Request) error {
	return s.setFolder(w, r, "", "folder_new")
}

func (s *Server) updateFolder(w http.ResponseWriter, r *http.Request) error {
	return s.setFolder(w, r, r.PathValue("id"), "folder")
}

func (s *Server) setFolder(w http.ResponseWriter, r *http.Request, id, what string) error {
	var f config.Folder
	if err := readJSON(r, &f); err != nil {
		return err
	}
	f, err := s.mgr.SetFolder(id, f)
	if err != nil {
		return err
	}
	s.did(r, what, f.Name)
	return s.listFolders(w, r)
}

func (s *Server) deleteFolder(w http.ResponseWriter, r *http.Request) error {
	id, name := r.PathValue("id"), ""
	for _, f := range s.cfg.Snapshot().Folders {
		if f.ID == id {
			name = f.Name
		}
	}
	if err := s.mgr.RemoveFolder(id); err != nil {
		return err
	}
	s.did(r, "folder_gone", name)
	return s.listFolders(w, r)
}
