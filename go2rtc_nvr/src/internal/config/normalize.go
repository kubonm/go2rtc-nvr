package config

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

func defaultData() Data {
	return Data{
		Version:    currentVersion,
		ServerName: defaultServerName,
		ListenAddr: defaultListenAddr,
		DataDir:    defaultDataDir,
		Servers:    []Server{{ID: "default", Name: "go2rtc", URL: "http://127.0.0.1:1984"}},
		Defaults:   factoryDefaults(),
		Cameras:    []Camera{},
		Notify:     Notify{Pause: defaultNotifyPause},
	}
}

func factoryDefaults() Defaults {
	return Defaults{
		MotionMode:         ModeHybrid,
		Sound:              SoundOn,
		PreBufferSeconds:   6,
		PostRecordSeconds:  25, // with the pre-buffer a clip has at least half a minute
		MaxClipSeconds:     300,
		RetentionDays:      14,
		MaxStorageGB:       50,
		BitrateSensitivity: 1.85,
		BitrateMinBytes:    900,
		BitrateConsecutive: 5,
		JPEGIntervalMS:     2000,
		JPEGThreshold:      15,
		JPEGAreaPercent:    1.0,
		LightMotion:        SoundOff,
		TimelapseMinutes:   60,
		Recognition:        Recognition{People: true, Animals: true, Vehicles: true, Shorten: true, Inside: true}, // off, as it costs the most
	}
}

// normalize migrates old documents, fills gaps and clamps out-of-range values.
func (d *Data) normalize() {
	d.migrate()

	setIfZero(&d.ListenAddr, defaultListenAddr)
	setIfZero(&d.DataDir, defaultDataDir)
	if d.ServerName = strings.TrimSpace(d.ServerName); d.ServerName == "" {
		d.ServerName = defaultServerName
	}
	if d.Servers == nil {
		d.Servers = []Server{}
	}
	if d.Cameras == nil {
		d.Cameras = []Camera{}
	}

	for i := range d.Servers {
		s := &d.Servers[i]
		// An unusable URL is kept as it is; connecting to it reports the error.
		_ = s.setURL(s.URL)
		if s.Name == "" {
			s.Name = ServerDisplayName(s.URL)
		}
		if s.ID == "" {
			s.ID = SanitizeID(s.Name)
		}
	}
	for i := range d.Cameras {
		cam := &d.Cameras[i]
		if cam.ServerID == "" && len(d.Servers) > 0 {
			cam.ServerID = d.Servers[0].ID
		}
		cam.normalize()
	}
	d.Defaults.normalize()
}

func (d *Data) migrate() {
	if len(d.Servers) == 0 && d.LegacyURL != "" {
		d.Servers = []Server{{
			ID:          "default",
			Name:        ServerDisplayName(d.LegacyURL),
			URL:         d.LegacyURL,
			InsecureTLS: d.LegacyInsecureTLS,
		}}
	}
	d.LegacyURL, d.LegacyInsecureTLS = "", false

	def := factoryDefaults()
	if d.Version < 2 {
		// Untouched v1.0-v1.2 thresholds caused false triggers on idle VBR/IR streams.
		if d.Defaults.BitrateSensitivity == 1.45 {
			d.Defaults.BitrateSensitivity = def.BitrateSensitivity
		}
		if d.Defaults.BitrateMinBytes == 500 {
			d.Defaults.BitrateMinBytes = def.BitrateMinBytes
		}
		if d.Defaults.BitrateConsecutive == 2 {
			d.Defaults.BitrateConsecutive = def.BitrateConsecutive
		}
	}
	if d.Version < 3 && d.Defaults.MotionMode == ModeBitrate {
		d.Defaults.MotionMode = def.MotionMode
	}
	// The default names before 2.0. A name chosen by the user stays.
	if d.Version < 4 && (d.ServerName == "go2rtc NVR" || d.ServerName == "Home Assistant NVR") {
		d.ServerName = defaultServerName
	}
	// Until 2.1.2 a short motion made a clip of 16 seconds, and many of them.
	if d.Version < 5 && d.Defaults.PostRecordSeconds == 10 {
		d.Defaults.PostRecordSeconds = def.PostRecordSeconds
	}
	// Since a change of light is no motion, a smaller difference finds a cat in the
	// shadow without more needless clips.
	if d.Version < 6 && d.Defaults.JPEGThreshold == 20 {
		d.Defaults.JPEGThreshold = def.JPEGThreshold
	}
	d.Version = max(d.Version, currentVersion)
}

func (v *Defaults) normalize() {
	def := factoryDefaults()
	if !ValidMode(v.MotionMode) {
		v.MotionMode = def.MotionMode
	}
	if v.LightMotion != SoundOn {
		v.LightMotion = SoundOff
	}
	if v.Sound != SoundOff {
		v.Sound = def.Sound
	}
	if v.BitrateSensitivity <= 1 {
		v.BitrateSensitivity = def.BitrateSensitivity
	}
	clamp(&v.PreBufferSeconds, def.PreBufferSeconds, 60)
	clamp(&v.PostRecordSeconds, def.PostRecordSeconds, 600)
	clamp(&v.MaxClipSeconds, def.MaxClipSeconds, 3600)
	v.MaxClipSeconds = max(v.MaxClipSeconds, 10)
	clamp(&v.BitrateSensitivity, def.BitrateSensitivity, 20)
	clamp(&v.BitrateMinBytes, def.BitrateMinBytes, 1_000_000)
	clamp(&v.BitrateConsecutive, def.BitrateConsecutive, 15)
	clamp(&v.JPEGIntervalMS, def.JPEGIntervalMS, 60_000)
	v.JPEGIntervalMS = max(v.JPEGIntervalMS, 500)
	clamp(&v.JPEGThreshold, def.JPEGThreshold, 255)
	clamp(&v.JPEGAreaPercent, def.JPEGAreaPercent, 100)
	if v.TimelapseMinutes != TimelapseNever && !validInterval(v.TimelapseMinutes) {
		v.TimelapseMinutes = def.TimelapseMinutes
	}
	// Zero is meaningful for both limits: keep forever / no quota.
	v.RetentionDays = max(v.RetentionDays, 0)
	v.MaxStorageGB = max(v.MaxStorageGB, 0)
}

