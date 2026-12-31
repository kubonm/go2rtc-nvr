// Package config holds the persisted NVR configuration: go2rtc servers, cameras
// and recording defaults.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"go2rtc-nvr/internal/safefile"
)

// Motion modes define how a camera triggers recordings.
const (
	ModeBitrate    = "bitrate"    // fMP4 P-frame size anomaly (~0% CPU)
	ModeHybrid     = "hybrid"     // P-frame spike verified by a JPEG diff
	ModeJPEG       = "jpeg"       // periodic JPEG grid diff
	ModeContinuous = "continuous" // 24/7 segmented recording
	ModeOff        = "off"        // live view and manual recording only
	ModeLive       = "live"       // live view only; connected just while somebody watches

	TalkOff = "off" // of Camera.TalkStream: no talking

	SoundOn  = "on" // of Sound
	SoundOff = "off"

	TimelapseNever = -1 // of TimelapseMinutes: no pictures
)

const (
	currentVersion    = 6
	defaultServerName = "NVR (go2rtc)"
	defaultListenAddr = ":8090"
	defaultDataDir    = "nvr_data"
)

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("already exists")
	ErrInvalid  = errors.New("invalid value")
)

// Zone is a detection rectangle in relative (0..1) picture coordinates.
type Zone struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

type Server struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	URL         string `json:"url"`
	Username    string `json:"username,omitempty"`
	Password    string `json:"password,omitempty"`
	InsecureTLS bool   `json:"insecure_tls,omitempty"`
}

type Defaults struct {
	MotionMode         string  `json:"motion_mode"`
	Sound              string  `json:"sound"` // in recordings: SoundOn or SoundOff
	PreBufferSeconds   int     `json:"pre_buffer_seconds"`
	PostRecordSeconds  int     `json:"post_record_seconds"`
	MaxClipSeconds     int     `json:"max_clip_seconds"`
	RetentionDays      int     `json:"retention_days"`
	MaxStorageGB       float64 `json:"max_storage_gb"`
	BitrateSensitivity float64 `json:"bitrate_sensitivity"`
	BitrateMinBytes    int     `json:"bitrate_min_bytes"`
	BitrateConsecutive int     `json:"bitrate_consecutive"`
	JPEGIntervalMS     int     `json:"jpeg_interval_ms"`
	JPEGThreshold      int     `json:"jpeg_threshold"`
	JPEGAreaPercent    float64 `json:"jpeg_area_percent"`
	LightMotion        string  `json:"light_motion"`      // a change of light alone starts a clip: SoundOn or SoundOff
	TimelapseMinutes   int     `json:"timelapse_minutes"` // 15, 30, 60 or TimelapseNever

	Recognition Recognition `json:"recognition"`
}

// Recognition chooses what is looked for in the pictures of clips.
type Recognition struct {
	Enabled  bool `json:"enabled"`
	People   bool `json:"people"`
	Animals  bool `json:"animals"`
	Vehicles bool `json:"vehicles"`
	Thorough bool `json:"thorough"` // in more pictures of each clip
	Shorten  bool `json:"shorten"`  // a clip in which nothing is recognized ends sooner
	Inside   bool `json:"inside"`   // of clips from Tapo folders, when the thumbnail shows nobody
}

// Camera is one recorded stream. Zero values of the tuning fields mean
// "use the global default".
type Camera struct {
	ID                 string  `json:"id"`
	ServerID           string  `json:"server_id"`
	Name               string  `json:"name"`
	Stream             string  `json:"stream"`
	DetectStream       string  `json:"detect_stream,omitempty"`
	Enabled            bool    `json:"enabled"`
	Order              int     `json:"order,omitempty"` // position in the UI, 0 = not chosen
	Color              string  `json:"color,omitempty"` // #rrggbb in the lists and on the timeline, "" = by its position
	MotionMode         string  `json:"motion_mode,omitempty"`
	ModeBefore         string  `json:"mode_before,omitempty"` // own mode that ModeLive replaced, comes back with it turned off
	Sound              string  `json:"sound,omitempty"`
	PreBufferSeconds   int     `json:"pre_buffer_seconds,omitempty"`
	PostRecordSeconds  int     `json:"post_record_seconds,omitempty"`
	BitrateSensitivity float64 `json:"bitrate_sensitivity,omitempty"`
	BitrateMinBytes    int     `json:"bitrate_min_bytes,omitempty"`
	BitrateConsecutive int     `json:"bitrate_consecutive,omitempty"`
	JPEGAreaPercent    float64 `json:"jpeg_area_percent,omitempty"`
	MinMotionPercent   float64 `json:"min_motion_percent,omitempty"` // smaller objects are ignored
	LightMotion        string  `json:"light_motion,omitempty"`       // LightOn or SoundOff, "" = as in Defaults
	Zones              []Zone  `json:"zones,omitempty"`
	Timelapse          *bool   `json:"timelapse,omitempty"`         // nil = when there are recordings of it
	TimelapseMinutes   int     `json:"timelapse_minutes,omitempty"` // 15, 30 or 60; 0 = as in Defaults; setting TimelapseNever clears Timelapse
	TalkStream         string  `json:"talk_stream,omitempty"`       // takes sound for the speaker; "" = found by itself
	PTZ                string  `json:"ptz,omitempty"`               // entities in Home Assistant that turn it, see ptz.js
	Recognize          string  `json:"recognize,omitempty"`         // SoundOn or SoundOff, "" = as in Defaults
}

