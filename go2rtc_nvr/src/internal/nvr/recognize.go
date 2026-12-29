package nvr

import (
	"context"
	"encoding/json"
	"log"
	"maps"
	"math"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/motion"
	"go2rtc-nvr/internal/safefile"
	"go2rtc-nvr/internal/vision"
)

const (
	samePlace   = 0.5                // overlap of a parked vehicle in two pictures
	goneAfter   = 3                  // pictures without it, as one alone may be wrong
	placesKept  = 3 * 24 * time.Hour // of vehicles that left, for clips that come late
	catchUpWith = 24 * time.Hour     // older clips are left as they are
	movingCells = 0.25               // of the area of a thing, or it only stands there
	oneThing    = 1. / 3             // of the picture, more changes with the light
	mostOf      = 0.7                // of a person close to the camera moves
	smallThing  = 0.2                // of the picture, in which a cat moves
	furniture   = 3                  // pictures with something that is always there and looks like a person
	remembered  = 10                 // pictures until it is forgotten again
	sameChair   = 0.3                // overlap of the same furniture, of which the model sees more or less
	fewAnimals  = 3                  // until then nobody knows whether a camera mostly sees animals
	mostly      = 4                  // times as many animals as people
	enoughSeen  = 40                 // small things, then the older ones count half

	extraPictures = 4 // of a clip, when it is looked at more closely
)

// Seen says what a picture shows.
type Seen struct {
	Things       []string `json:"things,omitempty"` // vision.Person, Animal, Vehicle
	VehicleColor string   `json:"vehicle_color,omitempty"`
	Marks        []Mark   `json:"marks,omitempty"`
	Look         int      `json:"look,omitempty"` // recognitionVersion that looked, also when nothing was found
}

func (s *Seen) add(o Seen) {
	for _, thing := range o.Things {
		if at, known := slices.BinarySearch(s.Things, thing); !known {
			s.Things = slices.Insert(s.Things, at, thing)
		}
	}
	if s.VehicleColor == "" {
		s.VehicleColor = o.VehicleColor
	}
	s.Marks = append(s.Marks, o.Marks...)
}

func (s *Seen) show(v vision.Thing) {
	s.add(Seen{Things: []string{v.Kind}, VehicleColor: v.Color, Marks: []Mark{markOf(v)}})
}

// Parked is a vehicle that stands somewhere.
type Parked struct {
	Color string    `json:"color,omitempty"`
	Since time.Time `json:"since"`
}

type place struct {
	Parked
	Kind   string     `json:"kind,omitempty"` // "" = a vehicle
	Sure   bool       `json:"sure,omitempty"` // it was seen well at least once
	Box    [4]float64 `json:"box"`            // x, y, width and height, from 0 to 1
	Count  int        `json:"count"`
	Missed int        `json:"missed,omitempty"`
	Before time.Time  `json:"before,omitzero"` // the last picture without it, it came after that
	Left   time.Time  `json:"left,omitzero"`   // since then it is not there

	// How it looks and in how many pictures in a row, see usual.
	Print     []byte    `json:"print,omitempty"`
	Same      int       `json:"same,omitempty"`
	SameSince time.Time `json:"same_since,omitzero"`
}

func (p *place) covers(v vision.Thing) bool {
	same := samePlace
	if p.Kind != "" {
		same = sameChair
	}
	return vision.Overlap(vision.Thing{X: p.Box[0], Y: p.Box[1], W: p.Box[2], H: p.Box[3]}, v) >= same
}

func (p *place) holds(v vision.Thing, at time.Time) bool {
	return p.Kind == "" && !p.Since.After(at) && (p.Missed < goneAfter || at.Before(p.Left)) && p.covers(v)
}

// mayCome tells that nobody knows whether a vehicle was already there at a time.
func (p *place) mayCome(at time.Time) bool {
	return p.Kind == "" && p.Since.After(at) && !at.Before(p.Before)
}

