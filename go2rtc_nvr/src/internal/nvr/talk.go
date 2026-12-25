package nvr

import (
	"strings"
	"time"

	"go2rtc-nvr/internal/config"
)

const talkInterval = 5 * time.Minute

// talkLoop finds out which cameras have a speaker that go2rtc can reach.
func (m *Manager) talkLoop() {
	ticker := time.NewTicker(talkInterval)
	defer ticker.Stop()
	for wait := time.After(5 * time.Second); ; { // the cameras connect first
		select {
		case <-m.ctx.Done():
			return
		case <-wait:
		case <-ticker.C:
		case <-m.talkCheck:
		}
		m.findSpeakers()
	}
}

func (m *Manager) findSpeakers() {
	servers := make(map[string]map[string]config.Stream)
	for _, srv := range m.cfg.Snapshot().Servers {
		streams, err := m.client.Streams(m.ctx, srv)
		if err != nil {
			continue // what was found before stays
		}
		byName := make(map[string]config.Stream, len(streams))
		for _, s := range streams {
			byName[s.Name] = s
		}
		servers[srv.ID] = byName
	}
	for _, w := range m.list() {
		w.mu.Lock()
		if streams := servers[w.cfg.Server.ID]; streams != nil {
			w.speaker = speakerStream(w.cfg.Camera, streams, w.speaker)
		}
		w.mu.Unlock()
	}
}

// speakerStream returns the stream that takes sound for the camera, or "". Only
// a connected camera tells go2rtc whether it has a speaker, so what is known
// from before counts as long as the stream exists.
func speakerStream(cam config.Camera, streams map[string]config.Stream, known string) string {
	names := []string{cam.Stream, cam.DetectStream}
	for _, name := range names {
		if streams[name].TwoWay {
			return name
		}
	}
	// Tapo cameras need a source of their own for it, by convention called _mic.
	base := strings.TrimSuffix(cam.Stream, "_stream")
	for _, name := range []string{base + "_mic", strings.TrimSuffix(strings.TrimSuffix(base, "_hd"), "_sd") + "_mic"} {
		if _, ok := streams[name]; ok {
			return name
		}
	}
	if _, ok := streams[known]; ok && (known == cam.Stream || known == cam.DetectStream) {
		return known
	}
	return ""
}

// TalkStream returns the stream to which sound for the speaker of the camera is
// sent, or "" when there is none.
func (w *CameraWorker) TalkStream() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.talkStreamLocked()
}

func (w *CameraWorker) talkStreamLocked() string {
	switch {
	case !w.cfg.Enabled || w.cfg.TalkStream == config.TalkOff:
		return ""
	case w.cfg.TalkStream != "":
		return w.cfg.TalkStream
	}
	return w.speaker
}