// EffectiveCamera is a Camera with every default filled in, plus its server.
type EffectiveCamera struct {
	Camera
	Server         Server
	MaxClipSeconds int
	JPEGIntervalMS int
	JPEGThreshold  int
	TakesPictures  bool // for the timelapse
}

// HAOptions remembers the Home Assistant add-on options applied last, so that
// only options the user really changed override settings made in the web UI.
type HAOptions struct {
	ServerName    string  `json:"server_name"`
	StoragePath   string  `json:"storage_path"`
	Go2RTCURL     string  `json:"go2rtc_url"`
	MotionMode    string  `json:"motion_mode"`
	RetentionDays int     `json:"retention_days"`
	MaxStorageGB  float64 `json:"max_storage_gb"`
}

// Login holds the password of the owner of an NVR outside of Home Assistant.
type Login struct {
	Hash string `json:"hash"`
	Key  string `json:"key"`            // signs the sessions of all accounts
	Code string `json:"code,omitempty"` // secret of the codes from the phone, see web/totp.go
}

// Data is the plain configuration document as stored on disk.
type Data struct {
	Version    int        `json:"config_version,omitempty"`
	ServerName string     `json:"server_name"`
	ListenAddr string     `json:"listen_addr"`
	DataDir    string     `json:"data_dir"`
	Servers    []Server   `json:"servers"`
	Defaults   Defaults   `json:"defaults"`
	Cameras    []Camera   `json:"cameras"`
	Login      Login      `json:"login,omitzero"`
	Users      []User     `json:"users,omitempty"`
	Folders    []Folder   `json:"folders,omitempty"`
	Notify     Notify     `json:"notify"`
	Debug      Debug      `json:"debug,omitzero"`
	HAOptions  *HAOptions `json:"ha_options,omitempty"`

	// Single-server fields of the first releases, migrated on load.
	LegacyURL         string `json:"go2rtc_url,omitempty"`
	LegacyInsecureTLS bool   `json:"insecure_tls,omitempty"`
}

// Debug lets one computer read what was recorded and recognized, see web/debug.go.
type Debug struct {
	Address string    `json:"address,omitempty"`
	Key     string    `json:"key,omitempty"` // hash of what its cookie has to contain
	Until   time.Time `json:"until,omitzero"`
	Frames  bool      `json:"frames,omitempty"`  // may see pictures from inside of clips
	Correct bool      `json:"correct,omitempty"` // may take wrong marks away
}

// Config guards Data and persists every change.
type Config struct {
	mu   sync.RWMutex
	path string
	data Data

	// dataDirOverride wins over Data.DataDir but is never saved. It is used for
	// storage that exists only while the add-on runs, such as an SMB mount.
	dataDirOverride string
}

// New returns an in-memory configuration with default values.
func New() *Config {
	return &Config{data: defaultData()}
}

// Load reads the configuration file. A missing file yields the defaults and
// created == true; nothing is written until the first change.
func Load(path string) (cfg *Config, created bool, err error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		cfg = New()
		cfg.path = path
		return cfg, true, nil
	}
	if err != nil {
		return nil, false, err
	}

	data := defaultData()
	defaultServers := data.Servers
	data.Version = 0
	data.Servers = nil
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, false, fmt.Errorf("parse config %s: %w", path, err)
	}
	if data.Servers == nil && data.LegacyURL == "" {
		data.Servers = defaultServers
	}

	migrated := data.Version < currentVersion
	data.normalize()
	cfg = &Config{path: path, data: data}
	if migrated {
		if err := cfg.Save(); err != nil {
			return nil, false, fmt.Errorf("save migrated config: %w", err)
		}
	}
	return cfg, false, nil
}

