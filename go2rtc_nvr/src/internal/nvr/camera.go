package nvr

import (
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"sync"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/fmp4"
	"go2rtc-nvr/internal/go2rtc"
	"go2rtc-nvr/internal/motion"
)

const (
	minBackoff = 2 * time.Second
	maxBackoff = 30 * time.Second

	telemetryWindow  = 1500 * time.Millisecond
	motionHold       = 2 * time.Second // how long the motion flag stays lit
	recordRetryDelay = 10 * time.Second
)

type CameraStatus struct {
	ID                 string  `json:"id"`
	ServerID           string  `json:"server_id"`
	ServerName         string  `json:"server_name"`
	Name               string  `json:"name"`
	Stream             string  `json:"stream"`
	DetectStream       string  `json:"detect_stream"`
	Enabled            bool    `json:"enabled"`
	Order              int     `json:"order"`
	Color              string  `json:"color,omitempty"`
	MotionMode         string  `json:"motion_mode"`
	PreBufferSeconds   int     `json:"pre_buffer_seconds"`
	PostRecordSeconds  int     `json:"post_record_seconds"`
	BitrateSensitivity float64 `json:"bitrate_sensitivity"`
	MinMotionPercent   float64 `json:"min_motion_percent"`
	Connected          bool    `json:"connected"`
	LastError          string  `json:"last_error,omitempty"`
	Codecs             string  `json:"codecs,omitempty"`
	FPS                float64 `json:"fps"`
	BitrateKbps        float64 `json:"bitrate_kbps"`
	LastPBytes         int     `json:"last_p_bytes"`
	BaselinePBytes     float64 `json:"baseline_p_bytes"`
	ThresholdPBytes    float64 `json:"threshold_p_bytes"`
	MotionScore        float64 `json:"motion_score"`
	MotionActive       bool    `json:"motion_active"`
	Recording          bool    `json:"recording"`
	RecordingTrigger   string  `json:"recording_trigger,omitempty"`
	RecordingSec       float64 `json:"recording_sec,omitempty"`
	recordingSince     time.Time
	ManualHold         bool      `json:"manual_hold"`
	LastMotionAt       time.Time `json:"last_motion_at,omitzero"`
	Timelapse          bool      `json:"timelapse"` // takes a picture every hour
	Talk               bool      `json:"talk"`      // has a speaker
	PTZ                string    `json:"ptz,omitempty"`

	Fast *FastProgress `json:"fast,omitempty"` // while one is running

	Vehicles []Parked `json:"vehicles,omitempty"` // that stand there
}

// CameraWorker keeps one camera connected, detects motion and records clips.
type CameraWorker struct {
	client  *go2rtc.Client
	store   *Store
	changed func()          // the status is another one; must not wait
	saved   func(Recording) // a clip is finished
	history *History        // may be nil
	notify  *Notifier       // may be nil
	look    *recognizer     // may be nil
	told    *announcer      // of the clip that is being recorded

	mu  sync.Mutex
	cfg config.EffectiveCamera

	ctx    context.Context // nil while stopped
	cancel context.CancelFunc
	wg     sync.WaitGroup // stream, detection and thumbnail goroutines
	saving sync.WaitGroup // clips being written or finalized

	init   *fmp4.InitSegment // nil while disconnected
	codecs string
	ring   *fmp4.RingBuffer
	subs   map[*LiveSub]struct{}

	streamErr string
	detectErr string
	recordErr string

	speaker string // stream that takes sound, see findSpeakers

	recorder    *clipRecorder
	recordRetry time.Time
	quietSince  time.Time        // the clip is over unless something moves soon, zero = it goes on
	held        []*fmp4.Fragment // since then
	manualHold  bool

	bitrate      *motion.BitrateDetector
	motionScore  float64
	motionActive bool
	lastMotionAt time.Time
	verifying    bool
	lastVerify   time.Time
	lastAnomaly  time.Time // last time the bitrate detector fired
	lastPoll     time.Time
	trustBitrate bool // the bitrate detector has caught motion on this camera

	jpegMu sync.Mutex // never held together with network or disk I/O
	jpeg   *motion.JPEGDetector

	winStart  time.Time
	winBytes  int
	winFrames int
	fps, kbps float64
}

func NewCameraWorker(cfg config.EffectiveCamera, client *go2rtc.Client, store *Store) *CameraWorker {
	return &CameraWorker{
		client:  client,
		store:   store,
		changed: func() {},
		saved:   func(Recording) {},
		cfg:     cfg,
		ring:    fmp4.NewRingBuffer(seconds(cfg.PreBufferSeconds)),
		subs:    make(map[*LiveSub]struct{}),
		bitrate: motion.NewBitrateDetector(cfg.BitrateSensitivity, cfg.BitrateMinBytes, cfg.BitrateConsecutive),
		jpeg:    motion.NewJPEGDetector(cfg.JPEGThreshold, cfg.JPEGAreaPercent, cfg.MinMotionPercent, cfg.LightMotion == config.SoundOn, cfg.Zones),
	}
}