var isColor = regexp.MustCompile(`^#[0-9a-f]{6}$`)

func (c *Camera) normalize() {
	if !ValidMode(c.MotionMode) {
		c.MotionMode = ""
	}
	if c.MotionMode != ModeLive || !ValidMode(c.ModeBefore) || c.ModeBefore == ModeLive {
		c.ModeBefore = ""
	}
	if !isColor.MatchString(c.Color) {
		c.Color = ""
	}
	if c.Sound != SoundOn && c.Sound != SoundOff {
		c.Sound = ""
	}
	if c.LightMotion != SoundOn && c.LightMotion != SoundOff {
		c.LightMotion = ""
	}
	if c.Recognize != SoundOn && c.Recognize != SoundOff {
		c.Recognize = ""
	}
	if c.BitrateSensitivity <= 1 {
		c.BitrateSensitivity = 0
	}
	clamp(&c.PreBufferSeconds, 0, 60)
	clamp(&c.PostRecordSeconds, 0, 600)
	clamp(&c.BitrateSensitivity, 0, 20)
	clamp(&c.BitrateMinBytes, 0, 1_000_000)
	clamp(&c.BitrateConsecutive, 0, 15)
	clamp(&c.JPEGAreaPercent, 0, 100)
	// An interval of its own means that the camera takes pictures, and the other
	// way round. Without both it follows the common settings.
	on, off := true, false
	switch {
	case c.TimelapseMinutes == TimelapseNever || c.Timelapse != nil && !*c.Timelapse:
		c.Timelapse, c.TimelapseMinutes = &off, 0
	case validInterval(c.TimelapseMinutes):
		c.Timelapse = &on
	case c.Timelapse != nil:
		c.TimelapseMinutes = 60
	default:
		c.TimelapseMinutes = 0
	}
	clamp(&c.MinMotionPercent, 0, 50)

	zones := c.Zones[:0]
	for _, z := range c.Zones {
		z.X, z.Y = min(max(z.X, 0), 1), min(max(z.Y, 0), 1)
		z.W, z.H = min(z.W, 1-z.X), min(z.H, 1-z.Y)
		if z.W > 0 && z.H > 0 {
			zones = append(zones, z)
		}
	}
	c.Zones = zones
}

func validInterval(minutes int) bool { return minutes == 15 || minutes == 30 || minutes == 60 }

// clamp replaces unset values with def and caps the rest at limit.
func clamp[T int | float64](v *T, def, limit T) {
	if *v <= 0 {
		*v = def
	}
	*v = min(*v, limit)
}

func ValidMode(mode string) bool {
	switch mode {
	case ModeBitrate, ModeHybrid, ModeJPEG, ModeContinuous, ModeOff, ModeLive:
		return true
	}
	return false
}

// CleanURL normalizes a go2rtc base URL and splits off inline credentials
// (http://user:pass@host:1984).
func CleanURL(raw string) (clean, user, pass string, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", "", "", fmt.Errorf("server URL is required: %w", ErrInvalid)
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		// The parse error would echo the URL including its password.
		return "", "", "", fmt.Errorf("server URL must look like http://host:1984: %w", ErrInvalid)
	}
	if u.User != nil {
		user = u.User.Username()
		pass, _ = u.User.Password()
	}
	clean = u.Scheme + "://" + u.Host + strings.TrimRight(u.EscapedPath(), "/")
	return clean, user, pass, nil
}

func (s *Server) setURL(raw string) error {
	clean, user, pass, err := CleanURL(raw)
	if err != nil {
		return err
	}
	s.URL = clean
	if user != "" && s.Username == "" && s.Password == "" {
		s.Username, s.Password = user, pass
	}
	return nil
}

// ServerDisplayName derives a short name from the host part of a URL.
func ServerDisplayName(raw string) string {
	s := raw
	if _, rest, ok := strings.Cut(s, "://"); ok {
		s = rest
	}
	s, _, _ = strings.Cut(s, "/")
	if i := strings.LastIndexByte(s, '@'); i >= 0 {
		s = s[i+1:]
	}
	if host, _, ok := strings.Cut(s, "."); ok && strings.ContainsFunc(host, unicode.IsLetter) {
		s = host
	}
	if s == "" {
		return "go2rtc"
	}
	return s
}

// SanitizeID turns a stream or server name into an identifier that is safe in
// URLs and as a folder name.
func SanitizeID(s string) string {
	s = strings.TrimPrefix(s, "camera.")
	for _, suffix := range []string{"_hd_stream", "_sd_stream", "_stream"} {
		s = strings.TrimSuffix(s, suffix)
	}
	s = strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_', r == '-':
			return r
		}
		return '_'
	}, strings.ToLower(s))
	if s = strings.Trim(s, "_-"); s == "" {
		return "cam"
	}
	return s
}

func uniqueID(base string, taken func(string) bool) string {
	id := base
	for n := 2; taken(id); n++ {
		id = fmt.Sprintf("%s_%d", base, n)
	}
	return id
}
