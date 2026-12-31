package motion

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

// room is a scene with things in it, on which a light may shine and somebody stand.
func room(light func(x, y int) float64, somebody image.Rectangle) Scene {
	s := make(Scene, gridW*gridH)
	for y := range gridH {
		for x := range gridW {
			v := 60 + float64((x*x*7+y*y*13+x*y*5)%50) // the things
			v *= light(x, y)
			if (image.Point{X: x, Y: y}).In(somebody) {
				v = 30 + float64((x*5+y*11)%90)
			}
			s[y*gridW+x] = uint8(min(v, 255))
		}
	}
	return s
}

func TestLightIsNoMotion(t *testing.T) {
	nobody, person := image.Rectangle{}, image.Rect(20, 8, 32, 34)
	lamp := func(int, int) float64 { return 1 }
	dark := func(x, _ int) float64 { return .35 + float64(x)/200 } // infrared light does not reach all of it
	sun := func(x, y int) float64 {
		if x < 20 && y < 20 {
			return 1.9
		}
		return 1
	}
	for _, c := range []struct {
		name  string
		light func(x, y int) float64
		who   image.Rectangle
		want  bool
	}{
		{"nothing", lamp, nobody, false},
		{"the camera adapts to the dark", dark, nobody, false},
		{"the sun comes out", sun, nobody, false},
		{"somebody comes", lamp, person, true},
		{"somebody comes and the sun with them", sun, person, true},
		{"a cat comes while the camera adapts", dark, image.Rect(38, 22, 44, 26), true},
	} {
		before, now := room(lamp, nobody), room(c.light, c.who)
		if got := NewJPEGDetector(20, 1, 0, false, nil).Compare(before, now); got.Moved != c.want {
			t.Errorf("%s: %+v", c.name, got)
		}
		if got := NewJPEGDetector(20, 1, 0, true, nil).Compare(before, now); got.Moved != (c.name != "nothing") {
			t.Errorf("%s, when light counts: %+v", c.name, got)
		}
	}
}

func BenchmarkCompare(b *testing.B) {
	flat := func(int, int) float64 { return 1 }
	before, now := room(flat, image.Rectangle{}), room(func(x, _ int) float64 { return .35 + float64(x)/200 }, image.Rectangle{})
	d := NewJPEGDetector(20, 1, 0, false, nil)
	for range b.N {
		d.Compare(before, now)
	}
}

func TestNightVisionIsNoMotion(t *testing.T) {
	picture := func(night bool, somebody int) []byte {
		img := image.NewRGBA(image.Rect(0, 0, 320, 180))
		for y := range 180 {
			for x := range 320 {
				c := color.RGBA{uint8(90 + x/4%60), uint8(60 + y/2%70), 50, 255}
				if night { // plants are bright and fabrics lose their pattern
					g := uint8(40 + (x*y/300)%150)
					c = color.RGBA{g, g, g, 255}
				}
				if somebody > 0 && x > somebody && x < somebody+60 && y > 40 {
					c = color.RGBA{20, 20, 20, 255}
				}
				img.Set(x, y, c)
			}
		}
		var b bytes.Buffer
		_ = jpeg.Encode(&b, img, nil)
		return b.Bytes()
	}
	see := func(light bool, pictures ...[]byte) (moved []bool) {
		d := NewJPEGDetector(15, 1, 0, light, nil)
		for _, p := range pictures {
			c, err := d.Observe(p)
			if err != nil {
				t.Fatal(err)
			}
			moved = append(moved, c.Moved)
		}
		return moved
	}
	if m := see(false, picture(false, 0), picture(true, 0), picture(true, 0), picture(false, 0)); m[1] || m[2] || m[3] {
		t.Errorf("nobody there: %v", m)
	}
	// Somebody turned on the lamp, which ended the night vision. The next picture shows them.
	if m := see(false, picture(true, 0), picture(false, 100), picture(false, 160)); m[1] || !m[2] {
		t.Errorf("somebody walks: %v", m)
	}
	if m := see(true, picture(false, 0), picture(true, 0)); !m[1] {
		t.Error("it does not count although light should")
	}
}
