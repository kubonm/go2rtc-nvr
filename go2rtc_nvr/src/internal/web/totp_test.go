package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go2rtc-nvr/internal/config"
)

// The examples of RFC 6238, of which only the last 6 digits are used.
func TestCodeAt(t *testing.T) {
	for at, want := range map[int64]string{59: "287082", 1111111109: "081804", 1111111111: "050471", 1234567890: "005924", 2000000000: "279037", 20000000000: "353130"} {
		if got := codeAt([]byte("12345678901234567890"), at/codeEvery); got != want {
			t.Errorf("at %d: %s, want %s", at, got, want)
		}
	}
	secret, now := base32Text.EncodeToString([]byte("12345678901234567890")), time.Unix(1111111111, 0)
	for code, want := range map[string]bool{"050471": true, "081804": true, "050472": false, "": false, "50471": false} {
		if got := codeStep(secret, code, now) > 0; got != want {
			t.Errorf("%q = %v", code, got)
		}
	}
	if codeStep("GEZDGNBV", "050471", now) > 0 {
		t.Error("a short secret was accepted")
	}
}

func TestSignInWithCode(t *testing.T) {
	t.Parallel()
	cfg, visit := newLoginServer(t)
	a, b := visit(), visit()
	a.do("POST", "/api/login/setup", `{"new":"the password"}`, 200)
	b.do("POST", "/api/login", `{"password":"the password"}`, 200)

	var offer struct{ Secret, Link, Path string }
	b.do("POST", "/api/login/code", `{"password":"wrong"}`, 403)
	visit().do("POST", "/api/login/code", `{"password":"the password"}`, 401)
	if err := json.Unmarshal([]byte(a.do("POST", "/api/login/code", `{"password":"the password"}`, 200)), &offer); err != nil || offer.Path == "" || !strings.Contains(offer.Link, "secret="+offer.Secret) {
		t.Fatalf("offer = %+v, %v", offer, err)
	}
	key, _ := base32Text.DecodeString(offer.Secret)
	code := func(ahead int64) string { return codeAt(key, time.Now().Unix()/codeEvery+ahead) }
	order := func(code string) string {
		return fmt.Sprintf(`{"password":"the password","secret":%q,"code":%q}`, offer.Secret, code)
	}
	a.do("PUT", "/api/login/code", order("000"), 422)
	if cfg.Snapshot().Login.Code != "" {
		t.Fatal("turned on without a right code")
	}
	a.do("PUT", "/api/login/code", order(code(0)), 200)
	a.do("GET", "/api/config", "", 200)
	b.do("GET", "/api/config", "", 401) // signed in without the code
	if s := a.do("GET", "/api/config", "", 200) + a.do("GET", "/api/users", "", 200) + a.do("GET", "/api/backup", "", 200) + a.do("GET", "/api/login/access", "", 200); strings.Contains(s, offer.Secret) || !strings.Contains(s, `"codes":[""]`) {
		t.Errorf("the secret can be seen, or it is not told that there is one: %s", s)
	}

	sign := func(code string) string { return fmt.Sprintf(`{"password":"the password","code":%q}`, code) }
	b.do("POST", "/api/login", `{"password":"the password"}`, 428)
	b.do("GET", "/api/config", "", 401)
	b.do("POST", "/api/login", sign("123"), 422)
	now := code(1) // of a phone that is ahead
	b.do("POST", "/api/login", sign(now[:3]+" "+now[3:]), 200)
	b.do("GET", "/api/config", "", 200)
	visit().do("POST", "/api/login", sign(now), 422) // each works once

	a.do("PUT", "/api/login/password", `{"password":"the password","new":"another password"}`, 200)
	if cfg.Snapshot().Login.Code == "" {
		t.Error("a new password has turned the codes off")
	}
	a.do("POST", "/api/login/code/off", `{"password":"the password"}`, 403)
	a.do("POST", "/api/login/code/off", `{"password":"another password"}`, 200)
	b.do("POST", "/api/login", `{"password":"another password"}`, 200)

	// The way back in for the owner.
	_ = cfg.Update(func(d *config.Data) error { d.Login.Code = offer.Secret; return nil })
	if err := EnsurePassword(cfg, "another password"); err != nil || cfg.Snapshot().Login.Code == "" {
		t.Errorf("the same password must not turn the codes off: %v", err)
	}
	if err := EnsurePassword(cfg, "from the environment"); err != nil || cfg.Snapshot().Login.Code != "" {
		t.Errorf("still needs a code: %v", err)
	}

	// Other users have their own, and an administrator lets them in again with a new password.
	b.do("POST", "/api/login", `{"password":"from the environment"}`, 200)
	b.do("PUT", "/api/users/ann", `{"name":"Ann","level":"view","password":"password of ann","code":"MINE"}`, 200)
	if u, _ := cfg.User("ann"); u.Code != "" {
		t.Error("somebody else can set the secret")
	}
	_ = cfg.Update(func(d *config.Data) error { d.Users[0].Code = offer.Secret; return nil })
	ann := visit()
	ann.do("POST", "/api/login", `{"name":"Ann","password":"password of ann"}`, 428)
	b.do("PUT", "/api/users/ann", `{"name":"Ann","level":"live"}`, 200)
	ann.do("POST", "/api/login", `{"name":"Ann","password":"password of ann"}`, 428)
	b.do("PUT", "/api/users/ann", `{"name":"Ann","level":"live","password":"new one for ann"}`, 200)
	ann.do("POST", "/api/login", `{"name":"Ann","password":"new one for ann"}`, 200)
}

// Whoever knows the password has only a few guesses, from all addresses together.
func TestGuessingCodes(t *testing.T) {
	cfg := config.New()
	secret := base32Text.EncodeToString([]byte("12345678901234567890"))
	_ = cfg.Update(func(d *config.Data) error { d.Login.Code = secret; return nil })
	l := &login{cfg: cfg}
	for i := range freeCodes {
		if err := l.checkCode(ownerID, "x"); err != errWrongCode {
			t.Fatalf("attempt %d: %v", i, err)
		}
	}
	key, _ := base32Text.DecodeString(secret)
	if err := l.checkCode(ownerID, codeAt(key, time.Now().Unix()/codeEvery)); err == nil || err == errWrongCode {
		t.Errorf("no pause after %d wrong codes: %v", freeCodes, err)
	}
}

// Over https from the internet a stranger could be faster with the first password.
func TestFirstPasswordAtHome(t *testing.T) {
	t.Parallel()
	cfg := config.New()
	l := &login{cfg: cfg}
	srv := httptest.NewTLSServer(l.protect(http.NotFoundHandler()))
	defer srv.Close()
	visitor{t, srv.URL, srv.Client()}.do("POST", "/api/login/setup", `{"new":"first password"}`, 403)
	if cfg.Snapshot().Login.Hash != "" {
		t.Error("the password was set")
	}
}
