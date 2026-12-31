package nvr

import (
	"bufio"
	"errors"
	"image"
	"image/gif"
	"image/jpeg"
	"io"
	"os"
)

const (
	thumbWidth  = 480
	maxGIFSide  = 8192
	thumbPixels = 32 << 20 // larger ones are not decoded, they would need too much memory
)

var errThumb = errors.New("no thumbnail")

// GIFThumb writes the first picture of a GIF as a small JPEG, so that a list of GIFs
// does not need them whole. A video needs none, as a browser loads only its beginning.
func GIFThumb(w io.Writer, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	size, err := gif.DecodeConfig(bufio.NewReader(f))
	if err != nil {
		return err
	}
	if size.Width < 1 || size.Height < 1 || size.Width > maxGIFSide || size.Height > maxGIFSide || size.Width*size.Height > thumbPixels {
		return errThumb
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	src, err := gif.Decode(bufio.NewReader(f))
	if err != nil {
		return err
	}
	return jpeg.Encode(w, shrink(src, thumbWidth), &jpeg.Options{Quality: 75})
}

// shrink takes the average of the pixels that become one.
func shrink(src image.Image, width int) image.Image {
	b := src.Bounds()
	if b.Dx() <= width {
		return src
	}
	height := max(1, b.Dy()*width/b.Dx())
	out := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		y0, y1 := b.Min.Y+y*b.Dy()/height, b.Min.Y+(y+1)*b.Dy()/height
		for x := range width {
			x0, x1 := b.Min.X+x*b.Dx()/width, b.Min.X+(x+1)*b.Dx()/width
			var sum [3]uint32
			for yy := y0; yy < y1; yy++ {
				for xx := x0; xx < x1; xx++ {
					r, g, bl, _ := src.At(xx, yy).RGBA()
					sum[0] += r >> 8
					sum[1] += g >> 8
					sum[2] += bl >> 8
				}
			}
			n, at := uint32((y1-y0)*(x1-x0)), out.PixOffset(x, y)
			for c, v := range sum {
				out.Pix[at+c] = uint8(v / n)
			}
			out.Pix[at+3] = 255
		}
	}
	return out
}
