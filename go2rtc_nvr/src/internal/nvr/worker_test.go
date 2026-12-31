package nvr

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"testing"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/fmp4"
	"go2rtc-nvr/internal/go2rtc"
	"go2rtc-nvr/internal/motion"
	"go2rtc-nvr/internal/testmedia"
)

type rig struct {
	*CameraWorker
	fake  *testmedia.Go2RTC
	store *Store
}

func newRig(t *testing.T, mode string, tweak func(*config.EffectiveCamera)) rig {
	t.Helper()
	fake := testmedia.NewGo2RTC(t)
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	d := config.New().Snapshot()
	eff := d.Effective(config.Camera{ID: "cam1", Name: "Yard", Stream: "yard", Enabled: true, MotionMode: mode})
	eff.Server = config.Server{ID: "s", Name: "s", URL: fake.URL}
	eff.PostRecordSeconds = 1
	eff.PreBufferSeconds = 1
	if tweak != nil {
		tweak(&eff)
	}
	w := NewCameraWorker(eff, go2rtc.NewClient(), store)
	w.Start()
	t.Cleanup(w.Stop)
	r := rig{w, fake, store}
	eventually(t, "camera to connect", func() bool { return w.Status().Connected })
	return r
}

func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s", what)
}

// learnBitrate waits until the detector knows the usual size of frames.
func (r rig) learnBitrate(t *testing.T) {
	t.Helper()
	eventually(t, "the usual size of frames", func() bool {
		r.mu.Lock()
		defer r.mu.Unlock()
		return r.motionScore > 0 // it is measured only after enough of them
	})
}

func (r rig) clips() []Recording { return r.store.List(RecordingFilter{}) }

func TestManualRecordingIsPlayable(t *testing.T) {
	t.Parallel()
	r := newRig(t, config.ModeOff, nil)
	eventually(t, "recording to start", func() bool { return r.SetManualRecording(true) == nil })
	eventually(t, "some media", func() bool { return r.Status().RecordingSec > 3 })
	if err := r.SetManualRecording(false); err != nil {
		t.Fatal(err)
	}
	eventually(t, "clip to be saved", func() bool { return len(r.clips()) == 1 })

	rec := r.clips()[0]
	if rec.Trigger != "manual" || rec.CameraName != "Yard" || !rec.HasThumb {
		t.Errorf("unexpected metadata: %+v", rec)
	}
	path, _, _ := r.store.VideoPath(rec.ID)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	duration, err := fmp4.IndexedDuration(bytes.NewReader(raw))
	if err != nil || int64(len(raw)) != rec.SizeBytes {
		t.Errorf("clip has no usable index: %d bytes, metadata says %d, err=%v", len(raw), rec.SizeBytes, err)
	}
	if diff := duration - rec.DurationSec; diff > 0.01 || diff < -0.01 {
		t.Errorf("metadata says %.2fs, file has %.2fs", rec.DurationSec, duration)
	}
}

func TestContinuousClipsDoNotOverlap(t *testing.T) {
	t.Parallel()
	r := newRig(t, config.ModeContinuous, func(c *config.EffectiveCamera) { c.MaxClipSeconds = 2 })
	eventually(t, "three clips", func() bool { return len(r.clips()) >= 3 })
	r.Stop()

	clips := r.clips()
	for i := 0; i+1 < len(clips); i++ {
		if clips[i].StartTime.Before(clips[i+1].EndTime) {
			t.Errorf("clip %s starts before %s ends", clips[i].ID, clips[i+1].ID)
		}
	}
	// 2 s plus at most one GOP; the pre-buffer must not be repeated.
	if d := clips[1].DurationSec; d < 1.5 || d > 2.6 {
		t.Errorf("rotated clip lasts %.2fs, want about 2s", d)
	}
}

