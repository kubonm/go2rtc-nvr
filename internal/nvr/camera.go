package nvr

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/fmp4"
	"go2rtc-nvr/internal/motion"
)

type CameraStatus struct {
	ID                 string    `json:"id"`
	ServerID           string    `json:"server_id"`
	ServerName         string    `json:"server_name"`
	Name               string    `json:"name"`
	Stream             string    `json:"stream"`
	DetectStream       string    `json:"detect_stream"`
	Enabled            bool      `json:"enabled"`
	MotionMode         string    `json:"motion_mode"`
	PreBufferSeconds   int       `json:"pre_buffer_seconds"`
	PostRecordSeconds  int       `json:"post_record_seconds"`
	BitrateSensitivity float64   `json:"bitrate_sensitivity"`
	Connected          bool      `json:"connected"`
	LastError          string    `json:"last_error,omitempty"`
	Codecs             string    `json:"codecs,omitempty"`
	FPS                float64   `json:"fps"`
	BitrateKbps        float64   `json:"bitrate_kbps"`
	LastPBytes         int       `json:"last_p_bytes"`
	BaselinePBytes     float64   `json:"baseline_p_bytes"`
	ThresholdPBytes    float64   `json:"threshold_p_bytes"`
	MotionScore        float64   `json:"motion_score"`
	MotionActive       bool      `json:"motion_active"`
	Recording          bool      `json:"recording"`
	RecordingTrigger   string    `json:"recording_trigger,omitempty"`
	RecordingSec       float64   `json:"recording_sec,omitempty"`
	ManualHold         bool      `json:"manual_hold"`
	LastMotionAt       time.Time `json:"last_motion_at,omitempty"`
}

type LiveSub struct {
	C      chan []byte
	Codecs string
	Init   []byte

	seqNum    uint32
	baseDT    map[uint32]uint64
	hasBaseDT map[uint32]bool
	started   bool
}

type CameraWorker struct {
	mu      sync.Mutex
	cfg     config.EffectiveCameraConfig
	client  *http.Client
	jpegCli *http.Client
	store   *Store
	onEvent func(Event)

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	ring       *fmp4.RingBuffer
	bitrateDet *motion.BitrateDetector
	jpegMu     sync.Mutex
	jpegDet    *motion.JPEGDetector

	initSeg *fmp4.InitSegment
	codecs  string

	connected        bool
	lastErr          string
	recorder         *clipRecorder
	manualHold       bool
	lastMotionAt     time.Time
	motionScore      float64
	motionActive     bool
	hybridVerifyBusy bool
	lastHybridVerify time.Time

	// Telemetry window
	winStart  time.Time
	winBytes  int64
	winFrames int
	fps       float64
	kbps      float64

	subs map[*LiveSub]struct{}
}

func NewCameraWorker(
	cfg config.EffectiveCameraConfig,
	streamClient, jpegClient *http.Client,
	store *Store,
	onEvent func(Event),
) *CameraWorker {
	return &CameraWorker{
		cfg:        cfg,
		client:     streamClient,
		jpegCli:    jpegClient,
		store:      store,
		onEvent:    onEvent,
		ring:       fmp4.NewRingBuffer(time.Duration(cfg.PreBufferSeconds) * time.Second),
		bitrateDet: motion.NewBitrateDetector(cfg.BitrateSensitivity, cfg.BitrateMinBytes, cfg.BitrateConsecutive),
		jpegDet:    motion.NewJPEGDetector(cfg.JPEGThreshold, cfg.JPEGAreaPercent, cfg.Zones),
		subs:       make(map[*LiveSub]struct{}),
		winStart:   time.Now(),
	}
}

func (w *CameraWorker) Start() {
	w.mu.Lock()
	if w.cancel != nil {
		w.mu.Unlock()
		return
	}
	w.ctx, w.cancel = context.WithCancel(context.Background())
	cfg := w.cfg
	w.mu.Unlock()

	if !cfg.Enabled || cfg.Server.URL == "" {
		return
	}

	w.wg.Add(1)
	go w.streamLoop(w.ctx)

	if cfg.MotionMode == config.ModeJPEG || cfg.MotionMode == config.ModeHybrid {
		w.wg.Add(1)
		go w.jpegPollLoop(w.ctx)
	}
}

