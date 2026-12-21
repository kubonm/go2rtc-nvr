package config

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// MotionMode constants define how a camera triggers recordings.
const (
	ModeBitrate    = "bitrate"    // Pure fMP4 P-frame window anomaly (~0% CPU)
	ModeHybrid     = "hybrid"     // Smart hybrid: P-frame spike triggers JPEG verification + slow CBR backup
	ModeJPEG       = "jpeg"       // Periodic pure-Go JPEG grid diff
	ModeContinuous = "continuous" // Continuous segmented recording
	ModeOff        = "off"        // Live view & manual recording only
)

type Zone struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

type ServerConfig struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	URL         string `json:"url"`
	Username    string `json:"username,omitempty"`
	Password    string `json:"password,omitempty"`
	InsecureTLS bool   `json:"insecure_tls,omitempty"`
}

type DefaultsConfig struct {
	MotionMode         string  `json:"motion_mode"`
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
}

type CameraConfig struct {
	ID                 string  `json:"id"`
	ServerID           string  `json:"server_id"`
	Name               string  `json:"name"`
	Stream             string  `json:"stream"`
	DetectStream       string  `json:"detect_stream,omitempty"`
	Enabled            bool    `json:"enabled"`
	MotionMode         string  `json:"motion_mode,omitempty"`
	PreBufferSeconds   int     `json:"pre_buffer_seconds,omitempty"`
	PostRecordSeconds  int     `json:"post_record_seconds,omitempty"`
	BitrateSensitivity float64 `json:"bitrate_sensitivity,omitempty"`
	BitrateMinBytes    int     `json:"bitrate_min_bytes,omitempty"`
	BitrateConsecutive int     `json:"bitrate_consecutive,omitempty"`
	JPEGAreaPercent    float64 `json:"jpeg_area_percent,omitempty"`
	Zones              []Zone  `json:"zones,omitempty"`
}

type EffectiveCameraConfig struct {
	CameraConfig
	Server             ServerConfig
	MotionMode         string
	PreBufferSeconds   int
	PostRecordSeconds  int
	MaxClipSeconds     int
	BitrateSensitivity float64
	BitrateMinBytes    int
	BitrateConsecutive int
	JPEGIntervalMS     int
	JPEGThreshold      int
	JPEGAreaPercent    float64
}

type Config struct {
	mu            sync.RWMutex
	path          string
	ConfigVersion int            `json:"config_version,omitempty"`
	ServerName    string         `json:"server_name"`
	ListenAddr    string         `json:"listen_addr"`
	DataDir       string         `json:"data_dir"`
	Servers       []ServerConfig `json:"servers"`
	Defaults      DefaultsConfig `json:"defaults"`
	Cameras       []CameraConfig `json:"cameras"`

	// Legacy single-server fields (migrated into Servers on load)
	Go2RTCURL   string `json:"go2rtc_url,omitempty"`
	InsecureTLS bool   `json:"insecure_tls,omitempty"`
}

func DefaultConfig() *Config {
	return &Config{
		ConfigVersion: 3,
		ServerName:    "go2rtc NVR",
		ListenAddr:    ":8090",
		DataDir:       "nvr_data",
		Servers: []ServerConfig{
			{
				ID:   "default",
				Name: "go2rtc",
				URL:  "http://127.0.0.1:1984",
			},
		},
		Defaults: DefaultsConfig{
			MotionMode:         ModeHybrid,
			PreBufferSeconds:   6,
			PostRecordSeconds:  10,
			MaxClipSeconds:     300,
			RetentionDays:      14,
			MaxStorageGB:       50,
			BitrateSensitivity: 1.85,
			BitrateMinBytes:    900,
			BitrateConsecutive: 5,
			JPEGIntervalMS:     2000,
			JPEGThreshold:      20,
			JPEGAreaPercent:    1.0,
		},
		Cameras: []CameraConfig{},
	}
}

