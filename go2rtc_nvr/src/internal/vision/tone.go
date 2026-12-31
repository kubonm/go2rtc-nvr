package vision

import (
	"image"
	"math"
	"slices"
)

// Tone is how dark an animal is compared with what is around it, from its darkest
// parts to the brightest, and its colour. A black cat stays black wherever it walks
// and however it is turned, so this finds it again when a Print does not.
type Tone [7]byte

const (
	shades    = 5  // the first ones of a Tone, the other two are the colour
	toneStep  = 32 // for twice the brightness
	toneZero  = 160
	noColours = 0 // in a black and white picture
	surround  = 0.4
)

var shadeAt = [shades]float64{0.1, 0.3, 0.5, 0.7, 0.9}

func toneOf(img image.Image, t Thing, colours bool) (out Tone) {
	const n = 40
	b, at := img.Bounds(), pixels(img)
	point := func(x, y float64) (l, cb, cr float64) {
		r, g, bl := at(min(int(x*float64(b.Dx())), b.Dx()-1), min(int(y*float64(b.Dy())), b.Dy()-1))
		l = 0.299*float64(r) + 0.587*float64(g) + 0.114*float64(bl)
		return l, (float64(bl) - l) * 0.564, (float64(r) - l) * 0.713
	}
	var body, blue, red, around []float64
	for i := range n * n {
		u, v := (float64(i%n)+0.5)/n, (float64(i/n)+0.5)/n
		// The middle half is hardly anything but the thing itself.
		l, cb, cr := point(t.X+t.W*(0.25+0.5*u), t.Y+t.H*(0.25+0.5*v))
		body, blue, red = append(body, l), append(blue, cb), append(red, cr)
		x, y := t.X+t.W*(u*(1+2*surround)-surround), t.Y+t.H*(v*(1+2*surround)-surround)
		if beside := x < t.X || x > t.X+t.W; beside && x >= 0 && x < 1 && y >= 0 && y < 1 {
			l, _, _ := point(x, y)
			around = append(around, l)
		}
	}
	if len(around) == 0 { // it is as wide as the picture
		around = body
	}
	for _, list := range [][]float64{body, blue, red, around} {
		slices.Sort(list)
	}
	ground := around[len(around)/2]
	limit := func(v float64) byte { return byte(math.Round(min(max(v, 1), 255))) }
	for i, p := range shadeAt {
		out[i] = limit(toneZero + toneStep*math.Log2((body[int(p*float64(len(body)))]+8)/(ground+8)))
	}
	out[shades], out[shades+1] = noColours, noColours
	if colours {
		out[shades], out[shades+1] = limit(128+2*blue[len(blue)/2]), limit(128+2*red[len(red)/2])
	}
	return out
}

// Differ tells how different two animals look, 0 for the same. The colour only
// counts when both pictures have one.
func Differ(a, b Tone) float64 {
	sum, n := 0.0, 0
	for i := range a {
		if i >= shades && (a[i] == noColours || b[i] == noColours) {
			continue
		}
		d := float64(a[i]) - float64(b[i])
		sum += d * d
		n++
	}
	return math.Sqrt(sum / float64(n))
}
