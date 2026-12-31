package motion

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"testing"

	"go2rtc-nvr/internal/config"
)

// Frame size patterns seen on real cameras.
var patterns = map[string]struct {
	gop    int
	pFrame func(i int) int // i counts P-frames from the keyframe
}{
	"even":           {30, func(i int) int { return 7500 + i%3*200 }},
	"every other":    {30, func(i int) int { return []int{3600, 21800}[i%2] }},
	"three layers":   {30, func(i int) int { return []int{3100, 6900, 14700}[i%3] }},
	"mostly skipped": {30, func(i int) int { return []int{200, 100, 12500, 2100}[i%4] }},
	"repair frame": {30, func(i int) int {
		if i == 0 {
			return 26000
		}
		return 2500 + i%5*300
	}},
	"spike in GOP": {28, func(i int) int {
		if i == 9 {
			return 4000
		}
		return 1000 + i%2*250
	}},
	"long GOP": {250, func(i int) int { return 3000 + i%2*500 }},
}

// feed sends n frames to d and returns the number of frames until the first
// trigger, or -1.
func feed(d *BitrateDetector, gop, n int, size func(i int) int) int {
	for k := range n {
		if k%gop == 0 {
			d.OnKeyframe()
			continue
		}
		if moving, _ := d.Observe(size(k%gop - 1)); moving {
			return k
		}
	}
	return -1
}

func TestBitrateDetector(t *testing.T) {
	for name, p := range patterns {
		t.Run(name, func(t *testing.T) {
			d := NewBitrateDetector(1.85, 900, 5)
			if at := feed(d, p.gop, 1500, p.pFrame); at >= 0 {
				t.Fatalf("false alarm at frame %d", at)
			}
			quiet := d.BaselineBytes()
			moving := func(i int) int { return p.pFrame(i) + int(1.5*quiet) }
			if at := feed(d, p.gop, 30, moving); at < 0 {
				t.Errorf("motion not found within 30 frames, baseline %.0f, threshold %.0f", quiet, d.ThresholdBytes())
			}
		})
	}
}

func TestBitrateDetectorAcceptsNewNormal(t *testing.T) {
	d := NewBitrateDetector(1.85, 900, 5)
	feed(d, 30, 300, func(int) int { return 3000 })
	// Night mode doubles the noise for good: at most a short alarm.
	night := func(int) int { return 7500 }
	if feed(d, 30, 60, night) < 0 {
		t.Error("a jump of the bitrate should be reported first")
	}
	for range 1200 {
		d.Observe(7500)
	}
	if moving, ratio := d.Observe(7500); moving {
		t.Errorf("still alarmed, ratio %.2f", ratio)
	}
}

func TestBitrateDetectorIgnoresEncoderQuirks(t *testing.T) {
	normal := func(int) int { return 11000 }
	quirks := map[string]func(d *BitrateDetector) int{
		"one huge frame": func(d *BitrateDetector) int {
			return feed(d, 30, 30, func(i int) int {
				if i == 5 {
					return 130000
				}
				return 11000
			})
		},
		"silence for some seconds": func(d *BitrateDetector) int {
			return max(feed(d, 60, 60, func(int) int { return 300 }), feed(d, 60, 120, normal))
		},
	}
	for name, quirk := range quirks {
		d := NewBitrateDetector(1.85, 900, 5)
		feed(d, 30, 600, normal)
		if at := quirk(d); at >= 0 {
			t.Errorf("%s: false alarm at frame %d", name, at)
		}
	}
}

func picture(base uint8, objects ...image.Rectangle) []byte {
	img := image.NewGray(image.Rect(0, 0, 640, 360)) // one grid cell is 10x10
	for y := range 360 {
		for x := range 640 {
			v := base + uint8(x/16) // some texture
			for _, o := range objects {
				if (image.Point{X: x, Y: y}).In(o) {
					v = 220
				}
			}
			img.SetGray(x, y, color.Gray{Y: v})
		}
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85})
	return buf.Bytes()
}

func TestJPEGDetector(t *testing.T) {
	person := image.Rect(300, 100, 350, 230)
	drops := []image.Rectangle{}
	for i := range 40 {
		x, y := i%10*60+20, i/10*80+20
		drops = append(drops, image.Rect(x, y, x+10, y+10))
	}
	// Together they change as much of the picture as a person does.
	cats := []image.Rectangle{image.Rect(40, 300, 90, 330), image.Rect(300, 300, 350, 330), image.Rect(500, 200, 550, 230)}
	left := []config.Zone{{X: 0, Y: 0, W: 0.3, H: 1}}

	for _, c := range []struct {
		name    string
		next    []byte
		minSize float64
		zones   []config.Zone
		want    bool
	}{
		{"same picture", picture(40), 0, nil, false},
		{"brighter picture", picture(90), 0, nil, false},
		{"person", picture(40, person), 0, nil, true},
		{"person, small things ignored", picture(40, person), 2, nil, true},
		{"cats, small things ignored", picture(40, cats...), 2, nil, false},
		{"cats", picture(40, cats...), 0, nil, true},
		{"person in a brighter picture", picture(90, person), 0, nil, true},
		{"rain", picture(40, drops...), 0, nil, false},
		{"person outside of the zone", picture(40, person), 0, left, false},
	} {
		d := NewJPEGDetector(20, 1, c.minSize, false, c.zones)
		if c, err := d.Observe(picture(40)); c.Moved || err != nil {
			t.Fatalf("first picture: %+v err=%v", c, err)
		}
		if got, err := d.Observe(c.next); got.Moved != c.want || err != nil {
			t.Errorf("%s: %+v, err=%v", c.name, got, err)
		}
	}
	if _, err := NewJPEGDetector(20, 1, 0, false, nil).Observe([]byte("junk")); err == nil {
		t.Error("a broken picture must be reported")
	}
}

func TestChangeIsMeasured(t *testing.T) {
	d := NewJPEGDetector(20, 1, 0, false, nil)
	_, _ = d.Observe(picture(40))
	// 8x4 and 2x2 cells of 64x36; the larger one is in the top left corner.
	got, err := d.Observe(picture(40, image.Rect(0, 0, 80, 40), image.Rect(600, 320, 620, 340)))
	if err != nil || got.Size < 1.3 || got.Size > 1.5 || got.Area < got.Size {
		t.Errorf("change = %+v, err=%v", got, err)
	}
	if len(got.Where) != 9 || got.Where[0] != 0b11 || got.Where[8] != 1<<15 || got.Where[4] != 0 {
		t.Errorf("map = %b", got.Where)
	}
}

func TestSensitivityAbove(t *testing.T) {
	for _, noise := range []float64{0, .3, 1, 5} {
		for _, ratio := range []float64{1.2, 1.9, 3} {
			s := SensitivityAbove(ratio, noise)
			if at := ThresholdRatio(s, noise); at < ratio-1e-9 {
				t.Errorf("noise %.1f: sensitivity %.2f triggers at %.2f, want at least %.2f", noise, s, at, ratio)
			}
		}
	}
}

func BenchmarkBitrateDetector(b *testing.B) {
	d := NewBitrateDetector(1.85, 900, 5)
	for i := range b.N {
		d.Observe(3000 + i%3*500)
	}
}

func TestPartOfThePicture(t *testing.T) {
	m := make(Map, mapH)
	if m.Part() != 0 || Map(nil).Part() != 0 {
		t.Error("nothing moved")
	}
	for i := range m {
		m[i] = 0x00ff
	}
	if m.Part() != 0.5 {
		t.Errorf("half of the picture is %v", m.Part())
	}
}
