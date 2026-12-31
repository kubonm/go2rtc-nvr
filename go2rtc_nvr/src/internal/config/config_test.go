package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func load(t *testing.T, doc string) *Config {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, created, err := Load(path)
	if err != nil || created {
		t.Fatalf("Load: created=%v err=%v", created, err)
	}
	return cfg
}

func TestLoadMigratesLegacyDocument(t *testing.T) {
	d := load(t, `{"go2rtc_url":"http://10.0.0.2:1984/","insecure_tls":true,
		"defaults":{"motion_mode":"bitrate","bitrate_sensitivity":1.45,"bitrate_min_bytes":500,"bitrate_consecutive":2},
		"cameras":[{"id":"a","name":"A","stream":"a"}]}`).Snapshot()
	if len(d.Servers) != 1 || d.Servers[0].URL != "http://10.0.0.2:1984" || !d.Servers[0].InsecureTLS {
		t.Errorf("servers = %+v", d.Servers)
	}
	if d.Cameras[0].ServerID != "default" {
		t.Errorf("camera server = %q", d.Cameras[0].ServerID)
	}
	if def := d.Defaults; def.MotionMode != ModeHybrid || def.BitrateSensitivity != 1.85 || def.BitrateMinBytes != 900 {
		t.Errorf("defaults = %+v", def)
	}
}

func TestExistingValuesSurvive(t *testing.T) {
	d := load(t, `{"config_version":3,"servers":[{"id":"x","name":"X","url":"https://host/sub"}],
		"defaults":{"motion_mode":"jpeg","retention_days":0,"max_storage_gb":0,"jpeg_threshold":33}}`).Snapshot()
	if def := d.Defaults; def.MotionMode != ModeJPEG || def.RetentionDays != 0 || def.MaxStorageGB != 0 || def.JPEGThreshold != 33 {
		t.Errorf("defaults = %+v", def)
	}
	if d.Servers[0].URL != "https://host/sub" || d.Servers[0].Name != "X" {
		t.Errorf("servers = %+v", d.Servers)
	}
}

func TestUpdateIsTransactional(t *testing.T) {
	cfg := New()
	boom := errors.New("boom")
	err := cfg.Update(func(d *Data) error {
		d.ServerName = "changed"
		d.Servers[0].Name = "changed"
		return boom
	})
	if d := cfg.Snapshot(); !errors.Is(err, boom) || d.ServerName == "changed" || d.Servers[0].Name == "changed" {
		t.Errorf("failed update leaked: %+v (%v)", d, err)
	}
}

func TestDataDirOverrideIsNotSaved(t *testing.T) {
	cfg := New()
	cfg.OverrideDataDir("/mnt/smb")
	if got := cfg.Snapshot().DataDir; got != "/mnt/smb" {
		t.Errorf("snapshot = %q", got)
	}
	_ = cfg.Update(func(d *Data) error { d.ServerName = "x"; return nil })
	if cfg.data.DataDir != defaultDataDir {
		t.Errorf("override was saved: %q", cfg.data.DataDir)
	}
	_ = cfg.SetDataDir("/mnt/other")
	if got := cfg.Snapshot().DataDir; got != "/mnt/other" {
		t.Errorf("explicit change ignored: %q", got)
	}
}

func TestCleanURL(t *testing.T) {
	for raw, want := range map[string]string{
		"10.0.0.2:1984":               "http://10.0.0.2:1984",
		" https://h.example/go2rtc/ ": "https://h.example/go2rtc",
		"http://u:p@h:1984":           "http://h:1984",
	} {
		if got, _, _, err := CleanURL(raw); err != nil || got != want {
			t.Errorf("CleanURL(%q) = %q, %v", raw, got, err)
		}
	}
	for _, raw := range []string{"", "ftp://h", "http://u:secret@"} {
		_, _, _, err := CleanURL(raw)
		if !errors.Is(err, ErrInvalid) || strings.Contains(err.Error(), "secret") {
			t.Errorf("CleanURL(%q) error = %v", raw, err)
		}
	}
}

func TestInlineCredentialsMoveToFields(t *testing.T) {
	d := New().Snapshot()
	srv, err := d.AddServer(Server{URL: "http://joe:pw@cam.local:1984"})
	if err != nil || srv.Username != "joe" || srv.Password != "pw" || strings.Contains(srv.URL, "joe") {
		t.Errorf("server = %+v, %v", srv, err)
	}
}

