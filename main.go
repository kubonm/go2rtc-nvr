package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/nvr"
	"go2rtc-nvr/internal/web"
)

type haOptions struct {
	ServerName    string  `json:"server_name"`
	StoragePath   string  `json:"storage_path"`
	Go2RTCURL     string  `json:"go2rtc_url"`
	Go2RTCUser    string  `json:"go2rtc_user"`
	Go2RTCPass    string  `json:"go2rtc_password"`
	InsecureTLS   bool    `json:"insecure_tls"`
	MotionMode    string  `json:"motion_mode"`
	RetentionDays int     `json:"retention_days"`
	MaxStorageGB  float64 `json:"max_storage_gb"`
	AutoDiscover  bool    `json:"auto_discover"`
	EnableActive  bool    `json:"enable_active"`
}

func applyHAOptions(path string, cfg *config.Config, created bool) (discover bool, enableActive bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		log.Printf("warning: cannot read HA options %s: %v", path, err)
		return false, false
	}
	var opt haOptions
	if err := json.Unmarshal(raw, &opt); err != nil {
		log.Printf("warning: invalid HA options %s: %v", path, err)
		return false, false
	}

	_ = cfg.Update(func(c *config.Config) {
		if strings.TrimSpace(opt.ServerName) != "" && created {
			c.ServerName = strings.TrimSpace(opt.ServerName)
		}
		if strings.TrimSpace(opt.StoragePath) != "" && created {
			c.DataDir = strings.TrimSpace(opt.StoragePath)
		}
		if opt.Go2RTCURL != "" {
			u := strings.TrimRight(strings.TrimSpace(opt.Go2RTCURL), "/")
			name := config.ServerDisplayName(u)
			id := config.SanitizeID(name)
			found := false
			for i := range c.Servers {
				if c.Servers[i].URL == u {
					found = true
					if opt.Go2RTCUser != "" {
						c.Servers[i].Username = opt.Go2RTCUser
					}
					if opt.Go2RTCPass != "" {
						c.Servers[i].Password = opt.Go2RTCPass
					}
					c.Servers[i].InsecureTLS = opt.InsecureTLS
					break
				}
			}
			if !found {
				srv := config.ServerConfig{
					ID:          id,
					Name:        name,
					URL:         u,
					Username:    opt.Go2RTCUser,
					Password:    opt.Go2RTCPass,
					InsecureTLS: opt.InsecureTLS,
				}
				if created || (len(c.Servers) == 1 && c.Servers[0].URL == "http://127.0.0.1:1984" && len(c.Cameras) == 0) {
					c.Servers = []config.ServerConfig{srv}
				} else {
					c.Servers = append(c.Servers, srv)
				}
			}
		}
		if created {
			if opt.MotionMode != "" {
				c.Defaults.MotionMode = opt.MotionMode
			}
			if opt.RetentionDays > 0 {
				c.Defaults.RetentionDays = opt.RetentionDays
			}
			if opt.MaxStorageGB > 0 {
				c.Defaults.MaxStorageGB = opt.MaxStorageGB
			}
		}
	})
	return opt.AutoDiscover, opt.EnableActive
}

func main() {
	cfgPath := flag.String("config", "config.json", "Path to NVR config JSON")
	haOptPath := flag.String("ha-options", "", "Optional path to Home Assistant /data/options.json")
	serverName := flag.String("name", "", "Display name of this NVR server (overrides config)")
	listenAddr := flag.String("addr", "", "HTTP listen address (overrides config)")
	go2rtcURL := flag.String("go2rtc", "", "Add/set go2rtc server URL")
	dataDir := flag.String("data", "", "Directory for recordings and metadata (overrides config)")
	discover := flag.Bool("discover", false, "Discover cameras from all configured go2rtc servers on startup")
	enableActive := flag.Bool("enable-active", false, "Auto-enable currently active go2rtc streams during discovery")
	flag.Parse()

	cfg, created, err := config.LoadOrCreate(*cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	haDiscover := false
	haEnableActive := false
	if *haOptPath != "" {
		haDiscover, haEnableActive = applyHAOptions(*haOptPath, cfg, created)
	}

	if *serverName != "" || *listenAddr != "" || *go2rtcURL != "" || *dataDir != "" {
		if err := cfg.Update(func(c *config.Config) {
			if *serverName != "" {
				c.ServerName = *serverName
			}
			if *listenAddr != "" {
				c.ListenAddr = *listenAddr
			}
			if *dataDir != "" {
				c.DataDir = *dataDir
			}
			if *go2rtcURL != "" {
				u := strings.TrimRight(strings.TrimSpace(*go2rtcURL), "/")
				name := config.ServerDisplayName(u)
				id := config.SanitizeID(name)
				if created {
					c.Servers = []config.ServerConfig{{
						ID:   id,
						Name: name,
						URL:  u,
					}}
				} else {
					exists := false
					for _, s := range c.Servers {
						if s.URL == u {
							exists = true
							break
						}
					}
					if !exists {
						c.Servers = append(c.Servers, config.ServerConfig{
							ID:   id,
							Name: name,
							URL:  u,
						})
					}
				}
			}
		}); err != nil {
			log.Fatalf("save config overrides: %v", err)
		}
	}

	if created || *discover || haDiscover {
		added, derr := cfg.DiscoverAllServers(*enableActive || haEnableActive)
		if derr != nil {
			log.Printf("warning: go2rtc discovery failed: %v", derr)
			if created {
				_ = cfg.Save()
			}
		} else {
			log.Printf("discovered %d camera(s) across %d server(s)", added, len(cfg.Snapshot().Servers))
		}
	}

	snap := cfg.Snapshot()
	store, err := nvr.NewStore(snap.DataDir)
	if err != nil {
		log.Fatalf("init recording store: %v", err)
	}

	mgr := nvr.NewManager(cfg, store)
	mgr.Start()

	srv := web.NewServer(cfg, store, mgr)
	httpSrv := &http.Server{
		Addr:              snap.ListenAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("go2rtc-nvr listening on http://localhost%s (%d go2rtc server(s))", snap.ListenAddr, len(snap.Servers))
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh

	log.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(ctx)
	mgr.Stop()
	log.Println("bye")
}
