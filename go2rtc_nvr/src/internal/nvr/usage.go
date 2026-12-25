package nvr

import (
	"cmp"
	"slices"
	"time"
)

// CameraUsage is what the recordings of one camera take.
type CameraUsage struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Bytes  int64  `json:"bytes"`
	PerDay int64  `json:"per_day"` // lately, 0 = not known yet
}

const (
	usageWindow = 7 * 24 * time.Hour
	usageLeast  = 24 * time.Hour // less says nothing about a day
)

// Usage tells how much every camera takes and records a day, the largest first.
func (s *Store) Usage(now time.Time) (cameras []CameraUsage, perDay int64) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	window := time.Duration(0)
	index := make(map[string]int)
	cameras = []CameraUsage{}
	for _, r := range s.items {
		i, seen := index[r.CameraID]
		if !seen {
			i = len(cameras)
			index[r.CameraID] = i
			cameras = append(cameras, CameraUsage{ID: r.CameraID, Name: r.CameraName})
		}
		cameras[i].Bytes += r.SizeBytes
		// A copy of a Tapo clip was not recorded here.
		if age := now.Sub(r.StartTime); age <= usageWindow && r.Source == "" {
			cameras[i].PerDay += r.SizeBytes
			window = max(window, age)
		}
	}
	for _, r := range s.items { // older ones mean that the whole window is covered
		if now.Sub(r.StartTime) > usageWindow && r.Source == "" {
			window = usageWindow
			break
		}
	}
	for i := range cameras {
		if window < usageLeast {
			cameras[i].PerDay = 0
			continue
		}
		cameras[i].PerDay = int64(float64(cameras[i].PerDay) * float64(24*time.Hour) / float64(window))
		perDay += cameras[i].PerDay
	}
	slices.SortStableFunc(cameras, func(a, b CameraUsage) int { return cmp.Compare(b.Bytes, a.Bytes) })
	return cameras, perDay
}