type cameraPlaces struct {
	Last     time.Time `json:"last"`               // picture
	Vehicles bool      `json:"vehicles,omitempty"` // it certainly saw one, so there may be more
	Animals  int       `json:"animals,omitempty"`  // small ones that moved, and people of that size
	People   int       `json:"people,omitempty"`
	Places   []*place  `json:"places"`
}

// recognizer looks at pictures that the NVR has anyway: the thumbnails of clips
// and the timelapse. It never asks go2rtc for one of its own.
type recognizer struct {
	cfg   *config.Config
	store *Store
	path  string // "" = only in memory

	left     atomic.Int64 // older clips that are being looked at, for the state of the program
	caughtUp atomic.Bool  // there are none, so a picture of now comes after all clips

	eyes    func(picture []byte) ([]vision.Thing, error) // vision.Find, except in tests
	looking sync.Mutex                                   // one picture at a time
	last    *byte                                        // the picture that was looked at last, and what was in it
	things  []vision.Thing

	mu      sync.Mutex
	cameras map[string]*cameraPlaces
	lessons map[string][]*lesson
}

// recognitionVersion changes when much more is recognized than before.
const recognitionVersion = 6

type recognized struct {
	Version int                      `json:"version"`
	Cameras map[string]*cameraPlaces `json:"cameras"`
	Clips   map[string]Seen          `json:"clips"` // of Tapo folders, which are only read
	Lessons map[string][]*lesson     `json:"lessons,omitempty"`
}

func newRecognizer(cfg *config.Config, store *Store) *recognizer {
	r := &recognizer{cfg: cfg, store: store, path: cfg.Sibling("recognized.json"), eyes: vision.Find, cameras: make(map[string]*cameraPlaces), lessons: make(map[string][]*lesson)}
	r.load()
	return r
}

func (r *recognizer) load() {
	raw, err := os.ReadFile(r.path)
	if err != nil {
		return
	}
	var saved recognized
	if err := json.Unmarshal(raw, &saved); err != nil {
		log.Printf("[recognition] %v", err)
		return
	}
	r.store.label(saved.Clips)
	for cam, lessons := range saved.Lessons {
		r.lessons[cam] = slices.DeleteFunc(lessons, func(l *lesson) bool { return l == nil })
	}
	if saved.Version != recognitionVersion {
		return // the clips of the last day are looked at again
	}
	for id, c := range saved.Cameras {
		if c != nil && !slices.Contains(c.Places, nil) {
			r.cameras[id] = c
		}
	}
}

func (r *recognizer) save() {
	if r.path == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	raw, err := json.Marshal(recognized{recognitionVersion, r.cameras, r.store.labels(), r.lessons})
	if err == nil {
		err = os.MkdirAll(filepath.Dir(r.path), 0o755)
	}
	if err == nil {
		err = safefile.Write(r.path, raw, 0o600)
	}
	if err != nil {
		log.Printf("[recognition] cannot save: %v", err)
	}
}

// Recognized returns what is known about the places of the cameras, for debugging.
func (m *Manager) Recognized() json.RawMessage {
	m.look.mu.Lock()
	defer m.look.mu.Unlock()
	raw, _ := json.Marshal(map[string]any{"version": recognitionVersion, "cameras": m.look.cameras, "lessons": m.look.lessons})
	return raw
}

// Sight is something the model sees, however unsure it is.
type Sight struct {
	Kind  string     `json:"kind"`
	Score float64    `json:"score"`
	Color string     `json:"color,omitempty"`
	Box   [4]float64 `json:"box"`
}

// LookAgain tells what the model sees in a picture and learns nothing from it.
// Rest gives the memory back afterwards.
func (m *Manager) LookAgain(picture []byte) ([]Sight, error) {
	things, err := m.look.find(picture)
	out := []Sight{}
	for _, v := range things {
		mark := markOf(v)
		out = append(out, Sight{v.Kind, math.Round(v.Score*100) / 100, v.Color, mark.Box})
	}
	return out, err
}

