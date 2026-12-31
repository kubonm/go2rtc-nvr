// Package vision finds people, animals and vehicles in a single picture. It is
// plain Go without libraries and needs memory only while it looks at one.
//
// The model is YOLOX-Nano by Megvii, see LICENSE-YOLOX, unchanged from
// https://github.com/Megvii-BaseDetection/YOLOX/releases/tag/0.1.1rc0
package vision

import (
	"bytes"
	_ "embed"
	"image"
	"image/jpeg"
	"math"
	"slices"
)

//go:embed yolox_nano.onnx
var model []byte

const (
	Person  = "person"
	Animal  = "animal"
	Vehicle = "vehicle"
)

const (
	// Sure is the score from which a thing counts. A Likely one may be real or a
	// coat on a hook, which depends on what is known about the place, and Certain is
	// for a place where nothing like that is expected. A Weak one only counts where
	// something moves, or when it is known to be there.
	Certain = 0.7
	Sure    = 0.5
	Likely  = 0.4
	Weak    = 0.2

	// A thing below this score gets a second look from close up, at most so many of
	// them in a picture.
	clear       = 0.6
	secondLooks = 2
	closeUp     = 2.5 // times the size of the thing
	atEdge      = 4   // the same for a small person cut off by the edge of the picture
	sameThing   = 0.3 // overlap of the two looks
	seenAgain   = 0.2 // score of the second look
	unseen      = 0.5 // what is left of the score when it is not seen again
	unseenClear = 0.75
	small       = 0.5  // height up to which it may as well be a cat
	large       = 0.7  // height from which it is nobody else than a person
	fills       = 0.15 // of the picture, from which an animal must be clear
	samePlace   = 0.6  // overlap of two kinds that are one thing
	upperPart   = 0.4  // of a person, where the hair is
	inside      = 0.6  // of the hair that lies in the box of the person
	partOf      = 0.8  // of a part of a person
	onlySmall   = 0.65 // what is left of the score when only the small picture shows it

	// Longer side of the picture for the model. People far away need a large one,
	// but a small picture only gets worse when it is enlarged.
	// Who fills most of it, like somebody right at the camera, is seen much better in
	// a small one, which costs a sixth of the time.
	minSide   = 320
	maxSide   = 640
	smallSide = 256

	overlap = 0.45
)

// Thing is something in the picture. The box is relative to its size.
type Thing struct {
	Kind       string
	Score      float64
	First      float64 // score of the first look, which may be better than after the second
	X, Y, W, H float64
	Color      string // of a vehicle, "" in a picture without colours
	Print      Print
	Tone       Tone // of an animal
}

// Doubtful tells that a person takes up so little of the picture that it may as
// well be an animal.
func (t Thing) Doubtful() bool { return t.Kind == Person && t.H < small && !t.Near() }

// kinds of the 80 classes that the model knows.
var kinds = map[int]string{0: Person, 2: Vehicle, 3: Vehicle, 5: Vehicle, 7: Vehicle,
	14: Animal, 15: Animal, 16: Animal, 17: Animal, 18: Animal, 19: Animal, 21: Animal}

// Near tells that somebody is so close that they fill much of the picture, which
// hardly anything else does by chance.
func (t Thing) Near() bool { return t.Kind == Person && t.W*t.H >= fills }

// Cut tells that the edge of the picture cuts it off.
func (t Thing) Cut() bool {
	const edge = 0.01
	return t.X < edge || t.Y < edge || t.X+t.W > 1-edge || t.Y+t.H > 1-edge
}

// Find returns the things in a JPEG picture, the surest first. It looks at the
// whole picture, at a small one for who is close to the camera, and then once more,
// from close up, at what it is not sure about.
func Find(picture []byte) ([]Thing, error) {
	img, err := jpeg.Decode(bytes.NewReader(picture))
	if err != nil {
		return nil, err
	}
	n, err := newNet(model)
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	longer := max(b.Dx(), b.Dy())
	found, err := look(n, img, min(max(longer, minSide), maxSide))
	if err != nil {
		return nil, err
	}
	if longer > smallSide {
		near, err := look(n, img, smallSide)
		if err != nil {
			return nil, err
		}
		found = withNear(found, near)
	}
	looks := 0
	for i, t := range found {
		if looks == secondLooks || t.Near() || (t.Score >= clear && !upright(img, t) && !t.Doubtful()) {
			continue
		}
		looks++
		if found[i], err = lookAgain(n, img, t); err != nil {
			return nil, err
		}
	}
	found = slices.DeleteFunc(found, func(t Thing) bool { return upright(img, t) })
	return describe(img, whole(single(distinct(settle(found))))), nil
}

