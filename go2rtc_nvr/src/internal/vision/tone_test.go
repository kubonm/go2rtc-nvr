package vision

import (
	"image/color"
	"testing"
)

func TestTone(t *testing.T) {
	cat := Thing{Kind: Animal, X: 0.4, Y: 0.4, W: 0.2, H: 0.2}
	tone := func(ground, fur uint8, day bool) Tone {
		img := street(640, 360)
		paint(img, color.RGBA{ground, ground, ground, 255}, 0, 0, 640, 360)
		paint(img, color.RGBA{fur, fur, fur, 255}, 256, 144, 384, 216)
		return toneOf(img, cat, day)
	}
	black, brighter, tabby := tone(120, 25, false), tone(170, 38, false), tone(120, 65, false)
	if d := Differ(black, brighter); d > 6 {
		t.Errorf("in a brighter picture the same one differs by %.1f", d)
	}
	if d := Differ(black, tabby); d < 25 {
		t.Errorf("another one differs only by %.1f", d)
	}
	if d := Differ(black, tone(120, 25, true)); d > 0 {
		t.Errorf("by day the same one differs by %.1f", d)
	}
	whole := toneOf(street(64, 36), Thing{W: 1, H: 1}, true) // nothing is around it
	if whole == (Tone{}) {
		t.Error("no tone")
	}
}
