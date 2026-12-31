package web

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/nvr"
)

// Somebody who looks for a mistake of the NVR needs its real data: what the clips
// show and what was recognized in them. An administrator can let one computer of
// the own network read that for some days, and take wrong marks away.
//
// Until then there is no such address. The administrator opens it for a few
// minutes, the computer asks and gets a cookie, and both sides show the same code.
// Only the computer with that cookie and address is let in afterwards.
const (
	debugPath   = "/debug/"
	debugCookie = "nvr_debug"
	debugDays   = 7
	debugOpen   = 10 * time.Minute // for asking
	askedMost   = 5
	debugHours  = 48 // of clips, unless more are wanted
	debugLimit  = 7 * 24
)

type asked struct {
	Address string    `json:"address"`
	Code    string    `json:"code"`
	At      time.Time `json:"at"`
	key     string    // its hash
}

// pairing remembers who asked while an administrator waits for it.
type pairing struct {
	mu    sync.Mutex
	until time.Time
	list  []asked // the latest first
}

func hashOf(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

func (p *pairing) open(on bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.until, p.list = time.Time{}, nil
	if on {
		p.until = time.Now().Add(debugOpen)
	}
}

func (p *pairing) isOpen() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return time.Now().Before(p.until)
}

// ask notes a computer and returns the code to compare and the key for its cookie.
// One that asks again with its key keeps both.
func (p *pairing) ask(address, key string) (code, newKey string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if key != "" {
		for _, a := range p.list {
			if a.Address == address && a.key == hashOf(key) {
				return a.Code, key
			}
		}
	}
	key = rand.Text()
	n, _ := rand.Int(rand.Reader, big.NewInt(1_000_000)) // never fails
	a := asked{Address: address, Code: fmt.Sprintf("%06d", n), At: time.Now(), key: hashOf(key)}
	p.list = slices.DeleteFunc(p.list, func(o asked) bool { return o.Address == address })
	p.list = slices.Insert(p.list, 0, a)
	p.list = p.list[:min(len(p.list), askedMost)]
	return a.Code, key
}

func (p *pairing) recent() []asked {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !time.Now().Before(p.until) {
		return []asked{} // for the page, which expects a list
	}
	return append([]asked{}, p.list...)
}

// gateway finds the address through which this machine reaches others, from the
// table of Linux. A container may see everybody outside under it.
func gateway(table string) netip.Addr {
	for line := range strings.Lines(table) {
		f := strings.Fields(line)
		if len(f) < 3 || f[1] != "00000000" {
			continue
		}
		if n, err := strconv.ParseUint(f[2], 16, 32); err == nil {
			return netip.AddrFrom4([4]byte{byte(n), byte(n >> 8), byte(n >> 16), byte(n >> 24)})
		}
	}
	return netip.Addr{}
}

// single tells whether an address belongs to one computer of the own network.
func single(ip netip.Addr) bool {
	table, _ := os.ReadFile("/proc/net/route")
	return ip.IsPrivate() && ip != supervisor && ip != gateway(string(table))
}

// reader returns the address of a computer that could be allowed to read. A proxy
// would stand for everybody behind it, and a page in a browser that pretends to
// be the NVR does so with a name.
func reader(r *http.Request) (netip.Addr, bool) {
	ip := peer(r)
	host := r.Host
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	_, err := netip.ParseAddr(host)
	forwarded := r.Header.Get("X-Forwarded-For") != "" || r.Header.Get("Forwarded") != ""
	return ip, err == nil && !forwarded && single(ip)
}

