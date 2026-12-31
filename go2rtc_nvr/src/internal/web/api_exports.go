package web

import (
	"bytes"
	"context"
	"fmt"
	"mime"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/nvr"
	"go2rtc-nvr/internal/render"
)

// The folder with finished videos and GIFs. The NVR makes those of recordings, if there
// is ffmpeg. A browser makes the others, such as of timelapses, and sends them in parts, which
// are small enough for any proxy in between. Whoever may see all cameras in a file sees it.

func (a access) allowsAll(cameras []string, need config.Level) bool {
	for _, id := range cameras {
		if !a.allows(id, need) {
			return false
		}
	}
	return len(cameras) > 0
}

// mayDelete: also the one who has made it.
func mayDelete(a access, cameras []string, owner string) bool {
	return a.allowsAll(cameras, config.LevelDelete) || a.user.ID != "" && a.user.ID == owner
}

func (s *Server) listExports(w http.ResponseWriter, r *http.Request) error {
	type item struct {
		nvr.ExportFile
		Owner     string `json:"owner,omitempty"` // hides the one of the file
		Deletable bool   `json:"deletable"`
	}
	out, a := []item{}, from(r)
	for _, file := range s.exports.List() {
		if a.allowsAll(file.Cameras, config.LevelView) {
			out = append(out, item{ExportFile: file, Deletable: mayDelete(a, file.Cameras, file.Owner)})
		}
	}
	type job struct {
		nvr.ExportJob
		Deletable bool `json:"deletable"`
	}
	jobs := []job{}
	for _, j := range s.exports.Jobs() {
		if a.allowsAll(j.Cameras, config.LevelView) {
			jobs = append(jobs, job{j, mayDelete(a, j.Cameras, j.Owner)})
		}
	}
	return ok(w, map[string]any{"exports": out, "jobs": jobs, "makes": render.Program() != ""})
}

// makeExport lets the NVR make a quick video or GIF of the recordings.
func (s *Server) makeExport(w http.ResponseWriter, r *http.Request) error {
	type label struct {
		PNG  []byte `json:"png"`
		X, Y int
	}
	var in struct {
		Name    string    `json:"name"`
		Title   string    `json:"title"`
		GIF     bool      `json:"gif"`
		Cameras []string  `json:"cameras"` // in the order of the picture
		From    time.Time `json:"from"`
		To      time.Time `json:"to"`
		Speed   float64   `json:"speed"`
		FPS     int       `json:"fps"`
		Columns int       `json:"columns"`
		Width   int       `json:"width"`
		Height  int       `json:"height"`
		Labels  []label   `json:"labels"` // of the cameras, or none
		Sound   []string  `json:"sound"`  // cameras that are heard
		Edits   []struct {
			Crop   *render.Crop  `json:"crop"`
			Covers []render.Rect `json:"covers"`
		} `json:"edits"` // of the pictures of the cameras, or none
		Stamp *struct {
			PNG                    []byte `json:"png"`
			Chars, Format, Zone    string
			Widths                 []int
			X, Up, Pad, Tall, Drop int
		} `json:"stamp"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	a := from(r)
	if len(in.Cameras) == 0 || len(in.Cameras) > 64 || len(in.Title) > 500 || (len(in.Labels) > 0 && len(in.Labels) != len(in.Cameras)) || (len(in.Edits) > 0 && len(in.Edits) != len(in.Cameras)) {
		return fmt.Errorf("cameras, labels or title: %w", config.ErrInvalid)
	}
	job := &render.Job{From: in.From.UnixMilli(), To: in.To.UnixMilli(), Speed: in.Speed, FPS: in.FPS, Columns: in.Columns, Width: in.Width, Height: in.Height, GIF: in.GIF}
	for i, id := range in.Cameras {
		if err := a.require(id, config.LevelControl); err != nil {
			return err
		}
		cam := render.Camera{Clips: s.store.ExportClips(id, in.From, in.To), Sound: slices.Contains(in.Sound, id)}
		if len(in.Edits) > 0 {
			cam.Crop, cam.Covers = in.Edits[i].Crop, in.Edits[i].Covers
		}
		if len(in.Labels) > 0 {
			label, err := render.NewLabel(in.Labels[i].PNG)
			if err != nil {
				return fmt.Errorf("%w: %w", err, config.ErrInvalid)
			}
			label.X, label.Y = in.Labels[i].X, in.Labels[i].Y
			cam.Label = label
		}
		job.Cameras = append(job.Cameras, cam)
	}
	if st := in.Stamp; st != nil {
		glyphs, err := render.NewLabel(st.PNG)
		if err != nil {
			return fmt.Errorf("%w: %w", err, config.ErrInvalid)
		}
		zone, err := time.LoadLocation(st.Zone)
		if err != nil {
			zone = time.Local
		}
		job.Stamp = &render.Stamp{Glyphs: glyphs, Chars: st.Chars, Widths: st.Widths, Format: st.Format, Zone: zone, X: st.X, Up: st.Up, Pad: st.Pad, Height: st.Tall, Drop: st.Drop}
	}
	if err := job.Check(); err != nil {
		return fmt.Errorf("%w: %w", err, config.ErrInvalid)
	}
	file, err := s.exports.Make(in.Name, nvr.ExportFile{Title: in.Title, Cameras: in.Cameras, Owner: a.user.ID}, func(ctx context.Context, out string, progress func(float64)) error {
		job.Out = out
		return job.Run(ctx, progress)
	})
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"id": file.ID})
}

// copyExport puts the original section of a camera in the folder, exactly what a download of it would be.
func (s *Server) copyExport(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Camera string    `json:"camera"`
		Title  string    `json:"title"`
		From   time.Time `json:"from"`
		To     time.Time `json:"to"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	a := from(r)
	if in.Camera == "" || len(in.Title) > 500 {
		return fmt.Errorf("camera and title: %w", config.ErrInvalid)
	}
	if err := a.require(in.Camera, config.LevelControl); err != nil {
		return err
	}
	parts, err := s.store.Export(in.Camera, in.From, in.To)
	if err != nil {
		return err
	}
	ids := []string{}
	for i, part := range parts {
		info := nvr.ExportFile{Title: in.Title, Cameras: []string{in.Camera}, Owner: a.user.ID, SizeBytes: part.SizeBytes}
		if i > 0 {
			info.Title += fmt.Sprintf(" (%d)", i+1)
		}
		file, err := s.exports.Make(originalName(in.Camera, part), info, s.exports.Copy(part))
		if err != nil {
			return err
		}
		ids = append(ids, file.ID)
	}
	return ok(w, map[string]any{"ids": ids})
}

func (s *Server) renameExport(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Title string `json:"title"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	_, file, found := s.exports.Find(r.PathValue("id"))
	a := from(r)
	if !found || !a.allowsAll(file.Cameras, config.LevelView) {
		return config.ErrNotFound
	}
	if !mayDelete(a, file.Cameras, file.Owner) {
		return errNotAllowed
	}
	if err := s.exports.Rename(file.ID, in.Title); err != nil {
		return err
	}
	return ok(w, map[string]any{})
}

// downloadName is that of the file, or the title that a user has given it.
func downloadName(file nvr.ExportFile) string {
	if !file.Renamed {
		return file.ID
	}
	return strings.Trim(strings.Map(func(c rune) rune {
		if c < ' ' || c == 0x7f || strings.ContainsRune(`/\:*?"<>|`, c) {
			return '_'
		}
		return c
	}, file.Title), " .") + filepath.Ext(file.ID)
}

