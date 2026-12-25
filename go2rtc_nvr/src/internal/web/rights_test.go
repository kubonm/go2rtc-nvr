package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/go2rtc"
	"go2rtc-nvr/internal/nvr"
)

// ingress calls the server the way the Supervisor does.
type ingress struct {
	t       *testing.T
	handler http.Handler
	cfg     *config.Config
}

func (i ingress) as(id, groups, method, path, body string) (int, string) {
	i.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.RemoteAddr = "172.30.32.2:41000"
	req.Header.Set("X-Ingress-Path", "/x")
	if id != "" {
		req.Header.Set(headerUserID, id)
		req.Header.Set(headerUserTitle, "Name of "+id)
	}
	if groups != "" {
		req.Header.Set(headerUserGroups, groups)
	}
	rec := httptest.NewRecorder()
	i.handler.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

func (i ingress) want(id, groups, method, path, body string, want int) string {
	i.t.Helper()
	code, out := i.as(id, groups, method, path, body)
	if code != want {
		i.t.Errorf("%s: %s %s = %d %.200s, want %d", id, method, path, code, out, want)
	}
	return out
}

const users = "system-users"

func newIngress(t *testing.T) ingress {
	dir := t.TempDir()
	cfg := config.New()
	err := cfg.Update(func(d *config.Data) error {
		d.DataDir = dir
		d.Servers[0].URL = "http://127.0.0.1:1"
		for _, id := range []string{"yard", "cellar", "hall"} {
			if _, err := d.AddCamera(config.Camera{ID: id, Name: id, Stream: id, ServerID: d.Servers[0].ID}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	store, err := nvr.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, cam := range []string{"yard", "cellar", "hall"} {
		rec := nvr.Recording{ID: "clip_" + cam, CameraID: cam, CameraName: cam, StartTime: time.Now().Add(-time.Hour), DurationSec: 5, Trigger: "motion", Stem: cam + "/clip"}
		if err := os.MkdirAll(filepath.Join(store.BaseDir(), cam), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(store.BaseDir(), cam, "clip.mp4"), []byte("video"), 0o600); err != nil {
			t.Fatal(err)
		}
		store.Add(rec)
	}
	client := go2rtc.NewClient()
	mgr := nvr.NewManager(cfg, store, client)
	mgr.SyncCameras()
	t.Cleanup(mgr.Stop)
	return ingress{t, NewServer(cfg, store, mgr, client, "test").WithHomeAssistant(false).Handler(), cfg}
}

func names(t *testing.T, body, list, key string) []string {
	t.Helper()
	var data map[string]json.RawMessage
	var items []map[string]any
	if json.Unmarshal([]byte(body), &data) != nil || json.Unmarshal(data[list], &items) != nil {
		t.Fatalf("no %s in %.300s", list, body)
	}
	out := []string{}
	for _, item := range items {
		out = append(out, item[key].(string))
	}
	slices.Sort(out)
	return out
}

func TestRightsPerCamera(t *testing.T) {
	t.Parallel()
	i := newIngress(t)
	i.want("boss", users+",system-admin", "PUT", "/api/users/ann",
		`{"name":"Ann","level":"view","cameras":{"cellar":"live","hall":"none"}}`, 200)

	all := i.want("ann", users, "GET", "/api/cameras", "", 200)
	if got := names(t, all, "cameras", "id"); !slices.Equal(got, []string{"cellar", "yard"}) {
		t.Errorf("cameras = %v", got)
	}
	if got := names(t, all, "recorded", "id"); !slices.Equal(got, []string{"yard"}) {
		t.Errorf("recorded = %v", got)
	}
	if strings.Contains(all, "127.0.0.1") || strings.Contains(all, "hall") {
		t.Errorf("the list gives away too much: %s", all)
	}
	if s := i.want("ann", users, "GET", "/api/health", "", 200); strings.Contains(s, "data_dir") || strings.Contains(s, "servers") {
		t.Errorf("health = %s", s)
	}
	for query, want := range map[string][]string{
		"":                           {"clip_yard"},
		"?camera=cellar":             {},
		"?camera=hall&camera=yard":   {"clip_yard"},
		"?camera=hall&limit=0":       {},
		"?camera=unknown":            {},
		"?from=2020-01-01T00:00:00Z": {"clip_yard"},
	} {
		if got := names(t, i.want("ann", users, "GET", "/api/recordings"+query, "", 200), "recordings", "id"); !slices.Equal(got, want) {
			t.Errorf("recordings%s = %v, want %v", query, got, want)
		}
	}

	i.want("ann", users, "GET", "/api/recordings/clip_yard/video.mp4", "", 200)
	i.want("ann", users, "GET", "/api/recordings/clip_cellar/video.mp4", "", 403)
	i.want("ann", users, "GET", "/api/recordings/clip_hall/video.mp4", "", 404)
	i.want("ann", users, "GET", "/api/recordings/clip_hall/thumb.jpg", "", 404)
	i.want("ann", users, "PUT", "/api/recordings/clip_yard", `{"locked":true}`, 403)
	i.want("ann", users, "DELETE", "/api/recordings/clip_yard", "", 403)
	i.want("ann", users, "GET", "/api/cameras/hall/ws", "", 404)
	i.want("ann", users, "GET", "/api/cameras/hall/snapshot.jpg", "", 404)
	if s := i.want("ann", users, "GET", "/api/cameras/cellar/snapshot.jpg", "", 502); strings.Contains(s, "127.0.0.1") {
		t.Errorf("error = %s", s)
	}
	i.want("ann", users, "POST", "/api/cameras/yard/record", `{"recording":true}`, 403)
	span := "&from=2020-01-01T00:00:00Z&to=2099-01-01T00:00:00Z"
	i.want("ann", users, "GET", "/api/export?camera=cellar"+span, "", 403)
	i.want("ann", users, "GET", "/api/export/video.mp4?camera=hall"+span, "", 404)

	// More rights for one camera only.
	i.want("boss", "system-admin", "PUT", "/api/users/ann", `{"name":"Ann","level":"none","cameras":{"yard":"control","cellar":"delete"}}`, 200)
	i.want("ann", users, "PUT", "/api/recordings/clip_yard", `{"false_alarm":true}`, 200)
	i.want("ann", users, "DELETE", "/api/recordings/clip_yard", "", 403)
	i.want("ann", users, "POST", "/api/recordings/bulk-delete", `{"ids":["clip_cellar","clip_yard"]}`, 403)
	i.want("ann", users, "POST", "/api/recordings/bulk-delete", `{"ids":["clip_cellar","clip_hall"]}`, 200)
	if got := names(t, i.want("boss", "system-admin", "GET", "/api/recordings", "", 200), "recordings", "id"); !slices.Equal(got, []string{"clip_hall", "clip_yard"}) {
		t.Errorf("left = %v", got)
	}
}

// Every route has to refuse users without rights, and settings have to refuse
// everybody but administrators. The routes are read from the source, so that a
// new one cannot be forgotten here.
func TestEveryRouteChecksRights(t *testing.T) {
	t.Parallel()
	i := newIngress(t)
	i.want("boss", "system-admin", "PUT", "/api/users/full", `{"name":"Full","level":"delete"}`, 200)
	src, err := os.ReadFile("server.go")
	if err != nil {
		t.Fatal(err)
	}
	routes := regexp.MustCompile(`(admin\(|user\(|camera\(|clip\(|mux\.\w+\().*?"(GET|POST|PUT|DELETE) (/api/[^"]+)"`).FindAllStringSubmatch(string(src), -1)
	if len(routes) < 30 {
		t.Fatalf("found only %d routes", len(routes))
	}
	for _, route := range routes {
		kind, method, path := route[1], route[2], strings.ReplaceAll(route[3], "{id}", "yard")
		if path == "/api/ping" || path == "/api/me" {
			continue
		}
		for _, id := range []string{"", "stranger"} {
			if code, out := i.as(id, users, method, path, "{}"); code != 403 && code != 404 {
				t.Errorf("%q: %s %s = %d %.100s", id, method, path, code, out)
			}
		}
		if kind == "admin(" {
			i.want("full", users, method, path, "{}", 403)
		}
	}
}

func TestWhoIsAdministrator(t *testing.T) {
	t.Parallel()
	i := newIngress(t)
	i.want("boss", "system-admin", "GET", "/api/config", "", 200)
	i.want("x", "not-system-admin,system-admins", "GET", "/api/config", "", 403)
	if s := i.want("x", "", "GET", "/api/me", "", 200); !strings.Contains(s, `"old_supervisor":true`) || !strings.Contains(s, `"sees":false`) {
		t.Errorf("me = %s", s)
	}
	i.want("boss", "system-admin", "PUT", "/api/users/deputy", `{"name":"Deputy","admin":true,"level":"none"}`, 200)
	i.want("deputy", users, "GET", "/api/config", "", 200)
	i.want("boss", "system-admin", "DELETE", "/api/users/deputy", "", 200)
	i.want("deputy", users, "GET", "/api/config", "", 403)
	i.want("boss", "system-admin", "PUT", "/api/users/y", `{"name":"Y","level":"everything"}`, 400)
	i.want("boss", "system-admin", "PUT", "/api/users/y", `{"name":"Y","level":"view","cameras":{"yard":""}}`, 400)

	// The headers count only when they come from the Supervisor. Others get in
	// here only from this machine or with ingress_only off, see IngressOnly.
	req := httptest.NewRequest("GET", "/api/me", nil)
	req.RemoteAddr = "127.0.0.1:5000"
	req.Header.Set(headerUserID, "stranger")
	rec := httptest.NewRecorder()
	i.handler.ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `"admin":true`) {
		t.Errorf("a program on this machine = %s", rec.Body)
	}
}

func TestAccounts(t *testing.T) {
	t.Parallel()
	cfg, visit := newLoginServer(t)
	owner, ann, stranger := visit(), visit(), visit()
	owner.do("POST", "/api/login/setup", `{"new":"owner password"}`, 200)
	owner.do("PUT", "/api/users/ann", `{"name":"Ann","level":"view"}`, 400) // no password
	owner.do("PUT", "/api/users/ann", `{"name":"Ann","level":"view","password":"short"}`, 400)
	owner.do("PUT", "/api/users/admin", `{"name":"Admin","level":"view","password":"long enough"}`, 400)
	owner.do("PUT", "/api/users/bob", `{"name":"Ann","level":"view","password":"long enough"}`, 400)
	if s := owner.do("PUT", "/api/users/ann", `{"name":"Ann","level":"view","password":"ann's password","hash":"x"}`, 200); strings.Contains(s, "pbkdf2") {
		t.Errorf("the hash leaked: %s", s)
	}

	stranger.do("POST", "/api/login", `{"name":"nobody","password":"ann's password"}`, 403)
	stranger.do("POST", "/api/login", `{"password":"ann's password"}`, 403)
	ann.do("POST", "/api/login", `{"name":" ANN ","password":"ann's password"}`, 200)
	if s := ann.do("GET", "/api/me", "", 200); !strings.Contains(s, `"name":"Ann"`) || !strings.Contains(s, `"admin":false`) {
		t.Errorf("me = %s", s)
	}
	ann.do("GET", "/api/recordings", "", 200)
	ann.do("GET", "/api/config", "", 403)
	ann.do("GET", "/api/users", "", 403)
	ann.do("PUT", "/api/users/ann", `{"name":"Ann","admin":true}`, 403)

	// Other rights apply at once and keep the password.
	owner.do("PUT", "/api/users/ann", `{"name":"Ann","level":"none"}`, 200)
	ann.do("GET", "/api/recordings", "", 403)
	owner.do("PUT", "/api/users/ann", `{"name":"Ann","level":"live"}`, 200)

	// A password belongs to one account only.
	second := visit()
	second.do("POST", "/api/login", `{"name":"ann","password":"ann's password"}`, 200)
	ann.do("PUT", "/api/login/password", `{"password":"ann's password","new":"another password"}`, 200)
	ann.do("GET", "/api/me", "", 200)
	second.do("GET", "/api/me", "", 401)
	owner.do("GET", "/api/config", "", 200)
	owner.do("PUT", "/api/login/password", `{"password":"owner password","new":"owner password 2"}`, 200)
	ann.do("GET", "/api/me", "", 200)

	owner.do("DELETE", "/api/users/ann", "", 200)
	ann.do("GET", "/api/me", "", 401)
	ann.do("POST", "/api/login", `{"name":"ann","password":"another password"}`, 403)
	if n := len(cfg.Snapshot().Users); n != 0 {
		t.Errorf("%d users left", n)
	}
}

func TestHistoryTellsWho(t *testing.T) {
	t.Parallel()
	i := newIngress(t)
	i.want("boss", "system-admin", "PUT", "/api/users/ann", `{"name":"Ann","level":"delete"}`, 200)
	i.want("ann", users, "DELETE", "/api/recordings/clip_yard", "", 200)
	i.want("boss", "system-admin", "POST", "/api/cameras/hall/enable", `{"enabled":true}`, 200)
	out := i.want("boss", "system-admin", "GET", "/api/history", "", 200)
	for _, want := range []string{`"user":"Name of ann","count":1`, `"text":"hall","user":"Name of boss","what":"camera_on"`, `"what":"user"`} {
		if !strings.Contains(out, want) {
			t.Errorf("no %s in %s", want, out)
		}
	}
}

func TestNotifyTokenStaysWithItsTopic(t *testing.T) {
	t.Parallel()
	i := newIngress(t)
	put := func(body string, want int) string {
		return i.want("boss", "system-admin", "PUT", "/api/notify", body, want)
	}
	if s := put(`{"enabled":true,"url":"https://ntfy.example/a","token":"tk_secret"}`, 200); strings.Contains(s, "tk_secret") || !strings.Contains(s, `"has_token":true`) {
		t.Errorf("settings = %s", s)
	}
	put(`{"enabled":true,"url":"https://ntfy.example/a","pause_minutes":9}`, 200)
	if n := i.cfg.Notify(); n.Token != "tk_secret" || n.Pause != 9 {
		t.Errorf("notify = %+v", n)
	}
	put(`{"enabled":true,"url":"https://elsewhere.example/a"}`, 200)
	if n := i.cfg.Notify(); n.Token != "" {
		t.Error("the token went to another server")
	}
	for _, bad := range []string{"", "ntfy.sh/a", "https://ntfy.sh", "https://ntfy.sh/", "ftp://ntfy.sh/a", "https://u:p@ntfy.sh/a"} {
		put(`{"enabled":true,"url":"`+bad+`"}`, 400)
	}
}
