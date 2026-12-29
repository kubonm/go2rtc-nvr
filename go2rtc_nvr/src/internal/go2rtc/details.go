package go2rtc

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"go2rtc-nvr/internal/config"
)

// userAgent makes the NVR recognizable among the viewers of a stream.
const (
	userAgent = "go2rtc-nvr"
	liveAgent = userAgent + " (live)" // for a browser
)

// Track is the picture or the sound of a stream.
type Track struct {
	Kind     string `json:"kind"` // "video" or "audio"
	Codec    string `json:"codec"`
	Profile  string `json:"profile,omitempty"`
	Rate     int    `json:"rate,omitempty"` // samples per second
	Channels int    `json:"channels,omitempty"`
}

// Source is where go2rtc gets a stream from. Addresses and logins stay out.
type Source struct {
	Kind      string  `json:"kind"` // "rtsp", "tapo", "ffmpeg", ...
	Connected bool    `json:"connected"`
	Protocol  string  `json:"protocol,omitempty"`
	Bytes     int64   `json:"bytes"` // received so far
	Tracks    []Track `json:"tracks,omitempty"`
}

// Viewer is somebody who gets the stream from go2rtc.
type Viewer struct {
	Who    string `json:"who"`    // "nvr", "snapshot" for the NVR, "browser", "Home Assistant", ... or ""
	Format string `json:"format"` // "webrtc", "mp4", ...
	Drops  int64  `json:"drops"`  // packets it was too slow for
}

// Details is what go2rtc knows about one stream.
type Details struct {
	Sources []Source `json:"sources"`
	Viewers []Viewer `json:"viewers"`
}

type connection struct {
	Format    string   `json:"format_name"`
	Protocol  string   `json:"protocol"`
	URL       string   `json:"url"`
	UserAgent string   `json:"user_agent"`
	Medias    []string `json:"medias"`
	Recv      int64    `json:"bytes_recv"`
	Receivers []node   `json:"receivers"`
	Senders   []node   `json:"senders"`
}

type node struct {
	Codec codec `json:"codec"`
	Bytes int64 `json:"bytes"`
	Drops int64 `json:"drops"`
}

// codec is an object or, in some versions, a text like "PCMA/8000/1".
type codec struct{ Track }

func (c *codec) UnmarshalJSON(raw []byte) error {
	var text string
	if json.Unmarshal(raw, &text) == nil {
		parts := strings.Split(text, "/")
		c.Codec = parts[0]
		if len(parts) > 1 {
			c.Rate, _ = strconv.Atoi(parts[1])
		}
		if len(parts) > 2 {
			c.Channels, _ = strconv.Atoi(parts[2])
		}
	} else {
		var v struct {
			Name     string      `json:"codec_name"`
			Kind     string      `json:"codec_type"`
			Profile  string      `json:"profile"`
			Rate     json.Number `json:"sample_rate"` // a text since go2rtc 1.11
			Channels int         `json:"channels"`
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil // a newer version may write it in another way
		}
		rate, _ := strconv.Atoi(v.Rate.String())
		c.Track = Track{Kind: v.Kind, Codec: v.Name, Profile: v.Profile, Rate: rate, Channels: v.Channels}
	}
	c.Codec = codecName(c.Codec)
	if c.Kind == "" {
		c.Kind = "audio"
		if strings.HasPrefix(c.Codec, "H.26") || c.Codec == "AV1" || c.Codec == "VP8" || c.Codec == "VP9" || c.Codec == "JPEG" {
			c.Kind = "video"
		}
	}
	return nil
}

// addSound adds the sound that the camera offers and nobody takes, because go2rtc
// lists only what it passes on. A sendonly one is for talking to the camera.
func (s *Source) addSound(medias []string) {
	if slices.ContainsFunc(s.Tracks, func(t Track) bool { return t.Kind == "audio" }) {
		return
	}
	for _, media := range medias { // like "audio, recvonly, PCMA/8000, PCMU/8000"
		parts := strings.Split(media, ", ")
		if len(parts) > 2 && parts[0] == "audio" && parts[1] == "recvonly" {
			var c codec
			if raw, err := json.Marshal(parts[2]); err == nil && c.UnmarshalJSON(raw) == nil {
				c.Kind = "audio"
				s.Tracks = append(s.Tracks, c.Track)
			}
			return
		}
	}
}

// codecName brings the names of FFmpeg and RTP together.
func codecName(name string) string {
	switch strings.ToLower(name) {
	case "h264":
		return "H.264"
	case "h265", "hevc":
		return "H.265"
	case "pcm_alaw", "pcma":
		return "G.711 A-law"
	case "pcm_mulaw", "pcmu":
		return "G.711 µ-law"
	case "aac", "mpeg4-generic":
		return "AAC"
	case "adpcm_g722", "g722":
		return "G.722"
	case "pcm_s16be", "pcm_s16le", "l16", "pcm", "pcml":
		return "PCM"
	case "opus":
		return "Opus"
	case "mjpeg", "jpeg":
		return "JPEG"
	}
	return strings.ToUpper(name)
}

// viewer tells who is behind the name of a program. The NVR itself takes no
// WebRTC, it only arranges it for the browser.
func viewer(agent, format string) string {
	switch {
	case agent == liveAgent, agent == userAgent && format == "webrtc":
		return "browser"
	case agent == userAgent && (format == "keyframe" || format == "mjpeg"):
		return "snapshot"
	}
	for _, known := range [][2]string{
		{userAgent, "nvr"}, {"HomeAssistant", "Home Assistant"}, {"Mozilla", "browser"}, {"Lavf", "FFmpeg"}, {"go2rtc", "go2rtc"},
	} {
		if strings.Contains(agent, known[0]) {
			return known[1]
		}
	}
	return ""
}

// Details describes the given streams of srv. Those it does not have are left out.
func (c *Client) Details(ctx context.Context, srv config.Server, names ...string) (map[string]Details, error) {
	var all map[string]struct {
		Producers []connection `json:"producers"`
		Consumers []connection `json:"consumers"`
	}
	if err := c.getJSON(ctx, srv, "/api/streams", &all); err != nil {
		return nil, err
	}
	out := make(map[string]Details)
	for _, name := range names {
		raw, ok := all[name]
		if !ok {
			continue
		}
		d := Details{Sources: []Source{}, Viewers: []Viewer{}}
		for _, p := range raw.Producers {
			kind, _, _ := strings.Cut(p.URL, ":")
			s := Source{Kind: cmp.Or(kind, p.Format), Connected: len(p.Medias)+len(p.Receivers) > 0, Protocol: p.Protocol, Bytes: p.Recv}
			var sum int64
			for _, r := range p.Receivers {
				s.Tracks = append(s.Tracks, r.Codec.Track)
				sum += r.Bytes
			}
			s.Bytes = max(s.Bytes, sum)
			s.addSound(p.Medias)
			d.Sources = append(d.Sources, s)
		}
		for _, v := range raw.Consumers {
			view := Viewer{Who: viewer(v.UserAgent, v.Format), Format: v.Format}
			for _, s := range v.Senders {
				view.Drops += s.Drops
			}
			d.Viewers = append(d.Viewers, view)
		}
		out[name] = d
	}
	return out, nil
}
