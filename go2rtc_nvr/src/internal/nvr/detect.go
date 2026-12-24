package nvr

import (
	"context"
	"log"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/fmp4"
)

// go2rtc starts ffmpeg for every snapshot of an H.264 or H.265 stream, which
// costs far more than the whole NVR. Hybrid mode therefore asks for as few as
// possible.
const (
	verifyInterval = 600 * time.Millisecond

	// Constant-bitrate cameras hide motion from the bitrate detector, so
	// snapshots are compared in the background as well.
	hybridPollInterval = 4 * time.Second
	// Once the bitrate detector has proved itself on a camera, the background
	// check only makes sure that this is still true.
	trustedPollInterval = 30 * time.Second
)

// detectBitrateLocked watches P-frame sizes. In bitrate mode an anomaly is
// motion; in hybrid mode it only asks for a JPEG check, so encoder spikes
// without a visible change never record.
func (w *CameraWorker) detectBitrateLocked(f *fmp4.Fragment) {
	mode := w.cfg.MotionMode
	if mode != config.ModeBitrate && mode != config.ModeHybrid {
		return
	}
	if f.IsKeyframe {
		w.bitrate.OnKeyframe()
		return
	}
	triggered, score := w.bitrate.Observe(len(f.Mdat))
	w.motionScore = score
	if triggered {
		w.lastAnomaly = time.Now()
	}
	switch {
	case !triggered:
		w.fadeMotionLocked()
	case mode == config.ModeBitrate:
		w.triggerMotionLocked(score, nil)
	case !w.verifying && time.Since(w.lastVerify) >= w.verifyIntervalLocked():
		w.verifying, w.lastVerify = true, time.Now()
		w.goLocked(func(ctx context.Context) { w.verifyMotion(ctx, score) })
	}
}

// verifyIntervalLocked saves snapshots while a clip is being recorded: it is
// enough to know in time that the motion goes on.
func (w *CameraWorker) verifyIntervalLocked() time.Duration {
	if w.recorder == nil {
		return verifyInterval
	}
	return max(verifyInterval, seconds(w.cfg.PostRecordSeconds)/4)
}

func (w *CameraWorker) fadeMotionLocked() {
	if w.motionActive && time.Since(w.lastMotionAt) > motionHold {
		w.motionActive = false
	}
}

func (w *CameraWorker) triggerMotionLocked(score float64, thumb []byte) {
	w.lastMotionAt = time.Now()
	w.motionActive = true
	w.motionScore = max(w.motionScore, score)
	if w.recorder != nil {
		if thumb != nil {
			w.recorder.SetThumb(thumb)
		}
		return
	}
	if w.lastMotionAt.Before(w.recordRetry) {
		return
	}
	_ = w.startClipLocked(triggerMotion, score, thumb, w.ring.SnapshotFromFirstKeyframe())
}

// endMotionClipLocked closes a clip once nothing moved for the post-record time.
func (w *CameraWorker) endMotionClipLocked(now time.Time) {
	if w.recorder == nil || w.manualHold || isContinuous(w.cfg.MotionMode) {
		return
	}
	if !w.lastMotionAt.IsZero() && now.Sub(w.lastMotionAt) >= seconds(w.cfg.PostRecordSeconds) {
		w.motionActive = false
		w.finishClipLocked()
		w.emitStatusLocked()
	}
}

// verifyMotion confirms a bitrate anomaly with a fresh frame. When no frame can
// be fetched the anomaly counts as motion: an extra clip is better than a missed
// event.
func (w *CameraWorker) verifyMotion(ctx context.Context, score float64) {
	data, moved, _, err := w.checkFrame(ctx)

	w.mu.Lock()
	defer w.mu.Unlock()
	w.verifying = false
	if ctx.Err() == nil && w.cfg.MotionMode == config.ModeHybrid && (moved || err != nil) {
		w.trustBitrate = w.trustBitrate || moved
		w.triggerMotionLocked(score, data)
	}
}

// checkFrame fetches a frame and compares it with the previous one.
func (w *CameraWorker) checkFrame(ctx context.Context) (data []byte, moved bool, percent float64, err error) {
	data, err = w.fetchJPEG(ctx)
	if err == nil {
		w.jpegMu.Lock()
		moved, percent, err = w.jpeg.Observe(data)
		w.jpegMu.Unlock()
	}
	if err != nil {
		data = nil
	}
	if ctx.Err() == nil {
		w.noteDetectError(err)
	}
	return data, moved, percent, err
}

func (w *CameraWorker) noteDetectError(err error) {
	msg := ""
	if err != nil {
		msg = "motion detection has no snapshot: " + err.Error()
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if msg != "" && w.detectErr == "" {
		log.Printf("[cam:%s] %s", w.cfg.ID, msg)
	}
	w.detectErr = msg
}

func (w *CameraWorker) jpegPollLoop(ctx context.Context) {
	for {
		w.mu.Lock()
		mode, connected := w.cfg.MotionMode, w.init != nil
		w.mu.Unlock()
		if connected {
			w.pollFrame(ctx, mode)
		}
		interval := w.pollInterval()
		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
		}
	}
}

func (w *CameraWorker) pollInterval() time.Duration {
	w.mu.Lock()
	defer w.mu.Unlock()
	interval := time.Duration(w.cfg.JPEGIntervalMS) * time.Millisecond
	switch {
	case w.cfg.MotionMode != config.ModeHybrid:
		return interval
	case w.trustBitrate:
		return max(interval, trustedPollInterval)
	}
	return max(interval, hybridPollInterval)
}

func (w *CameraWorker) pollFrame(ctx context.Context, mode string) {
	started := time.Now()
	data, moved, percent, err := w.checkFrame(ctx)
	if err != nil || ctx.Err() != nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if mode == config.ModeJPEG {
		w.motionScore = percent
	}
	lastPoll := w.lastPoll
	w.lastPoll = started
	if moved && w.trustBitrate && w.lastAnomaly.Before(lastPoll) {
		// Something changed since the last check and the bitrate did not show it.
		// It may be long over, so check more often instead of recording now.
		w.trustBitrate = false
		return
	}
	if moved {
		w.triggerMotionLocked(percent, data)
	} else {
		w.fadeMotionLocked()
	}
}