func TestHybridNeedsVisibleChange(t *testing.T) {
	t.Parallel()
	r := newRig(t, config.ModeHybrid, nil)
	eventually(t, "reference frame", func() bool {
		r.jpegMu.Lock()
		defer r.jpegMu.Unlock()
		c, _ := r.jpeg.Observe(testmedia.JPEG(false))
		return c.Area == 0
	})
	r.learnBitrate(t)
	r.fake.FrameSize.Store(6000)
	time.Sleep(700 * time.Millisecond)
	if r.Status().Recording {
		t.Fatal("bitrate spike without a visible change must not record")
	}

	r.fake.FrameSize.Store(1000)
	time.Sleep(2 * time.Second) // let the baseline settle again
	r.fake.Motion.Store(true)
	r.fake.FrameSize.Store(8000)
	eventually(t, "motion recording", func() bool { return r.Status().RecordingTrigger == triggerMotion })
	r.fake.FrameSize.Store(1000)
	eventually(t, "clip to end", func() bool { return len(r.clips()) == 1 })
	if c := r.clips()[0]; c.MotionSize < 5 || c.MotionRatio < 1.5 || len(c.MotionMap) != 9 {
		t.Errorf("motion was not measured: %+v", c)
	}
}

func TestHybridSavesSnapshots(t *testing.T) {
	t.Parallel()
	r := newRig(t, config.ModeHybrid, nil)
	r.Stop() // drive it by hand
	if d := r.pollInterval(); d != hybridPollInterval {
		t.Errorf("unproven camera is checked every %s", d)
	}
	verify := func(motion bool) {
		r.fake.Motion.Store(motion)
		r.verifyMotion(t.Context(), 2)
	}
	verify(false)
	verify(true)
	if d := r.pollInterval(); d != trustedPollInterval {
		t.Errorf("after a confirmed motion the camera is checked every %s", d)
	}

	// A change that the bitrate detector did not notice ends the trust.
	r.pollFrame(t.Context(), config.ModeHybrid)
	r.lastMotionAt = time.Time{}
	r.fake.Motion.Store(false)
	r.pollFrame(t.Context(), config.ModeHybrid)
	if d := r.pollInterval(); d != hybridPollInterval || !r.lastMotionAt.IsZero() {
		t.Errorf("missed change: interval %s, motion at %v", d, r.lastMotionAt)
	}
	r.fake.Motion.Store(true)
	r.pollFrame(t.Context(), config.ModeHybrid)
	if r.lastMotionAt.IsZero() {
		t.Error("frequent checks must report motion by themselves")
	}
}

func TestHybridRecordsWhenSnapshotsFail(t *testing.T) {
	t.Parallel()
	r := newRig(t, config.ModeHybrid, nil)
	r.fake.NoJPEG.Store(true)
	r.learnBitrate(t)
	r.fake.FrameSize.Store(8000)
	eventually(t, "motion recording", func() bool { return r.Status().RecordingTrigger == triggerMotion })
	// A busy computer may not have asked for a snapshot yet.
	eventually(t, "the broken snapshots in the camera status", func() bool { return r.Status().LastError != "" })
}

func TestStalledStreamReconnects(t *testing.T) {
	old := go2rtc.StallTimeout
	go2rtc.StallTimeout = 200 * time.Millisecond
	t.Cleanup(func() { go2rtc.StallTimeout = old })

	r := newRig(t, config.ModeOff, nil)
	eventually(t, "recording to start", func() bool { return r.SetManualRecording(true) == nil })
	r.fake.Stall.Store(true)
	eventually(t, "stall detection", func() bool { return !r.Status().Connected })
	if got := r.Status().LastError; got != go2rtc.ErrStalled.Error() {
		t.Errorf("LastError = %q", got)
	}
	r.fake.Stall.Store(false)
	eventually(t, "manual recording to resume", func() bool { return r.Status().Recording })
	if len(r.clips()) != 1 {
		t.Errorf("the clip before the stall should be saved, got %d", len(r.clips()))
	}
}

func TestSlowViewerResumesAtKeyframe(t *testing.T) {
	t.Parallel()
	r := newRig(t, config.ModeOff, nil)
	sub, unsubscribe, err := r.SubscribeLive()
	if err != nil {
		t.Fatal(err)
	}
	defer unsubscribe()
	eventually(t, "the viewer queue to fill up", func() bool { return len(sub.ch) == cap(sub.ch) })
	time.Sleep(100 * time.Millisecond)
	queued := len(sub.ch)
	for range queued {
		<-sub.C
	}
	pkt := <-sub.C
	// tfhd flags of the first packet after the gap.
	i := bytes.Index(pkt, []byte("tfhd"))
	if flags := pkt[i+4+16 : i+4+20]; flags[1]&1 != 0 {
		t.Errorf("first packet after a gap is not a keyframe: % x", flags)
	}
}

