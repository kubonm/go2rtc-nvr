package main

import (
	"testing"

	"go2rtc-nvr/internal/config"
)

func TestAddonOptions(t *testing.T) {
	var opt addonOptions
	opt.ServerName, opt.StoragePath, opt.Go2RTCURL = "HA", "/media/nvr", "http://10.0.0.2:1984"
	opt.MotionMode, opt.RetentionDays, opt.MaxStorageGB = config.ModeBitrate, 0, 20

	cfg := config.New()
	apply := func(first bool) config.Data {
		t.Helper()
		if err := cfg.Update(func(d *config.Data) error { opt.apply(d, first); return nil }); err != nil {
			t.Fatal(err)
		}
		return cfg.Snapshot()
	}

	d := apply(true)
	if d.ServerName != "HA" || d.DataDir != "/media/nvr" || d.Defaults.RetentionDays != 0 || d.Defaults.MaxStorageGB != 20 {
		t.Errorf("first start: %+v", d)
	}
	if len(d.Servers) != 1 || d.Servers[0].URL != opt.Go2RTCURL {
		t.Errorf("servers = %+v", d.Servers)
	}

	// Changes from the web UI survive a restart with unchanged options...
	_ = cfg.Update(func(d *config.Data) error { d.Defaults.RetentionDays = 30; d.DataDir = "/share/x"; return nil })
	if d = apply(false); d.Defaults.RetentionDays != 30 || d.DataDir != "/share/x" {
		t.Errorf("web settings lost: %+v", d)
	}
	// ...but an option changed in Home Assistant is applied.
	opt.RetentionDays, opt.Go2RTCURL = 7, "http://10.0.0.3:1984"
	d = apply(false)
	if d.Defaults.RetentionDays != 7 || d.DataDir != "/share/x" {
		t.Errorf("changed option ignored: %+v", d)
	}
	if len(d.Servers) != 1 || d.Servers[0].URL != opt.Go2RTCURL {
		t.Errorf("changed URL should replace the old one: %+v", d.Servers)
	}

	// Upgrade from a version that saved the SMB mount and tracked no options.
	_ = cfg.Update(func(d *config.Data) error { d.HAOptions = nil; d.DataDir = smbMount + "/go2rtc-nvr"; return nil })
	opt.RetentionDays = 99
	if d = apply(false); d.DataDir != "/media/nvr" || d.Defaults.RetentionDays != 7 {
		t.Errorf("upgrade: %+v", d)
	}
}