// WithDebug answers the requests of the computer that may read, and hands on all
// others. It stands before the login and the protection of the port.
func (s *Server) WithDebug(next http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /debug/state", apiFunc(s.debugState))
	mux.Handle("GET /debug/clips", apiFunc(s.debugClips))
	mux.Handle("GET /debug/clips/{id}/thumb.jpg", http.HandlerFunc(s.recordingThumb))
	mux.Handle("GET /debug/problems", apiFunc(func(w http.ResponseWriter, _ *http.Request) error {
		return ok(w, map[string]any{"problems": s.debugProblems()})
	}))
	mux.Handle("POST "+mcpPath, apiFunc(s.mcp))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, debugPath) {
			next.ServeHTTP(w, r)
			return
		}
		ip, could := reader(r)
		reads := r.Method == http.MethodGet || (r.Method == http.MethodPost && r.URL.Path == mcpPath && sameSite(r))
		if !could || !reads {
			http.NotFound(w, r)
			return
		}
		key, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ") // a program that keeps no cookies
		if c, err := r.Cookie(debugCookie); err == nil && key == "" {
			key = c.Value
		}
		if s.mayRead(ip, key) {
			if _, err := r.Cookie(debugCookie); err == nil {
				setDebugCookie(w, key) // the time may have become longer
			}
			mux.ServeHTTP(w, r)
			return
		}
		if !s.pairing.isOpen() {
			http.NotFound(w, r)
			return
		}
		code, key := s.pairing.ask(ip.String(), key)
		setDebugCookie(w, key)
		_ = writeJSON(w, http.StatusForbidden, map[string]string{"error": "an administrator has to allow this in Settings, where the same code has to be", "code": code, "key": key})
	})
}

func setDebugCookie(w http.ResponseWriter, key string) {
	http.SetCookie(w, &http.Cookie{Name: debugCookie, Value: key, Path: debugPath, MaxAge: (debugDays + 1) * 24 * 3600, HttpOnly: true, SameSite: http.SameSiteStrictMode})
}

func (s *Server) mayRead(ip netip.Addr, key string) bool {
	d := s.cfg.Snapshot().Debug
	return key != "" && d.Key != "" && d.Address == ip.String() && time.Now().Before(d.Until) &&
		subtle.ConstantTimeCompare([]byte(d.Key), []byte(hashOf(key))) == 1
}

func (s *Server) debugState(w http.ResponseWriter, _ *http.Request) error {
	return ok(w, s.debugFacts())
}

// debugFacts tell how the NVR and its cameras are doing, how they are set and what
// is known about their places.
func (s *Server) debugFacts() map[string]any {
	type camera struct {
		nvr.CameraStatus
		Recognition config.Recognition `json:"recognition"`
	}
	d := s.cfg.Snapshot()
	clean := s.cleaner()
	cameras := []camera{}
	for _, st := range s.mgr.Statuses() {
		if !st.Enabled {
			continue
		}
		st.LastError = clean(st.LastError)
		st.ServerID, st.ServerName, st.Stream, st.DetectStream, st.Fast = "", "", "", "", nil // a stream may be an address
		cameras = append(cameras, camera{st, s.cfg.Recognition(st.ID)})
	}
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	free, _, _ := nvr.DiskSpace(d.DataDir)
	return map[string]any{
		"version": s.version, "time": time.Now(),
		"up_seconds": time.Since(started).Seconds(), "cpu_seconds": cpuTime().Seconds(), "memory_mb": mem.Sys >> 20, "goroutines": runtime.NumGoroutine(),
		"free_bytes": free, "stats": s.store.Stats(), "defaults": d.Defaults,
		"cameras": cameras, "places": s.mgr.Recognized(), "clips_to_recognize": s.mgr.CatchingUp(),
	}
}

var addresses = regexp.MustCompile(`\w+://\S+|\[[0-9a-fA-F:.%]+\](:\d+)?|\d+\.\d+\.\d+\.\d+(:\d+)?`)

// cleaner takes addresses and names of servers and users out of a text of an error.
func (s *Server) cleaner() func(string) string {
	var private []string
	for _, srv := range s.cfg.Snapshot().Servers {
		if u, err := url.Parse(srv.URL); err == nil {
			private = append(private, u.Host, u.Hostname())
		}
		private = append(private, srv.Username, srv.Password)
	}
	if s.login != nil && s.login.https != nil {
		private = append(private, s.login.https().Names...)
	}
	private = slices.DeleteFunc(private, func(p string) bool { return p == "" })
	return func(text string) string {
		text = addresses.ReplaceAllString(text, "<address>")
		for _, p := range private {
			text = strings.ReplaceAll(text, p, "<address>")
		}
		return text
	}
}

