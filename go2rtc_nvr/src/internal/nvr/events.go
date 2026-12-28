package nvr

import (
	"sync"
	"time"
)

const (
	EventCameraStatus   = "camera_status"
	EventRecordingSaved = "recording_saved"
	EventRetentionRan   = "retention_ran"
	EventCamerasChanged = "cameras_changed" // turned on or off, renamed, added or removed
	EventSeen           = "seen"            // a user has looked at the events, only for that user
)

// Event is pushed to web clients.
type Event struct {
	Type      string        `json:"type"`
	CameraID  string        `json:"camera_id,omitempty"`
	Camera    *CameraStatus `json:"camera,omitempty"`
	Recording *Recording    `json:"recording,omitempty"`
	Seen      *time.Time    `json:"seen,omitempty"`
	User      string        `json:"-"` // the ID, with EventSeen
}

// broker fans events out to subscribers and drops them for slow ones.
type broker struct {
	mu   sync.Mutex
	subs map[chan Event]struct{}
}

func (b *broker) subscribe() (<-chan Event, func()) {
	ch := make(chan Event, 256)
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.subs == nil {
		b.subs = make(map[chan Event]struct{})
	}
	b.subs[ch] = struct{}{}
	return ch, func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		delete(b.subs, ch)
	}
}

func (b *broker) publish(ev Event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.subs {
		select {
		case ch <- ev:
		default:
		}
	}
}

func (b *broker) active() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.subs) > 0
}
