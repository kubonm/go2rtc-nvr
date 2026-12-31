package nvr

import (
	"errors"
	"slices"
	"testing"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/vision"
)

func TestSimilar(t *testing.T) {
	s := &Store{byID: map[string]*Recording{}}
	add := func(id, cam string, dark byte, kind string) {
		v := thing(kind, 0.8, 0.1, "")
		for i := range 5 {
			v.Tone[i] = dark + byte(i)
		}
		rec := &Recording{ID: id, CameraID: cam, StartTime: time.Now()}
		rec.show(v)
		s.items, s.byID[id] = append(s.items, rec), rec
	}
	add("black", "yard", 90, vision.Animal)
	add("tabby", "yard", 130, vision.Animal)
	add("black2", "cellar", 98, vision.Animal)
	add("black3", "yard", 92, vision.Animal)
	add("man", "yard", 90, vision.Person)
	find := func(id string, cams ...string) (ids []string) {
		list, err := s.Similar(id, cams)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range list {
			if r.Marks != nil {
				t.Error("the marks are for the program only")
			}
			ids = append(ids, r.ID)
		}
		return ids
	}
	if got := find("black"); !slices.Equal(got, []string{"black3", "black2"}) {
		t.Errorf("similar: %v", got)
	}
	if got := find("black", "cellar"); !slices.Equal(got, []string{"black2"}) {
		t.Errorf("in the cellar: %v", got)
	}
	if got := find("man"); got != nil {
		t.Errorf("like a man: %v", got)
	}
	s.byID["black3"].Things = nil // somebody corrected it
	if got := find("black"); !slices.Equal(got, []string{"black2"}) {
		t.Errorf("after a correction: %v", got)
	}
	if _, err := s.Similar("gone", nil); !errors.Is(err, config.ErrNotFound) {
		t.Errorf("an unknown clip: %v", err)
	}
}
