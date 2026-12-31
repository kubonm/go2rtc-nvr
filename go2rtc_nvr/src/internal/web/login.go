package web

import (
	"cmp"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"go2rtc-nvr/internal/certs"
	"go2rtc-nvr/internal/config"
)

// The login protects an NVR that runs outside of Home Assistant. The owner has
// all rights; other accounts are among the users of the configuration. A session
// is a signed account and expiry time in a cookie, so nothing has to be stored.
// The signature covers the password hash: a new password ends all sessions of
// the account, and so does removing it.
const (
	sessionCookie = "nvr_session"
	sessionLife   = 90 * 24 * time.Hour
	hashRounds    = 600_000
	minPassword   = 8
	maxPassword   = 200

	freeAttempts = 5
	maxPause     = time.Minute

	ownerID   = ""
	ownerName = "admin"
	maxName   = 64
)

var (
	errNotSignedIn   = statusError{http.StatusUnauthorized, errors.New("sign in first")}
	errWrongPassword = statusError{http.StatusForbidden, errors.New("wrong name or password")}
	errSetupAtHome   = statusError{http.StatusForbidden, errors.New("choose the first password in the home network, at the address without https")}
	errPasswordSet   = statusError{http.StatusConflict, errors.New("a password is already set")}
)

type login struct {
	cfg  *config.Config
	slot sync.Mutex // one hash at a time, so that guessing cannot take all the CPU

	mu       sync.Mutex
	failures map[string]failure // by address, and by account for its codes
	used     map[string]int64   // time steps of the last codes: each works once

	https func() *certs.State
}

type failure struct {
	count int
	until time.Time
}

func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	key, err := pbkdf2.Key(sha256.New, password, salt, hashRounds, sha256.Size)
	if err != nil {
		return "", err
	}
	enc := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s", hashRounds, enc(salt), enc(key)), nil
}

func checkPassword(hash, password string) bool {
	parts := strings.Split(hash, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2-sha256" || len(password) > maxPassword {
		return false
	}
	rounds, err := strconv.Atoi(parts[1])
	salt, err2 := base64.RawStdEncoding.DecodeString(parts[2])
	want, err3 := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil || err2 != nil || err3 != nil || rounds < 1 || len(want) == 0 {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, password, salt, rounds, len(want))
	return err == nil && hmac.Equal(got, want)
}

func newHash(password string) (string, error) {
	if len(password) < minPassword || len(password) > maxPassword {
		return "", fmt.Errorf("the password must have %d to %d characters: %w", minPassword, maxPassword, config.ErrInvalid)
	}
	return hashPassword(password)
}

// accountID is what a user types to sign in, regardless of upper and lower case.
func accountID(name string) string {
	id := strings.ToLower(strings.TrimSpace(name))
	if id == ownerName {
		return ownerID
	}
	return id
}

func validAccount(name string) bool {
	return accountID(name) != ownerID && len(name) <= maxName && !strings.ContainsFunc(name, unicode.IsControl)
}

// hash returns the password hash of an account, "" for an unknown one.
func (l *login) hash(id string) string {
	if id == ownerID {
		return l.cfg.Snapshot().Login.Hash
	}
	user, _ := l.cfg.User(id)
	return user.Hash
}

// code returns the secret of the codes of an account, "" when it needs none.
func (l *login) code(id string) string {
	if id == ownerID {
		return l.cfg.Snapshot().Login.Code
	}
	user, _ := l.cfg.User(id)
	return user.Code
}

// proof is what a session of an account depends on: a change ends it.
func (l *login) proof(id string) string {
	hash, code := l.hash(id), l.code(id)
	if hash == "" || code == "" {
		return hash
	}
	return hash + "\x00" + code
}

// setPassword stores a new password of the owner. With onlyFirst it fails when
// there is one.
func setPassword(cfg *config.Config, password string, onlyFirst bool) error {
	hash, err := newHash(password)
	if err != nil {
		return err
	}
	return cfg.Update(func(d *config.Data) error {
		if onlyFirst && d.Login.Hash != "" {
			return errPasswordSet
		}
		d.Login.Hash = hash
		if d.Login.Key == "" {
			key := make([]byte, 32)
			_, _ = rand.Read(key)
			d.Login.Key = base64.RawStdEncoding.EncodeToString(key)
		}
		return nil
	})
}

