package web

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/qr"
)

// The code from a phone (RFC 6238) that a sign-in can need besides the password. It is
// what all authenticator apps know: SHA-1, 6 digits, a new one every 30 seconds.
const (
	codeEvery  = 30
	codeSecret = 20 // bytes
	// Somebody who knows the password must not get far with guessing the code.
	freeCodes     = 5
	maxCodesPause = 15 * time.Minute
)

var (
	errCodeNeeded = statusError{http.StatusPreconditionRequired, errors.New("the code from the phone is needed, too")}
	errWrongCode  = statusError{http.StatusUnprocessableEntity, errors.New("wrong code")}

	base32Text = base32.StdEncoding.WithPadding(base32.NoPadding)
)

func codeAt(secret []byte, step int64) string {
	mac := hmac.New(sha1.New, secret)
	_ = binary.Write(mac, binary.BigEndian, step)
	sum := mac.Sum(nil)
	at := sum[len(sum)-1] & 15
	return fmt.Sprintf("%06d", binary.BigEndian.Uint32(sum[at:])&0x7FFFFFFF%1_000_000)
}

// codeStep returns the time step in which the code is valid, or 0. The clock of
// the phone may be one step off.
func codeStep(secret, code string, now time.Time) int64 {
	key, err := base32Text.DecodeString(secret)
	if err != nil || len(key) != codeSecret || len(code) != 6 {
		return 0
	}
	step := now.Unix() / codeEvery
	for _, s := range [...]int64{step, step - 1, step + 1} {
		if hmac.Equal([]byte(codeAt(key, s)), []byte(code)) {
			return s
		}
	}
	return 0
}

// checkCode asks for the code of an account that has turned it on. Its password is right already.
func (l *login) checkCode(id, code string) error {
	secret := l.code(id)
	if secret == "" {
		return nil
	}
	if code == "" {
		return errCodeNeeded
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	who, now := "code of "+id, time.Now()
	if err := l.waits(who, now); err != nil {
		return err
	}
	step := codeStep(secret, code, now)
	if step <= l.used[id] { // also one that somebody has seen being typed
		l.failed(who, now, freeCodes, maxCodesPause)
		return errWrongCode
	}
	if l.used == nil {
		l.used = make(map[string]int64)
	}
	l.used[id] = step
	delete(l.failures, who)
	return nil
}

// setCode stores the secret of an account, "" turns the code off.
func (l *login) setCode(id, secret string) error {
	return l.cfg.Update(func(d *config.Data) error {
		if id == ownerID {
			d.Login.Code = secret
			return nil
		}
		for i := range d.Users {
			if d.Users[i].ID == id {
				d.Users[i].Code = secret
				return nil
			}
		}
		return config.ErrNotFound
	})
}

type codeRequest struct {
	Password string `json:"password"`
	Secret   string `json:"secret"`
	Code     string `json:"code"`
}

// own runs fn for a signed-in user who has typed the password again.
func (l *login) own(fn func(w http.ResponseWriter, r *http.Request, id string, in codeRequest) error) apiFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		id, _, signedIn := l.session(r)
		if !signedIn {
			return errNotSignedIn
		}
		var in codeRequest
		if err := readJSON(r, &in); err != nil {
			return err
		}
		if err := l.check(r, id, in.Password); err != nil {
			return err
		}
		return fn(w, r, id, in)
	}
}

// offerCode returns a new secret, which counts only after enableCode.
func (l *login) offerCode(w http.ResponseWriter, _ *http.Request, id string, _ codeRequest) error {
	key := make([]byte, codeSecret)
	_, _ = rand.Read(key)
	secret, name := base32Text.EncodeToString(key), ownerName
	if id != ownerID {
		name = id
	}
	link := "otpauth://totp/NVR:" + url.PathEscape(name) + "?secret=" + secret + "&issuer=NVR"
	out := map[string]any{"secret": secret, "link": link}
	if picture, err := qr.New(link); err == nil { // a very long name does not fit
		out["size"], out["path"] = picture.Size, picture.Path()
	}
	return ok(w, out)
}

// enableCode turns it on after the phone has shown a right one, so that nobody locks himself out.
func (l *login) enableCode(w http.ResponseWriter, r *http.Request, id string, in codeRequest) error {
	if codeStep(in.Secret, in.Code, time.Now()) == 0 {
		return errWrongCode
	}
	if err := l.setCode(id, in.Secret); err != nil {
		return err
	}
	l.start(w, r, id) // the other devices have to sign in again
	return ok(w, map[string]bool{"code": true})
}

func (l *login) disableCode(w http.ResponseWriter, r *http.Request, id string, _ codeRequest) error {
	if err := l.setCode(id, ""); err != nil {
		return err
	}
	l.start(w, r, id)
	return ok(w, map[string]bool{"code": false})
}
