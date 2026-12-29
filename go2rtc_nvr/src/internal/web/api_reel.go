package web

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/nvr"
)

// reelFPS is how fast the pictures follow each other unless asked otherwise.
const reelFPS = 10

func (s *Server) findReel(r *http.Request) (*nvr.Reel, error) {
	q := r.URL.Query()
	start, err1 := time.Parse(time.RFC3339, q.Get("from"))
	end, err2 := time.Parse(time.RFC3339, q.Get("to"))
	every, err3 := strconv.Atoi(q.Get("every"))
	if err1 != nil || err2 != nil || err3 != nil {
		return nil, fmt.Errorf("from, to and every are required: %w", config.ErrInvalid)
	}
	return s.mgr.Reel(r.Context(), nvr.ReelQuery{CameraID: r.PathValue("id"), From: start, To: end, Trigger: q.Get("trigger"), Every: every})
}

// reel lists the pictures of a timelapse of clips.
func (s *Server) reel(w http.ResponseWriter, r *http.Request) error {
	reel, err := s.findReel(r)
	if err != nil {
		return err
	}
	return ok(w, reel)
}

// reelVideo is that timelapse as a video, in which every picture stands alone.
func (s *Server) reelVideo(w http.ResponseWriter, r *http.Request) error {
	reel, err := s.findReel(r)
	if err != nil {
		return err
	}
	if len(reel.Times) == 0 {
		return fmt.Errorf("no pictures: %w", config.ErrNotFound)
	}
	fps := reelFPS
	if n, err := strconv.Atoi(r.URL.Query().Get("fps")); err == nil && n >= 1 && n <= 50 {
		fps = n
	}
	h := w.Header()
	h.Set("Content-Type", "video/mp4")
	if r.URL.Query().Get("download") == "1" {
		day := func(ms int64) string { return time.UnixMilli(ms).Local().Format("2006-01-02") }
		h.Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q",
			config.SanitizeID(r.PathValue("id"))+"_"+day(reel.Times[0])+"_"+day(reel.Times[len(reel.Times)-1])+".mp4"))
	} else if header := r.Header.Get("Range"); header != "" {
		r.Header.Set("Range", chunkRange(header))
	}
	video := reel.Stills.Open(fps)
	defer video.Close()
	http.ServeContent(w, r, "", time.UnixMilli(reel.Times[len(reel.Times)-1]), video)
	return nil
}
