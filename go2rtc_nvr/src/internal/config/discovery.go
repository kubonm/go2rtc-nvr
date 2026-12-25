package config

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Stream describes a stream configured on a go2rtc server.
type Stream struct {
	Name   string `json:"name"`
	Active bool   `json:"active"`
	HasURL bool   `json:"has_url"`
	TwoWay bool   `json:"two_way"` // takes sound for the speaker of the camera
	// URL often contains camera credentials, so it never leaves the backend.
	URL string `json:"-"`
}

func (s Stream) recordable() bool {
	return s.HasURL && !strings.HasSuffix(s.Name, "_mic") && !strings.HasPrefix(s.URL, "tapo://")
}

// MergeStreams adds a camera for every recordable stream that has none yet and
// returns how many were added. HD streams with an SD twin become one camera that
// records HD and detects motion on SD.
func (d *Data) MergeStreams(serverID string, streams []Stream, enableActive bool) int {
	byName := make(map[string]Stream, len(streams))
	for _, s := range streams {
		if s.recordable() {
			byName[s.Name] = s
		}
	}
	isTwin := make(map[string]bool)
	for name := range byName {
		if sd, ok := byName[sdTwin(name)]; ok {
			isTwin[sd.Name] = true
		}
	}
	known := make(map[string]bool)
	for _, cam := range d.Cameras {
		if cam.ServerID == serverID {
			known[cam.Stream] = true
		}
	}

	added := 0
	for _, s := range streams {
		if !s.recordable() || isTwin[s.Name] || known[s.Name] {
			continue
		}
		detect := s
		if sd, ok := byName[sdTwin(s.Name)]; ok {
			detect = sd
		}
		taken := func(id string) bool { return d.camera(id) != nil }
		id := SanitizeID(s.Name)
		if taken(id) {
			id = uniqueID(SanitizeID(serverID+"_"+s.Name), taken)
		}
		d.Cameras = append(d.Cameras, Camera{
			ID:           id,
			ServerID:     serverID,
			Name:         prettyCameraName(s.Name),
			Stream:       s.Name,
			DetectStream: detect.Name,
			Enabled:      enableActive && (s.Active || detect.Active),
		})
		known[s.Name] = true
		added++
	}
	return added
}

// sdTwin returns the low-resolution sibling name of an HD stream, or "".
func sdTwin(name string) string {
	for _, suffix := range []string{"_stream", ""} {
		if base, ok := strings.CutSuffix(name, "_hd"+suffix); ok {
			return base + "_sd" + suffix
		}
	}
	return ""
}

func prettyCameraName(s string) string {
	for _, prefix := range []string{"camera.", "tb_kamera_", "tb_"} {
		s = strings.TrimPrefix(s, prefix)
	}
	for _, suffix := range []string{"_hd_stream", "_sd_stream", "_hd"} {
		s = strings.TrimSuffix(s, suffix)
	}
	words := strings.Fields(strings.ReplaceAll(s, "_", " "))
	for i, w := range words {
		r, size := utf8.DecodeRuneInString(w)
		words[i] = string(unicode.ToUpper(r)) + w[size:]
	}
	if len(words) == 0 {
		return "Camera"
	}
	return strings.Join(words, " ")
}