func (w *CameraWorker) Stop() {
	w.mu.Lock()
	cancel := w.cancel
	w.cancel = nil
	w.ctx = nil
	w.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	w.wg.Wait()

	w.mu.Lock()
	w.finishRecorderLocked()
	w.connected = false
	w.closeAllSubsLocked()
	w.mu.Unlock()
}

func (w *CameraWorker) UpdateConfig(cfg config.EffectiveCameraConfig, streamClient, jpegClient *http.Client) {
	w.mu.Lock()
	restartNeeded := w.cfg.Enabled != cfg.Enabled ||
		w.cfg.Stream != cfg.Stream ||
		w.cfg.DetectStream != cfg.DetectStream ||
		w.cfg.MotionMode != cfg.MotionMode ||
		w.cfg.Server.URL != cfg.Server.URL ||
		w.cfg.Server.Username != cfg.Server.Username ||
		w.cfg.Server.Password != cfg.Server.Password ||
		w.cfg.Server.InsecureTLS != cfg.Server.InsecureTLS

	w.cfg = cfg
	w.client = streamClient
	w.jpegCli = jpegClient
	w.ring.SetMaxDuration(time.Duration(cfg.PreBufferSeconds) * time.Second)
	w.bitrateDet.UpdateParams(cfg.BitrateSensitivity, cfg.BitrateMinBytes, cfg.BitrateConsecutive)
	w.jpegMu.Lock()
	w.jpegDet.UpdateParams(cfg.JPEGThreshold, cfg.JPEGAreaPercent, cfg.Zones)
	w.jpegMu.Unlock()
	w.mu.Unlock()

	if restartNeeded {
		w.Stop()
		w.Start()
	}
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
		MotionMode:         w.cfg.MotionMode,
		PreBufferSeconds:   w.cfg.PreBufferSeconds,
		PostRecordSeconds:  w.cfg.PostRecordSeconds,
		BitrateSensitivity: w.cfg.BitrateSensitivity,
		Connected:          w.connected,
		LastError:          w.lastErr,
		Codecs:             w.codecs,
		FPS:                w.fps,
		BitrateKbps:        w.kbps,
		LastPBytes:         w.bitrateDet.LastBytes(),
		BaselinePBytes:     w.bitrateDet.BaselineBytes(),
		ThresholdPBytes:    w.bitrateDet.ThresholdBytes(),
		MotionScore:        w.motionScore,
		MotionActive:       w.motionActive,
		ManualHold:         w.manualHold,
		LastMotionAt:       w.lastMotionAt,
	}
	if w.recorder != nil {
		st.Recording = true
		st.RecordingTrigger = w.recorder.trigger
		st.RecordingSec = w.recorder.DurationSeconds()
	}
	return st
}

func (w *CameraWorker) SetManualRecording(active bool) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.cfg.Enabled {
		return fmt.Errorf("camera %s is disabled", w.cfg.Name)
	}
	w.manualHold = active
	if active {
		if w.recorder == nil {
			if err := w.startRecorderLocked("manual", 0, nil); err != nil {
				w.manualHold = false
				return err
			}
			w.emitStatusLocked()
			if w.ctx != nil {
				go w.captureThumbAsync(w.ctx, w.recorder)
			}
		}
	} else {
		if w.recorder != nil && w.recorder.trigger == "manual" {
			w.finishRecorderLocked()
			w.emitStatusLocked()
		}
	}
	return nil
}

func (w *CameraWorker) SubscribeLive() (*LiveSub, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.initSeg == nil || w.codecs == "" {
		return nil, fmt.Errorf("stream not ready")
	}
	sub := &LiveSub{
		C:         make(chan []byte, 64),
		Codecs:    w.codecs,
		Init:      w.initSeg.Raw,
		baseDT:    make(map[uint32]uint64),
		hasBaseDT: make(map[uint32]bool),
	}
	for _, frag := range w.ring.SnapshotFromLatestKeyframe() {
		w.sendFragToSub(sub, frag)
	}
	w.subs[sub] = struct{}{}
	return sub, nil
}

func (w *CameraWorker) UnsubscribeLive(sub *LiveSub) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, ok := w.subs[sub]; ok {
		delete(w.subs, sub)
		close(sub.C)
	}
}

