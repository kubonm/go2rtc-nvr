package motion

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

func TestBitrateDetector(t *testing.T) {
	d := NewBitrateDetector(1.85, 900, 5)

	// Simulate 3 quiet GOPs where every GOP has a periodic 4000-byte encoder spike
	// at P-frame #3 plus normal quiet VBR variance (850-1650 B) without triggering.
	for gop := 0; gop < 3; gop++ {
		d.OnKeyframe()
		for i := 0; i < 28; i++ {
			sz := 950
			if i == 2 {
				sz = 4000
			} else if i == 3 || i == 4 {
				sz = 1750
			} else if i%2 == 0 {
				sz = 1250
			}
			trig, ratio := d.Observe(sz)
			if trig {
				t.Fatalf("unexpected false trigger on periodic GOP spike (gop=%d i=%d ratio=%.2f)", gop, i, ratio)
			}
		}
	}

	// Simulate a mild VBR drift (1500-1700 B for several frames) when nothing moves;
	// should NOT trigger with raised 1.85x threshold and consecutive=5 guard.
	d.OnKeyframe()
	for i := 0; i < 28; i++ {
		sz := 1450
		if i%3 == 0 {
			sz = 1650
		}
		trig, ratio := d.Observe(sz)
		if trig {
			t.Fatalf("unexpected false trigger on mild VBR drift (i=%d ratio=%.2f)", i, ratio)
		}
	}

	// Now simulate real motion (hand wave / person walking) raising P-frames to 3400 B.
	d.OnKeyframe()
	var triggered bool
	for i := 0; i < 25; i++ {
		trig, _ := d.Observe(3400)
		if trig {
			triggered = true
			break
		}
	}
	if !triggered {
		t.Fatalf("expected real motion burst to trigger")
	}
}

func makeTestJPEG(fill uint8, boxX, boxY, boxW, boxH int, boxVal uint8) []byte {
	img := image.NewGray(image.Rect(0, 0, 320, 180))
	for y := 0; y < 180; y++ {
		for x := 0; x < 320; x++ {
			v := fill
			if x >= boxX && x < boxX+boxW && y >= boxY && y < boxY+boxH {
				v = boxVal
			}
			img.SetGray(x, y, color.Gray{Y: v})
		}
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85})
	return buf.Bytes()
}

func TestJPEGDetector(t *testing.T) {
	d := NewJPEGDetector(20, 2.0, nil)

	f1 := makeTestJPEG(40, 0, 0, 0, 0, 0)
	trig, _, err := d.Observe(f1)
	if err != nil || trig {
		t.Fatalf("first frame should not trigger, err=%v", err)
	}

	// Identical frame should not trigger.
	trig, pct, err := d.Observe(f1)
	if err != nil || trig || pct > 0.5 {
		t.Fatalf("identical frame triggered: trig=%v pct=%v err=%v", trig, pct, err)
	}

	// Frame with bright moving object (~15% area).
	f2 := makeTestJPEG(40, 80, 40, 100, 80, 220)
	trig, pct, err = d.Observe(f2)
	if err != nil || !trig || pct < 5.0 {
		t.Fatalf("expected motion trigger, got trig=%v pct=%v err=%v", trig, pct, err)
	}
}
