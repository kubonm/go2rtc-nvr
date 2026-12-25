package fmp4

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"go2rtc-nvr/internal/testmedia"
)

// finalized returns a clip of n frames; frame i is filled with byte(first+i).
// Its keyframes are where first+i is a multiple of the GOP length.
func finalized(t *testing.T, init []byte, first, n int) (raw []byte, x *Index) {
	t.Helper()
	media := bytes.Clone(init)
	for i := range n {
		media = append(media, testmedia.Frame(first+i, 50+i%7)...)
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
	written, err := ReadIndex(f)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := written.Finalize(f); err != nil {
		t.Fatal(err)
	}
	x, err = ReadClip(f)
	if err != nil {
		t.Fatal(err)
	}
	for i, s := range x.tracks[1] {
		w := written.tracks[1][i]
		if s.pos != w.pos || s.size != w.size || s.duration != w.duration || s.keyframe() != w.keyframe() || s.dt != uint64(i)*testmedia.FrameTicks {
			t.Fatalf("sample %d read back as %+v, written %+v", i, s, w)
		}
	}
	raw, _ = os.ReadFile(path)
	return raw, x
}

func TestCutJoinsClips(t *testing.T) {
	first, a := finalized(t, testmedia.Init(), 0, 50) // 2 s at 25 fps
	second, b := finalized(t, testmedia.Init(), 100, 30)

	var c Cut
	for _, in := range []struct {
		x        *Index
		from, to float64
		want     bool
	}{
		{a, 0.9, 5, true}, // frame 22 is not a keyframe, so it starts at 20
		{a, 2, 1, false},
		{b, -3, 0.5, true}, // frames 100 to 112
	} {
		if added, err := c.Add(in.x, in.from, in.to); added != in.want || err != nil {
			t.Fatalf("Add(%v, %v) = %v, %v", in.from, in.to, added, err)
		}
	}
	out := c.Header()
	for i, raw := range [][]byte{first, second} {
		out = append(out, raw[c.Ranges()[i].From:c.Ranges()[i].To]...)
	}
	out = append(out, c.Trailer()...)
	if int64(len(out)) != c.Size() {
		t.Fatalf("Size() = %d, but the file has %d bytes", c.Size(), len(out))
	}

	joined, err := ReadClip(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	var frames []int
	for i, s := range joined.tracks[1] {
		payload := out[s.pos : s.pos+int64(s.size)]
		n := int(payload[0])
		if !bytes.Equal(payload, bytes.Repeat(payload[:1], int(s.size))) {
			t.Fatalf("sample %d is not one whole frame", i)
		}
		if s.keyframe() != (n%testmedia.GOP == 0) || s.dt != uint64(i)*testmedia.FrameTicks {
			t.Errorf("frame %d = %+v", n, s)
		}
		frames = append(frames, n)
	}
	var want []int
	for n := 20; n < 50; n++ {
		want = append(want, n)
	}
	for n := 100; n < 113; n++ {
		want = append(want, n)
	}
	if !reflect.DeepEqual(frames, want) {
		t.Errorf("frames = %v", frames)
	}
	if d, _ := IndexedDuration(bytes.NewReader(out)); d != 43/25.0 || c.Seconds() != d {
		t.Errorf("duration = %v, Seconds() = %v", d, c.Seconds())
	}
}

func TestCutRejectsOtherFormat(t *testing.T) {
	_, a := finalized(t, testmedia.Init(), 0, 10)
	other := testmedia.Init()
	at := bytes.Index(other, []byte("stsd"))
	other[at+11]++ // a different sample description
	_, b := finalized(t, other, 0, 10)
	var c Cut
	if _, err := c.Add(a, 0, 9); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Add(b, 0, 9); !errors.Is(err, ErrFormatChanged) {
		t.Errorf("err = %v", err)
	}
}

// Damaged tables must end in an error, not in a crash or endless loop.
func TestReadClipSurvivesDamage(t *testing.T) {
	raw, _ := finalized(t, testmedia.Init(), 0, 30)
	moov := bytes.LastIndex(raw, []byte("moov"))
	for i := moov; i < len(raw); i++ {
		for _, v := range []byte{0, 0x7F, 0xFF} {
			broken := bytes.Clone(raw)
			broken[i] = v
			_, _ = ReadClip(bytes.NewReader(broken))
		}
	}
	for n := range raw[moov:] {
		_, _ = ReadClip(bytes.NewReader(raw[:moov+n]))
	}
}

// shortOffsets rewrites co64 tables as stco, the way ffmpeg saves small files.
func shortOffsets(b []byte) (out []byte) {
	for len(b) >= 8 {
		size := binary.BigEndian.Uint32(b)
		name, body := string(b[4:8]), b[8:size]
		switch name {
		case "moov", "trak", "mdia", "minf", "stbl":
			body = shortOffsets(body)
		case "co64":
			name = "stco"
			short := bytes.Clone(body[:8])
			for i := 8; i < len(body); i += 8 {
				short = append(short, body[i+4:i+8]...)
			}
			body = short
		}
		out = binary.BigEndian.AppendUint32(out, uint32(8+len(body)))
		out = append(append(out, name...), body...)
		b = b[size:]
	}
	return out
}

func TestReadClipOfOtherPrograms(t *testing.T) {
	raw, want := finalized(t, testmedia.Init(), 0, 50)
	pos, err := findMoov(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	moov := shortOffsets(raw[pos:])
	if !bytes.Contains(moov, []byte("stco")) {
		t.Fatal("the test did not change anything")
	}
	got, err := ReadClip(bytes.NewReader(append(bytes.Clone(raw[:pos]), moov...)))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.tracks, want.tracks) {
		t.Error("the samples differ")
	}
}
