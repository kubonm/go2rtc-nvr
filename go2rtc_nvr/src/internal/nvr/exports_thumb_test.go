package nvr

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
)

func TestGIFThumb(t *testing.T) {
	t.Parallel()
	first := image.NewPaletted(image.Rect(0, 0, 1280, 240), color.Palette{color.RGBA{200, 0, 0, 255}, color.RGBA{0, 0, 200, 255}})
	for y := range 240 {
		for x := 640; x < 1280; x++ {
			first.SetColorIndex(x, y, 1)
		}
	}
	second := image.NewPaletted(first.Rect, first.Palette)
	path := filepath.Join(t.TempDir(), "a.gif")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := gif.EncodeAll(f, &gif.GIF{Image: []*image.Paletted{first, second}, Delay: []int{10, 10}}); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()

	var out bytes.Buffer
	if err := GIFThumb(&out, path); err != nil {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(&out)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.Bounds().Size(); got != image.Pt(480, 90) {
		t.Errorf("size = %v", got)
	}
	if r, _, b, _ := img.At(100, 45).RGBA(); r>>8 < 180 || b>>8 > 30 {
		t.Errorf("left = %d %d", r>>8, b>>8)
	}
	if r, _, b, _ := img.At(400, 45).RGBA(); b>>8 < 180 || r>>8 > 30 {
		t.Errorf("right = %d %d", r>>8, b>>8)
	}
	if err := os.WriteFile(path, []byte("GIF89a, but not really"), 0o600); err != nil {
		t.Fatal(err)
	}
	if GIFThumb(&out, path) == nil {
		t.Error("a broken GIF has a thumbnail")
	}
}
