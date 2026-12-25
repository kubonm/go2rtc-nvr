package nvr

import (
	"context"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/go2rtc"
)

// StreamState follows the picture of a camera on its way to the NVR, so that one
// can see where it got stuck.
type StreamState struct {
	Server  string        `json:"server"`
	Version string        `json:"version,omitempty"` // of go2rtc
	Millis  int64         `json:"ms"`                // it took to answer
	Error   string        `json:"error,omitempty"`   // go2rtc does not answer
	Streams []StreamUsage `json:"streams"`
}

// StreamUsage is a stream of go2rtc and what the NVR uses it for.
type StreamUsage struct {
	Name  string `json:"name"`
	Use   string `json:"use"` // "main", "detect" or "talk"
	Found bool   `json:"found"`
	*go2rtc.Details
}

// StreamState asks go2rtc about the streams of a camera.
func (m *Manager) StreamState(ctx context.Context, cameraID string) (StreamState, error) {
	w, err := m.Worker(cameraID)
	if err != nil {
		return StreamState{}, err
	}
	st, talk := w.Status(), w.TalkStream()
	out := StreamState{Server: st.ServerName, Streams: []StreamUsage{{Name: st.Stream, Use: "main"}}}
	if st.DetectStream != "" && st.DetectStream != st.Stream {
		out.Streams = append(out.Streams, StreamUsage{Name: st.DetectStream, Use: "detect"})
	}
	if talk != "" && talk != st.Stream && talk != st.DetectStream {
		out.Streams = append(out.Streams, StreamUsage{Name: talk, Use: "talk"})
	}
	var srv config.Server
	if srv, err = m.cfg.Server(st.ServerID); err != nil {
		out.Error = err.Error()
		return out, nil
	}
	names := make([]string, len(out.Streams))
	for i, s := range out.Streams {
		names[i] = s.Name
	}
	start := time.Now()
	details, err := m.client.Details(ctx, srv, names...)
	out.Millis = time.Since(start).Milliseconds()
	if err != nil {
		out.Error = err.Error()
		return out, nil
	}
	for i := range out.Streams {
		if d, ok := details[out.Streams[i].Name]; ok {
			out.Streams[i].Found, out.Streams[i].Details = true, &d
		}
	}
	if info, err := m.client.Info(ctx, srv); err == nil {
		out.Version = info.Version
	}
	return out, nil
}