// describe adds how the things look.
func describe(img image.Image, found []Thing) []Thing {
	day := len(found) > 0 && hasColors(img)
	for i := range found {
		found[i].Print = printOf(img, found[i])
		if found[i].Kind == Animal {
			found[i].Tone = toneOf(img, found[i], day)
		}
		if found[i].Kind == Vehicle {
			found[i].Color = colorOf(img, found[i])
		}
	}
	return found
}

// withNear adds who fills much of the small picture. What both pictures show in the
// same place has the better of both scores.
func withNear(found, small []Thing) []Thing {
	for _, t := range small {
		if t.Kind == Vehicle || t.W*t.H < fills {
			continue
		}
		t.Kind = Person
		i := slices.IndexFunc(found, func(o Thing) bool { return o.Kind == Person && Overlap(o, t) >= sameThing })
		if i < 0 { // it may be only the hair
			i = slices.IndexFunc(found, func(o Thing) bool { return o.Kind == Animal && Overlap(o, t) >= overlap })
		}
		if i < 0 {
			t.Score *= onlySmall
			t.First = t.Score
			if t.Score >= Weak {
				found = append(found, t)
			}
		} else if t.Score > found[i].Score && (found[i].Kind == Person || t.Score >= clear) {
			found[i] = t
		}
	}
	return distinct(found)
}

// look runs the model once, with the longer side of the picture scaled to side.
func look(n *net, img image.Image, side int) ([]Thing, error) {
	input, scale := prepare(img, side)
	heads, err := n.run(input)
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	var found []Thing
	for i, head := range heads {
		found = append(found, read(head, float64(int(8)<<i)/scale, float64(b.Dx()), float64(b.Dy()))...)
	}
	return distinct(found), nil
}

// lookAgain looks at the surroundings of a thing in the full resolution. The better
// of both looks counts, if both see something, and the closer one decides what it
// is. What only the first one saw is mostly a trick of the light.
func lookAgain(n *net, img image.Image, t Thing) (Thing, error) {
	part, ok := img.(interface {
		SubImage(r image.Rectangle) image.Image
	})
	if !ok {
		return t, nil
	}
	b := img.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	x, y, half := around(t, w, h)
	near := image.Rect(int(x-half), int(y-half), int(x+half), int(y+half)).Add(b.Min).Intersect(b)
	if near.Dx() < 16 || near.Dy() < 16 {
		return t, nil
	}
	found, err := lookAt(n, part.SubImage(near), near, b)
	if err != nil {
		return t, err
	}
	if t.Doubtful() && t.Cut() {
		found = notBoth(found)
	}
	first := t.Score
	// They are sorted, the surest first.
	i := slices.IndexFunc(settle(found), func(v Thing) bool { return v.Score >= seenAgain && Overlap(v, t) >= sameThing })
	if i < 0 && t.Score >= clear {
		t.Score *= unseenClear
	} else if i < 0 {
		t.Score *= unseen
	} else {
		found[i].Score = max(found[i].Score, t.Score)
		t = found[i]
	}
	t.First = first
	t.Score = max(t.Score, Weak) // enough for what is known to be there
	return t, nil
}

// around returns the middle of the surroundings of a thing and half of their size, in
// a picture of w x h. At the edge half of them would be missing, and a part of a cat
// looks like somebody, so there they are larger and moved into the picture.
func around(t Thing, w, h float64) (x, y, half float64) {
	x, y, half = (t.X+t.W/2)*w, (t.Y+t.H/2)*h, closeUp/2*max(t.W*w, t.H*h)
	if t.Doubtful() && t.Cut() {
		half = min(half*atEdge/closeUp, w/2, h/2)
		x, y = min(max(x, half), w-half), min(max(y, half), h-half)
	}
	return x, y, half
}

// notBoth leaves out animals that are seen as a person as well.
func notBoth(found []Thing) []Thing {
	return slices.DeleteFunc(slices.Clone(found), func(v Thing) bool {
		return v.Kind == Animal && slices.ContainsFunc(found, func(o Thing) bool { return o.Kind == Person && Overlap(o, v) > samePlace })
	})
}

