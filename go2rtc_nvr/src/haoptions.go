package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"go2rtc-nvr/internal/config"
)

// smbMount is where run.sh mounts a direct SMB share. It is passed with -data and
// must not be saved: without the mount the path would silently fill the local
// disk. Older versions did save it.
const smbMount = "/media/nvr_smb"

// addonOptions is /data/options.json written by the Home Assistant Supervisor.
type addonOptions struct {
	config.HAOptions
	Go2RTCUser     string `json:"go2rtc_user"`
	Go2RTCPassword string `json:"go2rtc_password"`
	InsecureTLS    bool   `json:"insecure_tls"`
	AutoDiscover   bool   `json:"auto_discover"`
	EnableActive   bool   `json:"enable_active"`
	IngressOnly    bool   `json:"ingress_only"`
}

func readAddonOptions(path string) (addonOptions, error) {
	var opt addonOptions
	raw, err := os.ReadFile(path)
	if err != nil {
		return opt, err
	}
	if err := json.Unmarshal(raw, &opt); err != nil {
		return opt, fmt.Errorf("parse %s: %w", path, err)
	}
	opt.ServerName = strings.TrimSpace(opt.ServerName)
	opt.StoragePath = strings.TrimSpace(opt.StoragePath)
	return opt, nil
}

// apply merges the add-on options into the configuration. The same settings can
// be changed in the web UI, so an option wins only on the first start or after
// it was changed in Home Assistant.
func (opt addonOptions) apply(d *config.Data, firstStart bool) {
	now := opt.HAOptions
	old := d.HAOptions
	if old == nil {
		old = &now // upgraded from a version that did not track options
	}
	changed := func(differs bool) bool { return firstStart || differs }

	if now.ServerName != "" && changed(now.ServerName != old.ServerName) {
		d.ServerName = now.ServerName
	}
	if now.StoragePath != "" && (changed(now.StoragePath != old.StoragePath) || strings.HasPrefix(d.DataDir, smbMount)) {
		d.DataDir = now.StoragePath
	}
	if config.ValidMode(now.MotionMode) && changed(now.MotionMode != old.MotionMode) {
		d.Defaults.MotionMode = now.MotionMode
	}
	if changed(now.RetentionDays != old.RetentionDays) {
		d.Defaults.RetentionDays = now.RetentionDays
	}
	if changed(now.MaxStorageGB != old.MaxStorageGB) {
		d.Defaults.MaxStorageGB = now.MaxStorageGB
	}
	d.HAOptions = &now

	if strings.TrimSpace(now.Go2RTCURL) != "" {
		if err := opt.applyServer(d, old.Go2RTCURL, firstStart); err != nil {
			log.Printf("warning: option go2rtc_url ignored: %v", err)
		}
	}
}

func (opt addonOptions) applyServer(d *config.Data, oldURL string, firstStart bool) error {
	srv := config.Server{
		URL:         opt.Go2RTCURL,
		Username:    opt.Go2RTCUser,
		Password:    opt.Go2RTCPassword,
		InsecureTLS: opt.InsecureTLS,
	}
	newURL, _, _, err := config.CleanURL(opt.Go2RTCURL)
	if err != nil {
		return err
	}
	if firstStart {
		d.Servers = nil // replace the built-in example server
	}
	// Follow a changed URL instead of leaving a dead server behind.
	oldURL, _, _, _ = config.CleanURL(oldURL)
	for _, match := range []string{newURL, oldURL} {
		for i := range d.Servers {
			s := &d.Servers[i]
			if match == "" || s.URL != match {
				continue
			}
			s.URL = srv.URL
			if srv.Username != "" {
				s.Username = srv.Username
			}
			if srv.Password != "" {
				s.Password = srv.Password
			}
			s.InsecureTLS = srv.InsecureTLS
			return nil
		}
	}
	_, err = d.AddServer(srv)
	return err
}
