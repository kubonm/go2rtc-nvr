package web

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/fmp4"
	"go2rtc-nvr/internal/nvr"
)

const defaultListLimit = 200

// listRecordings filters by camera (repeatable), date, trigger and a from/to
// range in RFC 3339. The range also returns clips that only overlap it.
func (s *Server) listRecordings(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	f := nvr.RecordingFilter{
		Date: q.Get("date"), Trigger: q.Get("trigger"), Locked: q.Get("locked") == "1", False: q.Get("false_alarm") == "1", Limit: defaultListLimit,
	}
	for _, id := range q["camera"] {
		if id != "" {
			f.CameraIDs = append(f.CameraIDs, id)
		}
	}
	ids, none := s.narrow(from(r), f.CameraIDs)
	if none {
		return ok(w, map[string]any{"recordings": []nvr.Recording{}, "dates": []string{}})
	}
	f.CameraIDs = ids
	for name, dst := range map[string]*time.Time{"from": &f.From, "to": &f.To} {
		if v := q.Get(name); v != "" {
			t, err := time.Parse(time.RFC3339, v)
			if err != nil {
				return fmt.Errorf("%s: %w", name, config.ErrInvalid)
			}
			*dst = t
		}
	}
	if n, err := strconv.Atoi(q.Get("limit")); err == nil && n >= 0 {
		f.Limit = n // 0 = everything
	}
	resp := map[string]any{"recordings": s.store.List(f), "dates": s.store.Dates(f.CameraIDs...)}
	if from(r).admin() {
		resp["stats"] = s.store.Stats()
	}
	return ok(w, resp)
}

// videoChunk bounds the answer to an open-ended range request.
const videoChunk = 1 << 20

// chunkRange turns "bytes=N-" into a bounded range. A player asks for the rest
// of the file, reads some seconds ahead and then keeps the connection open.
// Browsers allow only six of them per server, so a few cameras side by side
// would block each other. After a bounded answer the player simply asks again.
func chunkRange(header string) string {
	from, isRange := strings.CutPrefix(header, "bytes=")
	from, isOpen := strings.CutSuffix(from, "-")
	start, err := strconv.ParseInt(from, 10, 64)
	if !isRange || !isOpen || err != nil || start < 0 {
		return header
	}
	return fmt.Sprintf("bytes=%d-%d", start, start+videoChunk-1)
}

func (s *Server) recordingVideo(w http.ResponseWriter, r *http.Request) {
	path, rec, found := s.store.Seekable(r.PathValue("id"))
	if !found {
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
	if every, err := strconv.Atoi(r.URL.Query().Get("light")); err == nil && every > 0 {
		from, _ := strconv.ParseFloat(r.URL.Query().Get("from"), 64) // seconds
		// It is small, so the player gets it at once. Asking for it piece by piece would
		// cost a journey to the NVR and back each time, which is long over a VPN.
		if light, pictures, err := fmp4.Light(f, every, from); err == nil {
			w.Header().Set("X-Pictures", strconv.Itoa(pictures)) // tells the player how much work the whole clip would be
			http.ServeContent(w, r, "", info.ModTime(), light)
			return
		}
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			http.NotFound(w, r)
			return
		}
	}
	if r.URL.Query().Get("download") == "1" {
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", rec.CameraID+"_"+filepath.Base(path)))
	} else if header := r.Header.Get("Range"); header != "" {
		r.Header.Set("Range", chunkRange(header))
	}
	var clip io.ReadSeeker = f
	at := info.ModTime()
	if quick, err := fmp4.FastStart(f); err == nil {
		// Browsers may still have pieces of the file as it lies on the disk, and must
		// not put them together with these.
		clip, at = quick, at.Add(time.Second)
	} else if _, err := f.Seek(0, io.SeekStart); err != nil {
		http.NotFound(w, r)
		return
	}
	http.ServeContent(w, r, "", at, clip)
}

func (s *Server) recordingThumb(w http.ResponseWriter, r *http.Request) {
	path, found := s.store.ThumbPath(r.PathValue("id"))
	if !found {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=86400")
	http.ServeFile(w, r, path)
}

// updateRecording locks or unlocks a clip or marks it as a false alarm. Locking a
// clip of a Tapo folder answers with its copy, which has another ID.
func (s *Server) updateRecording(w http.ResponseWriter, r *http.Request) error {
	var in nvr.Marks
	if err := readJSON(r, &in); err != nil {
		return err
	}
	if in == (nvr.Marks{}) {
		return fmt.Errorf("locked or false_alarm is required: %w", config.ErrInvalid)
	}
	id := r.PathValue("id")
	if _, rec, found := s.store.VideoPath(id); found && rec.External && in.Locked != nil && *in.Locked {
		// Only a copy can be protected from the integration that owns the clip.
		if rec, err := s.store.Keep(id); err != nil {
			return err
		} else if in.FalseAlarm == nil {
			return ok(w, rec)
		} else {
			id = rec.ID
		}
	}
	rec, err := s.store.SetMarks(id, in)
	if err != nil {
		return err
	}
	return ok(w, rec)
}

// keepSection copies a part of a clip into a locked clip of its own. It answers
// with the copy.
func (s *Server) keepSection(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		From time.Time `json:"from"`
		To   time.Time `json:"to"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	rec, err := s.store.KeepSection(r.PathValue("id"), in.From, in.To)
	if err != nil {
		return err
	}
	s.mgr.Publish(nvr.RecordingEvent(nvr.EventRecordingSaved, rec))
	return ok(w, rec)
}

func (s *Server) deleteRecording(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	n, err := s.mgr.DeleteRecordings(from(r).user.Name, id)
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("recording %q: %w", id, config.ErrNotFound)
	}
	return ok(w, map[string]bool{"deleted": true})
}

func (s *Server) bulkDelete(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		IDs []string `json:"ids"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	var ids []string
	for _, id := range in.IDs {
		// A clip that is gone, or hidden from the user, is no reason to keep the others.
		if err := s.requireClip(from(r), id, config.LevelDelete); err == nil {
			ids = append(ids, id)
		} else if !errors.Is(err, config.ErrNotFound) {
			return err
		}
	}
	n, err := s.mgr.DeleteRecordings(from(r).user.Name, ids...)
	resp := map[string]any{"deleted": n}
	if err != nil {
		resp["error"] = err.Error()
	}
	return ok(w, resp)
}
