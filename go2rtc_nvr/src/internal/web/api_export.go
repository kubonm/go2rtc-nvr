package web

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/nvr"
)

func originalName(camera string, file *nvr.Export) string {
	return config.SanitizeID(camera) + "_" + file.StartTime.Local().Format("20060102_150405") + ".mp4"
}

func (s *Server) prepareExport(r *http.Request) (camera string, files []*nvr.Export, err error) {
	q := r.URL.Query()
	start, err1 := time.Parse(time.RFC3339, q.Get("from"))
	end, err2 := time.Parse(time.RFC3339, q.Get("to"))
	camera = q.Get("camera")
	if err1 != nil || err2 != nil || camera == "" {
		return "", nil, fmt.Errorf("camera, from and to are required: %w", config.ErrInvalid)
	}
	if err := from(r).require(camera, config.LevelView); err != nil {
		return "", nil, err
	}
	files, err = s.store.Export(camera, start, end)
	return camera, files, err
}

// exportInfo lists the files that an export of this range consists of.
func (s *Server) exportInfo(w http.ResponseWriter, r *http.Request) error {
	_, files, err := s.prepareExport(r)
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"files": files})
}

func (s *Server) exportVideo(w http.ResponseWriter, r *http.Request) error {
	camera, files, err := s.prepareExport(r)
	if err != nil {
		return err
	}
	part, _ := strconv.Atoi(r.URL.Query().Get("part"))
	if part < 0 || part >= len(files) {
		return fmt.Errorf("part %d: %w", part, config.ErrNotFound)
	}
	file := files[part]
	h := w.Header()
	h.Set("Content-Type", "video/mp4")
	h.Set("Content-Length", strconv.FormatInt(file.SizeBytes, 10))
	h.Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", originalName(camera, file)))
	h.Set("Cache-Control", "no-store")
	if _, err := file.WriteTo(w); err != nil && r.Context().Err() == nil {
		// The size is already announced, so the browser notices the missing rest.
		log.Printf("[web] export of %s failed: %v", camera, err)
		panic(http.ErrAbortHandler)
	}
	return nil
}