func TestSoundIsRecorded(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		sends   bool
		setting string
	}{{true, config.SoundOn}, {false, config.SoundOn}, {true, config.SoundOff}} {
		sound := c.sends && c.setting == config.SoundOn
		r := newRig(t, config.ModeOff, nil)
		r.Stop()
		r.fake.Sound.Store(c.sends)
		cfg := r.config()
		cfg.Sound = c.setting
		w := NewCameraWorker(cfg, go2rtc.NewClient(), r.store)
		w.Start()
		t.Cleanup(w.Stop)
		eventually(t, "recording to start", func() bool { return w.SetManualRecording(true) == nil })
		eventually(t, "some media", func() bool { return w.Status().RecordingSec > 1 })
		if err := w.SetManualRecording(false); err != nil {
			t.Fatal(err)
		}
		eventually(t, "clip to be saved", func() bool { return len(r.clips()) == 1 })
		rec := r.clips()[0]
		if rec.NoAudio == sound {
			t.Errorf("%+v: no_audio = %v", c, rec.NoAudio)
		}
		path, _, _ := r.store.VideoPath(rec.ID)
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		index, err := fmp4.ReadClip(f)
		_ = f.Close()
		if err != nil || index.HasAudio() != sound {
			t.Errorf("camera with sound %v: the file has sound %v, err=%v", sound, index != nil && index.HasAudio(), err)
		}
	}
}

func TestLiveOnlyCameraKeepsNoStreamOpen(t *testing.T) {
	t.Parallel()
	r := newRig(t, config.ModeLive, nil)
	time.Sleep(200 * time.Millisecond)
	if n := r.fake.Viewers.Load(); n != 0 {
		t.Errorf("%d streams are open although nobody watches", n)
	}
	if err := r.SetManualRecording(true); err == nil {
		t.Error("recording started without a stream")
	}
}

// The thumbnail is the picture with the most of what was not there before, not the
// one with the largest change: that may be somebody who has just left.
func TestThumbShowsTheMost(t *testing.T) {
	t.Parallel()
	r := newRig(t, config.ModeBitrate, nil) // takes no pictures by itself
	picture := func(width int) []byte {
		img := image.NewGray(image.Rect(0, 0, 640, 360))
		for y := range 360 {
			for x := range 640 {
				img.SetGray(x, y, color.Gray{Y: 40})
				if x < width && y > 100 {
					img.SetGray(x, y, color.Gray{Y: 220})
				}
			}
		}
		var buf bytes.Buffer
		_ = jpeg.Encode(&buf, img, nil)
		return buf.Bytes()
	}
	look := motion.NewJPEGDetector(20, 1, 0, false, nil)
	hit := func(width int) motionHit {
		data := picture(width)
		change, err := look.Observe(data)
		if err != nil {
			t.Fatal(err)
		}
		return motionHit{score: 2, ratio: 2, change: change, thumb: data}
	}
	hit(0)
	first := hit(60)
	eventually(t, "the clip to start", func() bool {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.lastVerify = time.Now().Add(-time.Millisecond)
		r.triggerMotionLocked(first)
		return r.recorder != nil
	})
	r.mu.Lock()
	if d := r.verifyIntervalLocked(); d != secondLook {
		t.Errorf("the second look comes after %s", d)
	}
	for _, width := range []int{300, 200, 0} {
		r.triggerMotionLocked(hit(width))
	}
	r.lastVerify = time.Now()
	if d := r.verifyIntervalLocked(); d == secondLook {
		t.Errorf("every look comes after %s", d)
	}
	r.mu.Unlock()
	eventually(t, "the clip to be saved", func() bool { return len(r.clips()) == 1 })
	path, ok := r.store.ThumbPath(r.clips()[0].ID)
	if got, err := os.ReadFile(path); !ok || err != nil || !bytes.Equal(got, picture(300)) {
		t.Errorf("another thumbnail: ok=%v err=%v first=%v", ok, err, bytes.Equal(got, picture(60)))
	}
}