func LoadOrCreate(path string) (*Config, bool, error) {
	cfg := DefaultConfig()
	cfg.path = path

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, true, nil
		}
		return nil, false, err
	}

	cfg.ConfigVersion = 0
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, false, fmt.Errorf("parse config %s: %w", path, err)
	}
	cfg.path = path
	prevVer := cfg.ConfigVersion
	cfg.applyMissingDefaults()
	if prevVer < 3 {
		_ = cfg.Save()
	}
	return cfg, false, nil
}

func (c *Config) applyMissingDefaults() {
	def := DefaultConfig().Defaults
	if strings.TrimSpace(c.ServerName) == "" {
		c.ServerName = "go2rtc NVR"
	}
	if c.ListenAddr == "" {
		c.ListenAddr = ":8090"
	}
	if c.DataDir == "" {
		c.DataDir = "nvr_data"
	}

	// Migrate legacy go2rtc_url if Servers is empty.
	if len(c.Servers) == 0 && c.Go2RTCURL != "" {
		u := strings.TrimRight(c.Go2RTCURL, "/")
		c.Servers = []ServerConfig{{
			ID:          "default",
			Name:        serverDisplayName(u),
			URL:         u,
			InsecureTLS: c.InsecureTLS,
		}}
	}
	c.Go2RTCURL = ""
	c.InsecureTLS = false

	for i := range c.Servers {
		c.Servers[i].URL = strings.TrimRight(strings.TrimSpace(c.Servers[i].URL), "/")
		if c.Servers[i].ID == "" {
			c.Servers[i].ID = sanitizeID(c.Servers[i].Name)
		}
		if c.Servers[i].Name == "" {
			c.Servers[i].Name = serverDisplayName(c.Servers[i].URL)
		}
	}

	if len(c.Servers) > 0 {
		defSrvID := c.Servers[0].ID
		for i := range c.Cameras {
			if c.Cameras[i].ServerID == "" {
				c.Cameras[i].ServerID = defSrvID
			}
		}
	}

	if c.ConfigVersion < 2 {
		// One-time upgrade of legacy v1.0-v1.2.3 untouched bitrate threshold defaults
		// to prevent false motion triggers on idle VBR/IR streams.
		if c.Defaults.BitrateSensitivity == 1.45 {
			c.Defaults.BitrateSensitivity = def.BitrateSensitivity
		}
		if c.Defaults.BitrateMinBytes == 500 {
			c.Defaults.BitrateMinBytes = def.BitrateMinBytes
		}
		if c.Defaults.BitrateConsecutive == 2 {
			c.Defaults.BitrateConsecutive = def.BitrateConsecutive
		}
		c.ConfigVersion = 2
	}
	if c.ConfigVersion < 3 {
		// One-time upgrade of legacy untouched default motion mode to verified hybrid.
		if c.Defaults.MotionMode == ModeBitrate || c.Defaults.MotionMode == "" {
			c.Defaults.MotionMode = def.MotionMode
		}
		c.ConfigVersion = 3
	}
	if c.Defaults.MotionMode == "" {
		c.Defaults.MotionMode = def.MotionMode
	}
	if c.Defaults.PreBufferSeconds <= 0 {
		c.Defaults.PreBufferSeconds = def.PreBufferSeconds
	}
	if c.Defaults.PostRecordSeconds <= 0 {
		c.Defaults.PostRecordSeconds = def.PostRecordSeconds
	}
	if c.Defaults.MaxClipSeconds <= 0 {
		c.Defaults.MaxClipSeconds = def.MaxClipSeconds
	}
	if c.Defaults.BitrateSensitivity <= 1.0 {
		c.Defaults.BitrateSensitivity = def.BitrateSensitivity
	}
	if c.Defaults.BitrateMinBytes <= 0 {
		c.Defaults.BitrateMinBytes = def.BitrateMinBytes
	}
	if c.Defaults.BitrateConsecutive <= 0 {
		c.Defaults.BitrateConsecutive = def.BitrateConsecutive
	}
	if c.Defaults.JPEGIntervalMS <= 0 {
		c.Defaults.JPEGIntervalMS = def.JPEGIntervalMS
	}
	if c.Defaults.JPEGThreshold <= 0 {
		c.Defaults.JPEGThreshold = def.JPEGThreshold
	}
	if c.Defaults.JPEGAreaPercent <= 0 {
		c.Defaults.JPEGAreaPercent = def.JPEGAreaPercent
	}
}

