package nvr

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/motion"
	"go2rtc-nvr/internal/vision"
)

// eyes tells what a picture shows by its text.
type eyes map[string][]vision.Thing

func (e eyes) see(picture []byte) ([]vision.Thing, error) { return e[string(picture)], nil }

func thing(kind string, score, x float64, color string) vision.Thing {
	return vision.Thing{Kind: kind, Score: score, X: x, Y: 0.4, W: 0.2, H: 0.2, Color: color}
}

func newTestEyes(t *testing.T, what config.Recognition, e eyes) *recognizer {
	t.Helper()
	cfg, _, err := config.Load(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.Update(func(d *config.Data) error { d.Defaults.Recognition = what; return nil }); err != nil {
		t.Fatal(err)
	}
	r := newRecognizer(cfg, &Store{})
	r.eyes = e.see
	return r
}

var everything = config.Recognition{Enabled: true, People: true, Animals: true, Vehicles: true}

func TestLookOnlyForWhatIsWanted(t *testing.T) {
	e := eyes{"all": {thing(vision.Person, 0.6, 0, ""), thing(vision.Animal, 0.7, 0.3, ""), thing(vision.Person, 0.4, 0.6, "")}, "hardly": {thing(vision.Person, 0.4, 0, ""), thing(vision.Animal, 0.3, 0.5, "")}}
	for _, c := range []struct {
		what    config.Recognition
		picture string
		want    []string
	}{
		{everything, "all", []string{"animal", "person"}},
		{everything, "hardly", nil},
		{config.Recognition{Enabled: true, Animals: true}, "all", []string{"animal"}},
		{config.Recognition{People: true}, "all", nil},
		{config.Recognition{Enabled: true}, "all", nil},
	} {
		if got := newTestEyes(t, c.what, e).look("yard", time.Now(), []byte(c.picture), nil, true); !slices.Equal(got.Things, c.want) {
			t.Errorf("%+v, %s: %v, want %v", c.what, c.picture, got.Things, c.want)
		}
	}
	var none *recognizer
	if got := none.look("yard", time.Now(), []byte("all"), nil, true); got.Things != nil || none.parked("yard") != nil {
		t.Error("something was found without eyes")
	}
}

func TestParkedVehicle(t *testing.T) {
	e := eyes{
		"empty":  nil,
		"car":    {thing(vision.Vehicle, 0.8, 0.1, "red")},
		"dark":   {thing(vision.Vehicle, 0.3, 0.11, "")}, // enough for one that is known
		"both":   {thing(vision.Vehicle, 0.8, 0.1, "red"), thing(vision.Vehicle, 0.7, 0.6, "blue")},
		"second": {thing(vision.Vehicle, 0.7, 0.6, "blue")},
	}
	r := newTestEyes(t, everything, e)
	start := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	at := func(minute int) time.Time { return start.Add(time.Duration(minute) * time.Minute) }
	look := func(minute int, picture string) string {
		s := r.look("yard", at(minute), []byte(picture), nil, true)
		if len(s.Things) == 0 {
			return ""
		}
		return s.Things[0] + " " + s.VehicleColor
	}
	steps := []struct {
		minute  int
		picture string
		want    string
		parked  int
	}{
		{0, "car", "", 0}, // it may have been there for days
		{1, "car", "", 1},
		{2, "dark", "", 1},
		{3, "both", "vehicle blue", 1}, // the second one may just pass by
		{4, "car", "", 1},
		{5, "both", "vehicle blue", 1},
		{6, "both", "", 2},
		{7, "empty", "", 2}, // one picture alone may be wrong
		{8, "both", "", 2},
		{10, "second", "", 2},
		{11, "second", "", 2},
		{12, "second", "", 1},
		{20, "both", "vehicle red", 1}, // it is back
		{21, "both", "", 2},
	}
	for _, s := range steps {
		if got := look(s.minute, s.picture); got != s.want {
			t.Errorf("minute %d: %q, want %q", s.minute, got, s.want)
		}
		if got := r.parked("yard"); len(got) != s.parked {
			t.Errorf("minute %d: parked %+v, want %d", s.minute, got, s.parked)
		}
	}
	// A clip from before that comes late changes nothing.
	if got := look(9, "both"); got != "" {
		t.Errorf("a late clip shows %q, but both were there", got)
	}
	// It is known only now that the car came sooner, and the clips after that do not
	// show it as a new one.
	for minute, want := range []string{13: "", 15: "vehicle red", 16: "", 18: ""} {
		if picture := map[int]string{13: "second", 15: "both", 16: "both", 18: "both"}[minute]; picture != "" {
			if got := look(minute, picture); got != want {
				t.Errorf("minute %d, late: %q, want %q", minute, got, want)
			}
		}
	}
	if got := r.parked("yard"); len(got) != 2 || got[1].Since != at(15) || got[1].Color != "red" {
		t.Errorf("parked %+v", got)
	}

	r.save()
	again := newRecognizer(r.cfg, &Store{})
	if got := again.parked("yard"); len(got) != 2 || !got[1].Since.Equal(at(15)) {
		t.Errorf("after a restart: %+v", got)
	}
}

// A car that came and left between two pictures of the timelapse is in several clips,
// which are all late. It came only once.
func TestVehicleOnlyInLateClips(t *testing.T) {
	r := newTestEyes(t, everything, eyes{"empty": nil, "car": {thing(vision.Vehicle, 0.8, 0.1, "red")}})
	start := time.Now()
	for i, s := range []struct {
		minute  int
		picture string
		want    int
	}{{0, "empty", 0}, {30, "empty", 0}, {5, "car", 1}, {10, "car", 0}, {20, "car", 0}, {60, "car", 1}, {61, "car", 0}} {
		if got := r.look("yard", start.Add(time.Duration(s.minute)*time.Minute), []byte(s.picture), nil, true); len(got.Things) != s.want {
			t.Errorf("%d: %q at %d shows %v", i, s.picture, s.minute, got.Things)
		}
		if got := r.parked("yard"); (len(got) > 0) != (s.minute == 61) {
			t.Errorf("%d: parked %+v", i, got)
		}
	}
}

// everywhere something moved.
var everywhere = motion.Map(slices.Repeat([]uint16{0xffff}, 9))

// A shelf in a cellar is taken for a vehicle now and then, a street is not.
func TestVehicleWhereNoneIsExpected(t *testing.T) {
	doubtful, clear := thing(vision.Vehicle, 0.6, 0.1, "grey"), thing(vision.Vehicle, 0.8, 0.6, "red")
	r := newTestEyes(t, everything, eyes{"shelf": {doubtful}, "car": {clear}, "empty": nil})
	start := time.Now()
	for i, s := range []struct {
		picture string
		want    int
	}{{"empty", 0}, {"shelf", 0}, {"shelf", 0}, {"car", 1}, {"shelf", 1}} {
		if got := r.look("yard", start.Add(time.Duration(i)*time.Minute), []byte(s.picture), everywhere, true); len(got.Things) != s.want {
			t.Errorf("%d: %q shows %v", i, s.picture, got.Things)
		}
	}
}

// A chair with a towel looks clearly like a person, in every clip of that camera.
func TestChairIsNobody(t *testing.T) {
	chair, cat := thing(vision.Person, 0.65, 0.1, ""), thing(vision.Animal, 0.6, 0.7, "")
	r := newTestEyes(t, everything, eyes{"chair": {chair, cat}})
	still := make(motion.Map, len(everywhere)) // a map without any motion
	left := motion.Map(slices.Repeat([]uint16{0x1f}, 9))
	start := time.Now()
	for i, s := range []struct {
		moved motion.Map
		want  int
	}{{still, 2}, {still, 2}, {still, 2}, {still, 0}, {everywhere, 0}, {left, 1}, {nil, 2}} {
		if got := r.look("cellar", start.Add(time.Duration(i)*time.Minute), []byte("chair"), s.moved, true); len(got.Things) != s.want {
			t.Errorf("%d: %v instead of %d things", i, got.Things, s.want)
		}
	}
}

// A cat in the dark is hard to recognize, but it is what moved.
func TestWeakThingThatMoved(t *testing.T) {
	there, elsewhere := motion.Map(slices.Repeat([]uint16{0x1f}, 9)), motion.Map(slices.Repeat([]uint16{0xf800}, 9))
	cat, small := thing(vision.Animal, 0.2, 0.1, ""), thing(vision.Person, 0.3, 0.1, "")
	cat.First = 0.3
	tall := small
	tall.H = 0.6
	missed := cat // by the second look
	missed.First = 0.45
	for i, c := range []struct {
		what  vision.Thing
		moved motion.Map
		want  int
	}{{cat, there, 1}, {cat, elsewhere, 0}, {cat, everywhere, 0}, {cat, nil, 0}, {missed, everywhere, 1}, {small, there, 0}, {tall, there, 1}} {
		if got := newTestEyes(t, everything, eyes{"a": {c.what}}).look("cellar", time.Now(), []byte("a"), c.moved, true); len(got.Things) != c.want {
			t.Errorf("%d: %v instead of %d things", i, got.Things, c.want)
		}
	}
}

// Somebody close to the camera counts as soon as they move, however unsure the model
// is, also where often somebody stands.
func TestNearPersonThatMoved(t *testing.T) {
	near := vision.Thing{Kind: vision.Person, Score: 0.25, X: 0.4, Y: 0.1, W: 0.4, H: 0.8}
	r := newTestEyes(t, everything, eyes{"a": {near}})
	still, little := make(motion.Map, len(everywhere)), motion.Map{4: 0xff0, 5: 0xff0, 8: 0}
	for i, c := range []struct {
		moved motion.Map
		want  int
	}{{everywhere, 1}, {everywhere, 1}, {everywhere, 1}, {everywhere, 1}, {little, 0}, {still, 0}, {nil, 0}} {
		if got := r.look("hall", time.Now(), []byte("a"), c.moved, true); len(got.Things) != c.want {
			t.Errorf("%d: %v instead of %d things", i, got.Things, c.want)
		}
	}
}

// From behind a cat looks like somebody far away. What the camera has seen decides.
func TestSmallOnesAreMostlyAnimals(t *testing.T) {
	there := motion.Map{3: 0x1f, 4: 0x1f, 5: 0x1f, 8: 0}
	pictures := eyes{"cat": {thing(vision.Animal, 0.6, 0.1, "")}, "person": {thing(vision.Person, 0.6, 0.1, "")},
		"unsure": {thing(vision.Person, 0.25, 0.1, "")}, "certain": {thing(vision.Person, 0.8, 0.1, "")}}
	for i, c := range []struct {
		before string
		last   string
		moved  motion.Map
		want   []string
	}{
		{"", "person", there, []string{vision.Person}},
		{"cat cat cat", "person", there, []string{vision.Animal}},
		{"cat cat cat", "unsure", there, []string{vision.Animal}},
		{"cat cat cat", "certain", there, []string{vision.Person}},
		{"cat cat cat", "person", everywhere, []string{vision.Person}},
		{"cat cat certain cat", "person", there, []string{vision.Person}},
		{"cat cat", "unsure", there, nil},
	} {
		r := newTestEyes(t, everything, pictures)
		for _, picture := range strings.Fields(c.before) {
			r.look("cellar", time.Now(), []byte(picture), there, true)
		}
		if got := r.look("cellar", time.Now(), []byte(c.last), c.moved, true); !slices.Equal(got.Things, c.want) {
			t.Errorf("%d: %v instead of %v", i, got.Things, c.want)
		}
	}
	r := newTestEyes(t, config.Recognition{Enabled: true, People: true}, pictures)
	for range 3 {
		r.look("cellar", time.Now(), []byte("cat"), there, true)
	}
	if got := r.look("cellar", time.Now(), []byte("person"), there, true); len(got.Things) > 0 {
		t.Errorf("%v on a camera that is only watched for people", got.Things)
	}
}

// A coat on a hook looks a little like a person in every picture.
func TestUsualThingIsNobody(t *testing.T) {
	coat, somebody := thing(vision.Person, 0.4, 0.1, ""), thing(vision.Person, 0.4, 0.6, "")
	well := coat
	well.Score = 0.8
	r := newTestEyes(t, everything, eyes{"coat": {coat}, "both": {coat, somebody}, "well": {well}, "empty": nil})
	start := time.Now()
	for i, s := range []struct {
		picture string
		want    int
	}{{"coat", 1}, {"coat", 1}, {"coat", 1}, {"coat", 0}, {"empty", 0}, {"coat", 0}, {"both", 1}, {"coat", 0}, {"well", 1}} {
		if got := r.look("hall", start.Add(time.Duration(i)*time.Minute), []byte(s.picture), everywhere, true); len(got.Things) != s.want {
			t.Errorf("%d: %q shows %v", i, s.picture, got.Things)
		}
	}
	for _, moved := range []motion.Map{nil, make(motion.Map, 9)} {
		if got := r.look("yard", start, []byte("coat"), moved, true); len(got.Things) != 0 {
			t.Error("nobody knows that something moved there")
		}
	}
	if len(r.parked("hall")) != 0 {
		t.Error("a coat is no vehicle")
	}
}

func TestOwnClipsAreCaughtUp(t *testing.T) {
	changed := 0
	note := func(Recording) { changed++ }
	r := newTapoRig(t)
	r.look.eyes = eyes{"somebody": {thing(vision.Person, 0.9, 0.1, "")}}.see
	add := func(ago time.Duration, trigger, picture string) {
		start := time.Now().Add(-ago)
		stem, f, err := createTemp(r.store.BaseDir(), "garden", trigger, start, extTemp)
		if err != nil {
			t.Fatal(err)
		}
		_ = f.Close()
		rec := Recording{ID: encodeID(stem), CameraID: "garden", Trigger: trigger, StartTime: start, DurationSec: 5, Stem: stem}
		if err := publishClip(r.store.BaseDir(), f.Name(), &rec, []byte(picture)); err != nil {
			t.Fatal(err)
		}
		r.store.addFrom(r.store.BaseDir(), rec)
	}
	add(time.Hour, triggerMotion, "somebody")
	add(2*time.Hour, triggerMotion, "nobody")
	add(3*time.Hour, triggerManual, "somebody")
	add(48*time.Hour, triggerMotion, "somebody")
	if err := r.cfg.Update(func(d *config.Data) error { d.Defaults.Recognition.Enabled = true; return nil }); err != nil {
		t.Fatal(err)
	}
	stopped, cancel := context.WithCancel(t.Context())
	cancel()
	if !r.look.catchUp(stopped, note) || changed > 0 {
		t.Error("it went on although it was stopped")
	}
	if r.look.catchUp(t.Context(), note); changed == 0 {
		t.Error("nothing was found")
	}
	found := r.store.List(RecordingFilter{Trigger: vision.Person})
	if len(found) != 1 {
		t.Fatalf("%d clips with a person, want 1", len(found))
	}
	if meta, err := readMeta(r.store.BaseDir(), found[0].Stem); err != nil || meta.Look != recognitionVersion || len(meta.Things) != 1 {
		t.Errorf("saved as %+v, %v", meta, err)
	}
	if left := r.store.unlabelled(time.Now().Add(-catchUpWith)); len(left) != 0 {
		t.Errorf("%d clips would be looked at again", len(left))
	}
}

func TestVehicleHasToMove(t *testing.T) {
	e := eyes{"empty": nil, "car": {thing(vision.Vehicle, 0.8, 0.1, "red")}}
	still, driving := make(motion.Map, 9), make(motion.Map, 9)
	still[4] = 1 << 15
	for y := range driving {
		driving[y] = 0x00ff
	}
	for want, where := range map[int]motion.Map{0: still, 1: driving} {
		r := newTestEyes(t, everything, e)
		r.look("yard", time.Now(), []byte("empty"), nil, true)
		if got := r.look("yard", time.Now(), []byte("car"), where, true); len(got.Things) != want {
			t.Errorf("%v instead of %d", got, want)
		}
	}
}

func TestRestBetweenOlderClips(t *testing.T) {
	for took, want := range map[time.Duration]float64{100 * time.Millisecond: 0.7, 300 * time.Millisecond: 0.7, 2 * time.Second: 0.1} {
		if share := took.Seconds() / (took + restAfter(took, took)).Seconds(); math.Abs(share-want) > 0.001 {
			t.Errorf("a look of %v takes %.2f of a core, want %.2f", took, share, want)
		}
	}
}

func TestTapoClipsAreRecognized(t *testing.T) {
	changed := 0
	note := func(rec Recording) { // the page counts clips with somebody, so it hears of all
		if changed++; rec.Look == 0 {
			t.Error("told without the look")
		}
	}
	r := newTapoRig(t)
	now := time.Now().Unix()
	name := func(ago int64) string {
		return fmt.Sprintf("%d-%d", now-ago, now-ago+20)
	}
	for ago, picture := range map[int64]string{7200: "nobody", 3600: "somebody", 3 * 86400: "somebody"} {
		r.write(t, "videos/"+name(ago)+".mp4")
		if err := os.WriteFile(filepath.Join(r.dir, tapoThumbs, name(ago)+".jpg"), []byte(picture), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r.look.eyes = eyes{"somebody": {thing(vision.Person, 0.9, 0.1, "")}}.see
	if _, err := r.SetFolder("", config.Folder{Name: "Front", Path: r.dir}); err != nil {
		t.Fatal(err)
	}
	if r.look.catchUp(t.Context(), note); changed > 0 {
		t.Error("recognized although it is off")
	}
	if err := r.cfg.Update(func(d *config.Data) error { d.Defaults.Recognition.Enabled = true; return nil }); err != nil {
		t.Fatal(err)
	}
	people := func() int { return len(r.store.List(RecordingFilter{Trigger: vision.Person})) }
	if more := r.look.catchUp(t.Context(), note); changed != 2 || more || people() != 1 {
		t.Errorf("%d clips with a person, want 1, told of %d", people(), changed)
	}
	r.look.eyes = func([]byte) ([]vision.Thing, error) { t.Error("looked twice"); return nil, nil }
	r.look.catchUp(t.Context(), func(Recording) {})
	r.ScanFolders()
	if people() != 1 || !slices.Contains(r.store.Cameras()[0].Kinds, vision.Person) {
		t.Errorf("forgotten after reading the folder again: %+v", r.store.Cameras())
	}
}

func TestMessageOnlyAboutPeople(t *testing.T) {
	url, got := fakeNtfy(t)
	r := newRig(t, config.ModeOff, nil)
	n := newTestNotifier(t, config.Notify{URL: url, Only: []string{vision.Person}})
	if err := n.cfg.Update(func(d *config.Data) error { d.Defaults.Recognition = everything; return nil }); err != nil {
		t.Fatal(err)
	}
	look := newRecognizer(n.cfg, r.store)
	look.eyes = eyes{"dog": {thing(vision.Animal, 0.9, 0, "")}, "man": {thing(vision.Person, 0.9, 0, "")}}.see
	r.mu.Lock()
	r.notify, r.look = n, look
	r.mu.Unlock()
	eventually(t, "a clip", func() bool {
		r.mu.Lock()
		defer r.mu.Unlock()
		return r.startClipLocked(triggerMotion, 1, []byte("dog"), r.ring.SnapshotFromFirstKeyframe()) == nil
	})
	r.mu.Lock()
	tell := r.told
	r.mu.Unlock()
	eventually(t, "the first look", func() bool { return len(tell.found().Things) == 1 })
	if len(got) != 0 || !tell.waiting() {
		t.Fatal("a message about a dog")
	}
	r.mu.Lock()
	r.triggerMotionLocked(motionHit{score: 5, thumb: []byte("man")})
	r.mu.Unlock()
	if m := next(t, got); m.body != "man" {
		t.Errorf("the picture is %q", m.body)
	}
	r.mu.Lock()
	r.finishClipLocked()
	r.mu.Unlock()
	eventually(t, "the saved clip", func() bool { return len(r.clips()) == 1 })
	if c := r.clips()[0]; !slices.Equal(c.Things, []string{"animal", "person"}) {
		t.Errorf("the clip shows %v", c.Things)
	}
	if len(got) != 0 {
		t.Error("a second message")
	}
	if meta, err := readMeta(r.store.BaseDir(), r.clips()[0].Stem); err != nil || len(meta.Things) != 2 {
		t.Errorf("saved as %+v, %v", meta, err)
	}
}

// printed gives a thing a look: pattern 0, 1, 2 ... look different.
func printed(v vision.Thing, pattern int) vision.Thing {
	for i := range v.Print {
		v.Print[i] = byte((i*i*(pattern+3) + i*pattern*7) % 200)
	}
	return v
}

func TestCorrection(t *testing.T) {
	r := newTapoRig(t)
	coat, somebody := printed(thing(vision.Person, 0.9, 0.1, ""), 1), printed(thing(vision.Person, 0.9, 0.1, ""), 2)
	r.look.eyes = eyes{"coat": {coat}, "somebody": {somebody}, "both": {coat, printed(thing(vision.Person, 0.9, 0.7, ""), 3)}}.see
	if err := r.cfg.Update(func(d *config.Data) error { d.Defaults.Recognition.Enabled = true; return nil }); err != nil {
		t.Fatal(err)
	}
	add := func(ago time.Duration, picture string) {
		start := time.Now().Add(-ago)
		stem, f, err := createTemp(r.store.BaseDir(), "garden", triggerMotion, start, extTemp)
		if err != nil {
			t.Fatal(err)
		}
		_ = f.Close()
		rec := Recording{ID: encodeID(stem), CameraID: "garden", Trigger: triggerMotion, StartTime: start, DurationSec: 5, Stem: stem}
		if err := publishClip(r.store.BaseDir(), f.Name(), &rec, []byte(picture)); err != nil {
			t.Fatal(err)
		}
		r.store.addFrom(r.store.BaseDir(), rec)
	}
	for i, picture := range []string{"coat", "coat", "somebody", "both"} {
		add(time.Duration(50-10*i)*time.Minute, picture)
	}
	r.look.path = filepath.Join(t.TempDir(), "recognized.json")
	r.look.catchUp(t.Context(), func(Recording) {})
	people := func() []Recording { return r.store.List(RecordingFilter{Trigger: vision.Person}) }
	if n := len(people()); n != 4 {
		t.Fatalf("%d clips with a person, want 4", n)
	}
	m := &Manager{store: r.store, look: r.look}
	oldest := people()[3].ID
	changed, lesson, err := m.Correct(Correction{IDs: []string{oldest}, Kind: vision.Person, By: ByUser})
	if err != nil || changed != 2 || len(people()) != 2 || m.Lessons() != 1 {
		t.Fatalf("changed %d, %d left, %v", changed, len(people()), err)
	}
	if _, _, err := m.Correct(Correction{IDs: []string{oldest}, Kind: vision.Person}); !errors.Is(err, config.ErrInvalid) {
		t.Errorf("a clip without a person: %v", err)
	}
	add(time.Minute, "coat")
	r.look.catchUp(t.Context(), func(Recording) {})
	if n := len(people()); n != 2 {
		t.Errorf("the coat is a person again, %d", n)
	}
	again := newRecognizer(r.cfg, r.store)
	again.path = r.look.path
	again.load()
	if len(again.lessons["garden"]) != 1 {
		t.Error("it is forgotten after a restart")
	}
	if cam, by, found := m.LessonCamera(lesson); by != ByUser || !found || cam != "garden" {
		t.Errorf("the lesson is about %q", cam)
	}
	m.Uncorrect(lesson)
	if n := len(people()); n != 4 || m.Lessons() != 0 {
		t.Errorf("%d clips with a person after taking it back, want 4", n)
	}

	// The coat is a cat now, in the old clips and in the next one.
	animals := func() []Recording { return r.store.List(RecordingFilter{Trigger: vision.Animal}) }
	correct := func(c Correction) (int, string) {
		t.Helper()
		changed, id, err := m.Correct(c)
		if err != nil {
			t.Fatal(err)
		}
		return changed, id
	}
	changed, lesson = correct(Correction{IDs: []string{oldest}, Kind: vision.Person, Is: vision.Animal, By: ByAssistant})
	if changed != 2 || len(people()) != 2 || len(animals()) != 2 { // the third coat was never marked, as it was known then
		t.Errorf("changed %d: %d people, %d animals", changed, len(people()), len(animals()))
	}
	add(time.Second, "coat")
	r.look.catchUp(t.Context(), func(Recording) {})
	if len(people()) != 2 || len(animals()) != 3 {
		t.Errorf("the next clip: %d people, %d animals", len(people()), len(animals()))
	}
	cams, days := m.Learning(time.Now())
	if len(cams) != 1 || cams[0].Kinds[vision.Person].Wrong != 2 || cams[0].Kinds[vision.Animal].Marked != 3 || len(cams[0].Mistakes) != 1 || len(days) != learningDays {
		t.Fatalf("learning: %+v %+v", cams, days)
	}
	if l := cams[0].Mistakes[0]; l.By != ByAssistant || l.Is != vision.Animal || l.Clips != 2 || l.Hits != 1 || l.Last.IsZero() {
		t.Errorf("mistake: %+v", l)
	}
	if n := days[learningDays-1].Marked + days[learningDays-2].Marked; n != 5 {
		t.Errorf("%d clips in the last days", n)
	}
	m.Uncorrect(lesson)
	if len(people()) != 4 || len(animals()) != 1 { // the last one was never marked as a person
		t.Errorf("taken back: %d people, %d animals", len(people()), len(animals()))
	}

	// Somebody corrects first and says later what it is.
	_, lesson = correct(Correction{IDs: []string{oldest}, Kind: vision.Person, By: ByUser})
	if changed, again := correct(Correction{IDs: []string{oldest}, Kind: vision.Person, Is: vision.Animal, By: ByUser}); again != lesson || changed != 2 || len(animals()) != 3 || m.Lessons() != 1 {
		t.Errorf("said later: %d changed, %d animals, %d lessons", changed, len(animals()), m.Lessons())
	}
	m.Uncorrect("")

	// The clip shows a person, only the coat in it is none.
	n := len(people())
	if changed, _ := correct(Correction{IDs: []string{oldest}, Kind: vision.Person, Keep: true}); changed != 1 || len(people()) != n-1 || !slices.Contains(people()[len(people())-1].Things, vision.Person) || people()[len(people())-1].ID != oldest {
		t.Errorf("kept: %d changed, %d people of %d", changed, len(people()), n)
	}
	for _, wrong := range []Correction{{Kind: "tree"}, {Kind: vision.Person, Is: "tree"}, {Kind: vision.Person, Is: vision.Person}, {Kind: vision.Person, Is: vision.Animal, Keep: true}, {Kind: vision.Vehicle, Is: vision.Animal}} {
		wrong.IDs = []string{oldest}
		if _, _, err := m.Correct(wrong); !errors.Is(err, config.ErrInvalid) {
			t.Errorf("%+v: %v", wrong, err)
		}
	}
}

// What looks exactly the same for hours is nobody, however sure the model is.
func TestItLearnsByItself(t *testing.T) {
	statue := printed(thing(vision.Person, 0.9, 0.1, ""), 1)
	r := newTestEyes(t, everything, eyes{"statue": {statue}, "a": {printed(statue, 2)}, "b": {printed(statue, 3)}})
	start := time.Now()
	for i := range 6 {
		got := r.look("yard", start.Add(time.Duration(i)*time.Hour), []byte("statue"), nil, true)
		if counts := len(got.Things) == 1; counts != (i < 3) {
			t.Errorf("picture %d: person %v", i, counts)
		}
	}
	for i := range 8 { // somebody sits there for hours and moves
		if got := r.look("room", start.Add(time.Duration(i)*time.Hour), []byte([]string{"a", "b"}[i%2]), nil, true); len(got.Things) != 1 {
			t.Errorf("picture %d: nobody there", i)
		}
	}
	for i := range 6 { // many pictures of one visit
		if got := r.look("gate", start.Add(time.Duration(i)*time.Minute), []byte("statue"), nil, true); len(got.Things) != 1 {
			t.Errorf("minute %d: nobody there", i)
		}
	}
}

func TestFilterByColor(t *testing.T) {
	s := Seen{Things: []string{vision.Vehicle}, VehicleColor: "red"}
	if got := s.kinds(); !slices.Equal(got, []string{"vehicle", "vehicle:red"}) {
		t.Errorf("kinds = %v", got)
	}
}
