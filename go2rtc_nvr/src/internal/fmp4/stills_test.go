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
