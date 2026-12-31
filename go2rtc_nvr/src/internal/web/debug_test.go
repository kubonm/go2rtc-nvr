package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go2rtc-nvr/internal/config"
)

func TestDebugReadsOnlyWhatIsAllowed(t *testing.T) {
	t.Parallel()
	i := newIngress(t)
	h := i.server.WithDebug(IngressOnly(i.handler))
	get := func(method, from, host, path, key string, header ...string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://"+host+path, nil)
		r.RemoteAddr = from + ":5555"
		if key != "" {
			r.AddCookie(&http.Cookie{Name: debugCookie, Value: key})
		}
		for n := 0; n+1 < len(header); n += 2 {
			r.Header.Set(header[n], header[n+1])
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if strings.Contains(w.Body.String(), "127.0.0.1:1") {
			t.Errorf("%s tells the address of go2rtc", path)
		}
		return w
	}
	const me, nvr, clips = "192.168.7.5", "192.168.7.2:8090", "/debug/clips"
	expect := func(what string, got *httptest.ResponseRecorder, want int) {
		t.Helper()
		if got.Code != want {
			t.Errorf("%s: %d instead of %d", what, got.Code, want)
		}
	}
	put := func(body string, want int) {
		t.Helper()
		i.want("boss", users+",system-admin", "PUT", "/api/debug", body, want)
	}
	ask := func(from, key string) (code, newKey string) {
		t.Helper()
		w := get("GET", from, nvr, clips, key)
		expect("asking", w, 403)
		var out struct{ Code string }
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		for _, c := range w.Result().Cookies() {
			newKey = c.Value
			if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Path != debugPath {
				t.Error("the cookie is not protected")
			}
		}
		if len(out.Code) != 6 || newKey == "" {
			t.Fatalf("no code or key: %s", w.Body)
		}
		return out.Code, newKey
	}

	if body := i.want("boss", users+",system-admin", "GET", "/api/debug", "", 200); !strings.Contains(body, `"open":false`) || !strings.Contains(body, `"address":""`) || !strings.Contains(body, `"asked":[]`) {
		t.Errorf("it is not off: %s", body)
	}
	expect("by default there is nothing", get("GET", me, nvr, clips, ""), 404)
	i.want("eve", users, "PUT", "/api/debug", `{"open":true}`, 403)

	put(`{"open":true}`, 200)
	expect("from the internet", get("GET", "8.8.8.8", nvr, clips, ""), 404)
	expect("a page with a name", get("GET", me, "evil.example:8090", clips, ""), 404)
	expect("a proxy", get("GET", me, nvr, clips, "", "X-Forwarded-For", "1.2.3.4"), 404)
	code, key := ask(me, "")
	if again, same := ask(me, key); again != code || same != key {
		t.Error("the code changed under the eyes of the administrator")
	}
	other, otherKey := ask("192.168.7.6", "")
	put(`{"code":"x"}`, 404)
	put(`{"code":"`+code+`"}`, 200)

	expect("clips", get("GET", me, nvr, clips, key), 200)
	expect("state", get("GET", me, nvr, "/debug/state", key), 200)
	expect("without the key", get("GET", me, nvr, clips, ""), 404)
	expect("with a wrong key", get("GET", me, nvr, clips, otherKey), 404)
	expect("another computer with the key", get("GET", "192.168.7.6", nvr, clips, key), 404)
	expect("a proxy with the key", get("GET", me, nvr, clips, key, "X-Forwarded-For", "1.2.3.4"), 404)
	expect("a change", get("DELETE", me, nvr, clips+"/clip_yard", key), 404)
	expect("the settings", get("GET", me, nvr, "/api/config", key), 403)
	expect("a video", get("GET", me, nvr, clips+"/clip_yard/video.mp4", key), 404)
	if code := get("GET", me, nvr, "/debug/../api/config", key).Code; code/100 != 3 { // 301 or 307, depending on the version of Go
		t.Errorf("a way around: %d instead of a redirect to the settings, which are refused above", code)
	}
	if strings.Contains(i.want("boss", users+",system-admin", "GET", "/api/debug", "", 200), i.cfg.Snapshot().Debug.Key) {
		t.Error("the page gets the key")
	}
	put(`{"code":"`+other+`"}`, 404) // the time for asking is over

	_ = i.cfg.Update(func(d *config.Data) error { d.Debug.Until = time.Now().Add(-time.Second); return nil })
	expect("a week later", get("GET", me, nvr, clips, key), 404)
}

func TestDebugLasts(t *testing.T) {
	t.Parallel()
	i := newIngress(t)
	i.want("boss", users+",system-admin", "PUT", "/api/debug", `{"more":true}`, 400) // nobody is allowed
	i.server.pairing.open(true)
	code, key := i.server.pairing.ask("192.168.7.5", "")
	i.want("boss", users+",system-admin", "PUT", "/api/debug", `{"code":"`+code+`","may":{"frames":true,"correct":false}}`, 200)
	soon := time.Now().Add(time.Hour)
	_ = i.cfg.Update(func(d *config.Data) error { d.Debug.Until = soon; return nil })
	i.want("eve", users, "PUT", "/api/debug", `{"more":true}`, 403)
	i.want("boss", users+",system-admin", "PUT", "/api/debug", `{"more":true}`, 200)
	if d := i.cfg.Snapshot().Debug; time.Until(d.Until) < 6*24*time.Hour || time.Until(d.Until) > 8*24*time.Hour || !d.Frames || d.Correct || d.Address != "192.168.7.5" {
		t.Errorf("%+v", d)
	}
	// The cookie of the computer would otherwise end before.
	r := httptest.NewRequest("GET", "http://192.168.7.2/debug/state", nil)
	r.RemoteAddr = "192.168.7.5:1"
	r.AddCookie(&http.Cookie{Name: debugCookie, Value: key})
	w := httptest.NewRecorder()
	i.server.WithDebug(http.NotFoundHandler()).ServeHTTP(w, r)
	if c := w.Result().Cookies(); w.Code != 200 || len(c) != 1 || c[0].Value != key || c[0].MaxAge < 7*24*3600 {
		t.Errorf("%d %+v", w.Code, c)
	}
}

func TestDebugEnds(t *testing.T) {
	t.Parallel()
	i := newIngress(t)
	i.server.pairing.open(true)
	code, key := i.server.pairing.ask("192.168.7.5", "")
	i.want("boss", users+",system-admin", "PUT", "/api/debug", `{"code":"`+code+`"}`, 200)
	r := httptest.NewRequest("GET", "http://192.168.7.2/debug/state", nil)
	r.RemoteAddr = "192.168.7.5:1"
	r.AddCookie(&http.Cookie{Name: debugCookie, Value: key})
	h := i.server.WithDebug(http.NotFoundHandler())
	for _, want := range []int{200, 404} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%d instead of %d", w.Code, want)
		}
		i.want("boss", users+",system-admin", "PUT", "/api/debug", `{}`, 200)
	}
}

func TestGateway(t *testing.T) {
	const table = "Iface\tDestination\tGateway\tFlags\neth0\t0000A8C0\t00000000\t0001\neth0\t00000000\t010011AC\t0003\n"
	if got := gateway(table).String(); got != "172.17.0.1" {
		t.Error(got)
	}
	if gateway("").IsValid() {
		t.Error("there is no table")
	}
}
