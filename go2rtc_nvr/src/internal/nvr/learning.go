package nvr

import (
	"cmp"
	"slices"
	"time"
)

// KindLearning counts clips of one kind.
type KindLearning struct {
	Marked int `json:"marked"`           // now
	Wrong  int `json:"wrong"`            // clips that lost the mark, as it was a mistake
	Missed int `json:"missed,omitempty"` // of Marked, those that somebody had to add
}

// LearnedMistake is one lesson without its imprints.
type LearnedMistake struct {
	ID    string    `json:"id"`
	At    time.Time `json:"at"`
	Kind  string    `json:"kind"`
	Is    string    `json:"is,omitempty"`
	By    string    `json:"by"` // see ByUser
	Clips int       `json:"clips"`
	Hits  int       `json:"hits"` // pictures in which it was seen again
	Last  time.Time `json:"last,omitzero"`

	Clip string     `json:"clip,omitempty"` // with a thumbnail that shows it, as long as there is one
	Box  [4]float64 `json:"box,omitzero"`   // where in the picture it is
}

type CameraLearning struct {
	ID       string                   `json:"id"`
	Name     string                   `json:"name"`
	Kinds    map[string]*KindLearning `json:"kinds"`
	Mistakes []LearnedMistake         `json:"mistakes"` // the latest first
}

// LearningDay tells how it went on one day, in clips with a mark.
type LearningDay struct {
	Day    string `json:"day"`
	Marked int    `json:"marked"`
	Wrong  int    `json:"wrong"`
}

const learningDays = 14

// Learning tells what the recognition has marked, what of it was wrong and what it
// has learned from that. It counts clips that still exist and looks at no picture.
func (m *Manager) Learning(now time.Time) (cameras []*CameraLearning, days []LearningDay) {
	index := make(map[string]*CameraLearning)
	camera := func(id, name string) *CameraLearning {
		c := index[id]
		if c == nil {
			c = &CameraLearning{ID: id, Name: name, Kinds: make(map[string]*KindLearning), Mistakes: []LearnedMistake{}}
			index[id] = c
		}
		return c
	}
	count := func(c *CameraLearning, kind string) *KindLearning {
		if c.Kinds[kind] == nil {
			c.Kinds[kind] = &KindLearning{}
		}
		return c.Kinds[kind]
	}
	lost := make(map[string][]string) // kinds by the clip
	type spot struct {
		c  *CameraLearning
		at int
		of bool // the very clip, not only one that shows the same
	}
	shown := make(map[string][]spot) // mistakes by the clip
	began := make(map[string]spot)   // and by the camera and the start of the clip
	start := func(cam string, at time.Time) string { return cam + at.UTC().Format(time.RFC3339Nano) }

	names := make(map[string]string) // a clip may still have an older one
	for _, c := range m.look.cfg.Snapshot().Cameras {
		names[c.ID] = c.Name
	}
	m.look.mu.Lock()
	for cam, lessons := range m.look.lessons {
		c := camera(cam, cmp.Or(names[cam], cam))
		for _, l := range slices.Backward(lessons) {
			by := l.By
			if by == "" {
				by = ByItself // most likely, as a correction always has a clip
				if len(l.Clips) > 0 {
					by = ByUser
				}
			}
			mistake := LearnedMistake{ID: l.ID, At: l.At, Kind: l.Kind, Is: l.Is, By: by, Clips: len(l.Clips), Hits: l.Hits, Last: l.Last}
			if len(l.Marks) > 0 {
				mistake.Box = l.Marks[0].Box
			}
			i := len(c.Mistakes)
			c.Mistakes = append(c.Mistakes, mistake)
			if l.Of != "" {
				shown[l.Of] = append(shown[l.Of], spot{c, i, true})
			} else if !l.Shown.IsZero() {
				began[start(cam, l.Shown)] = spot{c, i, true}
			}
			for id := range l.Clips {
				shown[id] = append(shown[id], spot{c, i, false})
				if !slices.Contains(lost[id], l.Kind) {
					lost[id] = append(lost[id], l.Kind)
				}
			}
		}
	}
	m.look.mu.Unlock()

	today := now.Local()
	at := make(map[string]int)
	for i := range learningDays {
		day := time.Date(today.Year(), today.Month(), today.Day()-learningDays+1+i, 12, 0, 0, 0, time.Local).Format(time.DateOnly)
		at[day] = i
		days = append(days, LearningDay{Day: day})
	}
	s := m.store
	s.mu.RLock()
	for rec := range s.everything() {
		if rec.HasThumb {
			spots := shown[rec.ID]
			if s, found := began[start(rec.CameraID, rec.StartTime)]; found && len(began) > 0 {
				spots = append(spots, s)
			}
			for _, s := range spots {
				if m := &s.c.Mistakes[s.at]; m.Clip == "" || s.of {
					m.Clip = rec.ID
				}
			}
		}
		wrong := lost[rec.ID]
		if len(rec.Things) == 0 && len(wrong) == 0 {
			continue
		}
		c := camera(rec.CameraID, cmp.Or(names[rec.CameraID], rec.CameraName))
		if c.Name == c.ID {
			c.Name = cmp.Or(rec.CameraName, c.ID)
		}
		for _, kind := range rec.Things {
			count(c, kind).Marked++
			if slices.Contains(rec.Added, kind) {
				count(c, kind).Missed++
			}
		}
		for _, kind := range wrong {
			count(c, kind).Wrong++
		}
		if i, recent := at[rec.StartTime.Local().Format(time.DateOnly)]; recent {
			days[i].Marked++
			if len(wrong) > 0 {
				days[i].Wrong++
			}
		}
	}
	s.mu.RUnlock()

	cameras = []*CameraLearning{}
	for _, c := range index {
		cameras = append(cameras, c)
	}
	sum := func(c *CameraLearning) (n int) {
		for _, k := range c.Kinds {
			n += k.Marked + k.Wrong
		}
		return n
	}
	slices.SortFunc(cameras, func(a, b *CameraLearning) int {
		return cmp.Or(cmp.Compare(sum(b), sum(a)), cmp.Compare(a.Name, b.Name))
	})
	return cameras, days
}
