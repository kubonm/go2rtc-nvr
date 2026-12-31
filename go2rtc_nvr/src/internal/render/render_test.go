package render

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"math"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func job(cams ...Camera) *Job {
	return &Job{Cameras: cams, From: 1_000_000, To: 1_100_000, Speed: 16, FPS: 10, Columns: len(cams), Width: 64 * len(cams), Height: 36}
}

// Time without any recording is left out, and a camera without one is black meanwhile.
func TestMoments(t *testing.T) {
	a := Camera{Clips: []Clip{{"a1", 1_000_000, 1_010_000}, {"a2", 1_050_000, 1_055_000}}}
	b := Camera{Clips: []Clip{{"b1", 990_000, 1_004_000}, {"b2", 1_040_000, 1_041_000}, {"b3", 1_053_000, 1_058_000}}}
	j := job(a, b)
	got, err := j.moments()
	if err != nil {
		t.Fatal(err)
	}
	want := []int64{1_000_000, 1_001_600, 1_003_200, 1_004_800, 1_006_400, 1_008_000, 1_009_600, 1_040_000, 1_050_000, 1_051_600, 1_053_200, 1_054_800, 1_056_400}
	if !slices.Equal(got, want) {
		t.Fatalf("moments = %v", got)
	}
	if got, want := a.pieces(got), []piece{{"a1", 0, 7}, {"", 0, 1}, {"a2", 0, 4}, {"", 0, 1}}; !slices.Equal(got, want) {
		t.Errorf("a = %v", got)
	}
	if got, want := b.pieces(got), []piece{{"b1", 10_000, 3}, {"", 0, 4}, {"b2", 0, 1}, {"", 0, 2}, {"b3", 200, 3}}; !slices.Equal(got, want) {
		t.Errorf("b = %v", got)
	}

	if err := job(Camera{}).Check(); !errors.Is(err, ErrNothing) {
		t.Errorf("no clips: %v", err)
	}
	long := job(Camera{Clips: []Clip{{"x", 0, 1e12}}})
	long.To = 1e11
	if err := long.Check(); !errors.Is(err, ErrTooLong) {
		t.Errorf("too long: %v", err)
	}
	for _, change := range []func(*Job){
		func(j *Job) { j.Columns = 3 }, func(j *Job) { j.Columns = 0 }, func(j *Job) { j.Width++ }, func(j *Job) { j.Height = 35 },
		func(j *Job) { j.Speed = 0 }, func(j *Job) { j.FPS = 0 }, func(j *Job) { j.To = j.From }, func(j *Job) { j.Width = 128_000 },
		func(j *Job) { j.Stamp = &Stamp{} }, func(j *Job) { j.Speed = math.NaN() },
		func(j *Job) { j.Cameras[0].Sound = true }, func(j *Job) { j.Speed, j.FPS, j.Cameras[0].Sound = 1, 7, true },
		func(j *Job) { j.Cameras[0].Crop = &Crop{.6, 0, .5} }, func(j *Job) { j.Cameras[0].Crop = &Crop{0, math.NaN(), .5} }, func(j *Job) { j.Cameras[0].Crop = &Crop{} },
		func(j *Job) { j.Cameras[0].Covers = []Rect{{-1, 0, 5, 5}} }, func(j *Job) { j.Cameras[0].Covers = []Rect{{0, math.MaxInt, 5, 5}} }, func(j *Job) { j.Cameras[0].Covers = make([]Rect, 51) },
	} {
		wrong := job(a, b)
		change(wrong)
		if err := wrong.Check(); err == nil || errors.Is(err, ErrNothing) {
			t.Errorf("%+v: %v", wrong, err)
		}
	}
}

