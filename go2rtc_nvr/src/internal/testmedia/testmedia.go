// Package testmedia builds synthetic fMP4 streams and a fake go2rtc server for
// tests. The media is structurally valid but contains no real video.
package testmedia

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

const (
	Timescale = 90000
	// FrameTicks is the media time of one frame at 25 fps.
	FrameTicks = Timescale / 25
	// GOP is the keyframe interval of the fake stream.
	GOP = 10
)

func box(name string, parts ...[]byte) []byte {
	payload := bytes.Join(parts, nil)
	b := binary.BigEndian.AppendUint32(nil, uint32(8+len(payload)))
	return append(append(b, name...), payload...)
}

func u32At(size int, values map[int]uint32) []byte {
	b := make([]byte, size)
	for off, v := range values {
		binary.BigEndian.PutUint32(b[off:], v)
	}
	return b
}

// Init returns ftyp and moov with a single video track.
func Init() []byte {
	hdlr := make([]byte, 25)
	copy(hdlr[8:], "vide")
	return append(
		box("ftyp", []byte("isom\x00\x00\x02\x00isomiso5")),
		box("moov",
			box("mvhd", u32At(100, map[int]uint32{12: 1000})),
			box("trak",
				box("tkhd", u32At(84, map[int]uint32{12: 1})),
				box("mdia",
					box("mdhd", u32At(24, map[int]uint32{12: Timescale})),
					box("hdlr", hdlr),
					box("minf", box("stbl", box("stsd", make([]byte, 8)))))),
			box("mvex", box("trex", make([]byte, 24))))...)
}

// Frame returns the moof+mdat of frame n; every GOP-th frame is a keyframe.
func Frame(n, size int) []byte {
	flags := uint32(0x01010000)
	if n%GOP == 0 {
		flags = 0x02000000
	}
	tfdt := make([]byte, 12)
	tfdt[0] = 1
	binary.BigEndian.PutUint64(tfdt[4:], uint64(n)*FrameTicks)
	moof := func(dataOffset int) []byte {
		return box("moof",
			box("mfhd", u32At(8, map[int]uint32{4: uint32(n)})),
			box("traf",
				box("tfhd", u32At(20, map[int]uint32{0: 0x00020038, 4: 1, 8: FrameTicks, 12: uint32(size), 16: flags})),
				box("tfdt", tfdt),
				box("trun", u32At(12, map[int]uint32{0: 1, 4: 1, 8: uint32(dataOffset)}))))
	}
	payload := bytes.Repeat([]byte{byte(n)}, size)
	return append(moof(len(moof(0))+8), box("mdat", payload)...)
}

// JPEG returns a grey picture, optionally with a bright box covering a quarter.
func JPEG(withBox bool) []byte {
	img := image.NewGray(image.Rect(0, 0, 160, 90))
	for y := range 90 {
		for x := range 160 {
			v := uint8(35)
			if withBox && x >= 30 && x < 110 && y >= 20 && y < 70 {
				v = 230
			}
			img.SetGray(x, y, color.Gray{Y: v})
		}
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, nil)
	return buf.Bytes()
}

// Go2RTC is a fake go2rtc server that streams ten times faster than real time.
type Go2RTC struct {
	*httptest.Server
	FrameSize atomic.Int64 // P-frame payload size
	Motion    atomic.Bool  // snapshots show a moved object
	NoJPEG    atomic.Bool  // snapshots fail
	Stall     atomic.Bool  // streams stay open but silent
	Viewers   atomic.Int64 // open streams
}

func NewGo2RTC(t *testing.T) *Go2RTC {
	g := &Go2RTC{}
	g.FrameSize.Store(1000)
	mux := http.NewServeMux()
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"version":"1.9.9","host":"fake"}`))
	})
	mux.HandleFunc("/api/streams", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{
			"yard_hd":{"producers":[{"url":"rtsp://user:secret@10.0.0.5/hd","medias":["video"]}]},
			"yard_sd":{"producers":[{"url":"rtsp://user:secret@10.0.0.5/sd"}]},
			"yard_mic":{"producers":[{"url":"rtsp://10.0.0.5/mic"}]},
			"empty":{"producers":null}}`))
	})
	mux.HandleFunc("/api/frame.jpeg", func(w http.ResponseWriter, r *http.Request) {
		if g.NoJPEG.Load() {
			http.Error(w, "no ffmpeg", http.StatusInternalServerError)
			return
		}
		_, _ = w.Write(JPEG(g.Motion.Load()))
	})
	mux.HandleFunc("/api/stream.mp4", func(w http.ResponseWriter, r *http.Request) {
		g.Viewers.Add(1)
		defer g.Viewers.Add(-1)
		w.Header().Set("Content-Type", `video/mp4; codecs="avc1.640029"`)
		rc := http.NewResponseController(w)
		_, _ = w.Write(Init())
		tick := time.NewTicker(4 * time.Millisecond)
		defer tick.Stop()
		for n := 0; ; n++ {
			if !g.Stall.Load() {
				if _, err := w.Write(Frame(n, int(g.FrameSize.Load()))); err != nil {
					return
				}
				_ = rc.Flush()
			}
			select {
			case <-r.Context().Done():
				return
			case <-tick.C:
			}
		}
	})
	g.Server = httptest.NewServer(mux)
	t.Cleanup(func() {
		g.CloseClientConnections()
		g.Close()
	})
	return g
}
