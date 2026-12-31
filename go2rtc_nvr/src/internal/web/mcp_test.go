package web

import (
	"bytes"
	"encoding/json"
	"go2rtc-nvr/internal/testmedia"
	"image"
	"image/jpeg"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go2rtc-nvr/internal/config"
)

func TestMCP(t *testing.T) {
	t.Parallel()
	i := newIngress(t)
	_ = i.cfg.Update(func(d *config.Data) error {
		d.Servers[0].Username, d.Servers[0].Password = "keeper", "hidden-word"
		return nil
	})
	h := i.server.WithDebug(IngressOnly(i.handler))
	i.server.pairing.open(true)
	code, key := i.server.pairing.ask("192.168.7.5", "")
	i.want("boss", users+",system-admin", "PUT", "/api/debug", `{"code":"`+code+`"}`, 200)

	post := func(key, body string, header ...string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "http://192.168.7.2:8090/debug/mcp", strings.NewReader(body))
		r.RemoteAddr = "192.168.7.5:1"
		r.Header.Set("Content-Type", "application/json")
		if key != "" {
			r.Header.Set("Authorization", "Bearer "+key)
		}
		for n := 0; n+1 < len(header); n += 2 {
			r.Header.Set(header[n], header[n+1])
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	type answer struct {
		Result struct {
			ProtocolVersion string
			IsError         bool
			Tools           []struct {
				Name        string
				Annotations struct{ ReadOnlyHint bool }
			}
			Content []struct{ Type, Text, Data string }
		}
		Error *struct{ Code int }
	}
	call := func(method, params string) (a answer) {
		t.Helper()
		w := post(key, `{"jsonrpc":"2.0","id":7,"method":"`+method+`","params":`+params+`}`)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"id":7`) || json.Unmarshal(w.Body.Bytes(), &a) != nil {
			t.Fatalf("%s: %d %s", method, w.Code, w.Body)
		}
		for _, private := range []string{"127.0.0.1", "keeper", "hidden-word", i.cfg.Snapshot().DataDir} {
			if raw, _ := json.Marshal(private); strings.Contains(w.Body.String(), strings.Trim(string(raw), `"`)) {
				t.Errorf("%s %s tells %s", method, params, private)
			}
		}
		return a
	}

	if v := call("initialize", `{"protocolVersion":"2025-06-18"}`).Result.ProtocolVersion; v != "2025-06-18" {
		t.Errorf("version %q", v)
	}
	if v := call("initialize", `{"protocolVersion":"1999-01-01"}`).Result.ProtocolVersion; v != mcpVersions[0] {
		t.Errorf("version %q", v)
	}
	if w := post(key, `{"jsonrpc":"2.0","method":"notifications/initialized"}`); w.Code != 202 || w.Body.Len() != 0 {
		t.Errorf("a notification: %d %s", w.Code, w.Body)
	}
	tools := call("tools/list", `{}`).Result.Tools
	if len(tools) != len(mcpTools) {
		t.Fatalf("%d tools", len(tools))
	}
	for _, tool := range tools {
		if changes := slices.Contains([]string{"correct_mark", "add_mark", "undo_correction"}, tool.Name); tool.Annotations.ReadOnlyHint == changes {
			t.Errorf("%s says the opposite of what it does", tool.Name)
		}
	}
	text := func(a answer) string {
		t.Helper()
		if a.Error != nil || a.Result.IsError || len(a.Result.Content) == 0 {
			t.Fatalf("failed: %+v", a)
		}
		return a.Result.Content[0].Text
	}
	if s := text(call("tools/call", `{"name":"nvr_state"}`)); !strings.Contains(s, `"name":"yard"`) {
		t.Errorf("state: %s", s)
	}
	text(call("tools/call", `{"name":"list_problems","arguments":{}}`))
	if s := text(call("tools/call", `{"name":"camera_stream","arguments":{"camera_id":"yard"}}`)); !strings.Contains(s, `"use":"main"`) || !strings.Contains(s, `"name":""`) {
		t.Errorf("stream: %s", s)
	}
	if s := text(call("tools/call", `{"name":"list_clips","arguments":{"camera_id":"yard","hours":3}}`)); strings.Count(s, `"id"`) != 1 || !strings.Contains(s, "clip_yard") {
		t.Errorf("clips: %s", s)
	}
	// What a page tells about playing can be read, but only about cameras its user may see.
	i.want("boss", users+",system-admin", "PUT", "/api/users/ann", `{"name":"Ann","level":"none","cameras":{"yard":"view"}}`, 200)
	report := func(camera string) string {
		return `{"rate":16,"cameras":["` + camera + `"],"ms":9000,"waiting_ms":120,"why":{"line start light":120}}`
	}
	i.want("ann", users, "POST", "/api/playback", report("yard"), 200)
	i.want("ann", users, "POST", "/api/playback", report("cellar"), 404)
	if s := text(call("tools/call", `{"name":"playback"}`)); strings.Count(s, `"rate":16`) != 1 || !strings.Contains(s, "line start light") {
		t.Errorf("playback: %s", s)
	}
	media := testmedia.Init()
	for n := range 50 {
		media = append(media, testmedia.Frame(n, 60)...)
	}
	clip := filepath.Join(i.server.store.BaseDir(), "yard", "clip.mp4")
	if s := text(call("tools/call", `{"name":"clip_files","arguments":{"ids":["clip_yard"]}}`)); !strings.Contains(s, `"error"`) {
		t.Errorf("a damaged file: %s", s)
	}
	if err := os.WriteFile(clip, media, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := i.server.store.Seekable("clip_yard"); !ok {
		t.Fatal("the clip is gone")
	}
	if s := text(call("tools/call", `{"name":"clip_files","arguments":{"ids":["clip_yard"]}}`)); !strings.Contains(s, `"keyframes":5`) || !strings.Contains(s, `"video_seconds":2`) {
		t.Errorf("files: %s", s)
	}
	for _, wrong := range []string{
		`{"name":"list_clips","arguments":{"hours":9999}}`, `{"name":"list_clips","arguments":{"path":"x"}}`,
		`{"name":"camera_stream","arguments":{"camera_id":"unknown"}}`, `{"name":"clip_pictures","arguments":{"ids":[]}}`, `{"name":"clip_pictures","arguments":{"ids":["../config"]}}`,
		`{"name":"clip_pictures","arguments":{"ids":["1","2","3","4","5","6"]}}`,
	} {
		if !call("tools/call", wrong).Result.IsError {
			t.Errorf("%s was accepted", wrong)
		}
	}
	if a := call("tools/call", `{"name":"delete_clip"}`); a.Error == nil {
		t.Error("there is no such tool")
	}
	if a := call("resources/list", `{}`); a.Error == nil || a.Error.Code != rpcNoMethod {
		t.Error("there is no such method")
	}
	if w := post(key, "{"); !strings.Contains(w.Body.String(), "-32700") {
		t.Errorf("nonsense: %s", w.Body)
	}

	for name, w := range map[string]*httptest.ResponseRecorder{
		"without the key":        post("", `{"jsonrpc":"2.0","id":1,"method":"ping"}`),
		"with a wrong key":       post("x"+key, `{"jsonrpc":"2.0","id":1,"method":"ping"}`),
		"a page of another site": post(key, `{"jsonrpc":"2.0","id":1,"method":"ping"}`, "Origin", "http://evil.example"),
	} {
		if w.Code != 404 {
			t.Errorf("%s: %d", name, w.Code)
		}
	}
}