func ServerDisplayName(u string) string {
	return serverDisplayName(u)
}

func serverDisplayName(u string) string {
	s := strings.TrimPrefix(u, "https://")
	s = strings.TrimPrefix(s, "http://")
	if idx := strings.IndexByte(s, '/'); idx > 0 {
		s = s[:idx]
	}
	if idx := strings.IndexByte(s, '.'); idx > 0 {
		s = s[:idx]
	}
	if s == "" {
		return "go2rtc"
	}
	return s
}

func (c *Config) Save() error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.saveLocked()
}

func (c *Config) saveLocked() error {
	if c.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(c.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := c.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, c.path)
}

// Snapshot is a lock-free point-in-time copy of Config fields.
type Snapshot struct {
	ConfigVersion int
	ServerName    string
	ListenAddr    string
	DataDir       string
	Servers       []ServerConfig
	Defaults      DefaultsConfig
	Cameras       []CameraConfig
}

func (c *Config) Snapshot() Snapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	srvs := make([]ServerConfig, len(c.Servers))
	copy(srvs, c.Servers)
	cams := make([]CameraConfig, len(c.Cameras))
	copy(cams, c.Cameras)
	return Snapshot{
		ConfigVersion: c.ConfigVersion,
		ServerName:    c.ServerName,
		ListenAddr:    c.ListenAddr,
		DataDir:       c.DataDir,
		Servers:       srvs,
		Defaults:      c.Defaults,
		Cameras:       cams,
	}
}

func (c *Config) ServerByID(id string) (ServerConfig, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, s := range c.Servers {
		if s.ID == id {
			return s, true
		}
	}
	if len(c.Servers) > 0 && id == "" {
		return c.Servers[0], true
	}
	return ServerConfig{}, false
}

func (c *Config) EffectiveCamera(cam CameraConfig) EffectiveCameraConfig {
	c.mu.RLock()
	def := c.Defaults
	var srv ServerConfig
	for _, s := range c.Servers {
		if s.ID == cam.ServerID {
			srv = s
			break
		}
	}
	if srv.URL == "" && len(c.Servers) > 0 {
		srv = c.Servers[0]
	}
	c.mu.RUnlock()

	eff := EffectiveCameraConfig{
		CameraConfig:       cam,
		Server:             srv,
		MotionMode:         def.MotionMode,
		PreBufferSeconds:   def.PreBufferSeconds,
		PostRecordSeconds:  def.PostRecordSeconds,
		MaxClipSeconds:     def.MaxClipSeconds,
		BitrateSensitivity: def.BitrateSensitivity,
		BitrateMinBytes:    def.BitrateMinBytes,
		BitrateConsecutive: def.BitrateConsecutive,
		JPEGIntervalMS:     def.JPEGIntervalMS,
		JPEGThreshold:      def.JPEGThreshold,
		JPEGAreaPercent:    def.JPEGAreaPercent,
	}
	if cam.MotionMode != "" {
		eff.MotionMode = cam.MotionMode
	}
	if cam.PreBufferSeconds > 0 {
		eff.PreBufferSeconds = cam.PreBufferSeconds
	}
	if cam.PostRecordSeconds > 0 {
		eff.PostRecordSeconds = cam.PostRecordSeconds
	}
	if cam.BitrateSensitivity > 1.0 {
		eff.BitrateSensitivity = cam.BitrateSensitivity
	}
	if cam.BitrateMinBytes > 0 {
		eff.BitrateMinBytes = cam.BitrateMinBytes
	}
	if cam.BitrateConsecutive > 0 {
		eff.BitrateConsecutive = cam.BitrateConsecutive
	}
	if cam.JPEGAreaPercent > 0 {
		eff.JPEGAreaPercent = cam.JPEGAreaPercent
	}
	if eff.DetectStream == "" {
		eff.DetectStream = eff.Stream
	}
	return eff
}

func (c *Config) Update(fn func(*Config)) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	fn(c)
	c.applyMissingDefaults()
	return c.saveLocked()
}