// lookAt runs the model on a part of a picture. The boxes are those in the whole.
func lookAt(n *net, img image.Image, part, whole image.Rectangle) ([]Thing, error) {
	found, err := look(n, img, min(max(part.Dx(), part.Dy(), minSide), maxSide))
	w, h := float64(whole.Dx()), float64(whole.Dy())
	for i := range found {
		v := &found[i]
		v.X, v.W = (float64(part.Min.X-whole.Min.X)+v.X*float64(part.Dx()))/w, v.W*float64(part.Dx())/w
		v.Y, v.H = (float64(part.Min.Y-whole.Min.Y)+v.Y*float64(part.Dy()))/h, v.H*float64(part.Dy())/h
	}
	return found, err
}

// FindIn looks from close up at a part of a JPEG picture, given like the box of a
// thing. It is for a part in which something moved and Find saw nothing.
func FindIn(picture []byte, x, y, w, h float64) ([]Thing, error) {
	img, err := jpeg.Decode(bytes.NewReader(picture))
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	whole, ok := img.(interface {
		SubImage(r image.Rectangle) image.Image
	})
	near := image.Rect(int(x*float64(b.Dx())), int(y*float64(b.Dy())), int((x+w)*float64(b.Dx())), int((y+h)*float64(b.Dy()))).Add(b.Min).Intersect(b)
	if !ok || near.Dx() < 16 || near.Dy() < 16 {
		return nil, nil
	}
	n, err := newNet(model)
	if err != nil {
		return nil, err
	}
	found, err := lookAt(n, whole.SubImage(near), near, b)
	if err != nil {
		return nil, err
	}
	return describe(img, single(distinct(settle(found)))), nil
}

// upright tells that a vehicle is much taller than wide, which is a person. Of one
// that is coming into the picture there may be only a part.
func upright(img image.Image, t Thing) bool {
	b := img.Bounds()
	complete := t.X > 0.01 && t.X+t.W < 0.99
	return t.Kind == Vehicle && complete && t.H*float64(b.Dy()) > 1.4*t.W*float64(b.Dx())
}

// settle decides about what may be both a person and an animal. A cat in the dark
// looks a little like a person, and somebody who bends down a little like a dog.
// So the size decides, and always about what fills most of the picture.
func settle(found []Thing) []Thing {
	kinds := make([]string, len(found))
	for i, t := range found {
		kinds[i] = t.Kind
		both := slices.ContainsFunc(found, func(o Thing) bool {
			return o.Kind != t.Kind && o.Kind != Vehicle && Overlap(o, t) > samePlace
		})
		switch {
		case t.Kind == Vehicle:
		case t.Kind == Animal && slices.ContainsFunc(found, func(o Thing) bool { return hair(t, o) }):
			kinds[i] = Person
		case t.H >= large, both && t.H >= small, t.W*t.H >= fills && t.Score < clear:
			kinds[i] = Person
		case both:
			kinds[i] = Animal
		}
	}
	for i := range found {
		found[i].Kind = kinds[i]
	}
	return found
}

// hair tells that an animal is the head of a person, which looks like one from above.
func hair(t, person Thing) bool {
	return person.Near() && t.Y < person.Y+person.H*upperPart && within(t, person) >= inside
}

// whole leaves out the parts of a person that is there as a whole.
func whole(found []Thing) []Thing {
	return slices.DeleteFunc(slices.Clone(found), func(t Thing) bool {
		return t.Kind == Person && slices.ContainsFunc(found, func(o Thing) bool {
			return o.Near() && o.W*o.H > t.W*t.H && within(t, o) >= partOf
		})
	})
}

// within is the part of a thing that lies in the box of another one.
func within(t, o Thing) float64 {
	w := min(t.X+t.W, o.X+o.W) - max(t.X, o.X)
	h := min(t.Y+t.H, o.Y+o.H) - max(t.Y, o.Y)
	return max(w, 0) * max(h, 0) / (t.W * t.H)
}

// single keeps the surest of different things in the same place. A person in
// front of a vehicle takes up much less of it.
func single(found []Thing) (out []Thing) {
	for _, t := range found {
		if !slices.ContainsFunc(out, func(o Thing) bool { return Overlap(o, t) > samePlace }) {
			out = append(out, t)
		}
	}
	return out
}