// Snapshot returns an independent copy of the current configuration.
func (c *Config) Snapshot() Data {
	c.mu.RLock()
	defer c.mu.RUnlock()
	d := c.data.clone()
	if c.dataDirOverride != "" {
		d.DataDir = c.dataDirOverride
	}
	return d
}

// Update applies fn to a copy of the configuration and commits it only when fn
// and the write to disk both succeed.
func (c *Config) Update(fn func(*Data) error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.updateLocked(fn)
}

func (c *Config) updateLocked(fn func(*Data) error) error {
	next := c.data.clone()
	if err := fn(&next); err != nil {
		return err
	}
	next.normalize()
	if err := writeFile(c.path, next); err != nil {
		return fmt.Errorf("save config: %w", err)
	}
	c.data = next
	return nil
}

// OverrideDataDir uses dir for this run only, without saving it.
func (c *Config) OverrideDataDir(dir string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.dataDirOverride = dir
}

// SetDataDir persists a new recordings directory and drops any override.
func (c *Config) SetDataDir(dir string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	err := c.updateLocked(func(d *Data) error {
		d.DataDir = dir
		return nil
	})
	if err == nil {
		c.dataDirOverride = ""
	}
	return err
}

// Sibling returns the path of a file next to the configuration, or "" when the
// configuration is only in memory.
func (c *Config) Sibling(name string) string {
	if c.path == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(c.path), name)
}

func (c *Config) Save() error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return writeFile(c.path, c.data)
}

func (c *Config) Server(id string) (Server, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if s := c.data.server(id); s != nil {
		return *s, nil
	}
	return Server{}, fmt.Errorf("server %q: %w", id, ErrNotFound)
}

// UpdateServer edits one server in place.
func (c *Config) UpdateServer(id string, fn func(*Server) error) error {
	return c.Update(func(d *Data) error {
		s := d.server(id)
		if s == nil {
			return fmt.Errorf("server %q: %w", id, ErrNotFound)
		}
		return fn(s)
	})
}

// UpdateCamera edits one camera in place.
func (c *Config) UpdateCamera(id string, fn func(*Camera)) error {
	return c.Update(func(d *Data) error {
		cam := d.camera(id)
		if cam == nil {
			return fmt.Errorf("camera %q: %w", id, ErrNotFound)
		}
		fn(cam)
		return nil
	})
}

// Recognition returns what to look for in the pictures of a camera, also of one
// that was removed or that has only a folder.
func (c *Config) Recognition(cameraID string) Recognition {
	c.mu.RLock()
	defer c.mu.RUnlock()
	r := c.data.Defaults.Recognition
	if cam := c.data.camera(cameraID); cam != nil && cam.Recognize != "" {
		r.Enabled = cam.Recognize == SoundOn
	}
	r.Enabled = r.Enabled && (r.People || r.Animals || r.Vehicles)
	return r
}

func (d *Data) server(id string) *Server {
	i := slices.IndexFunc(d.Servers, func(s Server) bool { return s.ID == id })
	if i < 0 {
		return nil
	}
	return &d.Servers[i]
}

func (d *Data) camera(id string) *Camera {
	i := slices.IndexFunc(d.Cameras, func(c Camera) bool { return c.ID == id })
	if i < 0 {
		return nil
	}
	return &d.Cameras[i]
}

// AddServer validates s, gives it a free ID and returns the stored value.
func (d *Data) AddServer(s Server) (Server, error) {
	if err := s.setURL(s.URL); err != nil {
		return Server{}, err
	}
	s.Name = strings.TrimSpace(s.Name)
	if s.Name == "" {
		s.Name = ServerDisplayName(s.URL)
	}
	base := SanitizeID(s.Name)
	if s.ID != "" {
		base = SanitizeID(s.ID)
	}
	s.ID = uniqueID(base, func(id string) bool { return d.server(id) != nil })
	d.Servers = append(d.Servers, s)
	return s, nil
}

// RemoveServer deletes a server and, optionally, its cameras.
func (d *Data) RemoveServer(id string, withCameras bool) error {
	if d.server(id) == nil {
		return fmt.Errorf("server %q: %w", id, ErrNotFound)
	}
	d.Servers = slices.DeleteFunc(d.Servers, func(s Server) bool { return s.ID == id })
	if withCameras {
		d.Cameras = slices.DeleteFunc(d.Cameras, func(c Camera) bool { return c.ServerID == id })
	}
	return nil
}

