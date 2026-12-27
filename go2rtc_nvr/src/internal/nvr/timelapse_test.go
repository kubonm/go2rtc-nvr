package nvr

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"go2rtc-nvr/internal/config"
)

func TestTimelapse(t *testing.T) {
	r := newTapoRig(t)
	asked, broken := []string{}, false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		asked = append(asked, req.URL.Path+"?"+req.URL.RawQuery)
		if broken {
			http.Error(w, "no", http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte{0xFF, 0xD8, 1})
	}))
	defer srv.Close()
	off := false
	if err := r.cfg.Update(func(d *config.Data) error {
		d.Servers = []config.Server{{ID: "s", URL: srv.URL}}
		d.Cameras = []config.Camera{
			{ID: "yard", ServerID: "s", Stream: "yard", Enabled: true},
			{ID: "watched", ServerID: "s", Stream: "watched", Enabled: true, MotionMode: config.ModeLive},
			{ID: "unwanted", ServerID: "s", Stream: "unwanted", Enabled: true, Timelapse: &off},
			{ID: "off", ServerID: "s", Stream: "off"},
			{ID: "tapo", ServerID: "s", Stream: "tapo", Enabled: true, MotionMode: config.ModeLive},
		}
		d.Folders = []config.Folder{{ID: "tapo", Path: r.dir}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	state := &timelapse{tried: map[string]time.Time{}, failing: map[string]bool{}}
	noon := time.Date(2026, 6, 15, 12, 1, 0, 0, time.Local)
	r.takePictures(state, noon)
	r.takePictures(state, noon.Add(time.Minute))
	r.takePictures(state, noon.Add(30*time.Minute))
	if want := []string{"/api/frame.jpeg?src=yard&width=1280", "/api/frame.jpeg?src=tapo&width=1280"}; !slices.Equal(asked, want) {
		t.Fatalf("asked for %q, want %q", asked, want)
	}
	if got := r.store.Timelapse("yard"); !slices.Equal(got, []string{"2026-06-15T12"}) {
		t.Errorf("pictures = %q", got)
	}

	// A camera that does not answer is asked again, but not every minute.
	broken, asked = true, nil
	for minute := range 21 {
		r.takePictures(state, noon.Add(time.Hour+time.Duration(minute)*time.Minute))
	}
	if len(asked) != 6 {
		t.Errorf("%d requests in 20 minutes, want 3 for each camera", len(asked))
	}

	// Old pictures become fewer and finally go.
	for _, day := range []int{-1100, -100, -5} {
		for hour := range 24 {
			at := time.Date(2026, 6, 15+day, hour, 0, 0, 0, time.Local)
			if err := r.store.addTimelapse("removed", pictureName(at, 0), []byte("x")); err != nil {
				t.Fatal(err)
			}
			if err := r.store.addTimelapse("removed", pictureName(at.Add(30*time.Minute), 30), []byte("x")); err != nil {
				t.Fatal(err)
			}
		}
	}
	r.takePictures(state, noon.AddDate(0, 0, 1))
	left := r.store.Timelapse("removed")
	if len(left) != 8+48 || left[0] != "2026-03-07T00" || left[1] != "2026-03-07T03" {
		t.Errorf("%d pictures left: %q", len(left), left)
	}
	if days, _ := os.ReadDir(r.store.timelapseDir("removed")); len(days) != 2 {
		t.Errorf("%d days left, want 2", len(days))
	}

	for _, bad := range [][2]string{{"..", "2026-06-15T12"}, {"yard", "../../x"}, {"yard", "2026-06-15T24"}, {"yard", "2026-06-15T12-60"}, {"yard", "2026-06-15T12-3"}, {"a/b", "2026-06-15T12"}, {"", "2026-06-15T12"}} {
		if name, ok := r.store.TimelapsePath(bad[0], bad[1]); ok {
			t.Errorf("%q is %s", bad, name)
		}
	}
	if name, ok := r.store.TimelapsePath("yard", "2026-06-15T12"); !ok || filepath.Base(name) != "12.jpg" {
		t.Errorf("path = %q, %v", name, ok)
	}
}

// Each camera has its own interval; every picture is taken once and in order.
func TestTimelapseIntervals(t *testing.T) {
	r := newTapoRig(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte{0xFF, 0xD8, 1}) }))
	defer srv.Close()
	if err := r.cfg.Update(func(d *config.Data) error {
		d.Servers = []config.Server{{ID: "s", URL: srv.URL}}
		d.Cameras = nil
		d.Defaults.TimelapseMinutes = 30
		for id, minutes := range map[string]int{"common": 0, "half": 30, "quarter": 15, "own": 60} {
			d.Cameras = append(d.Cameras, config.Camera{ID: id, ServerID: "s", Stream: id, Enabled: true, TimelapseMinutes: minutes})
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	state := &timelapse{tried: map[string]time.Time{}, failing: map[string]bool{}}
	for minute := range 75 {
		r.takePictures(state, time.Date(2026, 6, 15, 12, minute, 5, 0, time.Local))
	}
	const day = "2026-06-15T"
	for id, want := range map[string][]string{
		"own":     {day + "12", day + "13"},
		"common":  {day + "12", day + "12-30", day + "13"},
		"half":    {day + "12", day + "12-30", day + "13"},
		"quarter": {day + "12", day + "12-15", day + "12-30", day + "12-45", day + "13"},
	} {
		if got := r.store.Timelapse(id); !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", id, got, want)
		}
	}
}

func TestLastPicture(t *testing.T) {
	t.Parallel()
	r := newTapoRig(t)
	if _, _, ok := r.store.LastPicture("yard"); ok {
		t.Error("there is one without any pictures")
	}
	if _, _, ok := r.store.LastPicture("../x"); ok {
		t.Error("an unsafe ID was accepted")
	}
	for _, name := range []string{"2026-12-20T23", "2026-12-24T10", "2026-12-24T10-45", "2026-12-24T09-30"} {
		if err := r.store.addTimelapse("yard", name, []byte(name)); err != nil {
			t.Fatal(err)
		}
	}
	name, at, ok := r.store.LastPicture("yard")
	if raw, _ := os.ReadFile(name); !ok || string(raw) != "2026-12-24T10-45" || !at.Equal(time.Date(2026, 12, 24, 10, 45, 0, 0, time.Local)) {
		t.Errorf("last = %s, %v, %v", name, at, ok)
	}
}