func (m *Manager) Rest() { m.look.rest() }

// rest saves what is known and gives the memory back at once. Go would keep it
// for minutes, and the next clip may come in hours.
func (r *recognizer) rest() {
	r.save()
	r.looking.Lock()
	r.last, r.things = nil, nil
	r.looking.Unlock()
	debug.FreeOSMemory()
}

func (r *recognizer) find(picture []byte) ([]vision.Thing, error) {
	r.looking.Lock()
	defer r.looking.Unlock()
	if len(picture) == 0 {
		return nil, nil
	}
	if r.last == &picture[0] {
		return r.things, nil
	}
	things, err := r.eyes(picture)
	if err == nil {
		r.last, r.things = &picture[0], things
	}
	return things, err
}

// look tells what a picture shows, as far as the camera should be watched for it.
// moved is where something moved, nil when that is not known. With learn it also
// remembers which vehicles stand where.
func (r *recognizer) look(cam string, at time.Time, picture []byte, moved motion.Map, learn bool) Seen {
	if r == nil {
		return Seen{}
	}
	what := r.cfg.Recognition(cam)
	if !what.Enabled {
		return Seen{}
	}
	things, err := r.find(picture)
	if err != nil {
		log.Printf("[cam:%s] cannot recognize anything: %v", cam, err)
		return Seen{}
	}
	var vehicles, living []vision.Thing
	r.mu.Lock()
	defer r.mu.Unlock()
	c := r.cameras[cam]
	first := c == nil // nobody knows what has been there for days
	if first {
		c = &cameraPlaces{}
	}
	late := learn && at.Before(c.Last) // like clips of Tapo cameras
	learn = learn && !late
	for _, thing := range things { // a copy, they are kept for the next question
		thing.Kind = c.kindOf(thing, moved, learn)
		if r.wrong(cam, markOf(thing)) {
			continue
		}
		if thing.Kind == vision.Vehicle && what.Vehicles {
			vehicles = append(vehicles, thing)
		} else if (thing.Kind == vision.Person && what.People) || (thing.Kind == vision.Animal && what.Animals) {
			living = append(living, thing)
		}
	}
	seen, usual := c.living(living, at, moved, learn)
	for _, v := range usual {
		r.teach(cam, v.Kind, []Mark{markOf(v)})
	}
	if what.Vehicles {
		seen.add(c.vehicles(vehicles, at, moved, first, learn, late))
	}
	if learn {
		c.Last = at
		r.cameras[cam] = c
	}
	return seen
}

// movedAlone tells whether something moved, and whether it was the only one.
func movedAlone(v vision.Thing, moved motion.Map) (moving, alone bool) {
	moving = len(moved) > 0 && moved.Share(v.X, v.Y, v.W, v.H) >= movingCells
	return moving, moving && moved.Part() <= oneThing
}

// kindOf decides what a small thing is that alone moved. From behind a cat looks like
// somebody far away, so where nearly all of that size are animals it is one as well,
// unless the model is certain.
func (c *cameraPlaces) kindOf(v vision.Thing, moved motion.Map, learn bool) string {
	if _, alone := movedAlone(v, moved); !alone || moved.Part() > smallThing {
		return v.Kind
	}
	if v.Doubtful() && v.Score < vision.Certain && c.Animals >= max(fewAnimals, mostly*c.People) {
		return vision.Animal
	}
	if learn && v.Score >= vision.Sure && !v.Near() {
		if v.Kind == vision.Animal {
			c.Animals++
		} else if v.Doubtful() {
			c.People++
		}
		if c.Animals+c.People >= enoughSeen {
			c.Animals, c.People = c.Animals/2, c.People/2
		}
	}
	return v.Kind
}

