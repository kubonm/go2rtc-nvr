package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/nvr"
	"go2rtc-nvr/internal/recent"
	"go2rtc-nvr/internal/render"
)

// tool runs one like the assistant does, and returns its text.
func tool(t *testing.T, s *Server, name, args string) (string, error) {
	t.Helper()
	for _, tool := range mcpTools {
		if tool.Name == name {
			out, err := tool.run(s, json.RawMessage(args))
			if err != nil {
				return "", err
			}
			return out[0].Text, nil
		}
	}
	t.Fatalf("no tool %s", name)
	return "", nil
}

// Both are on for a computer that is allowed now, can be turned off before or after
// that, and are gone with it. One that was allowed when it could only read gets nothing more.
func TestDebugRights(t *testing.T) {
	t.Parallel()
	i := newIngress(t)
	boss := users + ",system-admin"
	pair := func(more string) {
		i.server.pairing.open(true)
		code, _ := i.server.pairing.ask("192.168.7.5", "")
		i.want("boss", boss, "PUT", "/api/debug", `{"code":"`+code+`"`+more+`}`, 200)
	}
	expect := func(what string, frames, correct bool) {
		t.Helper()
		if d := i.cfg.Snapshot().Debug; d.Frames != frames || d.Correct != correct {
			t.Errorf("%s: %+v", what, d)
		}
	}
	i.want("boss", boss, "PUT", "/api/debug", `{"may":{"frames":true,"correct":true}}`, 400)
	expect("nobody is allowed", false, false)
	pair("")
	expect("by default", true, true)
	i.want("eve", users, "PUT", "/api/debug", `{"may":{"frames":true,"correct":true}}`, 403)
	i.want("boss", boss, "PUT", "/api/debug", `{"may":{"frames":true,"correct":false}}`, 200)
	expect("one turned off", true, false)
	if d := i.cfg.Snapshot().Debug; d.Address == "" || d.Key == "" || time.Until(d.Until) < 6*24*time.Hour {
		t.Errorf("the access has changed: %+v", d)
	}
	i.want("boss", boss, "PUT", "/api/debug", `{}`, 200)
	expect("ended", false, false)
	pair(`,"may":{"frames":false,"correct":true}`)
	expect("chosen before", false, true)

	_ = i.cfg.Update(func(d *config.Data) error { d.Debug.Frames, d.Debug.Correct = false, false; return nil })
	for name, args := range map[string]string{"clip_frames": `{"id":"clip_yard","seconds":[1]}`, "correct_mark": `{"ids":["clip_yard"],"kind":"person"}`, "undo_correction": `{"correction":"x"}`} {
		if _, err := tool(t, i.server, name, args); !errors.Is(err, errFramesOff) && !errors.Is(err, errCorrectOff) {
			t.Errorf("%s without the right: %v", name, err)
		}
	}
}

