package fmp4_test

import (
	"bytes"
	"encoding/binary"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"go2rtc-nvr/internal/fmp4"
	"go2rtc-nvr/internal/testmedia"
)

func TestParseAndRewrite(t *testing.T) {
	init, err := fmp4.ReadInitSegment(bytes.NewReader(testmedia.Init()))
	if err != nil {
		t.Fatal(err)
	}
	if init.VideoTrackID != 1 || init.Tracks[1].Timescale != testmedia.Timescale {
		t.Fatalf("init = %+v", init)
	}
	for _, n := range []int{10, 11} {
		r := bytes.NewReader(testmedia.Frame(n, 200))
		_, moof, _ := fmp4.ReadBox(r)
		_, mdat, _ := fmp4.ReadBox(r)
		f, err := fmp4.ParseFragment(moof, mdat, init, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		if f.IsVideoKeyframe() != (n == 10) || f.DecodeTime != uint64(n)*testmedia.FrameTicks {
			t.Errorf("frame %d = %+v", n, f)
		}
		f, err = fmp4.ParseFragment(fmp4.RewriteMoof(moof, 2, 3000), mdat, init, time.Now())
		if err != nil || f.DecodeTime != 3000 {
			t.Errorf("rewritten decode time = %d, %v", f.DecodeTime, err)
		}
	}
}

// The finalized file must describe every frame at its real position.
func TestFinalizeBuildsSampleTables(t *testing.T) {
	const frames = 35
	media := testmedia.Init()
	for n := range frames {
		media = append(media, testmedia.Frame(n, 100+n)...)
	}
	path := filepath.Join(t.TempDir(), "clip.mp4")
	if err := os.WriteFile(path, append(media, testmedia.Frame(frames, 100)[:90]...), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	index, err := fmp4.ReadIndex(f)
	if err != nil {
		t.Fatal(err)
	}
	size, err := index.Finalize(f)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if int64(len(raw)) != size {
		t.Fatalf("size %d, file has %d bytes", size, len(raw))
	}

	// Top level: ftyp, free, one mdat reaching up to moov.
	var names []string
	for pos := 0; pos < len(raw); {
		n := int(binary.BigEndian.Uint32(raw[pos:]))
		if n == 1 {
			n = int(binary.BigEndian.Uint64(raw[pos+8:]))
		}
		names = append(names, string(raw[pos+4:pos+8]))
		pos += n
	}
	if got := strings.Join(names, " "); got != "ftyp free mdat moov" {
		t.Fatalf("boxes = %s", got)
	}

	moov := raw[bytes.LastIndex(raw, []byte("moov")):]
	entries := func(name string, skip int) []byte { return moov[bytes.Index(moov, []byte(name))+4+skip:] }
	u32 := binary.BigEndian.Uint32
	stsz, co64, stss := entries("stsz", 12), entries("co64", 8), entries("stss", 4)
	for n := range frames {
		pos := binary.BigEndian.Uint64(co64[8*n:])
		if got := u32(stsz[4*n:]); got != uint32(100+n) {
			t.Fatalf("frame %d has size %d", n, got)
		}
		if raw[pos] != byte(n) || raw[pos+uint64(99+n)] != byte(n) {
			t.Fatalf("frame %d is not at offset %d", n, pos)
		}
	}
	if u32(stss) != 4 || u32(stss[4:]) != 1 || u32(stss[8:]) != 11 {
		t.Errorf("keyframes = %v", stss[:20])
	}
	if stts := entries("stts", 4); u32(stts) != 1 || u32(stts[4:]) != frames || u32(stts[8:]) != testmedia.FrameTicks {
		t.Errorf("stts = %v", stts[:12])
	}
	if d, err := fmp4.IndexedDuration(bytes.NewReader(raw)); err != nil || d != frames/25.0 {
		t.Errorf("duration = %v, %v", d, err)
	}
	if done, err := fmp4.IsIndexed(bytes.NewReader(raw)); !done || err != nil {
		t.Errorf("IsIndexed = %v, %v", done, err)
	}
	if done, _ := fmp4.IsIndexed(bytes.NewReader(media)); done {
		t.Error("fragmented file reported as indexed")
	}
}

func TestRingBufferKeyframes(t *testing.T) {
	rb := fmp4.NewRingBuffer(4 * time.Second)
	t0 := time.Now()
	rb.Push(&fmp4.Fragment{IsVideo: true, IsKeyframe: false, WallTime: t0})
	rb.Push(&fmp4.Fragment{IsVideo: true, IsKeyframe: true, WallTime: t0.Add(1 * time.Second)})
	rb.Push(&fmp4.Fragment{IsVideo: true, IsKeyframe: false, WallTime: t0.Add(2 * time.Second)})
	rb.Push(&fmp4.Fragment{IsVideo: true, IsKeyframe: true, WallTime: t0.Add(4 * time.Second)})
	rb.Push(&fmp4.Fragment{IsVideo: true, IsKeyframe: false, WallTime: t0.Add(7 * time.Second)})

	snap := rb.SnapshotFromFirstKeyframe()
	if len(snap) == 0 || !snap[0].IsKeyframe {
		t.Fatalf("snapshot must start on a keyframe, got len=%d", len(snap))
	}
	latest := rb.SnapshotFromLatestKeyframe()
	if len(latest) != 2 || !latest[0].IsKeyframe {
		t.Fatalf("expected 2 fragments from latest keyframe, got %d", len(latest))
	}
}

// The buffer always holds the least that covers the wanted time from a keyframe.
func TestRingBufferKeepsTheLeast(t *testing.T) {
	t.Parallel()
	const keep = 4 * time.Second
	rnd := rand.New(rand.NewPCG(1, 2))
	rb := fmp4.NewRingBuffer(keep)
	at := time.Unix(1000, 0)
	var all []*fmp4.Fragment
	for range 3000 {
		at = at.Add(time.Duration(rnd.IntN(100)) * time.Millisecond)
		f := &fmp4.Fragment{IsVideo: rnd.IntN(2) == 0, WallTime: at}
		f.IsKeyframe = !f.IsVideo || rnd.IntN(20) == 0 // every fragment of sound is one
		all = append(all, f)
		rb.Push(f)
		from := -1
		for i, f := range all {
			if f.IsVideoKeyframe() && (from < 0 || !f.WallTime.After(at.Add(-keep))) {
				from = i
			}
		}
		if from < 0 {
			continue
		}
		if got := rb.SnapshotFromFirstKeyframe(); !slices.Equal(got, all[from:]) {
			t.Fatalf("after %d fragments: %d are kept, not %d", len(all), len(got), len(all)-from)
		}
	}
}

func TestReadBoxSizes(t *testing.T) {
	t.Parallel()
	box := func(size, really int) []byte {
		b := binary.BigEndian.AppendUint32(nil, uint32(size))
		return append(append(b, "mdat"...), bytes.Repeat([]byte{7}, really-8)...)
	}
	for _, size := range []int{8, 100, 2 << 20, 2<<20 + 1, 5 << 20} {
		name, raw, err := fmp4.ReadBox(bytes.NewReader(box(size, size)))
		if err != nil || name != "mdat" || !bytes.Equal(raw, box(size, size)) {
			t.Errorf("a box of %d bytes: %d, %v", size, len(raw), err)
		}
	}
	for _, size := range []int{7, 100, 5 << 20, 40 << 20} {
		if _, _, err := fmp4.ReadBox(bytes.NewReader(box(size, 60))); err == nil {
			t.Errorf("a torn box of %d bytes was accepted", size)
		}
	}
}

func TestShorten(t *testing.T) {
	media := testmedia.InitWithSound()
	for n := range 50 {
		media = append(append(media, testmedia.Frame(n, 100)...), testmedia.Sound(n)...)
	}
	path := filepath.Join(t.TempDir(), "clip.mp4")
	if err := os.WriteFile(path, media, 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	index, err := fmp4.ReadIndex(f)
	if err != nil {
		t.Fatal(err)
	}
	index.Shorten(10) // longer than it is
	if d := index.VideoDuration(); d != 2 {
		t.Errorf("%.2f s", d)
	}
	index.Shorten(.5)
	size, err := index.Finalize(f)
	if err != nil || size > int64(len(media))/2 {
		t.Fatalf("%d of %d bytes, %v", size, len(media), err)
	}
	if d, err := fmp4.IndexedDuration(f); err != nil || d < .5 || d > .6 {
		t.Errorf("%.2f s, %v", d, err)
	}
	index.Shorten(-5)
	if d := index.VideoDuration(); d <= 0 {
		t.Error("nothing is left")
	}
}