func label(t *testing.T, w, h int) *Label {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := range w * h {
		img.Set(i%w, i/w, color.White)
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	l, err := NewLabel(b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestStamp(t *testing.T) {
	s := &Stamp{Glyphs: label(t, 24, 4), Chars: "0123456789:.", Widths: slices.Repeat([]int{2}, 12), Format: "{d}.{m}.{y} {H}:{M}:{S}", Zone: time.UTC, X: 2, Up: 10, Pad: 2, Height: 8, Drop: 2}
	if !s.OK() {
		t.Fatal("not accepted")
	}
	if got := s.text(time.Date(2026, 12, 3, 4, 5, 6, 0, time.UTC).UnixMilli()); got != "3.12.2026 04:05:06" {
		t.Errorf("text = %q", got)
	}
	p := newPicture(64, 36)
	s.draw(p, 0)
	if on, back, out := p.data[28*64+4], p.data[26*64+2], p.data[24*64+4]; on != 235 || back != 16 || out != 16 {
		t.Errorf("white %d, background %d, outside %d", on, back, out)
	}
	s.X, s.Up = 60, 2 // it ends outside of the picture
	s.draw(p, 0)
	if _, err := NewLabel([]byte("GIF89a")); err == nil {
		t.Error("something else than a PNG was accepted")
	}
}

// The real thing, where ffmpeg is installed.
func TestRun(t *testing.T) {
	program := Program()
	if program == "" {
		t.Skip("no ffmpeg")
	}
	dir := t.TempDir()
	clip := func(name, colour, size string, seconds string) string {
		path := filepath.Join(dir, name+".mp4")
		if out, err := exec.Command(program, "-loglevel", "error", "-f", "lavfi", "-i", "color=c="+colour+":s="+size+":r=25:d="+seconds, "-c:v", "libx264", "-g", "50", "-pix_fmt", "yuv420p", path).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
		return path
	}
	left := Camera{Label: label(t, 6, 4), Clips: []Clip{{clip("red", "red", "640x360", "10"), 1_000_000, 1_010_000}, {clip("blue", "blue", "640x360", "4"), 1_010_000, 1_020_000}}}
	right := Camera{Clips: []Clip{{clip("green", "lime", "480x480", "10"), 1_005_000, 1_015_000}, {filepath.Join(dir, "missing.mp4"), 1_015_000, 1_018_000}}}

	for _, gif := range []bool{false, true} {
		j := job(left, right)
		j.Speed, j.GIF, j.Out = 10, gif, filepath.Join(dir, "out.part")
		part := 0.0
		if err := j.Run(t.Context(), func(p float64) {
			if p < part {
				t.Errorf("progress went back to %v", p)
			}
			part = p
		}); err != nil {
			t.Fatal(err)
		}
		raw, err := exec.Command(program, "-loglevel", "error", "-i", j.Out, "-f", "rawvideo", "-pix_fmt", "rgb24", "pipe:1").Output()
		if err != nil || len(raw) != 20*128*36*3 {
			t.Fatalf("gif %v: %d pictures, %v", gif, len(raw)/(128*36*3), err)
		}
		// The colour of a camera in a picture.
		at := func(frame, x, y int) string {
			c := raw[(frame*36+y)*128*3+x*3:][:3]
			name := ""
			for i, letter := range "RGB" {
				if c[i] > 128 {
					name += string(letter)
				}
			}
			return name
		}
		var seen []string
		for f := range 20 {
			seen = append(seen, at(f, 32, 25)+"/"+at(f, 96, 18))
		}
		want := slices.Concat(slices.Repeat([]string{"R/"}, 5), slices.Repeat([]string{"R/G"}, 5), slices.Repeat([]string{"B/G"}, 5), slices.Repeat([]string{"B/"}, 5))
		if !slices.Equal(seen, want) {
			t.Errorf("gif %v: %s", gif, strings.Join(seen, " "))
		}
		if at(7, 3, 2) != "RGB" || at(7, 68, 18) != "" {
			t.Errorf("gif %v: label %q, edge beside a square picture %q", gif, at(7, 3, 2), at(7, 68, 18))
		}
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "out.part.*")); len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}

	ctx, stop := context.WithCancel(t.Context())
	j := job(left, right)
	j.Speed, j.Out = 1, filepath.Join(dir, "stopped.part")
	if err := j.Run(ctx, func(float64) { stop() }); !errors.Is(err, context.Canceled) {
		t.Errorf("stopped: %v", err)
	}
	j.Out = filepath.Join(dir, "no", "folder.part")
	if err := j.Run(t.Context(), func(float64) {}); err == nil || !strings.Contains(err.Error(), "ffmpeg") {
		t.Errorf("no folder: %v", err)
	}
}

// Nothing of what was covered is left but the mean, and everything beside it stays.
func TestCover(t *testing.T) {
	p := newPicture(64, 48)
	for i := range p.data {
		p.data[i] = byte(i * 37)
	}
	before := slices.Clone(p.data)
	p.cover(9, 6, 41, 30)
	colours := make(map[byte]bool)
	for y := range 48 {
		for x := range 64 {
			i := y*64 + x
			if x >= 8 && x < 42 && y >= 6 && y < 30 {
				colours[p.data[i]] = true
			} else if p.data[i] != before[i] {
				t.Fatalf("%d,%d changed", x, y)
			}
		}
	}
	if len(colours) > 6 {
		t.Errorf("%d shades are left", len(colours))
	}
	p.cover(60, 40, 500, 500) // goes on outside of the picture
	p.cover(70, 60, 80, 80)
}

// Cameras are heard at the right time, together or alone, in slow motion as well, and only a part of the picture is shown.
func TestSoundAndCrop(t *testing.T) {
	program := Program()
	if program == "" {
		t.Skip("no ffmpeg")
	}
	t.Parallel()
	dir := t.TempDir()
	clip := func(name, tone string, extra ...string) string {
		path := filepath.Join(dir, name+".mp4")
		args := []string{"-loglevel", "error", "-f", "lavfi", "-i", "color=c=red:s=320x180:r=25:d=4,drawbox=x=160:y=0:w=160:h=180:c=blue:t=fill"}
		if tone != "" {
			args = append(args, "-f", "lavfi", "-i", "sine=frequency="+tone+":sample_rate=16000:duration=4", "-c:a", "aac")
		}
		args = append(append(args, "-c:v", "libx264", "-g", "25", "-pix_fmt", "yuv420p"), extra...)
		if out, err := exec.Command(program, append(args, path)...).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
		return path
	}
	low, high, mute := clip("low", "300"), clip("high", "3000"), clip("mute", "")
	// loud returns how loud each half second is below and above 1000 Hz.
	loud := func(path string) (lows, highs []bool) {
		half := func(filter string) (out []bool) {
			raw, err := exec.Command(program, "-loglevel", "error", "-i", path, "-map", "0:a:0", "-af", filter, "-ar", "8000", "-ac", "1", "-f", "s16le", "pipe:1").Output()
			if err != nil {
				t.Fatal(err)
			}
			for at := 0; at+8000 <= len(raw); at += 8000 {
				sum := 0.0
				for i := at; i < at+8000; i += 2 {
					v := float64(int16(uint16(raw[i]) | uint16(raw[i+1])<<8))
					sum += v * v
				}
				out = append(out, math.Sqrt(sum/4000) > 400)
			}
			return out
		}
		return half("lowpass=f=600,lowpass=f=600"), half("highpass=f=2000,highpass=f=2000")
	}
	const T, F = true, false
	for name, c := range map[string]struct {
		speed       float64
		first, both bool
		lows, highs []bool
	}{
		// The first camera has 4 seconds, the second one begins after 2 and has a silent clip behind.
		"both":   {1, true, true, []bool{T, T, T, T, T, T, T, T, F, F, F, F, F, F, F, F, F, F, F, F}, []bool{F, F, F, F, T, T, T, T, T, T, T, T, F, F, F, F, F, F, F, F}},
		"second": {2, false, true, []bool{F, F, F, F, F, F, F, F, F, F}, []bool{F, F, T, T, T, T, F, F, F, F}},
		"slow":   {.5, true, false, append(slices.Repeat([]bool{T}, 16), slices.Repeat([]bool{F}, 24)...), slices.Repeat([]bool{F}, 40)},
	} {
		j := job(Camera{Sound: c.first, Clips: []Clip{{low, 1_000_000, 1_004_000}}, Crop: &Crop{.6, .3, .4}},
			Camera{Sound: c.both, Clips: []Clip{{high, 1_002_000, 1_006_000}, {mute, 1_006_000, 1_010_000}}, Covers: []Rect{{0, 0, 64, 36}}})
		j.Speed, j.FPS, j.Out = c.speed, 25, filepath.Join(dir, name+".part")
		if err := j.Run(t.Context(), func(float64) {}); err != nil {
			t.Fatal(name, err)
		}
		lows, highs := loud(j.Out)
		// AAC may be a little longer than the pictures.
		n := int(math.Round(20 / c.speed))
		if len(lows) < n || !slices.Equal(lows[:n], c.lows) || !slices.Equal(highs[:n], c.highs) {
			t.Errorf("%s: low %v, high %v", name, lows, highs)
		}
		raw, err := exec.Command(program, "-loglevel", "error", "-i", j.Out, "-f", "rawvideo", "-pix_fmt", "rgb24", "pipe:1").Output()
		if frames := len(raw) / (128 * 36 * 3); err != nil || frames != int(250/c.speed) {
			t.Fatalf("%s: %d pictures, %v", name, frames, err)
		}
		pixel := func(x, y int) string {
			c := raw[(20*36+y)*128*3+x*3:][:3]
			return strconv.FormatBool(c[0] > 128) + strconv.FormatBool(c[2] > 128)
		}
		if got := pixel(4, 18); got != "falsetrue" { // the blue half only
			t.Errorf("%s: cropped picture is %s", name, got)
		}
		at := (int(75/c.speed)*36+18)*128*3 + (64+34)*3 // of the blue half in the second camera, where most of the square was red
		if c := raw[at:][:3]; c[0] < 100 || c[2] > 128 {
			t.Errorf("%s: %v can be seen under the cover", name, c)
		}
	}
	j := job(Camera{Sound: true, Clips: []Clip{{mute, 1_000_000, 1_004_000}}})
	j.Speed, j.FPS, j.Out = 1, 25, filepath.Join(dir, "silent.part")
	if err := j.Run(t.Context(), func(float64) {}); err != nil {
		t.Fatal(err)
	}
	if out, _ := exec.Command(program, "-hide_banner", "-i", j.Out).CombinedOutput(); strings.Contains(string(out), "Audio:") {
		t.Error("a video without any sound has a silent track")
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "*.part.*")); len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}
}
