// Command go2rtc-nvr is a lightweight network video recorder on top of go2rtc.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"slices"
	"strconv"
	"syscall"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/go2rtc"
	"go2rtc-nvr/internal/nvr"
	"go2rtc-nvr/internal/web"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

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

	server := web.NewServer(cfg, store, mgr, client, version)
	if askPassword {
		server = server.WithLogin()
	}
	if f.haOptions != "" || f.ingressOnly {
		server = server.WithHomeAssistant(!f.ingressOnly)
	}
	handler := server.Handler()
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
