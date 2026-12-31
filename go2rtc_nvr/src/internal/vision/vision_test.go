package vision

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"math"
	"slices"
	"testing"
)

func paint(img draw.Image, c color.Color, x0, y0, x1, y1 int) {
	draw.Draw(img, image.Rect(x0, y0, x1, y1), image.NewUniform(c), image.Point{}, draw.Src)
}

// street has a figure in its middle that is simple, but enough for the model.
func street(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	paint(img, color.RGBA{120, 170, 220, 255}, 0, 0, w, h/2)
	paint(img, color.RGBA{90, 120, 70, 255}, 0, h/2, w, h)
	return img
}

func encode(t testing.TB, img image.Image) []byte {
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 92}); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// The results of the reference (ONNX Runtime 1.32) for a picture that anybody can
// compute again: every channel is a slow wave.
func TestSameAsReference(t *testing.T) {
	n, err := newNet(model)
	if err != nil {
		t.Fatal(err)
	}
	x := &tensor{shape: []int{1, 3, 416, 416}, data: make([]float32, 3*416*416)}
	wave(x)
	heads, err := n.run(x)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range reference {
		c, h, w := heads[i].dims()
		if side := 52 >> i; c != 85 || h != side || w != side {
			t.Fatalf("grid %d is %dx%dx%d", i, c, h, w)
		}
		for k, v := range want {
			if got := heads[i].data[k*7*h*w+(h/2)*w+w/3]; math.Abs(float64(got-v)) > 1e-3 {
				t.Errorf("grid %d, channel %d: %v instead of %v", i, k*7, got, v)
			}
		}
	}
}

func wave(x *tensor) {
	_, h, w := x.dims()
	for i := range x.data {
		c, y, px := i/(h*w), i/w%h, i%w
		x.data[i] = float32((y*(c+1) + px*(3-c)) % 256)
	}
}

func TestFindNothing(t *testing.T) {
	for _, size := range [][2]int{{640, 360}, {1920, 1080}, {240, 135}, {360, 640}, {33, 17}} {
		found, err := Find(encode(t, street(size[0], size[1])))
		if err != nil {
			t.Fatal(size, err)
		}
		for _, f := range found {
			if f.Score >= Sure {
				t.Errorf("%v: %+v in an empty picture", size, f)
			}
		}
	}
	if _, err := Find([]byte("no picture")); err == nil {
		t.Error("no error for a broken picture")
	}
	if _, err := newNet(model[:len(model)/2]); err == nil {
		t.Error("no error for a damaged model")
	}
}

func TestColor(t *testing.T) {
	car := Thing{Kind: Vehicle, X: 0.25, Y: 0.4, W: 0.5, H: 0.4}
	for want, c := range map[string]color.RGBA{
		"red": {170, 25, 30, 255}, "blue": {30, 60, 160, 255}, "green": {30, 110, 50, 255}, "yellow": {225, 200, 40, 255},
		"black": {25, 25, 28, 255}, "grey": {120, 122, 125, 255}, "white": {232, 232, 235, 255},
	} {
		day := street(640, 360)
		paint(day, c, 160, 144, 480, 288)
		paint(day, color.RGBA{30, 32, 35, 255}, 200, 150, 440, 200) // windows
		if got := colorOf(day, car); got != want {
			t.Errorf("a %s car is %q", want, got)
		}
		night := image.NewGray(day.Bounds())
		draw.Draw(night, night.Bounds(), day, image.Point{}, draw.Src)
		if got := colorOf(night, car); got != "" {
			t.Errorf("a %s car is %q in the dark", want, got)
		}
	}
}

func TestDistinct(t *testing.T) {
	a := Thing{Kind: Person, Score: 0.6, X: 0.1, Y: 0.1, W: 0.2, H: 0.4}
	b, c, d := a, a, a
	b.Score, b.X = 0.8, 0.12
	c.Kind = Animal
	d.X = 0.5
	if got := distinct([]Thing{a, b, c, d}); len(got) != 3 || got[0] != b {
		t.Errorf("%+v", got)
	}
}

func BenchmarkFind(b *testing.B) {
	picture := encode(b, street(640, 360))
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Find(picture); err != nil {
			b.Fatal(err)
		}
	}
}

