package nvr

import (
	"errors"

	"go2rtc-nvr/internal/fmp4"
)

var ErrStreamNotReady = errors.New("stream not ready")

// LiveSub is one live viewer fed from the camera's shared stream.
type LiveSub struct {
	C      <-chan []byte
	Codecs string
	Init   []byte

	ch     chan []byte
	rebase fmp4.Rebaser
}

func (s *LiveSub) send(f *fmp4.Fragment) {
	pkt := s.rebase.Packet(f)
	if pkt == nil {
		return
	}
	select {
	case s.ch <- pkt:
	default:
		s.rebase.Resync() // viewer too slow: continue at the next keyframe
	}
}

// SubscribeLive attaches a viewer, starting at the latest keyframe. The returned
// function detaches it.
func (w *CameraWorker) SubscribeLive() (*LiveSub, func(), error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.init == nil {
		return nil, nil, ErrStreamNotReady
	}
	backlog := w.ring.SnapshotFromLatestKeyframe()
	ch := make(chan []byte, len(backlog)+128)
	sub := &LiveSub{C: ch, ch: ch, Codecs: w.codecs, Init: w.init.Raw}
	for _, f := range backlog {
		sub.send(f)
	}
	w.subs[sub] = struct{}{}
	return sub, func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		w.dropSubLocked(sub)
	}, nil
}

func (w *CameraWorker) dropSubLocked(sub *LiveSub) {
	if _, ok := w.subs[sub]; ok {
		delete(w.subs, sub)
		close(sub.ch)
	}
}

func (w *CameraWorker) dropAllSubsLocked() {
	for sub := range w.subs {
		w.dropSubLocked(sub)
	}
}
