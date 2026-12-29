package fmp4

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"go2rtc-nvr/internal/testmedia"
)

func TestFastStart(t *testing.T) {
	own, _ := finalized(t, testmedia.Init(), 0, 40)
	at, err := findMoov(bytes.NewReader(own))
	if err != nil {
		t.Fatal(err)
	}
	other := append(bytes.Clone(own[:at]), shortOffsets(own[at:])...)
	for name, raw := range map[string][]byte{"own": own, "of another program": other} {
		path := filepath.Join(t.TempDir(), "clip.mp4")
		if err := os.WriteFile(path, raw, 0o644); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		before, err := ReadClip(f)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			t.Fatal(err)
		}
		quick, err := FastStart(f)
		if err != nil {
			t.Fatal(name, err)
		}
		got, err := io.ReadAll(quick)
		if err != nil || len(got) != len(raw) {
			t.Fatalf("%s: %d bytes instead of %d, %v", name, len(got), len(raw), err)
		}
		if pos, _ := findMoov(bytes.NewReader(got)); pos != int64(len(before.init.Ftyp)) {
			t.Errorf("%s: the tables are at %d", name, pos)
		}
		after, err := ReadClip(bytes.NewReader(got))
		if err != nil {
			t.Fatal(name, err)
		}
		a, b := before.tracks[before.init.VideoTrackID], after.tracks[after.init.VideoTrackID]
		if len(a) != 40 || len(a) != len(b) {
			t.Fatalf("%s: %d and %d frames", name, len(a), len(b))
		}
		for i := range a {
			if !bytes.Equal(raw[a[i].pos:a[i].pos+int64(a[i].size)], got[b[i].pos:b[i].pos+int64(b[i].size)]) {
				t.Fatalf("%s: frame %d is another one", name, i)
			}
		}
		// Any piece is the same as in the whole.
		for _, from := range []int64{0, 5, int64(len(before.init.Ftyp)) + 20, int64(len(got)) - 3} {
			piece := make([]byte, min(700, int64(len(got))-from))
			if _, err := quick.Seek(from, io.SeekStart); err != nil {
				t.Fatal(err)
			}
			if _, err := io.ReadFull(quick, piece); err != nil || !slices.Equal(piece, got[from:from+int64(len(piece))]) {
				t.Errorf("%s: a piece from %d differs, %v", name, from, err)
			}
		}
	}
}
