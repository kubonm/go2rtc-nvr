package nvr

import (
	"context"
	"log"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/fmp4"
	"go2rtc-nvr/internal/motion"
)

// go2rtc starts ffmpeg for every snapshot of an H.264 or H.265 stream, which
// costs far more than the whole NVR. Hybrid mode therefore asks for as few as
// possible.
const (
	verifyInterval = 600 * time.Millisecond
	// At the beginning of a motion hardly anybody is in the picture yet, so the
	// thumbnail gets a second chance soon.
	secondLook = 2 * time.Second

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
		w.triggerMotionLocked(motionHit{score: score, ratio: score})
	case !w.verifying && time.Since(w.lastVerify) >= w.verifyIntervalLocked():
		w.verifying, w.lastVerify = true, time.Now()
		w.goLocked(func(ctx context.Context) { w.verifyMotion(ctx, score) })
	}
}

// verifyIntervalLocked saves snapshots while a clip is being recorded: it is
// enough to know in time that the motion goes on.
func (w *CameraWorker) verifyIntervalLocked() time.Duration {
	if w.recorder == nil || !w.quietSince.IsZero() {
		return verifyInterval
	}
	if w.lastVerify.Before(w.recorder.began) {
		return secondLook
	}
	return max(verifyInterval, seconds(w.cfg.PostRecordSeconds)/4)
}

func (w *CameraWorker) fadeMotionLocked() {
	if w.motionActive && time.Since(w.lastMotionAt) > motionHold {
		w.motionActive = false
	}
}

// motionHit is one detected motion with everything that is known about it.
type motionHit struct {
	score  float64
	ratio  float64 // of the bitrate, 0 = not measured
	change motion.Change
	thumb  []byte
}

func (w *CameraWorker) triggerMotionLocked(hit motionHit) {
	w.lastMotionAt = time.Now()
	w.motionActive = true
	w.motionScore = max(w.motionScore, hit.score)
	w.resumeClipLocked()
	if w.recorder != nil {
		w.recorder.note(hit.ratio, hit.change)
		if hit.thumb != nil {
			w.recorder.SetThumb(shot{hit.thumb, w.newInLocked(hit.change.Scene), hit.change.Where})
			if w.told.waiting() {
				tell, picture := w.told, hit.thumb
				w.goLocked(func(context.Context) { tell.picture(picture) })
			}
		}
		return
	}
	if w.lastMotionAt.Before(w.recordRetry) {
		return
	}
	if w.startClipLocked(triggerMotion, hit.score, hit.thumb, w.ring.SnapshotFromFirstKeyframe()) == nil {
		w.recorder.note(hit.ratio, hit.change)
		if hit.thumb != nil {
			w.recorder.empty = hit.change.Before
			w.recorder.SetThumb(shot{hit.thumb, w.newInLocked(hit.change.Scene), hit.change.Where})
		}
	}
}

// newInLocked says how much of the picture is something that was not there before
// the motion. Somebody who has just left changes the picture too, but not here.
func (w *CameraWorker) newInLocked(scene motion.Scene) float64 {
	w.jpegMu.Lock()
	defer w.jpegMu.Unlock()
	return w.jpeg.Compare(w.recorder.empty, scene).Size
}

// endMotionClipLocked closes a clip once nothing moved for the post-record time. A
// new clip would begin with what the ring buffer keeps from before the motion. While
// that reaches back into this clip, it stays open: when something moves again, it
// goes on, instead of a second clip that repeats its end.
func (w *CameraWorker) endMotionClipLocked(now time.Time) {
	if w.recorder == nil || w.manualHold || isContinuous(w.cfg.MotionMode) {
		return
	}
	switch {
	case w.lastMotionAt.IsZero():
	case !w.quietSince.IsZero():
		if w.ring.Since().After(w.quietSince) {
			w.finishClipLocked()
		}
	case now.Sub(w.lastMotionAt) >= seconds(w.cfg.PostRecordSeconds):
		w.motionActive = false
		w.recorder.quiet(w.lastMotionAt)
		w.quietSince = now
		w.changed()
	}
}

// verifyMotion confirms a bitrate anomaly with a fresh frame. When no frame can
// be fetched the anomaly counts as motion: an extra clip is better than a missed
// event.
func (w *CameraWorker) verifyMotion(ctx context.Context, score float64) {
	data, change, err := w.checkFrame(ctx)

	w.mu.Lock()
	defer w.mu.Unlock()
	w.verifying = false
	if ctx.Err() == nil && w.cfg.MotionMode == config.ModeHybrid && (change.Moved || err != nil) {
		w.trustBitrate = w.trustBitrate || change.Moved
		w.triggerMotionLocked(motionHit{score, score, change, data})
	}
}

// checkFrame fetches a frame and compares it with the previous one.
func (w *CameraWorker) checkFrame(ctx context.Context) (data []byte, change motion.Change, err error) {
	data, err = w.fetchJPEG(ctx)
	if err == nil {
		w.jpegMu.Lock()
		change, err = w.jpeg.Observe(data)
		w.jpegMu.Unlock()
	}
	if err != nil {
		data = nil
	}
	if ctx.Err() == nil {
		w.noteDetectError(err)
	}
	return data, change, err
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
		w.history.begin(HistorySnapshot, w.cfg.ID, w.cfg.Name, err.Error())
	} else if msg == "" && w.detectErr != "" {
		w.history.end(HistorySnapshot, w.cfg.ID)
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
	data, change, err := w.checkFrame(ctx)
	if err != nil || ctx.Err() != nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if mode == config.ModeJPEG {
		w.motionScore = change.Area
	}
	lastPoll := w.lastPoll
	w.lastPoll = started
	if change.Moved && w.trustBitrate && w.lastAnomaly.Before(lastPoll) {
		// Something changed since the last check and the bitrate did not show it.
		// It may be long over, so check more often instead of recording now.
		w.trustBitrate = false
		return
	}
	if change.Moved {
		w.triggerMotionLocked(motionHit{score: change.Area, change: change, thumb: data})
	} else {
		w.fadeMotionLocked()
	}
}
