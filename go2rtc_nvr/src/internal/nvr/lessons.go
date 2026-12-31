package nvr

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/motion"
	"go2rtc-nvr/internal/vision"
)

const (
	usualLooks  = 4             // pictures in which something looks exactly the same
	usualFor    = 2 * time.Hour // and for how long, until it is no person or animal
	lessonsKept = 100           // of a camera, the oldest are forgotten
)

// Mark is where a thing was found and how it looked.
type Mark struct {
	Kind  string     `json:"kind"`
	Color string     `json:"color,omitempty"`
	Box   [4]float64 `json:"box"`
	Print []byte     `json:"print"`
	Tone  []byte     `json:"tone,omitempty"` // of an animal
}

func markOf(v vision.Thing) Mark {
	round := func(x float64) float64 { return math.Round(x*1000) / 1000 }
	m := Mark{Kind: v.Kind, Color: v.Color, Box: [4]float64{round(v.X), round(v.Y), round(v.W), round(v.H)}, Print: v.Print[:]}
	if v.Kind == vision.Animal {
		m.Tone = v.Tone[:]
	}
	return m
}

func (m Mark) thing() (v vision.Thing) {
	v = vision.Thing{Kind: m.Kind, X: m.Box[0], Y: m.Box[1], W: m.Box[2], H: m.Box[3]}
	copy(v.Print[:], m.Print)
	return v
}

func (m Mark) same(o Mark) bool {
	a, b := m.thing(), o.thing()
	return a.Kind == b.Kind && vision.Overlap(a, b) >= samePlace && vision.Alike(a.Print, b.Print)
}

// lesson says that something is not what it looks like. Somebody told so, or it
// always stands there.
type lesson struct {
	ID    string            `json:"id"`
	At    time.Time         `json:"at"`
	Kind  string            `json:"kind"`
	Is    string            `json:"is,omitempty"` // what it is instead, when somebody said so
	By    string            `json:"by,omitempty"` // ByUser, ByAssistant or ByItself, "" before version 2.54
	Marks []Mark            `json:"marks"`
	Clips map[string]string `json:"clips"`          // that lost the kind, with the colour of the vehicle, to take it back
	Of    string            `json:"of,omitempty"`   // the clip that was corrected
	Shown time.Time         `json:"shown,omitzero"` // or the start of the one in which the NVR learned it itself

	Gained map[string]bool `json:"gained,omitempty"` // clips that did not show what it is before
	Hits   int             `json:"hits,omitempty"`   // pictures in which it was there again
	Last   time.Time       `json:"last,omitzero"`
}

// Who has corrected something.
const (
	ByUser      = "user"
	ByAssistant = "assistant"
	ByItself    = "itself"
)

// Correction says what is wrong with clips of one camera.
type Correction struct {
	IDs  []string
	Kind string // that they do not show
	Is   string // what is there instead, may be ""
	Keep bool   // the clips show that kind elsewhere, only the marked thing is something else
	By   string
}

// lessonAbout returns the latest one about a thing, or nil.
func (r *recognizer) lessonAbout(cam string, m Mark) *lesson {
	for _, l := range slices.Backward(r.lessons[cam]) {
		if slices.ContainsFunc(l.Marks, m.same) {
			return l
		}
	}
	return nil
}

// usual counts in how many pictures in a row a thing looks the same. It tells when
// that is long enough: people and animals move at least a little.
func (p *place) usual(v vision.Thing, at time.Time, moved motion.Map) bool {
	still := len(moved) == 0 || moved.Share(v.X, v.Y, v.W, v.H) < movingCells
	var print vision.Print
	copy(print[:], p.Print)
	if len(p.Print) == 0 || !still || !vision.Alike(print, v.Print) {
		p.Print, p.Same, p.SameSince = slices.Clone(v.Print[:]), 0, at
	}
	p.Same++
	return p.Same >= usualLooks && at.Sub(p.SameSince) >= usualFor
}