// prepare scales the picture down for the model, which wants blue, green and red
// from 0 to 255 and a size divisible by 32. The rest of the area is grey.
func prepare(img image.Image, side int) (*tensor, float64) {
	b := img.Bounds()
	scale := float64(side) / float64(max(b.Dx(), b.Dy()))
	w, h := int(math.Round(float64(b.Dx())*scale)), int(math.Round(float64(b.Dy())*scale))
	tw, th := (w+31)/32*32, (h+31)/32*32
	t := &tensor{shape: []int{1, 3, th, tw}, data: make([]float32, 3*th*tw)}
	fill(t.data, 114)
	at := pixels(img)
	// Up to 4x4 pixels are averaged, a picture that is too small is only stretched.
	n := min(max(int(math.Round(1/scale)), 1), 4)
	for y := range h {
		for x := range w {
			var r, g, bl float32
			for i := range n * n {
				sx := int((float64(x) + (float64(i%n)+0.5)/float64(n)) / scale)
				sy := int((float64(y) + (float64(i/n)+0.5)/float64(n)) / scale)
				pr, pg, pb := at(min(sx, b.Dx()-1), min(sy, b.Dy()-1))
				r, g, bl = r+pr, g+pg, bl+pb
			}
			p, area := y*tw+x, float32(n*n)
			t.data[p], t.data[th*tw+p], t.data[2*th*tw+p] = bl/area, g/area, r/area
		}
	}
	return t, scale
}

// pixels returns a fast way to read red, green and blue from 0 to 255.
func pixels(img image.Image) func(x, y int) (r, g, b float32) {
	min := img.Bounds().Min
	if m, ok := img.(*image.YCbCr); ok {
		return func(x, y int) (r, g, b float32) {
			c := m.COffset(x+min.X, y+min.Y)
			l, cb, cr := float32(m.Y[m.YOffset(x+min.X, y+min.Y)]), float32(m.Cb[c])-128, float32(m.Cr[c])-128
			return limit(l + 1.402*cr), limit(l - 0.344136*cb - 0.714136*cr), limit(l + 1.772*cb)
		}
	}
	return func(x, y int) (float32, float32, float32) {
		r, g, b, _ := img.At(x+min.X, y+min.Y).RGBA()
		return float32(r >> 8), float32(g >> 8), float32(b >> 8)
	}
}

func limit(v float32) float32 { return min(max(v, 0), 255) }

// read turns one grid of results into things. step is the size of its cells in
// pixels of the picture.
func read(head *tensor, step, width, height float64) (found []Thing) {
	c, h, w := head.dims()
	value := func(channel, cell int) float64 { return float64(head.data[channel*h*w+cell]) }
	for cell := range h * w {
		object := value(4, cell)
		if object < Weak {
			continue
		}
		class, best := 0, 0.0
		for i := range c - 5 {
			if v := value(5+i, cell); v > best {
				class, best = i, v
			}
		}
		kind, score := kinds[class], object*best
		if kind == "" || score < Weak {
			continue
		}
		cx, cy := (value(0, cell)+float64(cell%w))*step/width, (value(1, cell)+float64(cell/w))*step/height
		tw, th := math.Exp(value(2, cell))*step/width, math.Exp(value(3, cell))*step/height
		x0, y0, x1, y1 := max(cx-tw/2, 0), max(cy-th/2, 0), min(cx+tw/2, 1), min(cy+th/2, 1)
		if x1 > x0 && y1 > y0 {
			found = append(found, Thing{Kind: kind, Score: score, First: score, X: x0, Y: y0, W: x1 - x0, H: y1 - y0})
		}
	}
	return found
}

// distinct keeps the surest one of those that lie over each other.
func distinct(found []Thing) (out []Thing) {
	slices.SortFunc(found, func(a, b Thing) int { return int(math.Copysign(1, b.Score-a.Score)) })
	for _, t := range found {
		if !slices.ContainsFunc(out, func(o Thing) bool { return o.Kind == t.Kind && Overlap(o, t) > overlap }) {
			out = append(out, t)
		}
	}
	return out
}

// Overlap is the common part of two boxes, from 0 to 1 for the same place.
func Overlap(a, b Thing) float64 {
	w := min(a.X+a.W, b.X+b.W) - max(a.X, b.X)
	h := min(a.Y+a.H, b.Y+b.H) - max(a.Y, b.Y)
	if w <= 0 || h <= 0 {
		return 0
	}
	return w * h / (a.W*a.H + b.W*b.H - w*h)
}
