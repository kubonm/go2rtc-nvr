package config

import "strings"

// ServerPatch and CameraPatch carry partial updates: a nil field is left alone.
type ServerPatch struct {
	Name        *string `json:"name"`
	URL         *string `json:"url"`
	Username    *string `json:"username"`
	Password    *string `json:"password"` // empty keeps the stored password
	InsecureTLS *bool   `json:"insecure_tls"`
}

func (p ServerPatch) Apply(s *Server) error {
	setText(&s.Name, p.Name)
	if p.Username != nil {
		if s.Username = strings.TrimSpace(*p.Username); s.Username == "" {
			s.Password = ""
		}
	}
	if p.Password != nil && *p.Password != "" {
		s.Password = *p.Password
	}
	if p.InsecureTLS != nil {
		s.InsecureTLS = *p.InsecureTLS
	}
	if p.URL != nil {
		return s.setURL(*p.URL)
	}
	return nil
}

type CameraPatch struct {
	ServerID           *string  `json:"server_id"`
	Name               *string  `json:"name"`
	Stream             *string  `json:"stream"`
	DetectStream       *string  `json:"detect_stream"`
	Enabled            *bool    `json:"enabled"`
	Color              *string  `json:"color"`
	MotionMode         *string  `json:"motion_mode"`
	LiveOnly           *bool    `json:"live_only"` // turns ModeLive on, or brings back the mode before it
	Sound              *string  `json:"sound"`
	PreBufferSeconds   *int     `json:"pre_buffer_seconds"`
	PostRecordSeconds  *int     `json:"post_record_seconds"`
	BitrateSensitivity *float64 `json:"bitrate_sensitivity"`
	BitrateMinBytes    *int     `json:"bitrate_min_bytes"`
	BitrateConsecutive *int     `json:"bitrate_consecutive"`
	JPEGAreaPercent    *float64 `json:"jpeg_area_percent"`
	MinMotionPercent   *float64 `json:"min_motion_percent"`
	LightMotion        *string  `json:"light_motion"`
	Zones              *[]Zone  `json:"zones"`
	Timelapse          *bool    `json:"timelapse"`
	TimelapseMinutes   *int     `json:"timelapse_minutes"` // decides about Timelapse, too
	TalkStream         *string  `json:"talk_stream"`
	PTZ                *string  `json:"ptz"`
	Recognize          *string  `json:"recognize"`
}

func (p CameraPatch) Apply(c *Camera) {
	setText(&c.ServerID, p.ServerID)
	setText(&c.Name, p.Name)
	setText(&c.Stream, p.Stream)
	set(&c.DetectStream, p.DetectStream)
	set(&c.Enabled, p.Enabled)
	set(&c.Color, p.Color)
	c.setMode(p)
	set(&c.Sound, p.Sound)
	set(&c.PreBufferSeconds, p.PreBufferSeconds)
	set(&c.PostRecordSeconds, p.PostRecordSeconds)
	set(&c.BitrateSensitivity, p.BitrateSensitivity)
	set(&c.BitrateMinBytes, p.BitrateMinBytes)
	set(&c.BitrateConsecutive, p.BitrateConsecutive)
	set(&c.JPEGAreaPercent, p.JPEGAreaPercent)
	set(&c.MinMotionPercent, p.MinMotionPercent)
	set(&c.LightMotion, p.LightMotion)
	set(&c.Zones, p.Zones)
	set(&c.TalkStream, p.TalkStream)
	set(&c.PTZ, p.PTZ)
	set(&c.Recognize, p.Recognize)
	if p.Timelapse != nil {
		c.Timelapse = p.Timelapse
	}
	if p.TimelapseMinutes != nil {
		c.Timelapse, c.TimelapseMinutes = nil, *p.TimelapseMinutes
	}
}

// setMode remembers the mode of the camera while it is only watched.
func (c *Camera) setMode(p CameraPatch) {
	mode := c.MotionMode
	set(&mode, p.MotionMode)
	if p.LiveOnly != nil && *p.LiveOnly {
		mode = ModeLive
	} else if p.LiveOnly != nil && mode == ModeLive {
		mode = c.ModeBefore
	}
	switch {
	case mode != ModeLive:
		c.ModeBefore = ""
	case c.MotionMode != ModeLive:
		c.ModeBefore = c.MotionMode
	}
	c.MotionMode = mode
}

func set[T any](dst *T, v *T) {
	if v != nil {
		*dst = *v
	}
}

// setText ignores blank values: these fields must never become empty.
func setText(dst *string, v *string) {
	if v != nil && strings.TrimSpace(*v) != "" {
		*dst = strings.TrimSpace(*v)
	}
}