// EnsurePassword makes password the valid one of the owner. It serves the NVR_PASSWORD
// variable, which is also the way back in after forgetting the password.
func EnsurePassword(cfg *config.Config, password string) error {
	if checkPassword(cfg.Snapshot().Login.Hash, password) {
		return nil
	}
	if err := setPassword(cfg, password, false); err != nil {
		return err
	}
	return cfg.Update(func(d *config.Data) error { d.Login.Code = ""; return nil }) // the phone may be lost, too
}

// sign returns the content of a session cookie.
func sign(key, hash, id string, expires int64) []byte {
	raw := binary.BigEndian.AppendUint64(nil, uint64(expires))
	raw = append(raw, id...)
	mac := hmac.New(sha256.New, []byte(key))
	fmt.Fprintf(mac, "nvr session\x00%s\x00", hash)
	mac.Write(raw)
	return mac.Sum(raw)
}

// session returns the account that a request belongs to.
func (l *login) session(r *http.Request) (id string, expires time.Time, signedIn bool) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return "", time.Time{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(cookie.Value)
	if err != nil || len(raw) < 8+sha256.Size {
		return "", time.Time{}, false
	}
	id = string(raw[8 : len(raw)-sha256.Size])
	until := int64(binary.BigEndian.Uint64(raw))
	key, hash := l.cfg.Snapshot().Login.Key, l.proof(id)
	if key == "" || hash == "" || !hmac.Equal(raw, sign(key, hash, id, until)) || time.Now().Unix() >= until {
		return "", time.Time{}, false
	}
	return id, time.Unix(until, 0), true
}

func (l *login) start(w http.ResponseWriter, r *http.Request, id string) {
	value := sign(l.cfg.Snapshot().Login.Key, l.proof(id), id, time.Now().Add(sessionLife).Unix())
	l.setCookie(w, r, base64.RawURLEncoding.EncodeToString(value), int(sessionLife.Seconds()))
}

func (l *login) setCookie(w http.ResponseWriter, r *http.Request, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: value, Path: "/", MaxAge: maxAge, HttpOnly: true,
		SameSite: http.SameSiteLaxMode, // Strict would ask again after following a link to a recording
		Secure:   r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https"),
	})
}

// noHash takes as long to check as a real one, so that the time does not tell
// which accounts exist.
var noHash = fmt.Sprintf("pbkdf2-sha256$%d$%s$%s", hashRounds, strings.Repeat("A", 22), strings.Repeat("A", 43))

// waits tells how long somebody has to wait after too many failures. l.mu is locked.
func (l *login) waits(who string, now time.Time) error {
	if wait := l.failures[who].until.Sub(now); wait > 0 {
		return statusError{http.StatusTooManyRequests, fmt.Errorf("too many attempts, try again in %d s", int(wait.Seconds())+1)}
	}
	return nil
}

// failed counts a failure. l.mu is locked.
func (l *login) failed(who string, now time.Time, free int, longest time.Duration) {
	f := l.failures[who]
	if now.Sub(f.until) > time.Hour && !f.until.IsZero() {
		f.count = 0
	}
	f.count++
	f.until = now
	if over := f.count - free; over >= 0 {
		f.until = now.Add(min(time.Second<<min(over, 10), longest))
	}
	if l.failures == nil || len(l.failures) > 1000 {
		l.failures = make(map[string]failure)
	}
	l.failures[who] = f
}

// check verifies a password and slows down guessing.
func (l *login) check(r *http.Request, id, password string) error {
	who, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		who = r.RemoteAddr
	}
	l.slot.Lock()
	defer l.slot.Unlock()

	l.mu.Lock()
	err = l.waits(who, time.Now())
	l.mu.Unlock()
	if err != nil {
		return err
	}
	hash := l.hash(id)
	good := checkPassword(cmp.Or(hash, noHash), password) && hash != ""
	l.mu.Lock()
	defer l.mu.Unlock()
	if good {
		delete(l.failures, who)
		return nil
	}
	// The pause starts now: on a slow computer the check alone takes seconds.
	l.failed(who, time.Now(), freeAttempts, maxPause)
	return errWrongPassword
}