func TestCorrectByAssistant(t *testing.T) {
	t.Parallel()
	i := newIngress(t)
	s := i.server
	_ = i.cfg.Update(func(d *config.Data) error {
		d.Debug = config.Debug{Address: "192.168.7.5", Key: "x", Until: time.Now().Add(time.Hour), Correct: true}
		return nil
	})
	_, rec, _ := s.store.VideoPath("clip_yard")
	shows := func(id string) string {
		_, rec, _ := s.store.VideoPath(id)
		return strings.Join(rec.Things, " ")
	}
	for n := range mcpCorrects + 1 {
		rec.ID, rec.Things = fmt.Sprintf("man_%d", n), []string{"person", "animal"}
		s.store.Add(rec)
	}
	text, err := tool(t, s, "correct_mark", `{"ids":["man_0"],"kind":"person"}`)
	if err != nil || shows("man_0") != "animal" || shows("man_1") != "person animal" {
		t.Fatalf("%s %v: %q %q", text, err, shows("man_0"), shows("man_1"))
	}
	var made struct{ Correction string }
	_ = json.Unmarshal([]byte(text), &made)
	if text, err := tool(t, s, "learning", ""); err != nil || !strings.Contains(text, `"by":"assistant"`) || !strings.Contains(text, `"person":{"marked":30,"wrong":1}`) {
		t.Errorf("learning: %s %v", text, err)
	}
	if text, err := tool(t, s, "correct_mark", `{"ids":["man_0"],"kind":"person","is":"vehicle"}`); err != nil || shows("man_0") != "animal vehicle" || !strings.Contains(text, made.Correction) {
		t.Errorf("said later what it is: %s %v, %q", text, err, shows("man_0"))
	}
	if h := s.mgr.History(); len(h) == 0 || h[0].What != "mark" || h[0].User != "192.168.7.5 (MCP)" {
		t.Errorf("history: %+v", h)
	}
	// Only its own corrections, never all of them at once.
	_, user, err := s.mgr.Correct(nvr.Correction{IDs: []string{"man_1"}, Kind: "person", By: nvr.ByUser})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"", user, "unknown"} {
		if _, err := tool(t, s, "undo_correction", fmt.Sprintf(`{"correction":%q}`, id)); err == nil {
			t.Errorf("took %q back", id)
		}
	}
	if shows("man_1") != "animal" {
		t.Error("the correction of a user is gone")
	}
	if _, err := tool(t, s, "undo_correction", fmt.Sprintf(`{"correction":%q}`, made.Correction)); err != nil || !strings.Contains(shows("man_0"), "person") {
		t.Errorf("not taken back: %v, %q", err, shows("man_0"))
	}
	for _, wrong := range []string{`{"ids":[],"kind":"person"}`, `{"ids":["man_2"]}`, `{"ids":["man_2"],"kind":"vehicle"}`, `{"ids":["nothing"],"kind":"person"}`, `{"ids":["1","2","3","4","5","6"],"kind":"person"}`} {
		if _, err := tool(t, s, "correct_mark", wrong); err == nil {
			t.Errorf("%s was accepted", wrong)
		}
	}
	if _, err := tool(t, s, "add_mark", `{"ids":["man_2"],"kind":"vehicle"}`); err != nil || shows("man_2") != "animal person vehicle" && shows("man_2") != "person animal vehicle" {
		t.Errorf("not added: %v, %q", err, shows("man_2"))
	}
	if h := s.mgr.History(); h[0].What != "mark_added" {
		t.Errorf("history: %+v", h[0])
	}
	for n := 1; n < mcpCorrects-2; n++ { // together with the first three
		if _, err := tool(t, s, "correct_mark", fmt.Sprintf(`{"ids":["man_%d"],"kind":"animal"}`, n)); err != nil {
			t.Fatal(n, err)
		}
	}
	if _, err := tool(t, s, "add_mark", `{"ids":["man_30"],"kind":"vehicle"}`); !errors.Is(err, errCorrects) {
		t.Errorf("no end of adding: %v", err)
	}
	if _, err := tool(t, s, "correct_mark", `{"ids":["man_30"],"kind":"person"}`); !errors.Is(err, errCorrects) {
		t.Errorf("no end: %v", err)
	}
}