func HTTPClient(insecureTLS bool, timeout time.Duration) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.MaxIdleConns = 32
	tr.MaxIdleConnsPerHost = 16
	tr.IdleConnTimeout = 90 * time.Second
	if insecureTLS {
		tr.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: tr,
	}
}

func NewServerRequest(method, fullURL string, srv ServerConfig) (*http.Request, error) {
	user, pass := srv.Username, srv.Password
	cleanURL := fullURL
	if parsed, err := url.Parse(fullURL); err == nil && parsed.User != nil {
		if user == "" && pass == "" {
			user = parsed.User.Username()
			pass, _ = parsed.User.Password()
		}
		parsed.User = nil
		cleanURL = parsed.String()
	}
	req, err := http.NewRequest(method, cleanURL, nil)
	if err != nil {
		return nil, err
	}
	if user != "" || pass != "" {
		req.SetBasicAuth(user, pass)
	}
	return req, nil
}

type go2rtcStreamInfo struct {
	Producers []struct {
		URL    string   `json:"url"`
		Medias []string `json:"medias"`
	} `json:"producers"`
	Consumers []any `json:"consumers"`
}

// DiscoveredStream describes a stream returned by go2rtc /api/streams.
type DiscoveredStream struct {
	Name   string `json:"name"`
	Active bool   `json:"active"`
	HasURL bool   `json:"has_url"`
	URL    string `json:"url,omitempty"`
}

type ServerInfo struct {
	Version string `json:"version"`
	Host    string `json:"host"`
}

