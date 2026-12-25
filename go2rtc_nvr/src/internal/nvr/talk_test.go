package nvr

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go2rtc-nvr/internal/config"
)

func TestSpeakers(t *testing.T) {
	r := newTapoRig(t)
	body, status := `{
		"door": {"producers": [{"url": "rtsp://x", "medias": ["video, recvonly, H264", "audio, recvonly, PCMA/8000", "audio, sendonly, PCMU/8000"]}]},
		"yard_hd_stream": {"producers": [{"url": "rtsp://x"}]},
		"yard_hd_mic": {"producers": [{"url": "tapo://x"}]},
		"quiet": {"producers": [{"url": "rtsp://x", "medias": ["video, recvonly, H264"]}]}
	}`, http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	if err := r.cfg.Update(func(d *config.Data) error {
		d.Servers = []config.Server{{ID: "s", URL: srv.URL}}
		d.Cameras = nil
		for id, stream := range map[string]string{"door": "door", "yard": "yard_hd_stream", "quiet": "quiet", "own": "quiet", "off": "door"} {
			cam := config.Camera{ID: id, ServerID: "s", Stream: stream, Enabled: true, MotionMode: config.ModeLive}
			switch id {
			case "own":
				cam.TalkStream = "other"
			case "off":
				cam.TalkStream = config.TalkOff
			}
			d.Cameras = append(d.Cameras, cam)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	r.SyncCameras()
	check := func(when string, want map[string]string) {
		t.Helper()
		r.findSpeakers()
		for id, stream := range want {
			w, err := r.Worker(id)
			if err != nil {
				t.Fatal(err)
			}
			if got := w.TalkStream(); got != stream || w.Status().Talk != (stream != "") {
				t.Errorf("%s: %s talks through %q, want %q", when, id, got, stream)
			}
		}
	}
	all := map[string]string{"door": "door", "yard": "yard_hd_mic", "quiet": "", "own": "other", "off": ""}
	check("connected", all)
	body = `{"door": {"producers": [{"url": "rtsp://x"}]}, "yard_hd_mic": {"producers": []}, "quiet": {}}`
	check("idle", all)
	status = http.StatusBadGateway
	check("go2rtc is down", all)
	body, status = `{}`, http.StatusOK
	check("streams removed", map[string]string{"door": "", "yard": "", "own": "other"})
}
