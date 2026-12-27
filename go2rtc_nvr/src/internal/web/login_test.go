package web

import (
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/go2rtc"
	"go2rtc-nvr/internal/nvr"
)

type visitor struct {
	t   *testing.T
	url string
	c   *http.Client
}

func (v visitor) do(method, path, body string, want int) string {
	v.t.Helper()
	req, _ := http.NewRequest(method, v.url+path, strings.NewReader(body))
	resp, err := v.c.Do(req)
	if err != nil {
		v.t.Fatal(err)
	}
	defer resp.Body.Close()
	var b strings.Builder
	buf := make([]byte, 1<<16)
	for {
		n, err := resp.Body.Read(buf)
		b.Write(buf[:n])
		if err != nil {
			break
		}
	}
	if resp.StatusCode != want {
		v.t.Fatalf("%s %s = %d %.200s, want %d", method, path, resp.StatusCode, b.String(), want)
	}
	return b.String()
}

func newLoginServer(t *testing.T) (*config.Config, func() visitor) {
	cfg := config.New()
	store, err := nvr.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	client := go2rtc.NewClient()
	srv := httptest.NewServer(NewServer(cfg, store, nvr.NewManager(cfg, store, client), client, "test").WithLogin().Handler())
	t.Cleanup(srv.Close)
	return cfg, func() visitor {
		jar, _ := cookiejar.New(nil)
		return visitor{t, srv.URL, &http.Client{Jar: jar}}
	}
}

func TestLogin(t *testing.T) {
	t.Parallel()
	cfg, visit := newLoginServer(t)
	a, b := visit(), visit()

	// Before the first password there is nothing to see but the setup.
	a.do("GET", "/api/config", "", 401)
	a.do("GET", "/api/events", "", 401)
	a.do("GET", "/api/recordings/x/video.mp4", "", 401)
	a.do("GET", "/api/ping", "", 200)
	a.do("GET", "/style.css", "", 200)
	a.do("GET", "/manifest.webmanifest", "", 200) // the browser may ask without the cookie
	if page := a.do("GET", "/", "", 200); !strings.Contains(page, "login.js") {
		t.Errorf("start page = %.200s", page)
	}
	if s := a.do("GET", "/api/login", "", 200); !strings.Contains(s, `"setup":true`) {
		t.Errorf("state = %s", s)
	}
	a.do("POST", "/api/login", `{"password":""}`, 403)
	a.do("POST", "/api/login/setup", `{"new":"short"}`, 400)
	a.do("POST", "/api/login/setup", `{"new":"first password"}`, 200)
	b.do("POST", "/api/login/setup", `{"new":"second password"}`, 409)

	a.do("GET", "/api/config", "", 200)
	if s := a.do("GET", "/api/config", "", 200); strings.Contains(s, "pbkdf2") || strings.Contains(s, cfg.Snapshot().Login.Key) {
		t.Error("the API gives away the password hash or the key")
	}
	if page := a.do("GET", "/", "", 200); strings.Contains(page, "login.js") {
		t.Error("a signed-in visitor should see the NVR")
	}
	b.do("GET", "/api/config", "", 401)
	b.do("POST", "/api/login", `{"password":"wrong password"}`, 403)
	b.do("POST", "/api/login", `{"password":"first password"}`, 200)
	b.do("GET", "/api/config", "", 200)

	// A new password signs out everybody else.
	a.do("PUT", "/api/login/password", `{"password":"nope","new":"another password"}`, 403)
	a.do("PUT", "/api/login/password", `{"password":"first password","new":"another password"}`, 200)
	a.do("GET", "/api/config", "", 200)
	b.do("GET", "/api/config", "", 401)
	b.do("PUT", "/api/login/password", `{"password":"another password","new":"stolen password"}`, 401)

	a.do("POST", "/api/logout", "", 200)
	a.do("GET", "/api/config", "", 401)

	if err := EnsurePassword(cfg, "from the environment"); err != nil {
		t.Fatal(err)
	}
	hash := cfg.Snapshot().Login.Hash
	if err := EnsurePassword(cfg, "from the environment"); err != nil || cfg.Snapshot().Login.Hash != hash {
		t.Errorf("an unchanged password must keep the sessions, err=%v", err)
	}
	b.do("POST", "/api/login", `{"password":"from the environment"}`, 200)
}

func TestGuessingIsSlowedDown(t *testing.T) {
	t.Parallel()
	cfg, visit := newLoginServer(t)
	if err := setPassword(cfg, "the password", true); err != nil {
		t.Fatal(err)
	}
	v := visit()
	for range freeAttempts {
		v.do("POST", "/api/login", `{"password":"guess guess"}`, 403)
	}
	v.do("POST", "/api/login", `{"password":"the password"}`, 429)
}

func TestForgedSession(t *testing.T) {
	t.Parallel()
	cfg, visit := newLoginServer(t)
	if err := setPassword(cfg, "the password", true); err != nil {
		t.Fatal(err)
	}
	v := visit()
	for _, value := range []string{"", "AAAA", strings.Repeat("A", 54), strings.Repeat("f", 54)} {
		req, _ := http.NewRequest("GET", v.url+"/api/config", nil)
		req.AddCookie(&http.Cookie{Name: sessionCookie, Value: value})
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != 401 {
			t.Errorf("cookie %q = %d", value, resp.StatusCode)
		}
	}
}
