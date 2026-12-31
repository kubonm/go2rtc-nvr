package fmp4

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"go2rtc-nvr/internal/testmedia"
)

func TestStillsAreKeyframesOfManyClips(t *testing.T) {
	var s Stills
	dir := t.TempDir()
	for i, in := range []struct {
		init   []byte
		first  int
		wanted []int
	}{
		{testmedia.Init(), 0, []int{1, 3}}, // frames 10 and 30
		{testmedia.InitWithSound(), 100, []int{0}},
	} {
		raw, x := finalized(t, in.init, in.first, 50)
		if got := x.Keyframes(); !slices.Equal(got, []float64{0, .4, .8, 1.2, 1.6}) {
			t.Fatalf("keyframes at %v", got)
		}
		path := filepath.Join(dir, string(rune('a'+i)))
		if err := os.WriteFile(path, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := s.Add(x, path, in.wanted); err != nil {
			t.Fatal(err)
		}
	}
	video := s.Open(5)
	defer video.Close()
	raw, err := io.ReadAll(video)
	if err != nil {
		t.Fatal(err)
	}
	if size, _ := video.Seek(0, io.SeekEnd); size != int64(len(raw)) {
		t.Errorf("the end is at %d of %d bytes", size, len(raw))
	}
	x, err := ReadClip(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if got := x.Keyframes(); !slices.Equal(got, []float64{0, .2, .4}) || x.HasAudio() || s.Len() != 3 {
		t.Errorf("pictures at %v, sound %v, %d of them", got, x.HasAudio(), s.Len())
	}
	for i, frame := range []byte{10, 30, 100} {
		at := x.tracks[1][i]
		if got := raw[at.pos : at.pos+int64(at.size)]; !bytes.Equal(got, bytes.Repeat([]byte{frame}, len(got))) {
			t.Errorf("picture %d is not frame %d", i, frame)
		}
	}
	// A player reads pieces from anywhere.
	piece := make([]byte, 60)
	if _, err := video.Seek(int64(len(raw)-60), io.SeekStart); err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadFull(video, piece); err != nil || !bytes.Equal(piece, raw[len(raw)-60:]) {
		t.Errorf("a piece from the end is different, %v", err)
	}

	_, other := finalized(t, bytes.Replace(testmedia.Init(), []byte("stsd\x00"), []byte("stsd\x01"), 1), 0, 20)
	if err := s.Add(other, "", []int{0}); !errors.Is(err, ErrFormatChanged) {
		t.Errorf("another format: %v", err)
	}
}

func TestLightClipIsAsLong(t *testing.T) {
	raw, x := finalized(t, testmedia.InitWithSound(), 0, 56) // the last keyframe is 50
	path := filepath.Join(t.TempDir(), "clip")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r, _, err := Light(f, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	light, err := ReadClip(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if got := light.Keyframes(); !slices.Equal(got, x.Keyframes()) || len(light.tracks[1]) != len(got) || light.HasAudio() {
		t.Errorf("pictures at %v", got)
	}
	if light.VideoDuration() != x.VideoDuration() {
		t.Errorf("%v s instead of %v s", light.VideoDuration(), x.VideoDuration())
	}
	for i, at := range light.tracks[1] {
		if got := out[at.pos : at.pos+int64(at.size)]; !bytes.Equal(got, bytes.Repeat([]byte{byte(i * testmedia.GOP)}, len(got))) {
			t.Errorf("picture %d is another frame", i)
		}
	}
}

// A slow line gets fewer pictures, and who begins in the middle nothing from before.
// The rest stays at its time.
func TestLighterClip(t *testing.T) {
	raw, x := finalized(t, testmedia.Init(), 0, 100)
	path := filepath.Join(t.TempDir(), "clip")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	at := x.Keyframes()
	if len(at) != 10 {
		t.Fatalf("%d keyframes", len(at))
	}
	for _, test := range []struct {
		every  int
		from   float64
		frames []int // keyframes that are left
		times  []float64
	}{
		{2, 0, []int{0, 2, 4, 6, 8}, []float64{0, at[2], at[4], at[6], at[8]}},
		{4, 0, []int{0, 4, 8}, []float64{0, at[4], at[8]}},
		{1, at[7] + 0.01, []int{7, 8, 9}, []float64{0, at[8], at[9]}},
		{2, at[5], []int{5, 7, 9}, []float64{0, at[7], at[9]}},
		{1, 1000, []int{9}, []float64{0}},
		{0, -5, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, at},
	} {
		r, pictures, err := Light(f, test.every, test.from)
		if err != nil {
			t.Fatal(err)
		}
		out, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		light, err := ReadClip(bytes.NewReader(out))
		if err != nil {
			t.Fatal(err)
		}
		if pictures != 100 {
			t.Errorf("the whole clip has %d pictures", pictures)
		}
		if got := light.Keyframes(); !slices.Equal(got, test.times) {
			t.Errorf("every %d from %v: pictures at %v, want %v", test.every, test.from, got, test.times)
			continue
		}
		if light.VideoDuration() != x.VideoDuration() {
			t.Errorf("every %d from %v: %v s instead of %v s", test.every, test.from, light.VideoDuration(), x.VideoDuration())
		}
		for i, s := range light.tracks[1] {
			if got := out[s.pos]; got != byte(test.frames[i]*testmedia.GOP) {
				t.Errorf("every %d from %v: picture %d is frame %d", test.every, test.from, i, got)
			}
		}
	}
}

// Sound of a constant size per sample is stored in a way that is not read here.
func TestLightClipDoesNotDependOnSound(t *testing.T) {
	media := testmedia.InitWithSound()
	for i := range 30 {
		media = append(append(media, testmedia.Frame(i, 50)...), testmedia.Sound(i)...)
	}
	path := filepath.Join(t.TempDir(), "clip")
	if err := os.WriteFile(path, media, 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	x, err := ReadIndex(f)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := x.Finalize(f); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	at := bytes.LastIndex(raw, []byte("stsz")) // of the second track
	if _, err := f.WriteAt([]byte{40}, int64(at+4+4+3)); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadClip(f); err == nil {
		t.Fatal("the test did not change anything")
	}
	r, _, err := Light(f, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if light, err := ReadClip(r); err != nil || len(light.Keyframes()) != 3 {
		t.Errorf("the light clip cannot be read: %v", err)
	}
}