func (w *CameraWorker) closeAllSubsLocked() {
	for sub := range w.subs {
		delete(w.subs, sub)
		close(sub.C)
	}
}

func (w *CameraWorker) sendFragToSub(sub *LiveSub, frag *fmp4.Fragment) {
	if !sub.started {
		if !frag.IsVideo || !frag.IsKeyframe {
			return
		}
		sub.started = true
	}
	if !sub.hasBaseDT[frag.TrackID] {
		sub.baseDT[frag.TrackID] = frag.DecodeTime
		sub.hasBaseDT[frag.TrackID] = true
	}
	var rebasedDT uint64
	if frag.DecodeTime >= sub.baseDT[frag.TrackID] {
		rebasedDT = frag.DecodeTime - sub.baseDT[frag.TrackID]
	}
	sub.seqNum++
	moof := fmp4.RewriteMoof(frag.Moof, sub.seqNum, rebasedDT)
	pkt := make([]byte, len(moof)+len(frag.Mdat))
	copy(pkt, moof)
	copy(pkt[len(moof):], frag.Mdat)

	select {
	case sub.C <- pkt:
	default:
	}
}

func (w *CameraWorker) streamLoop(ctx context.Context) {
	defer w.wg.Done()
	backoff := 2 * time.Second

	for {
		if ctx.Err() != nil {
			return
		}
		err := w.consumeStream(ctx)
		if ctx.Err() != nil {
			return
		}

		w.mu.Lock()
		w.connected = false
		if err != nil {
			w.lastErr = err.Error()
		}
		w.finishRecorderLocked()
		w.ring.Clear()
		w.initSeg = nil
		w.closeAllSubsLocked()
		w.emitStatusLocked()
		w.mu.Unlock()

		w.jpegMu.Lock()
		w.jpegDet.Reset()
		w.jpegMu.Unlock()

		log.Printf("[cam:%s] stream ended (%v), reconnecting in %s", w.cfg.ID, err, backoff)
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		if backoff < 20*time.Second {
			backoff *= 2
		}
	}
}

func (w *CameraWorker) consumeStream(ctx context.Context) error {
	w.mu.Lock()
	srv := w.cfg.Server
	streamName := w.cfg.Stream
	cli := w.client
	w.mu.Unlock()

	streamURL := fmt.Sprintf("%s/api/stream.mp4?src=%s", srv.URL, url.QueryEscape(streamName))
	req, err := config.NewServerRequest(http.MethodGet, streamURL, srv)
	if err != nil {
		return err
	}
	req = req.WithContext(ctx)

	resp, err := cli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("go2rtc HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	ct := resp.Header.Get("Content-Type")
	if ct == "" {
		ct = `video/mp4; codecs="avc1.4D0028"`
	}

	br := bufio.NewReaderSize(resp.Body, 64*1024)
	initSeg, err := fmp4.ReadInitSegment(br)
	if err != nil {
		return fmt.Errorf("read init segment: %w", err)
	}

	w.mu.Lock()
	w.initSeg = initSeg
	w.codecs = ct
	w.connected = true
	w.lastErr = ""
	w.winStart = time.Now()
	w.winBytes = 0
	w.winFrames = 0
	w.bitrateDet.Reset()
	w.jpegDet.Reset()
	w.emitStatusLocked()
	w.mu.Unlock()

	log.Printf("[cam:%s] connected to %s (%s)", w.cfg.ID, srv.Name, ct)

	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		name, moof, err := fmp4.ReadBox(br)
		if err != nil {
			return err
		}
		if name != "moof" {
			continue
		}
		mname, mdat, err := fmp4.ReadBox(br)
		if err != nil {
			return err
		}
		if mname != "mdat" {
			continue
		}

		now := time.Now()
		frag, err := fmp4.ParseFragment(moof, mdat, initSeg, now)
		if err != nil {
			continue
		}
		w.handleFragment(frag)
	}
}

