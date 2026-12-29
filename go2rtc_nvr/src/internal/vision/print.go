package vision

import (
	"image"
	"math"
)

const (
	printSide = 8
	sameLook  = 0.9 // correlation of two prints from which they show the same thing
)

// Print is how a thing looks, in 8 x 8 shades of grey. Comparing two of them costs
// nothing, so a mistake can be known again without looking at a picture.
type Print [printSide * printSide]byte

func printOf(img image.Image, t Thing) (p Print) {
	const n = 4 // points of a shade in each direction
	b, at := img.Bounds(), pixels(img)
	for i := range p {
		var sum float32
		for j := range n * n {
			x := t.X + t.W*(float64(i%printSide)+(float64(j%n)+0.5)/n)/printSide
			y := t.Y + t.H*(float64(i/printSide)+(float64(j/n)+0.5)/n)/printSide
			r, g, bl := at(min(int(x*float64(b.Dx())), b.Dx()-1), min(int(y*float64(b.Dy())), b.Dy()-1))
			sum += 0.3*r + 0.59*g + 0.11*bl
		}
		p[i] = byte(sum / (n * n))
	}
	return p
}

// Alike tells whether two prints show the same thing, also when one picture is
// brighter. Without any contrast nobody can tell.
func Alike(a, b Print) bool { return likeness(a, b) >= sameLook }

func likeness(a, b Print) float64 {
	var ma, mb float64
	for i := range a {
		ma, mb = ma+float64(a[i])/float64(len(a)), mb+float64(b[i])/float64(len(b))
	}
	var ab, aa, bb float64
	for i := range a {
		x, y := float64(a[i])-ma, float64(b[i])-mb
		ab, aa, bb = ab+x*y, aa+x*x, bb+y*y
	}
	if least := float64(4 * len(a)); aa < least || bb < least {
		return 0
	}
	return ab / math.Sqrt(aa*bb)
}