func TestCameraPatchKeepsMissingFields(t *testing.T) {
	cam := Camera{Name: "A", Stream: "a", Enabled: true, BitrateMinBytes: 1234, Zones: []Zone{{0, 0, 1, 1}}}
	name, zones := "B", []Zone{}
	CameraPatch{Name: &name}.Apply(&cam)
	if cam.Name != "B" || !cam.Enabled || cam.BitrateMinBytes != 1234 || len(cam.Zones) != 1 {
		t.Errorf("patch touched other fields: %+v", cam)
	}
	CameraPatch{Zones: &zones}.Apply(&cam)
	if len(cam.Zones) != 0 {
		t.Error("zones were not cleared")
	}
}

func TestAddCameraSanitizesID(t *testing.T) {
	d := New().Snapshot()
	cam, err := d.AddCamera(Camera{ID: "../../etc/Cam 1", Stream: "s"})
	if err != nil || strings.ContainsAny(cam.ID, "./\\ ") {
		t.Errorf("camera = %+v, %v", cam, err)
	}
	if _, err := d.AddCamera(cam); !errors.Is(err, ErrConflict) {
		t.Errorf("duplicate error = %v", err)
	}
}

func TestMergeStreams(t *testing.T) {
	streams := []Stream{
		{Name: "camera.tb_kamera_garage_hd_stream", HasURL: true},
		{Name: "camera.tb_kamera_garage_sd_stream", HasURL: true, Active: true},
		{Name: "yard_hd", HasURL: true}, {Name: "yard_sd", HasURL: true},
		{Name: "yard_mic", HasURL: true},
		{Name: "tapo", HasURL: true, URL: "tapo://x"},
		{Name: "empty"},
		{Name: "čierna_ulica", HasURL: true},
	}
	d := New().Snapshot()
	if n := d.MergeStreams("default", streams, true); n != 3 {
		t.Fatalf("added %d cameras: %+v", n, d.Cameras)
	}
	garage := d.Cameras[0]
	if garage.Name != "Garage" || garage.DetectStream != streams[1].Name || !garage.Enabled {
		t.Errorf("garage = %+v", garage)
	}
	if d.Cameras[2].Name != "Čierna Ulica" {
		t.Errorf("name = %q", d.Cameras[2].Name)
	}
	if n := d.MergeStreams("default", streams, true); n != 0 {
		t.Errorf("second discovery added %d cameras", n)
	}
	if n := d.MergeStreams("other", streams, false); n != 3 {
		t.Errorf("other server added %d cameras", n)
	}
	seen := map[string]bool{}
	for _, c := range d.Cameras {
		if seen[c.ID] {
			t.Errorf("duplicate ID %q", c.ID)
		}
		seen[c.ID] = true
	}
}

func TestOldDefaultNameIsReplaced(t *testing.T) {
	for old, want := range map[string]string{
		"go2rtc NVR": defaultServerName, "Home Assistant NVR": defaultServerName, "Our house": "Our house",
	} {
		path := filepath.Join(t.TempDir(), "config.json")
		if err := os.WriteFile(path, []byte(`{"config_version":3,"server_name":"`+old+`"}`), 0o600); err != nil {
			t.Fatal(err)
		}
		cfg, _, err := Load(path)
		if err != nil || cfg.Snapshot().ServerName != want {
			t.Errorf("%q became %q, err=%v", old, cfg.Snapshot().ServerName, err)
		}
	}
	// A user who wants the old name back can have it.
	cfg := New()
	_ = cfg.Update(func(d *Data) error { d.ServerName = "go2rtc NVR"; return nil })
	if got := cfg.Snapshot().ServerName; got != "go2rtc NVR" {
		t.Errorf("chosen name became %q", got)
	}
}

func TestClipsGetLonger(t *testing.T) {
	for _, tc := range []struct{ version, before, after int }{
		{4, 10, 25}, // the old default
		{4, 15, 15}, // chosen by the user
		{5, 10, 10}, // chosen after the update
	} {
		d := load(t, fmt.Sprintf(`{"config_version":%d,"defaults":{"post_record_seconds":%d}}`, tc.version, tc.before))
		if got := d.Snapshot().Defaults.PostRecordSeconds; got != tc.after {
			t.Errorf("version %d: %d s after motion became %d, want %d", tc.version, tc.before, got, tc.after)
		}
	}
}

