package fmp4

import (
	"slices"
	"sync"
	"time"
)

// RingBuffer retains recent fMP4 fragments aligned to a video keyframe boundary
// so pre-motion buffers and instant live playback always begin cleanly.
type RingBuffer struct {
	mu          sync.Mutex
	maxDuration time.Duration
	frags       []*Fragment
	keys        []int // where the video keyframes are in frags
}

// maxWithoutKey fragments are kept of a stream that sends no keyframes at all.
const maxWithoutKey = 300

func NewRingBuffer(maxDuration time.Duration) *RingBuffer {
	if maxDuration <= 0 {
		maxDuration = 6 * time.Second
	}
	return &RingBuffer{
		maxDuration: maxDuration,
	}
}

func (rb *RingBuffer) SetMaxDuration(d time.Duration) {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	if d > 0 {
		rb.maxDuration = d
		rb.trimLocked()
	}
}

func (rb *RingBuffer) Clear() {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	rb.frags, rb.keys = nil, nil
}

// Since is when the oldest kept fragment came, zero without any.
func (rb *RingBuffer) Since() time.Time {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	if len(rb.frags) == 0 {
		return time.Time{}
	}
	return rb.frags[0].WallTime
}

func (rb *RingBuffer) Push(f *Fragment) {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	if f.IsVideoKeyframe() {
		rb.keys = append(rb.keys, len(rb.frags))
	}
	rb.frags = append(rb.frags, f)
	rb.trimLocked()
}

// trimLocked drops everything before the latest keyframe that is old enough, so
// at least maxDuration stays and still begins cleanly.
func (rb *RingBuffer) trimLocked() {
	n := len(rb.frags)
	if n == 0 {
		return
	}
	if len(rb.keys) == 0 {
		if n > maxWithoutKey {
			rb.dropLocked(n - maxWithoutKey)
		}
		return
	}
	cutoff := rb.frags[n-1].WallTime.Add(-rb.maxDuration)
	start := 0
	for start+1 < len(rb.keys) && !rb.frags[rb.keys[start+1]].WallTime.After(cutoff) {
		start++
	}
	rb.dropLocked(rb.keys[start])
}

func (rb *RingBuffer) dropLocked(n int) {
	if n == 0 {
		return
	}
	rb.frags = slices.Delete(rb.frags, 0, n)
	rb.keys = slices.DeleteFunc(rb.keys, func(at int) bool { return at < n })
	for i := range rb.keys {
		rb.keys[i] -= n
	}
}

// SnapshotFromFirstKeyframe returns all buffered fragments starting at the
// oldest video keyframe in the buffer.
func (rb *RingBuffer) SnapshotFromFirstKeyframe() []*Fragment {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	if len(rb.keys) == 0 {
		return nil
	}
	return slices.Clone(rb.frags[rb.keys[0]:])
}

// SnapshotFromLatestKeyframe returns buffered fragments starting at the most
// recent video keyframe, for an instant start of live playback.
func (rb *RingBuffer) SnapshotFromLatestKeyframe() []*Fragment {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	if len(rb.keys) == 0 {
		return nil
	}
	return slices.Clone(rb.frags[rb.keys[len(rb.keys)-1]:])
}
