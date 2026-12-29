package nvr

import (
	"reflect"
	"sync"
	"time"
)

const (
	EventCameraStatus     = "camera_status"
	EventRecordingSaved   = "recording_saved"
	EventRecordingChanged = "recording_changed" // it shows something else than was thought
	EventRetentionRan     = "retention_ran"
	EventCamerasChanged   = "cameras_changed" // turned on or off, renamed, added or removed
	EventSeen             = "seen"            // a user has looked at the events, only for that user
)

// sameState tells whether a user would see any difference between two states of a
// camera. What is measured all the time does not count, as only the window with
// the state of one camera shows it, which asks by itself.
func sameState(a, b CameraStatus) bool {
	for _, st := range []*CameraStatus{&a, &b} {
		st.FPS, st.BitrateKbps, st.LastPBytes, st.BaselinePBytes, st.ThresholdPBytes = 0, 0, 0, 0, 0
		st.MotionScore, st.RecordingSec, st.LastMotionAt = 0, 0, time.Time{}
	}
	return reflect.DeepEqual(a, b)
}

// Event is pushed to web clients.
type Event struct {
	Type      string        `json:"type"`
	CameraID  string        `json:"camera_id,omitempty"`
	Camera    *CameraStatus `json:"camera,omitempty"`
	Recording *Recording    `json:"recording,omitempty"`
	Seen      *time.Time    `json:"seen,omitempty"`
	User      string        `json:"-"` // the ID, with EventSeen
}

// RecordingEvent tells about a clip. Its marks are only for the NVR itself.
func RecordingEvent(kind string, rec Recording) Event {
	rec.Marks = nil
	return Event{Type: kind, CameraID: rec.CameraID, Recording: &rec}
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