// A camera follows the common interval until it gets one of its own.
func TestTimelapseIsInherited(t *testing.T) {
	yes, no := true, false
	minutes := func(n int) CameraPatch { return CameraPatch{TimelapseMinutes: &n} }
	for name, c := range map[string]struct {
		common int
		before Camera
		patch  CameraPatch
		takes  bool
		every  int
	}{
		"nothing chosen":           {0, Camera{}, CameraPatch{}, true, 60},
		"common":                   {15, Camera{}, CameraPatch{}, true, 15},
		"unknown common":           {7, Camera{}, CameraPatch{}, true, 60},
		"never for all":            {TimelapseNever, Camera{}, CameraPatch{}, false, TimelapseNever},
		"own although never":       {TimelapseNever, Camera{}, minutes(30), true, 30},
		"own":                      {15, Camera{}, minutes(60), true, 60},
		"never":                    {15, Camera{}, minutes(TimelapseNever), false, 15},
		"back to common":           {15, Camera{Timelapse: &no}, minutes(0), true, 15},
		"back from own":            {15, Camera{TimelapseMinutes: 30}, minutes(0), true, 15},
		"only watched":             {15, Camera{MotionMode: ModeLive}, CameraPatch{}, false, 15},
		"only watched, own":        {15, Camera{MotionMode: ModeLive}, minutes(30), true, 30},
		"turned on before 2.7.1":   {15, Camera{MotionMode: ModeLive, Timelapse: &yes}, CameraPatch{}, true, 60},
		"turned off before 2.7.1":  {15, Camera{Timelapse: &no}, CameraPatch{}, false, 15},
		"unknown is like nothing":  {30, Camera{}, minutes(7), true, 30},
		"turned off by its switch": {15, Camera{TimelapseMinutes: 30}, CameraPatch{Timelapse: &no}, false, 15},
	} {
		d := Data{Defaults: Defaults{TimelapseMinutes: c.common}, Servers: []Server{{ID: "s", URL: "http://x"}}}
		c.before.ID, c.before.ServerID, c.before.Stream = "yard", "s", "yard"
		c.before.normalize()
		c.patch.Apply(&c.before)
		d.Cameras = []Camera{c.before}
		d.normalize()
		eff := d.Effective(d.Cameras[0])
		if eff.TakesPictures != c.takes || eff.TimelapseMinutes != c.every {
			t.Errorf("%s: takes %v every %d, want %v every %d", name, eff.TakesPictures, eff.TimelapseMinutes, c.takes, c.every)
		}
	}
}

// A camera that is only watched for a while records the same way again.
func TestLiveOnlyRemembersTheMode(t *testing.T) {
	yes, no, bitrate, live, own := true, false, ModeBitrate, ModeLive, ""
	c := Camera{MotionMode: ModeJPEG}
	for i, step := range []struct {
		patch        CameraPatch
		mode, before string
	}{
		{CameraPatch{LiveOnly: &yes}, ModeLive, ModeJPEG},
		{CameraPatch{LiveOnly: &yes}, ModeLive, ModeJPEG},
		{CameraPatch{Name: &own}, ModeLive, ModeJPEG},
		{CameraPatch{MotionMode: &live}, ModeLive, ModeJPEG}, // the form sends it again
		{CameraPatch{LiveOnly: &no}, ModeJPEG, ""},
		{CameraPatch{LiveOnly: &no}, ModeJPEG, ""},
		{CameraPatch{MotionMode: &live}, ModeLive, ModeJPEG},
		{CameraPatch{MotionMode: &bitrate}, ModeBitrate, ""},
		{CameraPatch{MotionMode: &own}, "", ""},
		{CameraPatch{LiveOnly: &yes}, ModeLive, ""},
		{CameraPatch{LiveOnly: &no}, "", ""},
	} {
		step.patch.Apply(&c)
		c.normalize()
		if c.MotionMode != step.mode || c.ModeBefore != step.before {
			t.Fatalf("step %d: mode %q, before %q", i, c.MotionMode, c.ModeBefore)
		}
	}
}

func TestCameraColor(t *testing.T) {
	for in, want := range map[string]string{"#1e88e5": "#1e88e5", "": "", "red": "", "#1e88e5;x": ""} {
		c := Camera{}
		CameraPatch{Color: &in}.Apply(&c)
		if c.normalize(); c.Color != want {
			t.Errorf("color %q is stored as %q", in, c.Color)
		}
	}
}

func TestThresholdFindsMore(t *testing.T) {
	for _, tc := range []struct{ version, before, after int }{{5, 20, 15}, {5, 30, 30}, {6, 20, 20}, {5, 0, 15}} {
		d := load(t, fmt.Sprintf(`{"config_version":%d,"defaults":{"jpeg_threshold":%d,"recognition":{"enabled":true,"people":true}}}`, tc.version, tc.before)).Snapshot()
		if got := d.Defaults.JPEGThreshold; got != tc.after {
			t.Errorf("version %d: %d became %d, want %d", tc.version, tc.before, got, tc.after)
		}
		if r := d.Defaults.Recognition; !r.Shorten || !r.Enabled || r.Thorough {
			t.Errorf("recognition: %+v", r)
		}
	}
}
