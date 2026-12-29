package web

import (
	"bufio"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/nvr"
)

// camera adds one that is turned on and returns its ID.
func (r rig) camera(name string) string {
	r.t.Helper()
	r.call("POST", "/api/cameras", map[string]any{"name": name, "stream": "yard_hd", "enabled": true}, 201)
	for _, c := range r.cfg.Snapshot().Cameras {
		if c.Name == name {
			return c.ID
		}
	}
	r.t.Fatalf("camera %s was not added", name)
	return ""
}

func TestServersFromBeginningToEnd(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	id := r.call("POST", "/api/servers", map[string]any{"name": "second", "url": r.fake.URL, "username": "u", "password": "first word"}, 201)["id"].(string)
	if out := r.call("POST", "/api/servers/"+id+"/test", nil, 200); out["version"] != "1.9.9" || out["stream_count"] != 4.0 {
		t.Errorf("test = %v", out)
	}
	// What is left out stays as it was.
	r.call("PUT", "/api/servers/"+id, map[string]any{"name": "renamed"}, 200)
	if srv, _ := r.cfg.Server(id); srv.Name != "renamed" || srv.Password != "first word" || srv.URL != r.fake.URL {
		t.Errorf("after a new name: %+v", srv)
	}
	r.call("PUT", "/api/servers/unknown", map[string]any{"name": "x"}, 404)

	r.call("POST", "/api/cameras", map[string]any{"name": "hall", "stream": "yard_hd", "server_id": id}, 201)
	left := func() (n int) {
		for _, c := range r.cfg.Snapshot().Cameras {
			if c.ServerID == id {
				n++
			}
		}
		return n
	}
	if left() != 1 {
		t.Fatal("the camera is missing")
	}
	r.call("DELETE", "/api/servers/"+id, nil, 200)
	if _, err := r.cfg.Server(id); err == nil || left() != 0 {
		t.Error("the server or its camera stayed")
	}
}

func TestMovingRecordings(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	old, next := r.cfg.Snapshot().DataDir, filepath.Join(t.TempDir(), "disk")
	r.call("PUT", "/api/config", map[string]any{"data_dir": next, "server_name": "Home", "defaults": map[string]any{"retention_days": 9}}, 200)
	if d := r.cfg.Snapshot(); d.DataDir != next || d.ServerName != "Home" || d.Defaults.RetentionDays != 9 || d.Defaults.MotionMode != config.ModeOff {
		t.Errorf("settings: %s %s %+v", d.DataDir, d.ServerName, d.Defaults)
	}
	if _, err := os.Stat(filepath.Join(next, "recordings")); err != nil {
		t.Error(err)
	}
	// Where nothing can be written, everything stays as it was.
	file := filepath.Join(old, "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	r.call("PUT", "/api/config", map[string]any{"data_dir": file, "server_name": "Other"}, 400)
	r.call("PUT", "/api/config", map[string]any{"defaults": map[string]any{"motion_mode": "nonsense"}}, 400)
	if d := r.cfg.Snapshot(); d.DataDir != next || d.ServerName != "Home" || d.Defaults.MotionMode != config.ModeOff {
		t.Errorf("after mistakes: %s %s %s", d.DataDir, d.ServerName, d.Defaults.MotionMode)
	}
}

func TestFastTimelapseOverHTTP(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	at := "/api/cameras/" + r.camera("yard") + "/fast"
	r.call("POST", at, map[string]any{"seconds": 0, "minutes": 10}, 400)
	run := r.call("POST", at, map[string]any{"seconds": 5, "minutes": 10}, 201)["id"].(string)
	var pictures []any
	waitFor(t, "the first picture", func() bool {
		pictures, _ = r.call("GET", at+"/"+run, nil, 200)["pictures"].([]any)
		return len(pictures) > 0
	})
	for path, code := range map[string]int{pictures[0].(string) + ".jpg": 200, "20200101_000000.jpg": 404, "..%2F..%2Fconfig.jpg": 404} {
		resp, err := http.Get(r.url + at + "/" + run + "/" + path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != code {
			t.Errorf("%s: %d, want %d", path, resp.StatusCode, code)
		}
	}
	r.call("POST", at+"/"+run+"/stop", nil, 200)
	waitFor(t, "the end", func() bool {
		return r.call("GET", "/api/cameras", nil, 200)["cameras"].([]any)[0].(map[string]any)["fast"] == nil
	})
	r.call("DELETE", at+"/"+run, nil, 200)
	if runs := r.call("GET", "/api/fast", nil, 200)["runs"].([]any); len(runs) != 0 {
		t.Errorf("left: %v", runs)
	}
}

// A page that only waits gets no messages: each of them would wake up a phone.
func TestEventsTellOnlyChanges(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	id := r.camera("yard")
	waitFor(t, "the camera", func() bool {
		return r.call("GET", "/api/cameras", nil, 200)["cameras"].([]any)[0].(map[string]any)["connected"] == true
	})
	time.Sleep(1200 * time.Millisecond) // until everybody has been told
	resp, err := http.Get(r.url + "/api/events")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	events := make(chan nvr.Event, 100)
	go func() {
		defer close(events)
		for lines := bufio.NewScanner(resp.Body); lines.Scan(); {
			if raw, ok := strings.CutPrefix(lines.Text(), "data: "); ok {
				var ev nvr.Event
				if json.Unmarshal([]byte(raw), &ev) == nil {
					events <- ev
				}
			}
		}
	}()
	next := func(wait time.Duration) *nvr.Event {
		select {
		case ev := <-events:
			return &ev
		case <-time.After(wait):
			return nil
		}
	}
	if ev := next(3 * time.Second); ev == nil || ev.Type != nvr.EventCameraStatus || !ev.Camera.Connected {
		t.Fatalf("the state at the beginning: %+v", ev)
	}
	quiet := 0
	for end := time.Now().Add(3500 * time.Millisecond); time.Now().Before(end); {
		if next(time.Until(end)) != nil {
			quiet++
		}
	}
	if quiet > 1 { // all states once more after nobody was listening
		t.Errorf("%d events although nothing happened", quiet)
	}
	r.call("POST", "/api/cameras/"+id+"/record", map[string]any{"recording": true}, 200)
	if ev := next(2 * time.Second); ev == nil || !ev.Camera.Recording {
		t.Errorf("after recording began: %+v", ev)
	}
}