// FetchServerStreams queries /api/streams on a specific go2rtc server.
func FetchServerStreams(srv ServerConfig) ([]DiscoveredStream, error) {
	client := HTTPClient(srv.InsecureTLS, 8*time.Second)
	req, err := NewServerRequest(http.MethodGet, srv.URL+"/api/streams", srv)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("go2rtc /api/streams HTTP %d: %s", resp.StatusCode, string(body))
	}

	var raw map[string]go2rtcStreamInfo
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}

	out := make([]DiscoveredStream, 0, len(raw))
	for name, info := range raw {
		ds := DiscoveredStream{
			Name:   name,
			HasURL: len(info.Producers) > 0,
		}
		for _, p := range info.Producers {
			if p.URL != "" && ds.URL == "" {
				ds.URL = p.URL
			}
			if len(p.Medias) > 0 {
				ds.Active = true
			}
		}
		out = append(out, ds)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// TestServer verifies connectivity to a go2rtc server and returns its info + stream count.
func TestServer(srv ServerConfig) (ServerInfo, int, error) {
	client := HTTPClient(srv.InsecureTLS, 6*time.Second)
	req, err := NewServerRequest(http.MethodGet, srv.URL+"/api", srv)
	if err != nil {
		return ServerInfo{}, 0, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return ServerInfo{}, 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return ServerInfo{}, 0, fmt.Errorf("HTTP 401 Unauthorized (check username and password)")
	}
	if resp.StatusCode != http.StatusOK {
		return ServerInfo{}, 0, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var info ServerInfo
	_ = json.NewDecoder(resp.Body).Decode(&info)

	streams, err := FetchServerStreams(srv)
	if err != nil {
		return info, 0, err
	}
	return info, len(streams), nil
}

// DiscoverFromServer discovers cameras on a single go2rtc server and merges new ones.
func (c *Config) DiscoverFromServer(serverID string, autoEnableActive bool) (int, error) {
	srv, ok := c.ServerByID(serverID)
	if !ok {
		return 0, fmt.Errorf("server %q not found", serverID)
	}
	streams, err := FetchServerStreams(srv)
	if err != nil {
		return 0, err
	}

	streamMap := make(map[string]DiscoveredStream, len(streams))
	for _, s := range streams {
		streamMap[s.Name] = s
	}

	added := 0
	err = c.Update(func(cfg *Config) {
		existingStreams := make(map[string]bool)
		existingIDs := make(map[string]bool)
		for _, cam := range cfg.Cameras {
			existingStreams[cam.ServerID+"|"+cam.Stream] = true
			existingIDs[cam.ID] = true
		}

		pairedSD := make(map[string]bool)
		for _, s := range streams {
			if !s.HasURL || strings.HasSuffix(s.Name, "_mic") || strings.HasPrefix(s.URL, "tapo://") {
				continue
			}
			if strings.HasSuffix(s.Name, "_hd_stream") {
				sdName := strings.TrimSuffix(s.Name, "_hd_stream") + "_sd_stream"
				if _, ok := streamMap[sdName]; ok {
					pairedSD[sdName] = true
				}
			} else if strings.HasSuffix(s.Name, "_hd") {
				sdName := strings.TrimSuffix(s.Name, "_hd") + "_sd"
				if _, ok := streamMap[sdName]; ok {
					pairedSD[sdName] = true
				}
			}
		}

		for _, s := range streams {
			if !s.HasURL || strings.HasSuffix(s.Name, "_mic") || strings.HasPrefix(s.URL, "tapo://") {
				continue
			}
			if pairedSD[s.Name] {
				continue
			}

			detectStream := s.Name
			if strings.HasSuffix(s.Name, "_hd_stream") {
				sdName := strings.TrimSuffix(s.Name, "_hd_stream") + "_sd_stream"
				if sd, ok := streamMap[sdName]; ok && sd.HasURL {
					detectStream = sdName
				}
			} else if strings.HasSuffix(s.Name, "_hd") {
				sdName := strings.TrimSuffix(s.Name, "_hd") + "_sd"
				if sd, ok := streamMap[sdName]; ok && sd.HasURL {
					detectStream = sdName
				}
			}

			if existingStreams[srv.ID+"|"+s.Name] {
				continue
			}

			id := sanitizeID(s.Name)
			if existingIDs[id] {
				id = sanitizeID(srv.ID + "_" + s.Name)
			}
			for n := 2; existingIDs[id]; n++ {
				id = fmt.Sprintf("%s_%d", sanitizeID(srv.ID+"_"+s.Name), n)
			}

			enabled := autoEnableActive && (s.Active || streamMap[detectStream].Active)
			cfg.Cameras = append(cfg.Cameras, CameraConfig{
				ID:           id,
				ServerID:     srv.ID,
				Name:         prettyCameraName(s.Name),
				Stream:       s.Name,
				DetectStream: detectStream,
				Enabled:      enabled,
			})
			existingStreams[srv.ID+"|"+s.Name] = true
			existingIDs[id] = true
			added++
		}
	})
	return added, err
}

// DiscoverAllServers discovers cameras from every configured go2rtc server.
func (c *Config) DiscoverAllServers(autoEnableActive bool) (int, error) {
	snap := c.Snapshot()
	if len(snap.Servers) == 0 {
		return 0, fmt.Errorf("no go2rtc servers configured")
	}
	totalAdded := 0
	var firstErr error
	for _, srv := range snap.Servers {
		added, err := c.DiscoverFromServer(srv.ID, autoEnableActive)
		if err != nil && firstErr == nil {
			firstErr = err
		}
		totalAdded += added
	}
	if totalAdded == 0 && firstErr != nil {
		return 0, firstErr
	}
	return totalAdded, nil
}

func SanitizeID(s string) string {
	return sanitizeID(s)
}

func sanitizeID(s string) string {
	s = strings.TrimPrefix(s, "camera.")
	s = strings.TrimSuffix(s, "_hd_stream")
	s = strings.TrimSuffix(s, "_sd_stream")
	s = strings.TrimSuffix(s, "_stream")
	b := strings.Builder{}
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	res := strings.Trim(b.String(), "_-")
	if res == "" {
		return "cam"
	}
	return res
}

func prettyCameraName(s string) string {
	s = strings.TrimPrefix(s, "camera.")
	s = strings.TrimPrefix(s, "tb_kamera_")
	s = strings.TrimPrefix(s, "tb_")
	s = strings.TrimSuffix(s, "_hd_stream")
	s = strings.TrimSuffix(s, "_sd_stream")
	s = strings.TrimSuffix(s, "_hd")
	s = strings.ReplaceAll(s, "_", " ")
	parts := strings.Fields(s)
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	if len(parts) == 0 {
		return "Camera"
	}
	return strings.Join(parts, " ")
}
