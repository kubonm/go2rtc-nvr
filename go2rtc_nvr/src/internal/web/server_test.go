package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/fmp4"
	"go2rtc-nvr/internal/go2rtc"
	"go2rtc-nvr/internal/nvr"
	"go2rtc-nvr/internal/testmedia"
)

type rig struct {
	t    *testing.T
	url  string
	cfg  *config.Config
	fake *testmedia.Go2RTC
}

func newRig(t *testing.T) rig {
	fake := testmedia.NewGo2RTC(t)
	cfg := config.New()
	_ = cfg.Update(func(d *config.Data) error {
		d.DataDir = t.TempDir()
		d.Servers[0].URL = fake.URL
		d.Defaults.MotionMode = config.ModeOff
		return nil
	})
	store, err := nvr.NewStore(cfg.Snapshot().DataDir)
	if err != nil {
		t.Fatal(err)
	}
	client := go2rtc.NewClient()
	mgr := nvr.NewManager(cfg, store, client)
	mgr.Start()
	srv := httptest.NewServer(NewServer(cfg, store, mgr, client, "test").Handler())
	t.Cleanup(func() { mgr.Stop(); srv.CloseClientConnections(); srv.Close() })
	return rig{t, srv.URL, cfg, fake}
}

// call sends a JSON request and decodes the reply.
func (r rig) call(method, path string, body any, want int) map[string]any {
	r.t.Helper()
	raw, _ := json.Marshal(body)
	req, _ := http.NewRequest(method, r.url+path, bytes.NewReader(raw))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		r.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if resp.StatusCode != want {
		r.t.Fatalf("%s %s = %d %v, want %d", method, path, resp.StatusCode, out, want)
	}
	return out
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for range 500 {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestDiscoverRecordAndDelete(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	if out := r.call("POST", "/api/go2rtc/discover", nil, 200); out["added"] != 1.0 {
		t.Fatalf("discover = %v", out)
	}
	r.call("POST", "/api/cameras/yard_hd/enable", map[string]any{"enabled": true}, 200)
	waitFor(t, "manual recording", func() bool {
		resp, err := http.Post(r.url+"/api/cameras/yard_hd/record", "application/json", strings.NewReader(`{"recording":true}`))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode == 200
	})
	time.Sleep(200 * time.Millisecond)
	r.call("POST", "/api/cameras/yard_hd/record", map[string]any{"recording": false}, 200)

	var clips []any
	waitFor(t, "the clip", func() bool {
		clips = r.call("GET", "/api/recordings?camera=yard_hd&camera=x", nil, 200)["recordings"].([]any)
		return len(clips) == 1
	})
	id := clips[0].(map[string]any)["id"].(string)

	req, _ := http.NewRequest("GET", r.url+"/api/recordings/"+id+"/video.mp4", nil)
	req.Header.Set("Range", "bytes=4-7")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var got bytes.Buffer
	_, _ = got.ReadFrom(resp.Body)
	if resp.StatusCode != http.StatusPartialContent || got.String() != "ftyp" {
		t.Errorf("range request = %d %q", resp.StatusCode, got.String())
	}

	// The export of a wide range contains the whole clip.
	start, _ := time.Parse(time.RFC3339, clips[0].(map[string]any)["start_time"].(string))
	query := "?camera=yard_hd&from=" + url.QueryEscape(start.Add(-time.Minute).Format(time.RFC3339)) +
		"&to=" + url.QueryEscape(start.Add(time.Minute).Format(time.RFC3339))
	file := r.call("GET", "/api/export"+query, nil, 200)["files"].([]any)[0].(map[string]any)
	resp, err = http.Get(r.url + "/api/export/video.mp4" + query)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	exported, _ := io.ReadAll(resp.Body)
	duration, err := fmp4.IndexedDuration(bytes.NewReader(exported))
	if err != nil || float64(len(exported)) != file["size_bytes"] || duration < 0.1 {
		t.Errorf("export: %d bytes, %v s, %v; announced %v", len(exported), duration, err, file)
	}
	r.call("GET", "/api/export"+strings.Replace(query, "yard_hd", "nobody", 1), nil, 404)
	r.call("GET", "/api/export?camera=yard_hd", nil, 400)

	// The same file stays in the folder with exports.
	order := map[string]any{"camera": "yard_hd", "title": "Yard", "from": start.Add(-time.Minute), "to": start.Add(time.Minute)}
	stored := r.call("POST", "/api/exports/original", order, 200)["ids"].([]any)[0].(string)
	for n := 0; len(r.call("GET", "/api/exports", nil, 200)["jobs"].([]any)) > 0 && n < 100; n++ {
		time.Sleep(20 * time.Millisecond)
	}
	resp, err = http.Get(r.url + "/api/exports/" + stored)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if copied, _ := io.ReadAll(resp.Body); !bytes.Equal(copied, exported) || resp.Header.Get("Content-Type") != "video/mp4" {
		t.Errorf("%s: %d bytes of %s, want %d", stored, len(copied), resp.Header.Get("Content-Type"), len(exported))
	}

	r.call("PUT", "/api/recordings/"+id, map[string]any{"locked": true}, 200)
	r.call("DELETE", "/api/recordings/"+id, nil, 409)
	r.call("PUT", "/api/recordings/"+id, map[string]any{"locked": false}, 200)

	if out := r.call("POST", "/api/recordings/bulk-delete", map[string]any{"ids": []string{id, "missing"}}, 200); out["deleted"] != 1.0 {
		t.Errorf("bulk delete = %v", out)
	}
	r.call("DELETE", "/api/recordings/"+id, nil, 404)
}

func TestChunkRange(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"bytes=0-":       "bytes=0-1048575",
		"bytes=1048576-": "bytes=1048576-2097151",
		"bytes=0-1":      "bytes=0-1",
		"bytes=-500":     "bytes=-500",
		"bytes=0-,5-":    "bytes=0-,5-",
		"junk":           "junk",
	} {
		if got := chunkRange(in); got != want {
			t.Errorf("chunkRange(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPartialUpdates(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.call("POST", "/api/cameras", map[string]any{"stream": "a", "bitrate_min_bytes": 1500}, 201)
	r.call("PUT", "/api/cameras/a", map[string]any{"name": "Front"}, 200)
	r.call("PUT", "/api/config", map[string]any{"defaults": map[string]any{"retention_days": 3}}, 200)
	d := r.cfg.Snapshot()
	if c := d.Cameras[0]; c.Name != "Front" || c.BitrateMinBytes != 1500 {
		t.Errorf("camera = %+v", c)
	}
	if d.Defaults.RetentionDays != 3 || d.Defaults.MaxClipSeconds != 300 {
		t.Errorf("defaults = %+v", d.Defaults)
	}
	r.call("PUT", "/api/config", map[string]any{"defaults": map[string]any{"motion_mode": "nope"}}, 400)
	r.call("PUT", "/api/cameras/missing", map[string]any{}, 404)
	r.call("POST", "/api/cameras", map[string]any{"stream": "a"}, 409)
	r.call("POST", "/api/servers", map[string]any{"url": "ftp://x"}, 400)
}

func TestSecretsStayInBackend(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	created := r.call("POST", "/api/servers", map[string]any{"name": "n", "url": "http://joe:hunter2@127.0.0.1:1"}, 201)
	streams := r.call("GET", "/api/servers/default/streams", nil, 200)
	cfg := r.call("GET", "/api/config", nil, 200)
	raw, _ := json.Marshal([]any{created, streams, cfg})
	for _, secret := range []string{"hunter2", "user:secret"} {
		if strings.Contains(string(raw), secret) {
			t.Errorf("response leaks %q", secret)
		}
	}
}

func TestCrossSiteRequestsAreRejected(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	for name, tc := range map[string]struct {
		header map[string]string
		want   int
	}{
		"other origin":     {map[string]string{"Origin": "http://evil.example"}, 403},
		"fetch metadata":   {map[string]string{"Sec-Fetch-Site": "cross-site"}, 403},
		"same origin":      {map[string]string{"Origin": r.url}, 200},
		"no browser":       {nil, 200},
		"ingress":          {map[string]string{"Origin": "http://ha.local:8123", "X-Ingress-Path": "/api/x"}, 200},
		"ingress 2026.12+": {map[string]string{"Origin": "http://ha.local:8123", "X-Forwarded-Prefix": "/api/x"}, 200},
	} {
		req, _ := http.NewRequest("POST", r.url+"/api/bin/empty", nil)
		for k, v := range tc.header {
			req.Header.Set(k, v)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != tc.want {
			t.Errorf("%s: %d, want %d", name, resp.StatusCode, tc.want)
		}
	}
}

func TestLiveStreamAndRelease(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.call("POST", "/api/cameras", map[string]any{"stream": "yard_hd", "detect_stream": "yard_sd"}, 201)
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(r.url, "http")+"/api/cameras/yard_hd/ws?quality=sd", nil)
	if err != nil {
		t.Fatal(err)
	}
	var msg struct{ Type, Value string }
	if err := conn.ReadJSON(&msg); err != nil || msg.Type != "mime" || !strings.Contains(msg.Value, "avc1") {
		t.Fatalf("first message = %+v, %v", msg, err)
	}
	for i, want := range []string{"ftyp", "moof"} {
		if _, pkt, err := conn.ReadMessage(); err != nil || string(pkt[4:8]) != want {
			t.Fatalf("packet %d is not %s (%v)", i, want, err)
		}
	}
	conn.Close()
	waitFor(t, "the camera stream to be released", func() bool { return r.fake.Viewers.Load() == 0 })
}

func TestPagesRunOnlyTheirScripts(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	for path, inline := range map[string]bool{"/": false, "/login.html": false, "/card.html": false, "/offline.html": true} {
		resp, err := http.Get(r.url + path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		policy := resp.Header.Get("Content-Security-Policy")
		if !strings.Contains(policy, "script-src 'self'") || strings.Contains(policy, "'sha256-") != inline || resp.Header.Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: %q %v", path, policy, resp.Header)
		}
	}
	resp, err := http.Get(r.url + "/api/me")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Error("an answer may be taken for a page")
	}
}

func TestStaticFilesAreRevalidated(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	resp, err := http.Get(r.url + "/")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	req, _ := http.NewRequest("GET", r.url+"/", nil)
	req.Header.Set("If-None-Match", resp.Header.Get("ETag"))
	if resp, err = http.DefaultClient.Do(req); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotModified {
		t.Errorf("status = %d", resp.StatusCode)
	}
	if resp, err = http.Get(r.url + "/missing.js"); err == nil && resp.StatusCode != 404 {
		t.Errorf("missing file = %d", resp.StatusCode)
	}
}

// A browser installs the page as an app only when all of this fits together.
func TestInstallableApp(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	get := func(path, contentType string) []byte {
		t.Helper()
		resp, err := http.Get(r.url + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), contentType) {
			t.Fatalf("%s = %d %s", path, resp.StatusCode, resp.Header.Get("Content-Type"))
		}
		body, _ := io.ReadAll(resp.Body)
		return body
	}
	var manifest struct {
		StartURL string `json:"start_url"`
		Icons    []struct{ Src, Sizes, Type string }
	}
	if err := json.Unmarshal(get("/manifest.webmanifest", "application/manifest+json"), &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.StartURL != "./" || len(manifest.Icons) < 3 {
		t.Errorf("manifest = %+v", manifest)
	}
	for _, icon := range manifest.Icons {
		img, err := png.DecodeConfig(bytes.NewReader(get("/"+icon.Src, icon.Type)))
		if err != nil || fmt.Sprintf("%dx%d", img.Width, img.Height) != icon.Sizes {
			t.Errorf("%s is %dx%d, not %s (%v)", icon.Src, img.Width, img.Height, icon.Sizes, err)
		}
	}
	get("/icons/apple-180.png", "image/png")
	if worker := string(get("/sw.js", "text/javascript")); !strings.Contains(worker, "'offline.html'") {
		t.Error("the service worker does not know the page for a lost connection")
	}
	get("/offline.html", "text/html")
}

func TestCameraOrder(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	for _, id := range []string{"a", "b", "c"} {
		r.call("POST", "/api/cameras", map[string]any{"name": id, "stream": "s_" + id}, 201)
	}
	order := func(out map[string]any) (ids []string) {
		for _, c := range out["cameras"].([]any) {
			ids = append(ids, c.(map[string]any)["name"].(string))
		}
		return ids
	}
	all := r.call("GET", "/api/cameras", nil, 200)
	byName := map[string]string{}
	for _, c := range all["cameras"].([]any) {
		byName[c.(map[string]any)["name"].(string)] = c.(map[string]any)["id"].(string)
	}
	if got := strings.Join(order(all), ""); got != "abc" {
		t.Errorf("default order = %s", got)
	}
	// A camera that was not placed follows the others.
	out := r.call("POST", "/api/cameras/order", map[string]any{"ids": []string{byName["c"], byName["a"]}}, 200)
	if got := strings.Join(order(out), ""); got != "cab" {
		t.Errorf("order = %s", got)
	}
	// Editing a camera must not move it.
	r.call("PUT", "/api/cameras/"+byName["c"], map[string]any{"motion_mode": "off"}, 200)
	if got := strings.Join(order(r.call("GET", "/api/cameras", nil, 200)), ""); got != "cab" {
		t.Errorf("order after an edit = %s", got)
	}
}

// A page may switch from the video of the NVR to WebRTC, which it negotiates
// with go2rtc through the same socket.
func TestWebRTCSignaling(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.call("POST", "/api/cameras", map[string]any{"stream": "yard_hd", "detect_stream": "yard_sd"}, 201)
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(r.url, "http")+"/api/cameras/yard_hd/ws?quality=sd", nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	next := func(prefix string) go2rtc.Message { // skips the video
		t.Helper()
		for {
			kind, raw, err := conn.ReadMessage()
			if err != nil {
				t.Fatalf("waiting for %s: %v", prefix, err)
			}
			var msg go2rtc.Message
			if kind == websocket.TextMessage && json.Unmarshal(raw, &msg) == nil && strings.HasPrefix(msg.Type, prefix) {
				return msg
			}
		}
	}
	next("mime")
	_ = conn.WriteJSON(go2rtc.Message{Type: "webrtc/offer", Value: "sdp"})
	if msg := next("webrtc"); msg.Type != "webrtc/answer" || msg.Value != "yard_sd:sdp" {
		t.Errorf("answer = %+v", msg)
	}
	_ = conn.WriteJSON(go2rtc.Message{Type: "webrtc/candidate", Value: "x"})
	if msg := next("webrtc"); msg.Type != "webrtc/error" || msg.Value != "" {
		t.Errorf("an error of go2rtc arrived as %+v", msg)
	}

	_ = conn.WriteJSON(go2rtc.Message{Type: "stop"})
	waitFor(t, "the video to stop", func() bool { return r.fake.Viewers.Load() == 0 })
	if r.fake.Signals.Load() != 1 {
		t.Error("the socket was closed with the video")
	}
	conn.Close()
	waitFor(t, "go2rtc to be released", func() bool { return r.fake.Signals.Load() == 0 })
}

func TestNewCamerasAreOnlyListed(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	names := func() (out []string) {
		for _, c := range r.call("GET", "/api/go2rtc/new", nil, 200)["cameras"].([]any) {
			out = append(out, c.(map[string]any)["stream"].(string))
		}
		return out
	}
	before := names()
	if len(before) == 0 {
		t.Fatal("go2rtc offers no cameras")
	}
	if n := len(r.cfg.Snapshot().Cameras); n != 0 {
		t.Errorf("%d cameras were added by listing them", n)
	}
	r.call("POST", "/api/cameras", map[string]any{"stream": before[0], "server_id": r.cfg.Snapshot().Servers[0].ID}, 201)
	if after := names(); len(after) != len(before)-1 {
		t.Errorf("offered %v after adding one of %v", after, before)
	}
}

// The microphone goes to the stream that takes sound, not to the one that is watched.
func TestTalkSignaling(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.call("POST", "/api/cameras", map[string]any{"stream": "yard_hd", "enabled": true, "motion_mode": "live"}, 201)
	talks := func() bool {
		return r.call("GET", "/api/cameras", nil, 200)["cameras"].([]any)[0].(map[string]any)["talk"].(bool)
	}
	waitFor(t, "the speaker to be found", talks)
	address := "ws" + strings.TrimPrefix(r.url, "http") + "/api/cameras/yard_hd/talk"
	conn, _, err := websocket.DefaultDialer.Dial(address, nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	_ = conn.WriteJSON(go2rtc.Message{Type: "webrtc/offer", Value: "sdp"})
	var msg go2rtc.Message
	if err := conn.ReadJSON(&msg); err != nil || msg.Type != "webrtc/answer" || msg.Value != "yard_mic:sdp" {
		t.Errorf("answer = %+v, %v", msg, err)
	}
	conn.Close()
	waitFor(t, "go2rtc to be released", func() bool { return r.fake.Signals.Load() == 0 })

	r.call("PUT", "/api/cameras/yard_hd", map[string]any{"talk_stream": "off"}, 200)
	if talks() {
		t.Error("talking was not turned off")
	}
	if conn, _, err := websocket.DefaultDialer.Dial(address, nil); err == nil {
		conn.Close()
		t.Error("a camera without a speaker accepted a microphone")
	}
}