// teach adds a lesson and takes the kind away from the clips that show the same,
// and in any case from those of the correction, unless it keeps them. Nothing is
// looked at again. The caller holds r.mu.
func (r *recognizer) teach(cam string, marks []Mark, c Correction) *lesson {
	kind, ids := c.Kind, c.IDs
	l := &lesson{ID: strconv.FormatInt(time.Now().UnixNano(), 36), At: time.Now(), Kind: kind, Is: c.Is, By: c.By, Marks: marks, Clips: make(map[string]string)}
	if len(ids) > 0 {
		l.Of = ids[0]
	}
	if len(marks) > 0 || len(ids) > 0 {
		r.lessons[cam] = append(r.lessons[cam], l)
	}
	if n := len(r.lessons[cam]); n > lessonsKept {
		r.lessons[cam] = slices.Delete(r.lessons[cam], 0, n-lessonsKept)
	}
	r.store.revise(cam, func(id string, seen *Seen) bool {
		if !slices.Contains(seen.Things, kind) || slices.Contains(seen.Added, kind) {
			return false
		}
		if slices.Contains(ids, id) {
			if c.Keep {
				return false
			}
		} else {
			own, hit := 0, false
			for _, m := range seen.Marks {
				if m.Kind == kind {
					hit = hit || slices.ContainsFunc(marks, m.same)
					if r.lessonAbout(cam, m) == nil {
						own++
					}
				}
			}
			if !hit || own > 0 { // there is somebody else, too
				return false
			}
		}
		l.Clips[id] = ""
		seen.Things = slices.DeleteFunc(slices.Clone(seen.Things), func(s string) bool { return s == kind })
		if kind == vision.Vehicle {
			l.Clips[id], seen.VehicleColor = seen.VehicleColor, ""
		}
		l.gain(id, seen)
		return true
	})
	if c := r.cameras[cam]; c != nil && kind == vision.Vehicle { // it does not stand there either
		c.Places = slices.DeleteFunc(c.Places, func(p *place) bool {
			return p.Kind == "" && slices.ContainsFunc(marks, func(m Mark) bool { return p.covers(m.thing()) })
		})
	}
	return l
}

// gain marks a clip with what the thing is instead.
func (l *lesson) gain(id string, seen *Seen) {
	if l.Is == "" || slices.Contains(seen.Things, l.Is) {
		return
	}
	if l.Gained == nil {
		l.Gained = make(map[string]bool)
	}
	l.Gained[id] = true
	seen.Things = slices.Clone(seen.Things)
	seen.add(Seen{Things: []string{l.Is}})
}

// refine adds to the lesson that took the kind from a clip what is there instead.
// The caller holds r.mu.
func (r *recognizer) refine(cam string, c Correction) (changed int, l *lesson) {
	for _, l := range slices.Backward(r.lessons[cam]) {
		if _, lost := l.Clips[c.IDs[0]]; !lost || l.Kind != c.Kind || l.Is != "" {
			continue
		}
		l.Is, l.By = c.Is, c.By
		r.store.revise(cam, func(id string, seen *Seen) bool {
			if _, lost := l.Clips[id]; !lost || slices.Contains(seen.Things, l.Is) {
				return false
			}
			l.gain(id, seen)
			changed++
			return true
		})
		return changed, l
	}
	return 0, nil
}

