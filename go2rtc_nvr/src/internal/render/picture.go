package render

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"strings"
	"time"
)

// picture is a frame in YUV 4:2:0.
type picture struct {
	w, h int
	data []byte
}

func newPicture(w, h int) *picture {
	p := &picture{w, h, make([]byte, w*h*3/2)}
	p.black(0, 0, w, h)
	return p
}

// planes calls fn for the brightness and both colours, with sizes halved for the colours.
func (p *picture) planes(fn func(plane []byte, stride, div int, black byte)) {
	n, c := p.w*p.h, p.w*p.h/4
	fn(p.data[:n], p.w, 1, 16)
	fn(p.data[n:n+c], p.w/2, 2, 128)
	fn(p.data[n+c:], p.w/2, 2, 128)
}

func (p *picture) black(x, y, w, h int) {
	p.planes(func(plane []byte, stride, div int, black byte) {
		for row := y / div; row < (y+h)/div; row++ {
			line := plane[row*stride+x/div:][:w/div]
			for i := range line {
				line[i] = black
			}
		}
	})
}

// put copies the frame of a camera, or black without one.
func (p *picture) put(frame []byte, x, y, w, h int) {
	if frame == nil {
		p.black(x, y, w, h)
		return
	}
	p.planes(func(plane []byte, stride, div int, _ byte) {
		for row := range h / div {
			n := copy(plane[(y/div+row)*stride+x/div:][:w/div], frame)
			frame = frame[n:]
		}
	})
}

// cover leaves only a few large squares of the part between two corners. They are the
// mean of what was there, so nobody can get it back.
func (p *picture) cover(x0, y0, x1, y1 int) {
	x0, y0, x1, y1 = x0&^1, y0&^1, min(p.w, (x1+1)&^1), min(p.h, (y1+1)&^1)
	if x1 <= x0 || y1 <= y0 {
		return
	}
	side := max(16, (min(x1-x0, y1-y0)/2+1)&^1)
	p.planes(func(plane []byte, stride, div int, _ byte) {
		for top := y0; top < y1; top += side {
			for left := x0; left < x1; left += side {
				right, bottom := min(x1, left+side)/div, min(y1, top+side)/div
				sum := 0
				for y := top / div; y < bottom; y++ {
					for _, v := range plane[y*stride+left/div : y*stride+right] {
						sum += int(v)
					}
				}
				mean := byte(sum / max(1, (right-left/div)*(bottom-top/div)))
				for y := top / div; y < bottom; y++ {
					row := plane[y*stride+left/div : y*stride+right]
					for i := range row {
						row[i] = mean
					}
				}
			}
		}
	})
}

// shade mixes a pixel with a grey one. alpha is 0 to 255.
func (p *picture) shade(x, y int, luma, alpha uint32) {
	if x < 0 || y < 0 || x >= p.w || y >= p.h || alpha == 0 {
		return
	}
	mix := func(at *byte, to uint32) { *at = byte((uint32(*at)*(255-alpha) + to*alpha + 127) / 255) }
	mix(&p.data[y*p.w+x], luma)
	if x%2+y%2 == 0 {
		n, c := p.w*p.h, p.w*p.h/4
		i := y/2*(p.w/2) + x/2
		mix(&p.data[n+i], 128)
		mix(&p.data[n+c+i], 128)
	}
}

// Label is a small grey picture with transparent parts. The browser draws it, because
// it has letters for every language.
type Label struct {
	X, Y        int // from the corner of the picture of the camera
	w, h        int
	luma, alpha []uint8
}

const maxLabel = 4096

var errLabel = errors.New("label is not a small PNG")

// NewLabel reads a PNG.
func NewLabel(data []byte) (*Label, error) {
	info, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || info.Width > maxLabel || info.Height > maxLabel/8 {
		return nil, errLabel
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errLabel
	}
	b := img.Bounds()
	l := &Label{w: b.Dx(), h: b.Dy()}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			l.add(img, x, y)
		}
	}
	return l, nil
}

func (l *Label) add(img image.Image, x, y int) {
	r, g, b, a := img.At(x, y).RGBA() // multiplied by the alpha
	luma := uint32(0)
	if a > 0 {
		luma = (299*r + 587*g + 114*b) / 1000 * 255 / a
	}
	l.luma = append(l.luma, uint8(16+min(luma, 255)*219/255))
	l.alpha = append(l.alpha, uint8(a>>8))
}

func (p *picture) blend(l *Label, x, y int) { p.blendPart(l, 0, l.w, x, y) }

// blendPart draws only some columns of the label.
func (p *picture) blendPart(l *Label, from, to, x, y int) {
	for row := range l.h {
		for col := from; col < min(to, l.w); col++ {
			i := row*l.w + col
			p.shade(x+col-from, y+row, uint32(l.luma[i]), uint32(l.alpha[i]))
		}
	}
}

// Stamp writes the time of the pictures. The glyphs lie next to each other in one label.
type Stamp struct {
	Glyphs *Label
	Chars  string
	Widths []int  // of each of the characters
	Format string // with {d} {m} {y} {H} {M} {S}
	Zone   *time.Location
	X, Up  int // from the left and the lower edge to the upper left corner
	Pad    int // on both sides of the text
	Height int
	Drop   int // from the upper edge of the background to the glyphs
}

// OK tells whether all numbers fit together.
func (s *Stamp) OK() bool {
	if s.Glyphs == nil || s.Zone == nil || len([]rune(s.Chars)) != len(s.Widths) || len(s.Format) > 100 || s.Height < 0 || s.Height > maxLabel/8 || s.Pad < 0 || s.Pad > maxLabel/8 {
		return false
	}
	sum := 0
	for _, w := range s.Widths {
		if w < 0 {
			return false
		}
		sum += w
	}
	return sum <= s.Glyphs.w
}

func (s *Stamp) text(ms int64) string {
	at := time.UnixMilli(ms).In(s.Zone)
	return strings.NewReplacer("{d}", at.Format("2"), "{m}", at.Format("1"), "{y}", at.Format("2006"), "{H}", at.Format("15"), "{M}", at.Format("04"), "{S}", at.Format("05")).Replace(s.Format)
}

func (s *Stamp) draw(p *picture, ms int64) {
	chars := []rune(s.Chars)
	type glyph struct{ from, width int }
	var line []glyph
	width := 2 * s.Pad
	for _, r := range s.text(ms) {
		from := 0
		for i, c := range chars {
			if c == r {
				line = append(line, glyph{from, s.Widths[i]})
				width += s.Widths[i]
				break
			}
			from += s.Widths[i]
		}
	}
	x, y := s.X, p.h-s.Up
	for row := range s.Height {
		for col := range min(width, p.w) {
			p.shade(x+col, y+row, 16, 128)
		}
	}
	x += s.Pad
	for _, g := range line {
		p.blendPart(s.Glyphs, g.from, g.from+g.width, x, y+s.Drop)
		x += g.width
	}
}