// living returns people and animals. What the model only suspects, like a cat in the
// dark, counts when it is the thing that moved. A chair that always looks like a
// person does not count when nothing moved there or only the light changed. What
// looks exactly the same for hours is usual, which means that it is nobody.
func (c *cameraPlaces) living(found []vision.Thing, at time.Time, moved motion.Map, learn bool) (seen Seen, usual []vision.Thing) {
	there := make(map[*place]bool)
	for _, v := range found {
		moving, alone := movedAlone(v, moved)
		still := len(moved) > 0 && !moving
		i := slices.IndexFunc(c.Places, func(p *place) bool { return !there[p] && p.Kind == v.Kind && p.covers(v) })
		often := i >= 0 && c.Places[i].Count >= furniture
		counts := v.Score >= vision.Sure
		switch {
		case v.Near(): // two cats next to each other move less than that
			counts = counts && !often || moving && moved.Part() >= mostOf*v.W*v.H
		case often:
			counts = counts && !still && (len(moved) == 0 || alone || v.Score >= vision.Certain)
		case moving && v.Doubtful(): // a cat from behind looks like that, too
			counts = v.Score >= vision.Likely
		case alone:
			counts = max(v.Score, v.First) >= vision.Weak
		case moving:
			counts = max(v.Score, v.First) >= vision.Likely
		}
		if !learn {
			if counts {
				seen.show(v)
			}
			continue
		}
		if i < 0 {
			c.Places = append(c.Places, &place{Parked: Parked{Since: at}, Kind: v.Kind, Box: [4]float64{v.X, v.Y, v.W, v.H}})
			i = len(c.Places) - 1
		}
		p := c.Places[i]
		if !alone { // furniture does not walk around
			p.Count = min(p.Count+1, remembered)
		}
		there[p] = true
		if p.usual(v, at, moved) {
			usual = append(usual, v)
		} else if counts {
			seen.show(v)
		}
	}
	if learn {
		c.Places = slices.DeleteFunc(c.Places, func(p *place) bool {
			if p.Kind != "" && !there[p] {
				p.Count--
			}
			return p.Kind != "" && p.Count <= 0
		})
	}
	return seen, usual
}

// vehicles returns those that are new or moving. A parked one is in every picture
// and nobody wants to hear of it again and again. A late picture is older than the
// last one. It tells more exactly when a vehicle came, but not what stands there now.
func (c *cameraPlaces) vehicles(found []vision.Thing, at time.Time, moved motion.Map, first, learn, late bool) (seen Seen) {
	if learn && slices.ContainsFunc(found, func(v vision.Thing) bool { return v.Score >= vision.Certain }) {
		c.Vehicles = true
	}
	enough := vision.Certain // a shelf in a cellar may look a little like one
	if c.Vehicles {
		enough = vision.Sure
	}
	there := make(map[*place]bool)
	for _, v := range found {
		i := slices.IndexFunc(c.Places, func(p *place) bool { return !there[p] && p.holds(v, at) })
		if i >= 0 {
			p := c.Places[i]
			there[p] = true
			if learn || late {
				p.Count++
			}
			if learn {
				p.Missed, p.Left = 0, time.Time{}
				p.Sure = p.Sure || v.Score >= vision.Sure
				if v.Color != "" {
					p.Color = v.Color
				}
			}
			continue
		}
		if v.Score < enough {
			continue
		}
		if !first && (len(moved) == 0 || moved.Share(v.X, v.Y, v.W, v.H) >= movingCells) {
			seen.show(v)
		}
		if !learn && !late {
			continue
		}
		if i := slices.IndexFunc(c.Places, func(p *place) bool { return late && !there[p] && p.mayCome(at) && p.covers(v) }); i >= 0 {
			p := c.Places[i]
			p.Since = at
			p.Count++
			there[p] = true
			continue
		}
		p := &place{Parked: Parked{Color: v.Color, Since: at}, Box: [4]float64{v.X, v.Y, v.W, v.H}, Count: 1, Sure: v.Score >= vision.Sure, Before: c.Last}
		if late { // the last picture does not show it
			p.Missed, p.Left = goneAfter, c.Last
		}
		c.Places = append(c.Places, p)
		there[p] = true
	}
	if late {
		for _, p := range c.Places {
			if !there[p] && p.mayCome(at) {
				p.Before = at
			}
		}
	}
	if !learn {
		return seen
	}
	c.Places = slices.DeleteFunc(c.Places, func(p *place) bool {
		if p.Kind != "" {
			return false
		}
		if !there[p] && p.Missed < goneAfter {
			if p.Missed++; p.Missed == 1 {
				p.Left = at
			}
		}
		return p.Missed > 0 && (p.Count < 2 || at.Sub(p.Left) > placesKept)
	})
	return seen
}