func (w *CameraWorker) Start() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.ctx != nil || !w.cfg.Enabled || w.cfg.Server.URL == "" || w.cfg.MotionMode == config.ModeLive {
		return
	}
	w.ctx, w.cancel = context.WithCancel(context.Background())
	w.goLocked(w.streamLoop)
	if w.cfg.MotionMode == config.ModeJPEG || w.cfg.MotionMode == config.ModeHybrid {
		w.goLocked(w.jpegPollLoop)
	}
}

// goLocked runs fn in a goroutine that Stop cancels and waits for.
func (w *CameraWorker) goLocked(fn func(context.Context)) {
	if w.ctx == nil {
		return
	}
	ctx := w.ctx
	w.wg.Add(1)
	go func() {
		defer w.wg.Done()
		fn(ctx)
	}()
}

// Stop disconnects the camera and waits until its last clip is saved.
func (w *CameraWorker) Stop() {
	w.mu.Lock()
	if w.ctx != nil {
		w.cancel()
		w.ctx, w.cancel = nil, nil
	}
	w.mu.Unlock()
	w.wg.Wait()

	w.mu.Lock()
	w.disconnectLocked("")
	w.detectErr = ""
	w.history.end(HistoryOffline, w.cfg.ID)
	w.history.end(HistorySnapshot, w.cfg.ID)
	w.manualHold = false
	w.mu.Unlock()
	w.saving.Wait()
}

func (w *CameraWorker) UpdateConfig(cfg config.EffectiveCamera) {
	w.mu.Lock()
	old := w.cfg
	restart := old.Enabled != cfg.Enabled ||
		old.Stream != cfg.Stream ||
		old.DetectStream != cfg.DetectStream ||
		old.MotionMode != cfg.MotionMode ||
		old.Server.URL != cfg.Server.URL ||
		old.Server.Username != cfg.Server.Username ||
		old.Server.Password != cfg.Server.Password ||
		old.Server.InsecureTLS != cfg.Server.InsecureTLS

	w.cfg = cfg
	w.ring.SetMaxDuration(seconds(cfg.PreBufferSeconds))
	w.bitrate.UpdateParams(cfg.BitrateSensitivity, cfg.BitrateMinBytes, cfg.BitrateConsecutive)
	w.mu.Unlock()

	w.jpegMu.Lock()
	if !slices.Equal(old.Zones, cfg.Zones) {
		w.jpeg.Reset()
	}
	w.jpeg.UpdateParams(cfg.JPEGThreshold, cfg.JPEGAreaPercent, cfg.MinMotionPercent, cfg.LightMotion == config.SoundOn, cfg.Zones)
	w.jpegMu.Unlock()

	if restart {
		w.Stop()
		w.Start()
	}
}

// CutClip finishes the clip in progress, for example when storage moves.
func (w *CameraWorker) CutClip() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.finishClipLocked()
}

func (w *CameraWorker) config() config.EffectiveCamera {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.cfg
}

func (w *CameraWorker) Status() CameraStatus {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.statusLocked()
}

func (w *CameraWorker) statusLocked() CameraStatus {
	st := CameraStatus{
		ID:                 w.cfg.ID,
		ServerID:           w.cfg.Server.ID,
		ServerName:         w.cfg.Server.Name,
		Name:               w.cfg.Name,
		Stream:             w.cfg.Stream,
		DetectStream:       w.cfg.DetectStream,
		Enabled:            w.cfg.Enabled,
		Order:              w.cfg.Order,
		MotionMode:         w.cfg.MotionMode,
		PreBufferSeconds:   w.cfg.PreBufferSeconds,
		PostRecordSeconds:  w.cfg.PostRecordSeconds,
		BitrateSensitivity: w.cfg.BitrateSensitivity,
		MinMotionPercent:   w.cfg.MinMotionPercent,
		Connected:          w.init != nil || (w.cfg.Enabled && w.cfg.MotionMode == config.ModeLive), // on demand
		Codecs:             w.codecs,
		FPS:                w.fps,
		BitrateKbps:        w.kbps,
		LastPBytes:         w.bitrate.AverageBytes(),
		BaselinePBytes:     w.bitrate.BaselineBytes(),
		ThresholdPBytes:    w.bitrate.ThresholdBytes(),
		MotionScore:        w.motionScore,
		MotionActive:       w.motionActive,
		ManualHold:         w.manualHold,
		LastMotionAt:       w.lastMotionAt,
		Timelapse:          w.cfg.TakesPictures,
		Talk:               w.talkStreamLocked() != "",
		PTZ:                w.cfg.PTZ,
		Color:              w.cfg.Color,
	}
	for _, msg := range []string{w.streamErr, w.recordErr, w.detectErr} {
		if msg != "" {
			st.LastError = msg
			break
		}
	}
	if w.recorder != nil && w.quietSince.IsZero() {
		st.Recording = true
		st.RecordingTrigger = w.recorder.rec.Trigger
		st.RecordingSec = w.recorder.Duration()
		st.recordingSince = w.recorder.rec.StartTime
	}
	return st
}