func (w *CameraWorker) handleFragment(frag *fmp4.Fragment) {
	w.ring.Push(frag)

	w.mu.Lock()
	w.winBytes += int64(len(frag.Moof) + len(frag.Mdat))
	if frag.IsVideo {
		w.winFrames++
	}
	if elapsed := time.Since(w.winStart).Seconds(); elapsed >= 1.5 {
		w.fps = float64(w.winFrames) / elapsed
		w.kbps = (float64(w.winBytes) * 8.0) / (elapsed * 1000.0)
		w.winStart = frag.WallTime
		w.winBytes = 0
		w.winFrames = 0
	}

	for sub := range w.subs {
		w.sendFragToSub(sub, frag)
	}

	mode := w.cfg.MotionMode
	maxClip := time.Duration(w.cfg.MaxClipSeconds) * time.Second
	postDur := time.Duration(w.cfg.PostRecordSeconds) * time.Second

	if w.recorder != nil {
		if err := w.recorder.WriteFragment(frag); err != nil {
			log.Printf("[cam:%s] write fragment error: %v", w.cfg.ID, err)
			w.finishRecorderLocked()
		} else if frag.IsVideo && frag.IsKeyframe && w.recorder.DurationSeconds() >= maxClip.Seconds() {
			trigger := w.recorder.trigger
			score := w.recorder.motionScore
			w.finishRecorderLocked()
			if err := w.startRecorderLocked(trigger, score, nil); err == nil && w.ctx != nil {
				go w.captureThumbAsync(w.ctx, w.recorder)
			}
		}
	}

	if mode == config.ModeContinuous && w.recorder == nil && frag.IsVideo && frag.IsKeyframe {
		if err := w.startRecorderLocked("continuous", 0, nil); err == nil {
			w.emitStatusLocked()
			if w.ctx != nil {
				go w.captureThumbAsync(w.ctx, w.recorder)
			}
		}
	}

	// Fast zero-CPU GOP-aware P-frame anomaly detection.
	// Bitrate mode triggers directly; Hybrid mode triggers an instant JPEG pixel
	// verification so encoder/VBR bitrate spikes without visual change never record.
	if frag.IsVideo && (mode == config.ModeBitrate || mode == config.ModeHybrid) {
		if frag.IsKeyframe {
			w.bitrateDet.OnKeyframe()
		} else {
			triggered, score := w.bitrateDet.Observe(len(frag.Mdat))
			w.motionScore = score
			if triggered {
				if mode == config.ModeBitrate {
					w.triggerMotionLocked(score, nil)
				} else {
					w.scheduleHybridVerifyLocked(score)
				}
			} else if w.motionActive && time.Since(w.lastMotionAt) > 2*time.Second {
				w.motionActive = false
			}
		}
	}

	if w.recorder != nil && !w.manualHold && mode != config.ModeContinuous {
		if !w.lastMotionAt.IsZero() && frag.WallTime.Sub(w.lastMotionAt) >= postDur {
			w.motionActive = false
			w.finishRecorderLocked()
			w.emitStatusLocked()
		}
	}
	w.mu.Unlock()
}

func (w *CameraWorker) triggerMotionLocked(score float64, thumb []byte) {
	w.lastMotionAt = time.Now()
	w.motionActive = true
	if score > w.motionScore {
		w.motionScore = score
	}
	if w.recorder == nil {
		if err := w.startRecorderLocked("motion", score, thumb); err == nil {
			w.emitStatusLocked()
			if len(thumb) == 0 && w.ctx != nil {
				go w.captureThumbAsync(w.ctx, w.recorder)
			}
		}
	} else if len(thumb) > 0 && !w.recorder.hasThumb {
		w.recorder.SetThumb(thumb)
	}
}

func (w *CameraWorker) startRecorderLocked(trigger string, score float64, thumb []byte) error {
	if w.initSeg == nil {
		return fmt.Errorf("stream not initialized")
	}
	pre := w.ring.SnapshotFromFirstKeyframe()
	if len(pre) == 0 {
		return fmt.Errorf("waiting for keyframe")
	}
	cr, err := startClipRecorder(w.store, w.initSeg, w.cfg.ID, w.cfg.Name, trigger, score, pre, thumb)
	if err != nil {
		return err
	}
	w.recorder = cr
	log.Printf("[cam:%s] recording started (trigger=%s, pre=%d frags)", w.cfg.ID, trigger, len(pre))
	return nil
}