func (s *Server) beginExport(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Name    string   `json:"name"`
		Title   string   `json:"title"`
		Cameras []string `json:"cameras"`
		Size    int64    `json:"size"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	a := from(r)
	if len(in.Cameras) == 0 || len(in.Title) > 500 {
		return fmt.Errorf("cameras and title: %w", config.ErrInvalid)
	}
	for _, id := range in.Cameras {
		if err := a.require(id, config.LevelControl); err != nil {
			return err
		}
	}
	file, err := s.exports.Begin(in.Name, nvr.ExportFile{Title: in.Title, Cameras: in.Cameras, Owner: a.user.ID, SizeBytes: in.Size})
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"id": file.ID})
}

func (s *Server) appendExport(w http.ResponseWriter, r *http.Request) error {
	offset, err := strconv.ParseInt(r.URL.Query().Get("offset"), 10, 64)
	if err != nil {
		return fmt.Errorf("offset: %w", config.ErrInvalid)
	}
	done, err := s.exports.Append(r.PathValue("id"), from(r).user.ID, offset, r.Body)
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"done": done})
}

func (s *Server) exportFile(w http.ResponseWriter, r *http.Request) {
	path, file, found := s.exports.Find(r.PathValue("id"))
	if !found || !from(r).allowsAll(file.Cameras, config.LevelView) {
		http.NotFound(w, r)
		return
	}
	h := w.Header()
	h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": downloadName(file)}))
	h.Set("Cache-Control", "private, no-cache")
	http.ServeFile(w, r, path)
}

// exportThumb is there only for a GIF, see nvr.GIFThumb.
func (s *Server) exportThumb(w http.ResponseWriter, r *http.Request) {
	path, file, found := s.exports.Find(r.PathValue("id"))
	if !found || filepath.Ext(path) != ".gif" || !from(r).allowsAll(file.Cameras, config.LevelView) {
		http.NotFound(w, r)
		return
	}
	var out bytes.Buffer
	if err := nvr.GIFThumb(&out, path); err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=86400") // its address has the time of the file in it
	w.Header().Set("Content-Type", "image/jpeg")
	_, _ = w.Write(out.Bytes())
}

// deleteExport also stops one that the NVR is making.
func (s *Server) deleteExport(w http.ResponseWriter, r *http.Request) error {
	for _, job := range s.exports.Jobs() {
		if a := from(r); job.ID == r.PathValue("id") && a.allowsAll(job.Cameras, config.LevelView) {
			if !mayDelete(a, job.Cameras, job.Owner) {
				return errNotAllowed
			}
			s.exports.Cancel(job.ID)
			return ok(w, map[string]any{})
		}
	}
	_, file, found := s.exports.Find(r.PathValue("id"))
	a := from(r)
	if !found || !a.allowsAll(file.Cameras, config.LevelView) {
		return config.ErrNotFound
	}
	if !mayDelete(a, file.Cameras, file.Owner) {
		return errNotAllowed
	}
	if err := s.exports.Delete(file.ID); err != nil {
		return err
	}
	return ok(w, map[string]any{})
}