// --- Streaming ---

func (w *CameraWorker) streamLoop(ctx context.Context) {
	backoff := minBackoff
	for {
		started := time.Now()
		err := w.consumeStream(ctx)
		if ctx.Err() != nil {
			return
		}
		if time.Since(started) > time.Minute {
			backoff = minBackoff // it worked for a while, so retry quickly
		}

		w.mu.Lock()
		w.disconnectLocked(err.Error())
		w.changed()
		id := w.cfg.ID
		w.history.begin(HistoryOffline, id, w.cfg.Name, err.Error())
		w.mu.Unlock()
		log.Printf("[cam:%s] stream ended (%v), reconnecting in %s", id, err, backoff)

		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, maxBackoff)
	}
}

func (w *CameraWorker) consumeStream(ctx context.Context) error {
	cfg := w.config()
	ms, err := w.client.OpenStream(ctx, cfg.Server, cfg.Stream)
	if err != nil {
		return err
	}
	defer ms.Close()

	w.jpegMu.Lock()
	w.jpeg.Reset()
	w.jpegMu.Unlock()

	w.mu.Lock()
	w.init, w.codecs, w.streamErr = ms.Init, ms.Codecs, ""
	w.winStart, w.winBytes, w.winFrames = time.Now(), 0, 0
	w.bitrate.Reset()
	w.changed()
	w.mu.Unlock()
	w.history.end(HistoryOffline, cfg.ID)
	log.Printf("[cam:%s] connected to %s (%s)", cfg.ID, cfg.Server.Name, ms.Codecs)

	for {
		frag, err := ms.Next()
		if err != nil {
			return err
		}
		w.handleFragment(frag)
	}
}

func (w *CameraWorker) disconnectLocked(reason string) {
	w.finishClipLocked()
	w.ring.Clear()
	w.dropAllSubsLocked()
	w.init, w.streamErr = nil, reason
	w.motionActive, w.fps, w.kbps = false, 0, 0
}

func (w *CameraWorker) handleFragment(f *fmp4.Fragment) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.ring.Push(f)
	w.measureLocked(f)
	for sub := range w.subs {
		sub.send(f)
	}
	w.recordLocked(f)
	if f.IsVideo {
		w.detectBitrateLocked(f)
	}
	w.endMotionClipLocked(f.WallTime)
}

func (w *CameraWorker) measureLocked(f *fmp4.Fragment) {
	w.winBytes += len(f.Moof) + len(f.Mdat)
	if f.IsVideo {
		w.winFrames++
	}
	if elapsed := f.WallTime.Sub(w.winStart); elapsed >= telemetryWindow {
		w.fps = float64(w.winFrames) / elapsed.Seconds()
		w.kbps = float64(w.winBytes) * 8 / 1000 / elapsed.Seconds()
		w.winStart, w.winBytes, w.winFrames = f.WallTime, 0, 0
	}
}

// --- Recording ---

func (w *CameraWorker) recordLocked(f *fmp4.Fragment) {
	if r := w.recorder; r != nil {
		if !w.quietSince.IsZero() {
			w.held = append(w.held, f)
			return
		}
		if f.IsVideoKeyframe() && r.Duration() >= float64(w.cfg.MaxClipSeconds) {
			// Rotate on a keyframe so the next clip continues without gap or overlap.
			trigger, score := r.rec.Trigger, r.rec.MotionScore
			w.finishClipLocked()
			_ = w.startClipLocked(trigger, score, nil, []*fmp4.Fragment{f})
			return
		}
		w.writeLocked(f)
		return
	}
	if !f.IsVideoKeyframe() || f.WallTime.Before(w.recordRetry) {
		return
	}
	// Recordings without a motion trigger resume by themselves after a reconnect.
	switch {
	case w.manualHold:
		_ = w.startClipLocked(triggerManual, 0, nil, w.ring.SnapshotFromFirstKeyframe())
	case isContinuous(w.cfg.MotionMode):
		_ = w.startClipLocked(config.ModeContinuous, 0, nil, w.ring.SnapshotFromFirstKeyframe())
	}
}

