package nvr

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/fmp4"
)

func makeHybridTestJPEG(fill uint8, box bool) []byte {
	img := image.NewGray(image.Rect(0, 0, 160, 90))
	for y := 0; y < 90; y++ {
		for x := 0; x < 160; x++ {
			v := fill
			if box && x >= 30 && x < 110 && y >= 20 && y < 70 {
				v = 230
			}
			img.SetGray(x, y, color.Gray{Y: v})
		}
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85})
	return buf.Bytes()
}

func TestHybridVerification(t *testing.T) {
	calmJPEG := makeHybridTestJPEG(35, false)
	motionJPEG := makeHybridTestJPEG(35, true)
	var serveMotion atomic.Bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		if serveMotion.Load() {
			_, _ = w.Write(motionJPEG)
			return
		}
		_, _ = w.Write(calmJPEG)
	}))
	defer srv.Close()

	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	eff := config.EffectiveCameraConfig{
		CameraConfig: config.CameraConfig{
			ID:      "cam1",
			Name:    "Test Cam",
			Stream:  "cam1",
			Enabled: true,
		},
		Server: config.ServerConfig{
			ID:  "srv1",
			URL: srv.URL,
		},
		MotionMode:         config.ModeHybrid,
		PreBufferSeconds:   6,
		PostRecordSeconds:  10,
		MaxClipSeconds:     300,
		BitrateSensitivity: 1.85,
		BitrateMinBytes:    900,
		BitrateConsecutive: 5,
		JPEGIntervalMS:     2000,
		JPEGThreshold:      20,
		JPEGAreaPercent:    1.0,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	w := NewCameraWorker(eff, srv.Client(), srv.Client(), store, nil)
	w.ctx = ctx
	w.initSeg = &fmp4.InitSegment{
		Raw:          []byte("ftypmoov"),
		VideoTrackID: 1,
		Tracks:       map[uint32]fmp4.TrackInfo{1: {ID: 1, HandlerType: "vide", Timescale: 90000}},
		MvhdScale:    1000,
	}
	w.ring.Push(&fmp4.Fragment{
		TrackID:    1,
		IsVideo:    true,
		IsKeyframe: true,
		WallTime:   time.Now(),
		Moof:       []byte{0, 0, 0, 8, 'm', 'o', 'o', 'f'},
		Mdat:       []byte{0, 0, 0, 8, 'm', 'd', 'a', 't'},
	})

	// Seed baseline JPEG frame.
	w.wg.Add(1)
	w.verifyHybridMotion(ctx, 2.0)

	// 1) Bitrate spike while scene JPEG is unchanged must NOT start recording.
	w.wg.Add(1)
	w.verifyHybridMotion(ctx, 2.4)
	w.mu.Lock()
	if w.recorder != nil || w.motionActive {
		w.mu.Unlock()
		t.Fatalf("expected calm JPEG to reject bitrate spike in hybrid mode")
	}
	w.mu.Unlock()

	// 2) Bitrate spike accompanied by real JPEG pixel change MUST start recording.
	serveMotion.Store(true)
	w.wg.Add(1)
	w.verifyHybridMotion(ctx, 2.5)
	w.mu.Lock()
	started := w.recorder != nil && w.motionActive
	w.finishRecorderLocked()
	w.mu.Unlock()

	if !started {
		t.Fatalf("expected changed JPEG to confirm bitrate spike and start recording")
	}
}