func (l *login) changePassword(id, password string) error {
	if id == ownerID {
		return setPassword(l.cfg, password, false)
	}
	hash, err := newHash(password)
	if err != nil {
		return err
	}
	return l.cfg.Update(func(d *config.Data) error {
		for i := range d.Users {
			if d.Users[i].ID == id {
				d.Users[i].Hash = hash
				return nil
			}
		}
		return config.ErrNotFound
	})
}

type passwords struct {
	Name     string `json:"name"` // empty for the owner
	Password string `json:"password"`
	New      string `json:"new"`
	Code     string `json:"code"` // from the phone
}

// protect lets only signed-in visitors use the NVR. Scripts and styles are
// public: they are the same in every installation.
func (l *login) protect(next http.Handler) http.Handler {
	mux := http.NewServeMux()
	api := func(pattern string, fn apiFunc) { mux.Handle(pattern, fn) }

	api("GET /api/login", func(w http.ResponseWriter, r *http.Request) error {
		_, _, signedIn := l.session(r)
		snap := l.cfg.Snapshot()
		return ok(w, map[string]bool{"setup": snap.Login.Hash == "", "signed_in": signedIn, "accounts": len(snap.Users) > 0})
	})
	api("POST /api/login", func(w http.ResponseWriter, r *http.Request) error {
		var in passwords
		if err := readJSON(r, &in); err != nil {
			return err
		}
		id := accountID(in.Name)
		if err := l.check(r, id, in.Password); err != nil {
			return err
		}
		if err := l.checkCode(id, strings.ReplaceAll(in.Code, " ", "")); err != nil {
			return err
		}
		l.start(w, r, id)
		return ok(w, map[string]bool{"signed_in": true})
	})
	api("GET /api/login/access", func(w http.ResponseWriter, r *http.Request) error {
		id, _, signedIn := l.session(r)
		if !signedIn {
			return errNotSignedIn
		}
		out := map[string]any{"code": l.code(id) != ""}
		if id == ownerID && l.https != nil {
			out["https"] = l.https()
		}
		return ok(w, out)
	})
	api("POST /api/login/code", l.own(l.offerCode))
	api("PUT /api/login/code", l.own(l.enableCode))
	api("POST /api/login/code/off", l.own(l.disableCode))
	api("POST /api/login/setup", func(w http.ResponseWriter, r *http.Request) error {
		var in passwords
		if err := readJSON(r, &in); err != nil {
			return err
		}
		if l.cfg.Snapshot().Login.Hash != "" {
			return errPasswordSet
		}
		if r.TLS != nil { // open to the internet, where a stranger could be the first
			return errSetupAtHome
		}
		if err := setPassword(l.cfg, in.New, true); err != nil {
			return err
		}
		l.start(w, r, ownerID)
		return ok(w, map[string]bool{"signed_in": true})
	})
	api("PUT /api/login/password", func(w http.ResponseWriter, r *http.Request) error {
		id, _, signedIn := l.session(r)
		if !signedIn {
			return errNotSignedIn
		}
		var in passwords
		if err := readJSON(r, &in); err != nil {
			return err
		}
		if err := l.check(r, id, in.Password); err != nil {
			return err
		}
		if err := l.changePassword(id, in.New); err != nil {
			return err
		}
		l.start(w, r, id) // the other devices have to sign in again
		return ok(w, map[string]bool{"signed_in": true})
	})
	api("POST /api/logout", func(w http.ResponseWriter, r *http.Request) error {
		l.setCookie(w, r, "", -1)
		return ok(w, map[string]bool{"signed_in": false})
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		id, expires, signedIn := l.session(r)
		switch page := r.URL.Path; {
		case signedIn:
			if time.Until(expires) < sessionLife/2 && page == "/" {
				l.start(w, r, id)
			}
		case page == "/" || page == "/index.html":
			r = r.Clone(r.Context())
			r.URL.Path = "/login.html"
		case strings.HasPrefix(page, "/api/") && page != "/api/ping":
			_ = writeJSON(w, http.StatusUnauthorized, map[string]string{"error": errNotSignedIn.Error()})
			return
		}
		next.ServeHTTP(w, r)
	})
	return mux
}