func (w *CameraWorker) writeLocked(f *fmp4.Fragment) bool {
	err := w.recorder.Write(f)
	if err != nil {
		w.recordErr = err.Error()
		w.recordRetry = f.WallTime.Add(recordRetryDelay)
		w.finishClipLocked()
		w.changed()
	}
	return err == nil
}

// resumeClipLocked goes on with a clip that was nearly over.
func (w *CameraWorker) resumeClipLocked() {
	if w.quietSince.IsZero() {
		return
	}
	held := w.held
	w.quietSince, w.held = time.Time{}, nil
	w.recorder.quiet(time.Time{}) // it may end for another reason now
	for _, f := range held {
		if !w.writeLocked(f) {
			return
		}
	}
}

func (w *CameraWorker) startClipLocked(trigger string, score float64, thumb []byte, frags []*fmp4.Fragment) error {
	if w.init == nil {
		return ErrStreamNotReady
	}
	if len(frags) == 0 {
		return errors.New("waiting for keyframe")
	}
	id := w.cfg.ID
	tell, ctx := w.announcer(trigger), w.ctx
	extra, shorten := 0, false
	if w.look != nil && trigger == triggerMotion {
		if what := w.look.cfg.Recognition(id); what.Enabled {
			extra, shorten = extraPictures, what.Shorten
		}
	}
	w.saving.Add(1)
	cr, err := startClip(w.store, w.init, clipParams{
		look: func(rec *Recording, pictures []shot, video string) []byte {
			return w.recognize(ctx, rec, pictures, video, tell)
		},
		extra:      extra,
		shorten:    shorten,
		cameraID:   id,
		cameraName: w.cfg.Name,
		trigger:    trigger,
		score:      score,
		thumb:      thumb,
		silent:     w.cfg.Sound == config.SoundOff,
	}, frags, w.clipDone)
	if err != nil {
		w.saving.Done()
		w.recordErr = err.Error()
		w.recordRetry = time.Now().Add(recordRetryDelay)
		if !errors.Is(err, ErrDiskFull) { // logged once by the store
			log.Printf("[cam:%s] cannot start recording: %v", id, err)
			w.history.failed(HistoryRecord, id, w.cfg.Name, err.Error())
		}
		return err
	}
	w.recorder, w.told = cr, tell
	log.Printf("[cam:%s] recording started (%s)", id, trigger)
	if thumb == nil {
		w.goLocked(func(ctx context.Context) {
			data, err := w.fetchJPEG(ctx)
			if err == nil {
				cr.SetThumb(shot{jpeg: data})
			}
			tell.picture(data)
		})
	} else {
		w.goLocked(func(context.Context) { tell.picture(thumb) })
	}
	w.changed()
	return nil
}

func (w *CameraWorker) finishClipLocked() {
	if w.recorder != nil {
		w.recorder.Finish()
		w.recorder = nil
	}
	w.quietSince, w.held = time.Time{}, nil
}

// clipDone runs in the recorder goroutine after the clip hit the disk.
func (w *CameraWorker) clipDone(rec Recording, err error) {
	defer w.saving.Done()
	w.mu.Lock()
	id, name := w.cfg.ID, w.cfg.Name
	if err != nil {
		w.recordErr = err.Error()
	} else {
		w.recordErr = ""
	}
	w.mu.Unlock()

	if err != nil {
		log.Printf("[cam:%s] recording error: %v", id, err)
		w.history.failed(HistoryRecord, id, name, err.Error())
	}
	if rec.ID != "" {
		log.Printf("[cam:%s] recording saved: %s (%.1fs, %d KB)", id, rec.ID, rec.DurationSec, rec.SizeBytes/1024)
		w.saved(rec)
	}
}

// SetManualRecording starts or stops a recording requested by the user.
func (w *CameraWorker) SetManualRecording(active bool) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.cfg.Enabled {
		return fmt.Errorf("camera %s is disabled", w.cfg.Name)
	}
	if active && w.recorder == nil {
		if err := w.startClipLocked(triggerManual, 0, nil, w.ring.SnapshotFromFirstKeyframe()); err != nil {
			return err
		}
	}
	if active {
		w.resumeClipLocked()
	}
	w.manualHold = active
	if !active && w.recorder != nil && w.recorder.rec.Trigger == triggerManual {
		w.finishClipLocked()
	}
	w.changed()
	return nil
}

func (w *CameraWorker) fetchJPEG(ctx context.Context) ([]byte, error) {
	cfg := w.config()
	return w.client.Snapshot(ctx, cfg.Server, cfg.DetectStream, 0)
}

func seconds(n int) time.Duration { return time.Duration(n) * time.Second }
