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
}

func markOf(v vision.Thing) Mark {
	round := func(x float64) float64 { return math.Round(x*1000) / 1000 }
	return Mark{Kind: v.Kind, Color: v.Color, Box: [4]float64{round(v.X), round(v.Y), round(v.W), round(v.H)}, Print: v.Print[:]}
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
	Marks []Mark            `json:"marks"`
	Clips map[string]string `json:"clips"` // that lost the kind, with the colour of the vehicle, to take it back
}

func (r *recognizer) wrong(cam string, m Mark) bool {
	return slices.ContainsFunc(r.lessons[cam], func(l *lesson) bool { return slices.ContainsFunc(l.Marks, m.same) })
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
// and in any case from those with the given IDs. Nothing is looked at again.
// The caller holds r.mu.
func (r *recognizer) teach(cam, kind string, marks []Mark, ids ...string) *lesson {
	l := &lesson{ID: strconv.FormatInt(time.Now().UnixNano(), 36), At: time.Now(), Kind: kind, Marks: marks, Clips: make(map[string]string)}
	if len(marks) > 0 || len(ids) > 0 {
		r.lessons[cam] = append(r.lessons[cam], l)
	}
	if n := len(r.lessons[cam]); n > lessonsKept {
		r.lessons[cam] = slices.Delete(r.lessons[cam], 0, n-lessonsKept)
	}
	r.store.revise(cam, func(id string, seen *Seen) bool {
		if !slices.Contains(seen.Things, kind) {
			return false
		}
		if !slices.Contains(ids, id) {
			own, hit := 0, false
			for _, m := range seen.Marks {
				if m.Kind == kind {
					hit = hit || slices.ContainsFunc(marks, m.same)
					if !r.wrong(cam, m) {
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
		return true
	})
	if c := r.cameras[cam]; c != nil && kind == vision.Vehicle { // it does not stand there either
		c.Places = slices.DeleteFunc(c.Places, func(p *place) bool {
			return p.Kind == "" && slices.ContainsFunc(marks, func(m Mark) bool { return p.covers(m.thing()) })
		})
	}
	return l
}

// Correct learns that clips do not show what they were marked with. All have to be
// of one camera. It returns how many clips changed and the lesson for Uncorrect.
func (m *Manager) Correct(ids []string, kind string) (changed int, id string, err error) {
	r, cam := m.look, ""
	var marks []Mark
	var wrong []string
	for _, id := range ids {
		_, rec, found := m.store.VideoPath(id)
		if !found {
			return 0, "", fmt.Errorf("recording %q: %w", id, config.ErrNotFound)
		}
		if cam != "" && rec.CameraID != cam {
			return 0, "", fmt.Errorf("recordings of several cameras: %w", config.ErrInvalid)
		}
		cam = rec.CameraID
		if !slices.Contains(rec.Things, kind) {
			continue
		}
		wrong = append(wrong, id)
		for _, mark := range rec.Marks {
			if mark.Kind == kind {
				marks = append(marks, mark)
			}
		}
	}
	if len(wrong) == 0 {
		return 0, "", fmt.Errorf("no recording shows %q: %w", kind, config.ErrInvalid)
	}
	r.mu.Lock()
	l := r.teach(cam, kind, marks, wrong...)
	changed = len(l.Clips)
	r.mu.Unlock()
	r.save()
	return changed, l.ID, nil
}

// LessonCamera tells which camera a lesson is about.
func (m *Manager) LessonCamera(id string) (string, bool) {
	m.look.mu.Lock()
	defer m.look.mu.Unlock()
	for cam, lessons := range m.look.lessons {
		if slices.ContainsFunc(lessons, func(l *lesson) bool { return l.ID == id }) {
			return cam, true
		}
	}
	return "", false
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