// parked lists the vehicles that stand in front of a camera, as far as it is
// watched for them. One that was seen only once may have just passed by.
func (r *recognizer) parked(cam string) []Parked {
	if r == nil {
		return nil
	}
	if what := r.cfg.Recognition(cam); !what.Enabled || !what.Vehicles {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	c := r.cameras[cam]
	if c == nil {
		return nil
	}
	var out []Parked
	for _, p := range c.Places {
		if p.Kind == "" && p.Sure && p.Count > 1 && p.Missed < goneAfter {
			out = append(out, p.Parked)
		}
	}
	return out
}

const (
	quickLook  = 500 * time.Millisecond // a computer that needs longer is a weak one
	quickShare = 0.7                    // of one core for older clips
	slowShare  = 0.1
)

// restAfter says how long to wait after a look at an older clip. On a fast computer
// all of them are done in minutes, a weak one should hardly notice them.
func restAfter(took time.Duration) time.Duration {
	share := slowShare
	if took <= quickLook {
		share = quickShare
	}
	return time.Duration(float64(took) * (1/share - 1))
}

// catchUp looks at the thumbnails of clips that nobody looked at yet, which are the
// new ones from Tapo folders, and all when it was turned on just now. It takes its
// time, so that the computer hardly notices. It reports each clip that shows
// something else than was known and tells whether it was stopped before the end.
func (r *recognizer) catchUp(ctx context.Context, changed func(Recording)) (more bool) {
	var clips []Recording
	for _, rec := range slices.Backward(r.store.unlabelled(time.Now().Add(-catchUpWith))) { // the oldest first
		if r.cfg.Recognition(rec.CameraID).Enabled {
			clips = append(clips, rec)
		}
	}
	r.caughtUp.Store(len(clips) == 0)
	defer func() {
		r.left.Store(0)
		r.caughtUp.Store(!more)
	}()
	looks := 0
	for i, rec := range clips {
		if ctx.Err() != nil {
			more = true
			break
		}
		r.left.Store(int64(len(clips) - i))
		name, _ := r.store.ThumbPath(rec.ID)
		picture, err := os.ReadFile(name)
		if err != nil {
			continue
		}
		start := time.Now()
		seen := r.look(rec.CameraID, rec.StartTime, picture, rec.MotionMap, true)
		seen.Look = recognitionVersion
		looks++
		if rec.External {
			r.store.label(map[string]Seen{rec.ID: seen})
		} else {
			r.store.setSeen(rec.ID, seen)
		}
		if !slices.Equal(seen.Things, rec.Things) || seen.VehicleColor != rec.VehicleColor {
			rec.Seen = Seen{Things: seen.Things, VehicleColor: seen.VehicleColor}
			changed(rec)
		}
		select {
		case <-ctx.Done():
		case <-time.After(restAfter(time.Since(start))):
		}
	}
	if looks > 0 {
		r.rest()
	}
	return more
}

// CatchingUp returns how many older clips are still to be recognized.
func (m *Manager) CatchingUp() int64 { return m.look.left.Load() }

// --- Store ---

// label remembers what the clips of Tapo folders show.
func (s *Store) label(labels map[string]Seen) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.seen == nil {
		s.seen = make(map[string]Seen)
	}
	maps.Copy(s.seen, labels)
	for id, seen := range labels {
		if rec := s.foreignByID[id]; rec != nil {
			rec.Seen = seen
		}
	}
}

