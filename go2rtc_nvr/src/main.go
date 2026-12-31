// Command go2rtc-nvr is a lightweight network video recorder on top of go2rtc.
package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strconv"
	"syscall"
	"time"

	"go2rtc-nvr/internal/certs"
	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/go2rtc"
	"go2rtc-nvr/internal/nvr"
	"go2rtc-nvr/internal/recent"
	"go2rtc-nvr/internal/web"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

// lastLines of the log are for the access for debugging.
var lastLines recent.Log

type flags struct {
	config       string
	haOptions    string
	name         string
	addr         string
	go2rtcURL    string
	data         string
	discover     bool
	enableActive bool
	ingressOnly  bool
	noLogin      bool
	httpsAddr    string
	domain       string
	acmeEmail    string
	acmeURL      string
	tlsCert      string
	tlsKey       string
	health       bool
}

func parseFlags() flags {
	var f flags
	flag.StringVar(&f.config, "config", "config.json", "Path to NVR config JSON")
	flag.StringVar(&f.haOptions, "ha-options", "", "Path to Home Assistant /data/options.json")
	flag.StringVar(&f.name, "name", "", "Display name of this NVR server (saved to config)")
	flag.StringVar(&f.addr, "addr", "", "HTTP listen address (saved to config)")
	flag.StringVar(&f.go2rtcURL, "go2rtc", "", "Add a go2rtc server URL (saved to config)")
	flag.StringVar(&f.data, "data", "", "Directory for recordings (saved to config; with -ha-options valid for this run only)")
	flag.BoolVar(&f.discover, "discover", false, "Discover cameras from all go2rtc servers on startup")
	flag.BoolVar(&f.enableActive, "enable-active", false, "Enable discovered streams that are active in go2rtc")
	flag.BoolVar(&f.ingressOnly, "ingress-only", false, "Accept only requests from Home Assistant ingress and from this machine")
	flag.BoolVar(&f.noLogin, "no-login", envBool("NVR_NO_LOGIN"), "Do not ask for a password, for example behind a proxy that does")
	flag.StringVar(&f.httpsAddr, "https-addr", cmp.Or(os.Getenv("NVR_HTTPS_ADDR"), ":8443"), "Listen address for https, used with -domain or -tls-cert")
	flag.StringVar(&f.domain, "domain", os.Getenv("NVR_DOMAIN"), "Get a certificate for this name from Let's Encrypt, whose terms you accept by that; more names are divided by commas")
	flag.StringVar(&f.acmeEmail, "acme-email", os.Getenv("NVR_ACME_EMAIL"), "Address where Let's Encrypt may write")
	flag.StringVar(&f.acmeURL, "acme-url", os.Getenv("NVR_ACME_URL"), "Directory of another certificate authority with ACME")
	flag.StringVar(&f.tlsCert, "tls-cert", os.Getenv("NVR_TLS_CERT"), "File with your own certificate for https (PEM, with the chain)")
	flag.StringVar(&f.tlsKey, "tls-key", os.Getenv("NVR_TLS_KEY"), "File with the key of your own certificate")
	flag.BoolVar(&f.health, "health", false, "Ask the running NVR whether it works and exit")
	flag.Parse()
	return f
}

func envBool(name string) bool {
	on, _ := strconv.ParseBool(os.Getenv(name))
	return on
}

func main() {
	if os.Getenv("GOGC") == "" {
		// Most of the memory is video kept for the seconds before a motion, which
		// costs the garbage collector nothing to look at.
		debug.SetGCPercent(30)
	}
	f := parseFlags()
	if f.health {
		if err := checkHealth(f); err != nil {
			log.Fatal(err)
		}
		return
	}
	log.SetOutput(io.MultiWriter(os.Stderr, &lastLines))
	log.Printf("go2rtc-nvr %s", version)
	if err := run(f); err != nil {
		log.Fatal(err)
	}
}