func TestMCPPictures(t *testing.T) {
	t.Parallel()
	i := newIngress(t)
	dir := i.server.store.BaseDir()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, 64, 64)), nil); err != nil {
		t.Fatal(err)
	}
	picture := b.Bytes()
	_, rec, _ := i.server.store.VideoPath("clip_yard")
	if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(rec.Stem)+".jpg"), picture, 0o600); err != nil {
		t.Fatal(err)
	}
	rec.ID, rec.HasThumb = "with_picture", true
	i.server.store.Add(rec)
	shown, err := mcpShow(i.server, json.RawMessage(`{"ids":["with_picture"]}`))
	if err != nil || len(shown) != 2 || shown[1].Type != "image" || len(shown[1].Data) != len(picture) {
		t.Fatalf("%v %v", shown, err)
	}
	seen, err := mcpLook(i.server, json.RawMessage(`{"ids":["with_picture"]}`))
	if err != nil || !strings.Contains(seen[0].Text, `"sees":[]`) {
		t.Fatalf("%v %v", seen, err)
	}
}

func TestCleaner(t *testing.T) {
	t.Parallel()
	i := newIngress(t)
	_ = i.cfg.Update(func(d *config.Data) error { d.Servers[0].URL = "http://camserver:1984"; return nil })
	for in, want := range map[string]string{
		"dial tcp 192.168.1.4:1984: refused":              "dial tcp <address>: refused",
		"lookup camserver: no such host":                  "lookup <address>: no such host",
		`Get "http://a.example/x?src=rtsp://u:p@h": fail`: `Get "<address> fail`,
		"the disk is full":                                "the disk is full",
	} {
		if got := i.server.cleaner()(in); got != want {
			t.Errorf("%q became %q", in, got)
		}
	}
}