func (w *CameraWorker) finishRecorderLocked() {
	if w.recorder == nil {
		return
	}
	cr := w.recorder
	w.recorder = nil
	rec, err := cr.Finish()
	if err != nil {
		log.Printf("[cam:%s] finish recording error: %v", w.cfg.ID, err)
		return
	}
	log.Printf("[cam:%s] recording saved: %s (%.1fs, %d KB)", w.cfg.ID, rec.ID, rec.DurationSec, rec.SizeBytes/1024)
	if w.onEvent != nil {
		w.onEvent(Event{Type: "recording_saved", CameraID: w.cfg.ID, Recording: &rec})
	}
}

func (w *CameraWorker) fetchJPEG(ctx context.Context) ([]byte, error) {
	w.mu.Lock()
	stream := w.cfg.DetectStream
	srv := w.cfg.Server
	cli := w.jpegCli
	w.mu.Unlock()

	u := fmt.Sprintf("%s/api/frame.jpeg?src=%s", srv.URL, url.QueryEscape(stream))
	req, err := config.NewServerRequest(http.MethodGet, u, srv)
	if err != nil {
		return nil, err
	}
	req = req.WithContext(ctx)

	resp, err := cli.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("frame.jpeg HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8*1024*1024))
}

func (w *CameraWorker) observeJPEG(data []byte) (bool, float64, error) {
	w.jpegMu.Lock()
	defer w.jpegMu.Unlock()
	return w.jpegDet.Observe(data)
}

func (w *CameraWorker) scheduleHybridVerifyLocked(bitrateScore float64) {
	if w.ctx == nil || w.ctx.Err() != nil || w.hybridVerifyBusy || time.Since(w.lastHybridVerify) < 600*time.Millisecond {
		return
	}
	ctx := w.ctx
	w.hybridVerifyBusy = true
	w.lastHybridVerify = time.Now()
	w.wg.Add(1)
	go w.verifyHybridMotion(ctx, bitrateScore)
}

func (w *CameraWorker) verifyHybridMotion(ctx context.Context, bitrateScore float64) {
	defer w.wg.Done()
	defer func() {
		w.mu.Lock()
		w.hybridVerifyBusy = false
		w.mu.Unlock()
	}()

	data, err := w.fetchJPEG(ctx)
	if err != nil || len(data) == 0 || ctx.Err() != nil {
		return
	}
	ok, _, derr := w.observeJPEG(data)
	if derr != nil || ctx.Err() != nil || !ok {
		return
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	if ctx.Err() != nil || w.cfg.MotionMode != config.ModeHybrid {
		return
	}
	w.triggerMotionLocked(bitrateScore, data)
}

func (w *CameraWorker) captureThumbAsync(ctx context.Context, target *clipRecorder) {
	if ctx == nil || target == nil {
		return
	}
	data, err := w.fetchJPEG(ctx)
	if err != nil || len(data) == 0 {
		return
	}
	w.mu.Lock()
	if w.recorder == target {
		target.SetThumb(data)
	} else {
		target.SetThumb(data)
		w.store.MarkThumb(target.recID, target.relStem+".jpg")
	}
	w.mu.Unlock()
}

func (w *CameraWorker) jpegPollLoop(ctx context.Context) {
	defer w.wg.Done()
	for {
		w.mu.Lock()
		mode := w.cfg.MotionMode
		interval := time.Duration(w.cfg.JPEGIntervalMS) * time.Millisecond
		if mode == config.ModeHybrid && interval < 4000*time.Millisecond {
			interval = 4000 * time.Millisecond
		}
		if interval < 500*time.Millisecond {
			interval = 500 * time.Millisecond
		}
		w.mu.Unlock()

		data, err := w.fetchJPEG(ctx)
		if err == nil && len(data) > 0 {
			ok, pct, derr := w.observeJPEG(data)
			if derr == nil {
				w.mu.Lock()
				if mode == config.ModeJPEG {
					w.motionScore = pct
				}
				if ok {
					score := pct
					if mode == config.ModeHybrid && w.motionScore > score {
						score = w.motionScore
					}
					w.triggerMotionLocked(score, data)
				} else if mode == config.ModeJPEG && w.motionActive && time.Since(w.lastMotionAt) > 2*time.Second {
					w.motionActive = false
				}
				w.mu.Unlock()
			}
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
		}
	}
}

func (w *CameraWorker) emitStatusLocked() {
	if w.onEvent == nil {
		return
	}
	st := w.statusLocked()
	w.onEvent(Event{Type: "camera_status", CameraID: w.cfg.ID, Camera: &st})
}