// debugProblems lists outages and errors, not who changed or deleted something.
func (s *Server) debugProblems() []nvr.HistoryEntry {
	clean := s.cleaner()
	out := []nvr.HistoryEntry{}
	for _, e := range s.mgr.History() {
		if e.User != "" || e.Kind == "changed" {
			continue
		}
		e.Text = clean(e.Text)
		out = append(out, e)
	}
	return out
}

func (s *Server) debugClips(w http.ResponseWriter, r *http.Request) error {
	hours := debugHours
	if n, err := strconv.Atoi(r.URL.Query().Get("hours")); err == nil && n > 0 {
		hours = min(n, debugLimit)
	}
	return ok(w, map[string]any{"recordings": s.store.List(nvr.RecordingFilter{From: time.Now().Add(-time.Duration(hours) * time.Hour)})})
}

// --- Settings ---

func (s *Server) getDebug(w http.ResponseWriter, _ *http.Request) error {
	d := s.cfg.Snapshot().Debug
	if !time.Now().Before(d.Until) {
		d = config.Debug{}
	}
	return ok(w, map[string]any{"open": s.pairing.isOpen(), "address": d.Address, "until": d.Until, "frames": d.Frames, "correct": d.Correct, "asked": s.pairing.recent()})
}

// updateDebug opens the address for asking, allows the computer with a code to
// read for some days, changes what else it may do, lets it read for as long again from
// now on, or ends everything.
func (s *Server) updateDebug(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Open bool   `json:"open"`
		More bool   `json:"more"`
		Code string `json:"code"`
		May  *struct {
			Frames  bool `json:"frames"`
			Correct bool `json:"correct"`
		} `json:"may"` // both, unless it is said
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	if in.Open {
		s.pairing.open(true)
		return s.getDebug(w, r)
	}
	if in.More {
		if !s.debugging() {
			return fmt.Errorf("nobody is allowed to read: %w", config.ErrInvalid)
		}
		if err := s.cfg.Update(func(c *config.Data) error {
			c.Debug.Until = time.Now().AddDate(0, 0, debugDays)
			return nil
		}); err != nil {
			return err
		}
		s.did(r, "debug_more", s.cfg.Snapshot().Debug.Address)
		return s.getDebug(w, r)
	}
	if in.May != nil && in.Code == "" {
		if !s.debugging() {
			return fmt.Errorf("nobody is allowed to read: %w", config.ErrInvalid)
		}
		if err := s.cfg.Update(func(c *config.Data) error {
			c.Debug.Frames, c.Debug.Correct = in.May.Frames, in.May.Correct
			return nil
		}); err != nil {
			return err
		}
		s.did(r, "debug_may", s.cfg.Snapshot().Debug.Address)
		return s.getDebug(w, r)
	}
	var d config.Debug
	if in.Code != "" {
		list := s.pairing.recent()
		i := slices.IndexFunc(list, func(a asked) bool { return a.Code == in.Code })
		if i < 0 {
			return fmt.Errorf("code %q: %w", in.Code, config.ErrNotFound)
		}
		d = config.Debug{Address: list[i].Address, Key: list[i].key, Until: time.Now().AddDate(0, 0, debugDays), Frames: true, Correct: true}
		if in.May != nil {
			d.Frames, d.Correct = in.May.Frames, in.May.Correct
		}
	}
	was := s.cfg.Snapshot().Debug.Address
	if err := s.cfg.Update(func(c *config.Data) error { c.Debug = d; return nil }); err != nil {
		return err
	}
	s.pairing.open(false)
	if d.Address != "" {
		s.did(r, "debug", d.Address)
	} else if was != "" {
		s.did(r, "debug_off", "")
	}
	return s.getDebug(w, r)
}
