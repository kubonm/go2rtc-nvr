package config

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func full(t *testing.T) *Config {
	t.Helper()
	c := New()
	c.path = filepath.Join(t.TempDir(), "config.json")
	err := c.Update(func(d *Data) error {
		d.DataDir, d.ServerName, d.Login = "/here", "Home", Login{Hash: "OWNER", Key: "SESSION"}
		d.Servers = []Server{{ID: "main", Name: "Main", URL: "http://10.0.0.2:1984", Username: "me", Password: "SECRET1"}}
		d.Cameras = []Camera{{ID: "yard", Name: "Yard", Stream: "yard", ServerID: "main", Enabled: true, Zones: []Zone{{0, 0, .5, .5}}}}
		d.Users = []User{{ID: "ann", Name: "Ann", Level: LevelView, Hash: "SECRET2"}}
		d.Folders = []Folder{{ID: "yard", Name: "Yard", Path: "/media/tapo/yard"}}
		d.Notify = Notify{Enabled: true, URL: "https://ntfy.sh/SECRET3", Token: "SECRET4", Pause: 7}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestBackup(t *testing.T) {
	src := full(t)
	for _, secrets := range []bool{false, true} {
		raw, _ := json.Marshal(src.Snapshot().Backup(secrets))
		if strings.Contains(string(raw), "SECRET") != secrets || strings.Contains(string(raw), "OWNER") || strings.Contains(string(raw), "SESSION") {
			t.Errorf("secrets=%v: %s", secrets, raw)
		}
		var b Backup
		if err := json.Unmarshal(raw, &b); err != nil {
			t.Fatal(err)
		}
		dst := New()
		if err := dst.Update(func(d *Data) error { d.DataDir = "/there"; return d.Restore(b) }); err != nil {
			t.Fatal(err)
		}
		d := dst.Snapshot()
		if d.DataDir != "/there" || d.ServerName != "Home" || len(d.Cameras) != 1 || len(d.Cameras[0].Zones) != 1 ||
			len(d.Folders) != 1 || d.Users[0].Level != LevelView || d.Notify.Pause != 7 || d.Notify.Enabled != secrets {
			t.Errorf("secrets=%v: restored %+v", secrets, d)
		}
		if (d.Servers[0].Password == "SECRET1") != secrets || (d.Users[0].Hash == "SECRET2") != secrets {
			t.Errorf("secrets=%v: passwords %+v %+v", secrets, d.Servers, d.Users)
		}
		// Restored where it came from, nothing gets lost.
		if err := src.Update(func(d *Data) error { return d.Restore(b) }); err != nil {
			t.Fatal(err)
		}
		if d := src.Snapshot(); d.Servers[0].Password != "SECRET1" || d.Users[0].Hash != "SECRET2" || d.Notify.Token != "SECRET4" || !d.Notify.Enabled || d.Login.Hash != "OWNER" {
			t.Errorf("secrets=%v: lost something: %+v", secrets, d)
		}
	}
}

// A backup from before a setting existed must not turn it off.
func TestBackupOfAnOldVersion(t *testing.T) {
	var b Backup
	if err := json.Unmarshal([]byte(`{"app":"go2rtc-nvr","config_version":5,"defaults":{"motion_mode":"jpeg","jpeg_threshold":20,"recognition":{"enabled":true,"people":true,"animals":false,"vehicles":true,"thorough":false}}}`), &b); err != nil {
		t.Fatal(err)
	}
	c := New()
	if err := c.Update(func(d *Data) error { return d.Restore(b) }); err != nil {
		t.Fatal(err)
	}
	want := factoryDefaults()
	want.MotionMode, want.Recognition.Enabled, want.Recognition.Animals = ModeJPEG, true, false
	if got := c.Snapshot().Defaults; got != want {
		t.Errorf("restored\n%+v, want\n%+v", got, want)
	}
}

func TestBackupIsChecked(t *testing.T) {
	c := full(t)
	for name, change := range map[string]func(*Backup){
		"other file":       func(b *Backup) { b.App = "" },
		"newer version":    func(b *Backup) { b.Version = currentVersion + 1 },
		"camera ID":        func(b *Backup) { b.Cameras[0].ID = "../../etc" },
		"camera twice":     func(b *Backup) { b.Cameras = append(b.Cameras, b.Cameras[0]) },
		"no stream":        func(b *Backup) { b.Cameras[0].Stream = " " },
		"server URL":       func(b *Backup) { b.Servers[0].URL = "file:///etc" },
		"relative folder":  func(b *Backup) { b.Folders[0].Path = "../x" },
		"unknown level":    func(b *Backup) { b.Users[0].Level = "boss" },
		"user twice":       func(b *Backup) { b.Users = append(b.Users, b.Users[0]) },
		"broken ntfy link": func(b *Backup) { b.Notify.URL = "ntfy" },
	} {
		b := c.Snapshot().Backup(true)
		change(&b)
		if err := c.Update(func(d *Data) error { return d.Restore(b) }); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	// A password is not sent to a server that somebody else wrote into the file.
	b := c.Snapshot().Backup(false)
	b.Servers[0].URL = "http://evil.example"
	if err := c.Update(func(d *Data) error { return d.Restore(b) }); err != nil {
		t.Fatal(err)
	}
	if got := c.Snapshot().Servers[0]; got.Password != "" {
		t.Errorf("password for another server: %+v", got)
	}
}