// labels returns those of clips that still exist.
func (s *Store) labels() map[string]Seen {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.foreign) > 0 {
		maps.DeleteFunc(s.seen, func(id string, _ Seen) bool { return s.foreignByID[id] == nil })
	}
	return maps.Clone(s.seen)
}

// unlabelled returns the clips since a time that nobody looked at, newest first.
func (s *Store) unlabelled(since time.Time) (out []Recording) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for rec := range s.everything() {
		if rec.StartTime.Before(since) {
			break
		}
		if rec.Look != recognitionVersion && rec.HasThumb && (rec.Trigger == triggerMotion || rec.Trigger == triggerTapo) {
			out = append(out, *rec)
		}
	}
	return out
}

// setSeen remembers what a clip of this program shows.
func (s *Store) setSeen(id string, seen Seen) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rec := s.byID[id]; rec != nil {
		rec.Seen = seen
		_ = writeMeta(s.base, rec) // it would only be looked at again
	}
}

// --- Clips ---

// recognize fills in what a finished clip shows.
func (w *CameraWorker) recognize(rec *Recording, pictures [][]byte, tell *announcer) {
	if w.look == nil || rec.Trigger != triggerMotion || !w.look.cfg.Recognition(rec.CameraID).Enabled {
		return
	}
	for _, thing := range tell.found().Things {
		if thing != vision.Vehicle { // it was not known yet whether it moved
			rec.Seen.add(Seen{Things: []string{thing}})
		}
	}
	if len(pictures[0]) > 0 {
		rec.Seen.Look = recognitionVersion
	}
	for i, picture := range pictures {
		// Only the thumbnail tells what stands there, the others are of the same time.
		seen := w.look.look(rec.CameraID, rec.StartTime, picture, rec.MotionMap, i == 0)
		rec.Seen.add(seen)
		tell.about(picture, seen)
	}
	w.look.rest()
}

// announcer sends at most one message about a clip: at once, or as soon as a
// picture shows what the messages wait for.
type announcer struct {
	w        *CameraWorker
	id, name string
	at       time.Time
	only     []string

	mu    sync.Mutex
	done  bool
	looks int
	seen  Seen
}

// looksPerClip limits the pictures that are looked at while the clip is recorded.
// After it ends its thumbnail is looked at anyway.
const looksPerClip = 4

func (w *CameraWorker) announcer(trigger string) *announcer {
	a := &announcer{w: w, id: w.cfg.ID, name: w.cfg.Name, at: time.Now(), done: trigger != triggerMotion}
	if w.look != nil {
		a.only = w.notify.Only(a.id)
	}
	return a
}

// waiting tells whether another picture could help.
func (a *announcer) waiting() bool {
	if a == nil || len(a.only) == 0 {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return !a.done && a.looks < looksPerClip
}

func (a *announcer) picture(picture []byte) {
	if len(a.only) == 0 {
		a.send(picture, Seen{})
		return
	}
	if len(picture) == 0 || !a.waiting() {
		return
	}
	a.mu.Lock()
	a.looks++
	a.mu.Unlock()
	a.about(picture, a.w.look.look(a.id, a.at, picture, nil, false))
}

// about sends the message when the picture shows something it waits for.
func (a *announcer) about(picture []byte, seen Seen) {
	a.mu.Lock()
	a.seen.add(seen)
	a.mu.Unlock()
	if slices.ContainsFunc(seen.Things, func(s string) bool { return slices.Contains(a.only, s) }) {
		a.send(picture, seen)
	}
}

func (a *announcer) send(picture []byte, seen Seen) {
	a.mu.Lock()
	done := a.done
	a.done = true
	a.mu.Unlock()
	if !done {
		a.w.notify.Motion(a.id, a.name, a.at, picture, seen)
	}
}

func (a *announcer) found() Seen {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.seen
}
