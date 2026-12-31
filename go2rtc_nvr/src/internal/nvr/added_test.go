package nvr

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/vision"
)

// The thumbnail with the largest change may be a door. When it shows nobody, the other
// pictures of the clip are looked at until one does, and that is the thumbnail then.
func TestAnotherPictureShowsIt(t *testing.T) {
	seen := eyes{"man": {thing(vision.Person, 0.9, 0.1, "")}, "cat": {thing(vision.Animal, 0.9, 0.6, "")}, "edge": {thing(vision.Person, 0.75, 0, "")}}
	for _, c := range []struct {
		name     string
		thorough bool
		pictures []string // with less and less change
		thumb    string
		things   []string
		looks    int
	}{
		{"the thumbnail is enough", false, []string{"man", "cat", "door"}, "man", []string{"person"}, 1},
		{"another one shows it", false, []string{"door", "wall", "man", "cat"}, "man", []string{"person"}, 3},
		{"the best is the thumbnail", false, []string{"edge", "man", "cat"}, "man", []string{"person"}, 2},
		{"nobody", false, []string{"door", "wall"}, "door", nil, 2},
		{"all are wanted", true, []string{"door", "man", "wall", "cat"}, "man", []string{"animal", "person"}, 4},
		{"only so many are kept", false, []string{"door", "wall", "wall", "wall", "wall", "man"}, "door", nil, 1 + extraPictures},
	} {
		r := newRig(t, config.ModeOff, nil)
		cfg, _, err := config.Load(filepath.Join(t.TempDir(), "config.json"))
		if err != nil {
			t.Fatal(err)
		}
		what := everything
		what.Thorough = c.thorough
		if err := cfg.Update(func(d *config.Data) error { d.Defaults.Recognition = what; return nil }); err != nil {
			t.Fatal(err)
		}
		look, looks := newRecognizer(cfg, r.store), 0
		look.eyes = func(picture []byte) ([]vision.Thing, error) { looks++; return seen.see(picture) }
		r.mu.Lock()
		r.look = look
		r.mu.Unlock()
		eventually(t, "a clip", func() bool {
			r.mu.Lock()
			defer r.mu.Unlock()
			return r.startClipLocked(triggerMotion, 1, []byte("start"), r.ring.SnapshotFromFirstKeyframe()) == nil
		})
		r.mu.Lock()
		cr := r.recorder
		cr.thumb = shot{}
		for i, p := range slices.Backward(c.pictures) { // the largest comes last
			cr.SetThumb(shot{jpeg: []byte(p), size: float64(10 - i)})
		}
		r.finishClipLocked()
		r.mu.Unlock()
		eventually(t, "the saved clip", func() bool { return len(r.clips()) == 1 })
		rec := r.clips()[0]
		path, _ := r.store.ThumbPath(rec.ID)
		if thumb, _ := os.ReadFile(path); string(thumb) != c.thumb || !slices.Equal(rec.Things, c.things) || looks != c.looks {
			t.Errorf("%s: thumbnail %q, things %v, %d looks", c.name, thumb, rec.Things, looks)
		}
	}
}

func TestAddMissedMark(t *testing.T) {
	r := newTapoRig(t)
	r.look.path = filepath.Join(t.TempDir(), "recognized.json")
	start := time.Now().Add(-time.Hour)
	for _, id := range []string{"a", "b"} {
		r.store.Add(Recording{ID: id, Stem: "garden/" + id, CameraID: "garden", CameraName: "Garden", Trigger: triggerMotion, StartTime: start, HasThumb: true,
			Seen: Seen{Things: []string{vision.Animal}, Marks: []Mark{markOf(thing(vision.Animal, .9, .1, ""))}}})
	}
	shows := func(id string) []string { _, rec, _ := r.store.VideoPath(id); return rec.Things }

	if n, err := r.Add([]string{"a"}, vision.Person, true); n != 1 || err != nil || !slices.Equal(shows("a"), []string{"animal", "person"}) || len(shows("b")) != 1 {
		t.Fatalf("%d changed, %v: %v %v", n, err, shows("a"), shows("b"))
	}
	if n, _ := r.Add([]string{"a"}, vision.Person, true); n != 0 {
		t.Error("added twice")
	}
	// What the NVR finds later does not take it away, nor does a lesson about the same place.
	r.store.setSeen("a", Seen{Things: []string{vision.Vehicle}, Look: recognitionVersion})
	if !slices.Equal(shows("a"), []string{"person", "vehicle"}) {
		t.Errorf("after another look: %v", shows("a"))
	}
	if _, _, err := r.Correct(Correction{IDs: []string{"a"}, Kind: vision.Person, By: ByUser}); err == nil {
		t.Error("an added mark became a mistake of the recognition")
	}
	cameras, _ := r.Learning(time.Now())
	if k := cameras[0].Kinds[vision.Person]; k == nil || k.Missed != 1 || k.Marked != 1 || k.Wrong != 0 {
		t.Errorf("statistics: %+v", k)
	}
	// Only what was added can be taken back.
	if n, _ := r.Add([]string{"a", "b"}, vision.Animal, false); n != 0 || len(shows("b")) != 1 {
		t.Error("took a mark of the NVR away")
	}
	if n, _ := r.Add([]string{"a"}, vision.Person, false); n != 1 || !slices.Equal(shows("a"), []string{"vehicle"}) {
		t.Errorf("taken back: %d, %v", n, shows("a"))
	}
	for _, wrong := range []struct{ id, kind string }{{"a", "ghost"}, {"nothing", vision.Person}} {
		if _, err := r.Add([]string{wrong.id}, wrong.kind, true); err == nil {
			t.Errorf("%v was accepted", wrong)
		}
	}
	// A learned mistake comes with the clip and the place that show it.
	if _, _, err := r.Correct(Correction{IDs: []string{"b"}, Kind: vision.Animal, By: ByUser}); err != nil {
		t.Fatal(err)
	}
	cameras, _ = r.Learning(time.Now())
	if m := cameras[0].Mistakes; len(m) != 1 || m[0].Clip != "b" || m[0].Box[0] != .1 {
		t.Errorf("mistakes: %+v", m)
	}
}