func run(f flags) error {
	cfg, firstStart, err := config.Load(f.config)
	if err != nil {
		return err
	}
	if f.haOptions != "" {
		opt, err := readAddonOptions(f.haOptions)
		if err == nil {
			f.discover = f.discover || opt.AutoDiscover
			f.enableActive = f.enableActive || opt.EnableActive
			f.ingressOnly = f.ingressOnly || opt.IngressOnly
			err = cfg.Update(func(d *config.Data) error { opt.apply(d, firstStart); return nil })
		}
		if err != nil {
			log.Printf("warning: add-on options ignored: %v", err)
		}
	}
	if firstStart {
		// Only a starting point; later the web UI decides.
		setIfEmpty(&f.go2rtcURL, os.Getenv("GO2RTC_URL"))
		setIfEmpty(&f.data, os.Getenv("NVR_DATA"))
	}
	if err := applyFlags(cfg, f, firstStart); err != nil {
		return err
	}
	// Home Assistant signs its users in by itself.
	askPassword := f.haOptions == "" && !f.ingressOnly && !f.noLogin
	if password := os.Getenv("NVR_PASSWORD"); askPassword && password != "" {
		if err := web.EnsurePassword(cfg, password); err != nil {
			return fmt.Errorf("NVR_PASSWORD: %w", err)
		}
	}

	snap := cfg.Snapshot()
	store, err := nvr.NewStore(snap.DataDir)
	if err != nil {
		return err
	}
	client := go2rtc.NewClient()
	mgr := nvr.NewManager(cfg, store, client)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	server := web.NewServer(cfg, store, mgr, client, version).WithLog(&lastLines)
	if askPassword {
		server = server.WithLogin()
	}
	if f.haOptions != "" || f.ingressOnly {
		server = server.WithHomeAssistant(!f.ingressOnly)
	}
	secure, err := newCerts(f, askPassword)
	if err != nil {
		log.Printf("https does not work: %v", err) // recording goes on
	}
	handler := server.WithHTTPS(secure).Handler()
	httpsHandler := handler // without the access for debugging, which is only for the home network
	if f.ingressOnly {
		handler = web.IngressOnly(handler)
	}
	handler = server.WithDebug(handler)
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		// Ends event streams and live views on shutdown.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	ln, err := net.Listen("tcp", snap.ListenAddr)
	if err != nil {
		return err
	}
	log.Printf("listening on %s, recordings in %s", ln.Addr(), snap.DataDir)
	if askPassword && cfg.Snapshot().Login.Hash == "" {
		log.Printf("no password yet: open the NVR in a browser and choose one")
	}

	mgr.Start()
	if firstStart || f.discover {
		go discover(ctx, mgr, f.enableActive)
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()
	if secure != nil {
		stopHTTPS := serveHTTPS(ctx, f.httpsAddr, secure, httpsHandler)
		defer stopHTTPS()
	}
	select {
	case <-ctx.Done():
		err = nil
	case err = <-serveErr:
	}

	log.Println("shutting down...")
	stop()
	mgr.Stop() // first, so that running recordings are saved
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	if errors.Is(err, http.ErrServerClosed) {
		err = nil
	}
	return err
}

// newCerts returns nil when https is not wanted. Home Assistant has its own.
func newCerts(f flags, askPassword bool) (*certs.Certs, error) {
	if f.haOptions != "" || f.ingressOnly {
		return nil, nil
	}
	c, err := certs.New(certs.Options{
		Domains: certs.Domains(f.domain), Email: f.acmeEmail, Directory: f.acmeURL, Dir: filepath.Join(filepath.Dir(f.config), "certs"),
		CertFile: f.tlsCert, KeyFile: f.tlsKey,
	})
	if err == nil && c != nil && !askPassword {
		return nil, errors.New("not without a password: remove -no-login (NVR_NO_LOGIN)")
	}
	return c, err
}

// serveHTTPS runs beside the normal server. A failure does not stop the recording.
func serveHTTPS(ctx context.Context, addr string, secure *certs.Certs, handler http.Handler) (stop func()) {
	srv := &http.Server{
		Handler: handler, TLSConfig: secure.TLSConfig(), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute,
		BaseContext: func(net.Listener) context.Context { return ctx },
		ErrorLog:    log.New(io.Discard, "", 0), // strangers who try other names; errors of the certificate are logged by themselves
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Printf("https does not work: %v", err)
		return func() {}
	}
	log.Printf("listening with https on %s", ln.Addr())
	go func() {
		if err := srv.ServeTLS(ln, "", ""); !errors.Is(err, http.ErrServerClosed) {
			log.Printf("https has ended: %v", err)
		}
	}()
	go secure.Begin(ctx)
	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}
}

func applyFlags(cfg *config.Config, f flags, firstStart bool) error {
	if f.data != "" && f.haOptions != "" {
		cfg.OverrideDataDir(f.data)
	}
	return cfg.Update(func(d *config.Data) error {
		if f.name != "" {
			d.ServerName = f.name
		}
		if f.addr != "" {
			d.ListenAddr = f.addr
		}
		if f.data != "" && f.haOptions == "" {
			d.DataDir = f.data
		}
		if f.go2rtcURL == "" {
			return nil
		}
		clean, _, _, err := config.CleanURL(f.go2rtcURL)
		if err != nil {
			return err
		}
		if firstStart {
			d.Servers = nil
		}
		if slices.ContainsFunc(d.Servers, func(s config.Server) bool { return s.URL == clean }) {
			return nil
		}
		_, err = d.AddServer(config.Server{URL: f.go2rtcURL})
		return err
	})
}

// discover looks for cameras in the background. After a host reboot go2rtc often
// starts later than the NVR, so it tries again for a few minutes.
func discover(ctx context.Context, mgr *nvr.Manager, enableActive bool) {
	for delay := 5 * time.Second; ; delay *= 2 {
		added, err := mgr.DiscoverAll(ctx, enableActive)
		if err == nil {
			log.Printf("discovery: %d new camera(s)", added)
			return
		}
		if delay > 3*time.Minute || ctx.Err() != nil {
			log.Printf("discovery gave up: %v", err)
			return
		}
		log.Printf("discovery failed, next try in %s: %v", delay, err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
	}
}

func setIfEmpty(v *string, def string) {
	if *v == "" {
		*v = def
	}
}

// checkHealth serves the health check of the Docker image, which has no curl.
func checkHealth(f flags) error {
	addr := f.addr
	if addr == "" {
		cfg, _, err := config.Load(f.config)
		if err != nil {
			return err
		}
		addr = cfg.Snapshot().ListenAddr
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if ip := net.ParseIP(host); host == "" || (ip != nil && ip.IsUnspecified()) {
		host = "127.0.0.1"
	}
	client := http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("http://" + net.JoinHostPort(host, port) + "/api/ping")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("the NVR answers %s", resp.Status)
	}
	return nil
}
