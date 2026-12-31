package vision

import "image"

// Colors that a vehicle can have.
var Colors = []string{"red", "orange", "yellow", "green", "blue", "black", "grey", "white"}

// colorOf returns the colour of most of the body of a vehicle, or "" in the black
// and white picture of a night camera. Under a street lamp there are colours.
func colorOf(img image.Image, t Thing) string {
	if !hasColors(img) {
		return ""
	}
	b := img.Bounds()
	at := pixels(img)
	const n = 48
	// The middle of the box, without the ground, the sky and most of the glass.
	votes := map[string]int{}
	paint, total := 0, 0
	for i := range n * n {
		x := t.X + t.W*(0.12+0.76*float64(i%n)/n)
		y := t.Y + t.H*(0.30+0.45*float64(i/n)/n)
		h, s, v := hsv(at(int(x*float64(b.Dx()-1)), int(y*float64(b.Dy()-1))))
		total++
		switch {
		case s > 0.35 && v > 0.18:
			paint++
			votes[hue(h)]++
		case v < 0.25:
			votes["black"]++
		case v > 0.72:
			votes["white"]++
		default:
			votes["grey"]++
		}
	}
	// Windows, wheels and shadows are never coloured, so a part is enough.
	names := Colors
	if paint*4 >= total {
		names = Colors[:5]
	}
	best := names[0]
	for _, name := range names {
		if votes[name] > votes[best] {
			best = name
		}
	}
	return best
}

// hasColors tells a picture by day, or under a lamp, from one of a night camera.
func hasColors(img image.Image) bool {
	b, at := img.Bounds(), pixels(img)
	const n = 48
	colored := 0
	for i := range n * n {
		if _, s, v := hsv(at(i%n*b.Dx()/n, i/n*b.Dy()/n)); s > 0.3 && v > 0.2 {
			colored++
		}
	}
	return colored*200 >= n*n
}

func hue(h float32) string {
	switch {
	case h < 14 || h >= 330:
		return "red"
	case h < 42:
		return "orange"
	case h < 68:
		return "yellow"
	case h < 170:
		return "green"
	}
	return "blue"
}

// hsv returns the hue in degrees, saturation and brightness from 0 to 1.
func hsv(r, g, b float32) (h, s, v float32) {
	top, low := max(r, g, b), min(r, g, b)
	d := top - low
	if d == 0 {
		return 0, 0, top / 255
	}
	switch top {
	case r:
		h = (g - b) / d
	case g:
		h = 2 + (b-r)/d
	default:
		h = 4 + (r-g)/d
	}
	if h *= 60; h < 0 {
		h += 360
	}
	return h, d / top, top / 255
}
