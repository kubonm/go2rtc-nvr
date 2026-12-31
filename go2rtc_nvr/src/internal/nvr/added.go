package nvr

import (
	"fmt"
	"slices"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/vision"
)

// keep gives something newly found in a clip what somebody added to it before.
func (s Seen) keep(before Seen) Seen {
	if len(before.Added) > 0 {
		s.Added = before.Added
		s.Things = slices.Clone(s.Things)
		s.add(Seen{Things: before.Added})
	}
	return s
}

// Add marks clips with something that the recognition has missed, or takes such a mark
// back. It returns how many clips changed. Nothing is learned from it: it is not known
// where in the picture it is.
func (m *Manager) Add(ids []string, kind string, shows bool) (changed int, err error) {
	if !slices.Contains([]string{vision.Person, vision.Animal, vision.Vehicle}, kind) {
		return 0, fmt.Errorf("kind of the mark: %w", config.ErrInvalid)
	}
	cameras := make(map[string]bool)
	for _, id := range ids {
		_, rec, found := m.store.VideoPath(id)
		if !found {
			return 0, fmt.Errorf("recording %q: %w", id, config.ErrNotFound)
		}
		cameras[rec.CameraID] = true
	}
	for cam := range cameras {
		m.store.revise(cam, func(id string, seen *Seen) bool {
			if !slices.Contains(ids, id) || slices.Contains(seen.Things, kind) == shows || !shows && !slices.Contains(seen.Added, kind) {
				return false
			}
			other := func(s string) bool { return s == kind }
			seen.Things, seen.Added = slices.Clone(seen.Things), slices.DeleteFunc(slices.Clone(seen.Added), other)
			if shows {
				seen.add(Seen{Things: []string{kind}})
				seen.Added = append(seen.Added, kind)
			} else {
				seen.Things = slices.DeleteFunc(seen.Things, other)
			}
			changed++
			return true
		})
	}
	if changed > 0 {
		m.look.save() // the marks of clips from Tapo folders
	}
	return changed, nil
}