// AddCamera validates cam and returns the stored value. The ID becomes a folder
// name, so it is always sanitized.
func (d *Data) AddCamera(cam Camera) (Camera, error) {
	cam.Stream = strings.TrimSpace(cam.Stream)
	if cam.Stream == "" {
		return Camera{}, fmt.Errorf("stream is required: %w", ErrInvalid)
	}
	if cam.ID == "" {
		cam.ID = cam.Stream
	}
	cam.ID = SanitizeID(cam.ID)
	if cam.Name = strings.TrimSpace(cam.Name); cam.Name == "" {
		cam.Name = prettyCameraName(cam.Stream)
	}
	if d.camera(cam.ID) != nil {
		return Camera{}, fmt.Errorf("camera %q: %w", cam.ID, ErrConflict)
	}
	d.Cameras = append(d.Cameras, cam)
	return cam, nil
}

func (d *Data) RemoveCamera(id string) error {
	if d.camera(id) == nil {
		return fmt.Errorf("camera %q: %w", id, ErrNotFound)
	}
	d.Cameras = slices.DeleteFunc(d.Cameras, func(c Camera) bool { return c.ID == id })
	return nil
}

// Effective resolves a camera against the global defaults.
func (d *Data) Effective(cam Camera) EffectiveCamera {
	def := d.Defaults
	eff := EffectiveCamera{
		Camera:         cam,
		MaxClipSeconds: def.MaxClipSeconds,
		JPEGIntervalMS: def.JPEGIntervalMS,
		JPEGThreshold:  def.JPEGThreshold,
	}
	if s := d.server(cam.ServerID); s != nil {
		eff.Server = *s
	} else if len(d.Servers) > 0 {
		eff.Server = d.Servers[0]
	}
	setIfZero(&eff.DetectStream, cam.Stream)
	setIfZero(&eff.MotionMode, def.MotionMode)
	setIfZero(&eff.Sound, def.Sound)
	setIfZero(&eff.PreBufferSeconds, def.PreBufferSeconds)
	setIfZero(&eff.PostRecordSeconds, def.PostRecordSeconds)
	setIfZero(&eff.BitrateSensitivity, def.BitrateSensitivity)
	setIfZero(&eff.BitrateMinBytes, def.BitrateMinBytes)
	setIfZero(&eff.BitrateConsecutive, def.BitrateConsecutive)
	setIfZero(&eff.JPEGAreaPercent, def.JPEGAreaPercent)
	setIfZero(&eff.LightMotion, def.LightMotion)
	setIfZero(&eff.TimelapseMinutes, def.TimelapseMinutes)
	if cam.Timelapse != nil {
		eff.TakesPictures = *cam.Timelapse
	} else {
		eff.TakesPictures = eff.TimelapseMinutes != TimelapseNever && (eff.MotionMode != ModeLive || slices.ContainsFunc(d.Folders, func(f Folder) bool { return f.ID == cam.ID }))
	}
	return eff
}

func (d Data) clone() Data {
	d.Servers = slices.Clone(d.Servers)
	d.Cameras = slices.Clone(d.Cameras)
	for i := range d.Cameras {
		d.Cameras[i].Zones = slices.Clone(d.Cameras[i].Zones)
	}
	d.Users = slices.Clone(d.Users)
	for i := range d.Users {
		d.Users[i] = d.Users[i].clone()
	}
	d.Folders = slices.Clone(d.Folders)
	d.Notify = d.Notify.clone()
	if d.HAOptions != nil {
		opt := *d.HAOptions
		d.HAOptions = &opt
	}
	return d
}

// writeFile replaces the file atomically. It holds go2rtc passwords, hence 0600.
func writeFile(path string, data Data) error {
	if path == "" {
		return nil
	}
	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return safefile.WriteSync(path, raw, 0o600)
}

func setIfZero[T comparable](v *T, def T) {
	var zero T
	if *v == zero {
		*v = def
	}
}

// OrderCameras puts the given cameras first, in this order. The others follow
// sorted by name.
func (d *Data) OrderCameras(ids []string) {
	for i := range d.Cameras {
		d.Cameras[i].Order = slices.Index(ids, d.Cameras[i].ID) + 1
	}
}
