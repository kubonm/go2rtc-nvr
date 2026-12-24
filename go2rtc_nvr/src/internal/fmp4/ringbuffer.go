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
}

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
	rb.frags = nil
}

func (rb *RingBuffer) Push(f *Fragment) {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	rb.frags = append(rb.frags, f)
	rb.trimLocked()
}

func (rb *RingBuffer) trimLocked() {
	if len(rb.frags) == 0 {
		return
	}
	cutoff := rb.frags[len(rb.frags)-1].WallTime.Add(-rb.maxDuration)

	// Find the latest video keyframe that is at or before cutoff so we keep
	// at least maxDuration while still starting cleanly on a keyframe.
	bestStart := -1
	firstKeyframe := -1
	for i, f := range rb.frags {
		if f.IsVideoKeyframe() {
			if firstKeyframe == -1 {
				firstKeyframe = i
			}
			if !f.WallTime.After(cutoff) {
				bestStart = i
			}
		}
	}

	dropTo := 0
	if bestStart > 0 {
		dropTo = bestStart
	} else if firstKeyframe > 0 {
		dropTo = firstKeyframe
	} else if firstKeyframe == -1 && len(rb.frags) > 300 {
		// Safety cap if a stream sends no keyframes at all.
		dropTo = len(rb.frags) - 300
	}

	if dropTo > 0 {
		rb.frags = slices.Delete(rb.frags, 0, dropTo)
	}
}

// SnapshotFromFirstKeyframe returns all buffered fragments starting at the
// oldest video keyframe in the buffer.
func (rb *RingBuffer) SnapshotFromFirstKeyframe() []*Fragment {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	return rb.fromLocked(slices.IndexFunc(rb.frags, (*Fragment).IsVideoKeyframe))
}

// SnapshotFromLatestKeyframe returns buffered fragments starting at the most
// recent video keyframe, for an instant start of live playback.
func (rb *RingBuffer) SnapshotFromLatestKeyframe() []*Fragment {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	for i := len(rb.frags) - 1; i >= 0; i-- {
		if rb.frags[i].IsVideoKeyframe() {
			return rb.fromLocked(i)
		}
	}
	return nil
}

func (rb *RingBuffer) fromLocked(start int) []*Fragment {
	if start < 0 {
		return nil
	}
	return slices.Clone(rb.frags[start:])
}
