package nvr

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/motion"
	"go2rtc-nvr/internal/vision"
)

func TestLookInsideOfTapoClips(t *testing.T) {
	man, chair := thing(vision.Person, 0.9, 0.1, ""), thing(vision.Person, 0.65, 0.6, "")
	seen := eyes{"man": {man}, "garden with a chair": {thing(vision.Person, 0.3, 0.6, "")}, "chair": {chair}, "coat": {thing(vision.Person, 0.55, 0.3, "")}, "car": {thing(vision.Vehicle, 0.9, 0, "red")}}
	for _, c := range []struct {
		name, thumb string
		inside      []string // at the moments of the clip
		off         bool
		people      int
		looks       int
	}{
		{"he comes later", "garden", []string{"garden", "man", "man"}, false, 1, 2},
		{"he is on the thumbnail", "man", []string{"man"}, false, 1, 0},
		{"nobody comes", "garden", []string{"garden", "coat", "car", "garden"}, false, 0, 4},
		{"it was there before", "garden with a chair", []string{"chair", "chair", "chair", "chair"}, false, 0, 4},
		{"turned off", "garden", []string{"man"}, true, 0, 0},
		{"no ffmpeg", "garden", nil, false, 0, 1},
	} {
		r := newTapoRig(t)
		name := fmt.Sprintf("%d-%d", time.Now().Unix()-3600, time.Now().Unix()-3560)
		r.write(t, "videos/"+name+".mp4")
		if err := os.WriteFile(filepath.Join(r.dir, tapoThumbs, name+".jpg"), []byte(c.thumb), 0o644); err != nil {
			t.Fatal(err)
		}
		looks := 0
		r.look.eyes = seen.see
		r.look.inside = func(_ context.Context, video string, second float64) ([]byte, error) {
			if looks++; looks > len(c.inside) {
				return nil, errors.New("no program")
			}
			if filepath.Base(video) != name+".mp4" || second <= 0 || second >= 40 {
				t.Errorf("%s: %s at %v s", c.name, video, second)
			}
			return []byte(c.inside[looks-1]), nil
		}
		if err := r.cfg.Update(func(d *config.Data) error {
			d.Defaults.Recognition.Enabled, d.Defaults.Recognition.Inside = true, !c.off
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := r.SetFolder("", config.Folder{Name: "Front", Path: r.dir}); err != nil {
			t.Fatal(err)
		}
		r.look.catchUp(t.Context(), func(Recording) {})
		if n := len(r.store.List(RecordingFilter{Trigger: vision.Person})); n != c.people || looks != c.looks {
			t.Errorf("%s: %d clips with a person after %d looks", c.name, n, looks)
		}
	}
}

func TestMoments(t *testing.T) {
	for _, c := range []struct {
		seconds float64
		want    []float64
	}{{0, nil}, {5, []float64{3}}, {16, []float64{5.5, 8.5}}, {60, []float64{5.5, 8.5, 15, 36}}} {
		if got := moments(c.seconds); !slices.Equal(got, c.want) {
			t.Errorf("%v s: %v, want %v", c.seconds, got, c.want)
		}
	}
}

// What moved is looked at from close up, but only when it is small.
func TestLookCloser(t *testing.T) {
	small, large := make(motion.Map, 9), motion.Map(slices.Repeat([]uint16{0xffff}, 9))
	small[4], small[5] = 0x0300, 0x0300 // the columns 8 and 9
	cat := vision.Thing{Kind: vision.Animal, Score: 0.3, X: 0.5, Y: 0.45, W: 0.12, H: 0.2}
	for _, c := range []struct {
		name  string
		where motion.Map
		looks int
		want  []string
	}{{"a cat", small, 1, []string{vision.Animal}}, {"everything", large, 0, nil}, {"not known", nil, 0, nil}} {
		r, looks := newTestEyes(t, everything, nil), 0
		r.closer = func(_ []byte, x, y, w, h float64) ([]vision.Thing, error) {
			if looks++; x > 0.5 || x+w < 0.625 || y > 4./9 || y+h < 6./9 || w > 0.4 || h > 0.5 {
				t.Errorf("looked at %v %v %v %v", x, y, w, h)
			}
			return []vision.Thing{cat}, nil
		}
		if got := r.lookCloser("yard", time.Now(), shot{jpeg: []byte("p"), where: c.where}, c.where); !slices.Equal(got.Things, c.want) || looks != c.looks {
			t.Errorf("%s: %v after %d looks", c.name, got.Things, looks)
		}
	}
}

// Something that only looks a little like a person does not count when the motion was
// elsewhere, but somebody who is seen well does.
func TestStillAndUnsureIsNobody(t *testing.T) {
	left := motion.Map(slices.Repeat([]uint16{0x7}, 9))
	for score, want := range map[float64]int{0.6: 0, 0.8: 1} {
		r := newTestEyes(t, everything, eyes{"p": {thing(vision.Person, score, 0.6, "")}})
		if got := r.look("cellar", time.Now(), []byte("p"), left, true); len(got.Things) != want {
			t.Errorf("score %v: %v", score, got.Things)
		}
	}
}