// Correct learns that clips do not show what they were marked with. All have to be
// of one camera. It returns how many clips changed and the lesson for Uncorrect.
func (m *Manager) Correct(c Correction) (changed int, id string, err error) {
	things, kind := []string{vision.Person, vision.Animal, vision.Vehicle}, c.Kind
	if !slices.Contains(things, kind) || c.Is != "" && (c.Is == kind || !slices.Contains(things, c.Is)) || c.Keep && c.Is != "" {
		return 0, "", fmt.Errorf("kind of the correction: %w", config.ErrInvalid)
	}
	r, cam := m.look, ""
	var marks []Mark
	var wrong []string
	for _, id := range c.IDs {
		_, rec, found := m.store.VideoPath(id)
		if !found {
			return 0, "", fmt.Errorf("recording %q: %w", id, config.ErrNotFound)
		}
		if cam != "" && rec.CameraID != cam {
			return 0, "", fmt.Errorf("recordings of several cameras: %w", config.ErrInvalid)
		}
		cam = rec.CameraID
		if !slices.Contains(rec.Things, kind) || slices.Contains(rec.Added, kind) { // see Add for these
			continue
		}
		wrong = append(wrong, id)
		for _, mark := range rec.Marks {
			if mark.Kind == kind {
				marks = append(marks, mark)
			}
		}
	}
	if len(wrong) == 0 && c.Is != "" && len(c.IDs) == 1 {
		r.mu.Lock()
		changed, l := r.refine(cam, c)
		r.mu.Unlock()
		if l != nil {
			r.save()
			return changed, l.ID, nil
		}
	}
	if len(wrong) == 0 || c.Keep && len(marks) == 0 {
		return 0, "", fmt.Errorf("no recording shows %q: %w", kind, config.ErrInvalid)
	}
	c.IDs = wrong
	r.mu.Lock()
	l := r.teach(cam, marks, c)
	changed = len(l.Clips)
	r.mu.Unlock()
	r.save()
	return changed, l.ID, nil
}

// LessonCamera tells which camera a lesson is about, and who has corrected that.
func (m *Manager) LessonCamera(id string) (cam, by string, found bool) {
	m.look.mu.Lock()
	defer m.look.mu.Unlock()
	for cam, lessons := range m.look.lessons {
		if i := slices.IndexFunc(lessons, func(l *lesson) bool { return l.ID == id }); i >= 0 {
			return cam, lessons[i].By, true
		}
	}
	return "", "", false
}

// Lessons returns how many there are.
func (m *Manager) Lessons() (n int) {
	m.look.mu.Lock()
	defer m.look.mu.Unlock()
	for _, lessons := range m.look.lessons {
		n += len(lessons)
	}
	return n
}

// Uncorrect forgets a lesson, or all of them for "", and gives the clips back what
// they had been marked with.
func (m *Manager) Uncorrect(id string) {
	r := m.look
	r.mu.Lock()
	for cam, lessons := range r.lessons {
		var forgotten []*lesson
		r.lessons[cam] = slices.DeleteFunc(lessons, func(l *lesson) bool {
			if id != "" && l.ID != id {
				return false
			}
			forgotten = append(forgotten, l)
			return true
		})
		if len(r.lessons[cam]) == 0 {
			delete(r.lessons, cam)
		}
		if len(forgotten) == 0 {
			continue
		}
		r.store.revise(cam, func(id string, seen *Seen) (changed bool) {
			for _, l := range forgotten {
				if l.Gained[id] && slices.Contains(seen.Things, l.Is) {
					seen.Things = slices.DeleteFunc(slices.Clone(seen.Things), func(s string) bool { return s == l.Is })
					changed = true
				}
				if color, lost := l.Clips[id]; lost && !slices.Contains(seen.Things, l.Kind) {
					seen.Things = slices.Clone(seen.Things)
					seen.add(Seen{Things: []string{l.Kind}, VehicleColor: color})
					changed = true
				}
			}
			return changed
		})
	}
	r.mu.Unlock()
	r.save()
}

// revise changes what the clips of a camera show. The slices must not be changed
// in place, because copies of the recordings share them.
func (s *Store) revise(cam string, change func(id string, seen *Seen) bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for rec := range s.everything() {
		if rec.CameraID != cam {
			continue
		}
		seen := rec.Seen
		if !change(rec.ID, &seen) {
			continue
		}
		rec.Seen = seen
		if !rec.External {
			_ = writeMeta(s.base, rec) // it stays right until the next start
		} else if s.seen != nil {
			s.seen[rec.ID] = seen
		}
	}
}