func TestMoreReading(t *testing.T) {
	t.Parallel()
	i := newIngress(t)
	s, boss := i.server, users+",system-admin"
	i.want("boss", boss, "PUT", "/api/users/ann", `{"name":"Annabelle","level":"view"}`, 200)

	lines := new(recent.Log)
	s.WithLog(lines)
	fmt.Fprintf(lines, "[web] direct access from 192.168.1.9:80 rejected\n[store] skipping %s: broken\n[x] by Annabelle\n", filepath.Join(s.cfg.Snapshot().DataDir, "a.mp4"))
	text, err := tool(t, s, "log", "")
	if err != nil || strings.Contains(text, "192.168") || strings.Contains(text, "Annabelle") || strings.Contains(text, filepath.Base(s.cfg.Snapshot().DataDir)) || !strings.Contains(text, "a.mp4") {
		t.Errorf("log: %s %v", text, err)
	}
	if text, _ := tool(t, s, "log", `{"contains":"[STORE]","lines":5}`); strings.Contains(text, "[web]") || !strings.Contains(text, "[store]") {
		t.Errorf("found in the log: %s", text)
	}
	if _, err := tool(t, s, "log", `{"lines":0}`); err == nil {
		t.Error("no lines were accepted")
	}

	// Pages tell about errors only while somebody may read them.
	report := `{"text":"x is null","where":"at draw (http://nvr.home:8123/api/ingress/SECRET/js/live.js:7:1)","view":"live","browser":"Chrome/150","window":"390x844"}`
	i.want("ann", users, "POST", "/api/page-errors", report, 200)
	if text, _ := tool(t, s, "page_errors", ""); text != "[]" {
		t.Errorf("kept without need: %s", text)
	}
	_ = i.cfg.Update(func(d *config.Data) error {
		d.Debug = config.Debug{Address: "192.168.7.5", Key: "x", Until: time.Now().Add(time.Hour)}
		return nil
	})
	i.want("ann", users, "POST", "/api/page-errors", report, 200)
	i.want("ann", users, "POST", "/api/page-errors", report, 200)
	i.want("ann", users, "POST", "/api/page-errors", `{"text":"`+strings.Repeat("x", 501)+`"}`, 400)
	if text, _ := tool(t, s, "page_errors", ""); !strings.Contains(text, `"count":2`) || strings.Contains(text, "SECRET") || strings.Contains(text, "nvr.home") || strings.Count(text, `"text"`) != 1 {
		t.Errorf("errors: %s", text)
	}
	for n := range pageErrors + 5 {
		i.want("ann", users, "POST", "/api/page-errors", fmt.Sprintf(`{"text":"error %d"}`, n), 200)
	}
	if text, _ := tool(t, s, "page_errors", ""); strings.Count(text, `"text"`) != pageErrors {
		t.Errorf("%d are kept", strings.Count(text, `"text"`))
	}

	if text, err := tool(t, s, "storage", ""); err != nil || !strings.Contains(text, `"per_day"`) || !strings.Contains(text, `"max_bytes"`) {
		t.Errorf("storage: %s %v", text, err)
	}
	if text, err := tool(t, s, "exports", ""); err != nil || !strings.Contains(text, `"jobs":[]`) {
		t.Errorf("exports: %s %v", text, err)
	}
	if text, err := tool(t, s, "false_alarms", `{"camera_id":"yard"}`); err != nil || !strings.Contains(text, `"suggestions"`) {
		t.Errorf("tuning: %s %v", text, err)
	}
	if _, err := tool(t, s, "false_alarms", `{"camera_id":"unknown"}`); err == nil {
		t.Error("an unknown camera was accepted")
	}
}

func TestClipFrames(t *testing.T) {
	program := render.Program()
	if program == "" {
		t.Skip("no ffmpeg")
	}
	t.Parallel()
	i := newIngress(t)
	_ = i.cfg.Update(func(d *config.Data) error { d.Debug.Frames = true; return nil })
	path := filepath.Join(i.server.store.BaseDir(), "yard", "clip.mp4")
	_ = os.Remove(path)
	if out, err := exec.Command(program, "-loglevel", "error", "-f", "lavfi", "-i", "color=c=red:s=1280x720:r=10:d=3", "-c:v", "libx264", "-pix_fmt", "yuv420p", path).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	out, err := mcpInside(i.server, json.RawMessage(`{"id":"clip_yard","seconds":[1.5,99],"recognize":true}`))
	if err != nil || len(out) != 3 || out[1].MimeType != "image/jpeg" || len(out[1].Data) < 500 {
		t.Fatalf("%d answers, %v", len(out), err)
	}
	if !strings.Contains(out[0].Text, `"sees":[]`) || !strings.Contains(out[2].Text, "no picture at that moment") {
		t.Errorf("%s, %s", out[0].Text, out[2].Text)
	}
	for _, wrong := range []string{`{"id":"clip_yard","seconds":[]}`, `{"id":"clip_yard","seconds":[1,2,3,4,5,6,7]}`, `{"id":"../config","seconds":[1]}`} {
		if _, err := mcpInside(i.server, json.RawMessage(wrong)); err == nil {
			t.Errorf("%s was accepted", wrong)
		}
	}
}
