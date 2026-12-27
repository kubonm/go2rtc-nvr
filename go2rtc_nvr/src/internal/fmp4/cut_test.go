package fmp4

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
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
	// Players show 0.9 s to the end of the first clip and 0.5 s of the second one.
	if d, _ := IndexedDuration(bytes.NewReader(out)); math.Abs(d-1.6) > 1e-3 || math.Abs(c.Seconds()-1.6) > 1e-6 {
		t.Errorf("duration = %v, Seconds() = %v", d, c.Seconds())
	}
	if got, want := edits(out, joined), [][3]uint32{{1600, 100, 1 << 16}}; !reflect.DeepEqual(got, want) {
		t.Errorf("edit list in ms = %v, want %v", got, want)
	}
}

// edits reads the edit list of the only track: length and beginning in ms, rate.
func edits(file []byte, x *Index) (out [][3]uint32) {
	at := bytes.Index(file, []byte("elst"))
	if at < 0 {
		return nil
	}
	b := file[at+8:]
	n := binary.BigEndian.Uint32(b)
	for i := range n {
		f := b[4+12*i:]
		length, start := binary.BigEndian.Uint32(f), binary.BigEndian.Uint32(f[4:])
		out = append(out, [3]uint32{length * 1000 / x.init.MvhdScale, start * 1000 / x.timescale(1), binary.BigEndian.Uint32(f[8:])})
	}
	return out
}

func TestCutShowsOnlyWhatWasAskedFor(t *testing.T) {
	_, a := finalized(t, testmedia.Init(), 0, 50) // 2 s, a keyframe every 0.4 s
	type part struct{ from, to float64 }
	for name, c := range map[string]struct {
		parts   []part
		want    [][3]uint32
		seconds float64
	}{
		"whole clips need no list":    {[]part{{0, 2}, {-1, 9}}, nil, 4},
		"from a keyframe":             {[]part{{0.4, 9}}, nil, 1.6},
		"the end within a frame":      {[]part{{0, 1.01}}, [][3]uint32{{1010, 0, 1 << 16}}, 1.01},
		"both clips from the middle":  {[]part{{0.5, 2}, {0.6, 1}}, [][3]uint32{{1500, 100, 1 << 16}, {400, 1800, 1 << 16}}, 1.9},
		"the first one is not cut":    {[]part{{0, 2}, {0.5, 2}}, [][3]uint32{{2000, 0, 1 << 16}, {1500, 2100, 1 << 16}}, 3.5},
		"joined without a gap inside": {[]part{{0.5, 2}, {0, 2}}, [][3]uint32{{3500, 100, 1 << 16}}, 3.5},
	} {
		var cut Cut
		for _, p := range c.parts {
			if added, err := cut.Add(a, p.from, p.to); !added || err != nil {
				t.Fatal(added, err)
			}
		}
		if got := edits(cut.Trailer(), a); !reflect.DeepEqual(got, c.want) || math.Abs(cut.Seconds()-c.seconds) > 1e-6 {
			t.Errorf("%s: %v for %v s, want %v for %v s", name, got, cut.Seconds(), c.want, c.seconds)
		}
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

// withSound returns a clip of n frames, each with a piece of sound.
func withSound(t *testing.T, n int) *Index {
	t.Helper()
	media := testmedia.InitWithSound()
	for i := range n {
		media = append(append(media, testmedia.Frame(i, 50)...), testmedia.Sound(i)...)
	}
	x, err := ReadIndex(bytes.NewReader(media))
	if err != nil {
		t.Fatal(err)
	}
	return x
}

// Clips with and without sound belong to one file, and the sound stays in time.
func TestCutMixesClipsWithAndWithoutSound(t *testing.T) {
	_, silent := finalized(t, testmedia.Init(), 0, 50)
	loud := withSound(t, 50)
	var c Cut
	for _, x := range []*Index{silent, loud, silent, loud} {
		if added, err := c.Add(x, 0, 2); !added || err != nil {
			t.Fatal(added, err)
		}
	}
	if len(c.index.tracks[1]) != 200 || len(c.index.tracks[2]) != 100 || c.Seconds() != 8 {
		t.Fatalf("%d pictures, %d pieces of sound, %v s", len(c.index.tracks[1]), len(c.index.tracks[2]), c.Seconds())
	}
	if first, second := c.index.tracks[2][0].dt, c.index.tracks[2][50].dt; first != 2*testmedia.Timescale || second != 6*testmedia.Timescale {
		t.Errorf("sound at %d and %d", first, second)
	}
	moov := c.Trailer()
	i := bytes.LastIndex(moov, []byte("elst")) // of the sound, which is the second track
	if i < 0 {
		t.Fatal("the sound would start with the picture")
	}
	var got []uint32
	for n := range 6 {
		got = append(got, binary.BigEndian.Uint32(moov[i+12+4*n:]))
	}
	if want := []uint32{2000, math.MaxUint32, 1 << 16, 6000, 0, 1 << 16}; !reflect.DeepEqual(got, want) {
		t.Errorf("edit list of the sound = %v, want %v", got, want)
	}
}

func TestCutConvertsTimescales(t *testing.T) {
	_, a := finalized(t, testmedia.Init(), 0, 50)
	other := bytes.Replace(testmedia.Init(), binary.BigEndian.AppendUint32(nil, testmedia.Timescale), binary.BigEndian.AppendUint32(nil, testmedia.Timescale/2), 1)
	_, b := finalized(t, other, 0, 50) // the same ticks last twice as long
	var c Cut
	for _, x := range []*Index{a, b} {
		if _, err := c.Add(x, 0, 9); err != nil {
			t.Fatal(err)
		}
	}
	if d := c.index.VideoDuration(); d != 6 || c.Seconds() != 6 {
		t.Errorf("duration = %v, Seconds() = %v", d, c.Seconds())
	}
}

func TestBitrateIsNoOtherFormat(t *testing.T) {
	a := []byte("stsd avcC\x00\x00\x00\x14btrt0123456789ab colr")
	b := []byte("stsd avcC\x00\x00\x00\x14btrtabcdefghijkl colr")
	if !bytes.Equal(withoutBitrate(a), withoutBitrate(b)) || bytes.Equal(withoutBitrate(a), a) || !bytes.HasSuffix(withoutBitrate(a), []byte(" colr")) {
		t.Errorf("%q, %q", withoutBitrate(a), withoutBitrate(b))
	}
}