// A cat in the dark looks a little like a person, and somebody who bends down a
// little like a dog.
func TestPersonOrAnimal(t *testing.T) {
	at := func(kind string, y, h float64) Thing {
		return Thing{Kind: kind, Score: 0.5, X: 0.1, Y: y, W: 0.1, H: h}
	}
	for name, s := range map[string]struct {
		found []Thing
		want  string
	}{
		"a small one that may be both":     {[]Thing{at(Person, 0.4, 0.3), at(Animal, 0.4, 0.3)}, Animal},
		"a tall one that may be both":      {[]Thing{at(Animal, 0.3, 0.6), at(Person, 0.3, 0.6)}, Person},
		"it fills the picture":             {[]Thing{at(Animal, 0.1, 0.9)}, Person},
		"it bends down close by":           {[]Thing{{Kind: Animal, Score: 0.4, X: 0.4, Y: 0.2, W: 0.4, H: 0.6}}, Person},
		"a dog close by":                   {[]Thing{{Kind: Animal, Score: 0.8, X: 0.4, Y: 0.2, W: 0.4, H: 0.6}}, Animal},
		"a small person":                   {[]Thing{at(Person, 0.4, 0.3)}, Person},
		"a person with a dog in front":     {[]Thing{at(Person, 0.4, 0.3), at(Animal, 0.6, 0.1)}, Person},
		"a small animal":                   {[]Thing{at(Animal, 0.4, 0.3)}, Animal},
		"a person in front of a vehicle":   {[]Thing{at(Person, 0.4, 0.3), at(Vehicle, 0.4, 0.3)}, Person},
		"a vehicle that fills the picture": {[]Thing{at(Vehicle, 0.1, 0.9)}, Vehicle},
	} {
		if got := settle(s.found); got[0].Kind != s.want {
			t.Errorf("%s: %s", name, got[0].Kind)
		}
	}
}

// Somebody close to the camera is only seen in the small picture, a cat is not.
func TestWithNear(t *testing.T) {
	near, cat := Thing{Kind: Person, Score: 0.9, X: 0.4, W: 0.6, H: 1}, Thing{Kind: Animal, Score: 0.6, X: 0.1, Y: 0.7, W: 0.2, H: 0.2}
	animal, lower := near, near
	animal.Kind, animal.Score = Animal, 0.4
	lower.Score = 0.3
	less := near
	less.Score *= onlySmall
	less.First = less.Score
	for name, c := range map[string]struct {
		found, small []Thing
		want         []Thing
	}{
		"only in the small one": {nil, []Thing{near}, []Thing{less}},
		"in both":               {[]Thing{lower}, []Thing{near}, []Thing{near}},
		"taken for an animal":   {[]Thing{animal}, []Thing{near}, []Thing{near}},
		"it is worse there":     {[]Thing{near}, []Thing{lower}, []Thing{near}},
		"a cat":                 {nil, []Thing{cat}, nil},
	} {
		if got := withNear(c.found, c.small); !slices.Equal(got, c.want) {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

func TestPartsOfPerson(t *testing.T) {
	person := Thing{Kind: Person, Score: 0.7, X: 0.4, Y: 0.1, W: 0.4, H: 0.9}
	at := func(kind string, x, y float64) Thing {
		return Thing{Kind: kind, Score: 0.7, X: x, Y: y, W: 0.15, H: 0.2}
	}
	for name, c := range map[string]struct {
		other Thing
		want  []string
	}{
		"hair":                {at(Animal, 0.5, 0.1), []string{Person}},
		"an arm":              {at(Person, 0.5, 0.5), []string{Person}},
		"a cat at the feet":   {at(Animal, 0.5, 0.8), []string{Person, Animal}},
		"a cat behind":        {at(Animal, 0.75, 0.2), []string{Person, Animal}},
		"somebody else there": {at(Person, 0.1, 0.2), []string{Person, Person}},
	} {
		var got []string
		for _, v := range whole(settle([]Thing{person, c.other})) {
			got = append(got, v.Kind)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// A part of a cat at the edge looks like somebody, so more of its surroundings are seen.
func TestAroundTheEdge(t *testing.T) {
	const w, h = 1920, 1080
	for name, c := range map[string]struct {
		thing Thing
		size  float64 // of the surroundings, times the thing
	}{
		"in the middle":         {Thing{Kind: Person, X: 0.5, Y: 0.4, W: 0.06, H: 0.2}, closeUp},
		"at the left edge":      {Thing{Kind: Person, X: 0, Y: 0.4, W: 0.06, H: 0.2}, atEdge},
		"in the corner":         {Thing{Kind: Person, X: 0.94, Y: 0.8, W: 0.06, H: 0.2}, atEdge},
		"an animal at the edge": {Thing{Kind: Animal, X: 0, Y: 0.4, W: 0.06, H: 0.2}, closeUp},
	} {
		x, y, half := around(c.thing, w, h)
		if got := 2 * half / (c.thing.H * h); got < c.size-0.01 || got > c.size+0.01 {
			t.Errorf("%s: %.2f times the size", name, got)
		}
		if c.size == atEdge && (x < half || y < half || x+half > w+0.01 || y+half > h+0.01) {
			t.Errorf("%s: %.0f, %.0f and %.0f around are not in the picture", name, x, y, half)
		}
	}
	person, animal := Thing{Kind: Person, X: 0, Y: 0.4, W: 0.1, H: 0.2}, Thing{Kind: Animal, X: 0, Y: 0.4, W: 0.1, H: 0.2}
	if got := notBoth([]Thing{animal, person}); len(got) != 1 || got[0].Kind != Person {
		t.Errorf("both in one place: %v", got)
	}
	if got := notBoth([]Thing{animal}); len(got) != 1 {
		t.Error("the animal is lost")
	}
}
