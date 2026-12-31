package nvr

import (
	"context"
	"fmt"
	"math"
	"os"
	"slices"
	"sync"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/fmp4"
)

// maxReel is the most pictures in a timelapse of clips. It also limits how many
// files are looked into.
const maxReel = 2000

// maxReels are kept in memory. A player asks for one in many pieces.
const maxReels = 4

// ReelQuery chooses pictures out of the clips of a camera.
type ReelQuery struct {
	CameraID string
	From, To time.Time
	Trigger  string // like in RecordingFilter
	Every    int    // seconds between pictures of a clip, 0 = one of each clip
}

// Reel is a timelapse of what was recorded: pictures of clips one after another.
type Reel struct {
	Times     []int64 `json:"times"` // of the pictures, in milliseconds since 1970
	Clips     int     `json:"clips"`
	LeftOut   int     `json:"left_out"`       // clips that are damaged or have another picture format
	Every     int     `json:"every"`          // larger than asked for when there would be too many
	SomeClips bool    `json:"some,omitempty"` // there are too many clips, so only some of them were taken

	SizeBytes int64 `json:"size_bytes"`

	Stills *fmp4.Stills `json:"-"`
}

type reels struct {
	mu   sync.Mutex
	list []*madeReel // the last used one at the end
}

type madeReel struct {
	q    ReelQuery
	reel *Reel
}

// Reel puts pictures of clips together. Whoever asks for the same again gets the one
// made before.
func (m *Manager) Reel(ctx context.Context, q ReelQuery) (*Reel, error) {
	if !q.To.After(q.From) || q.Every < 0 {
		return nil, fmt.Errorf("from, to or every: %w", config.ErrInvalid)
	}
	q.From, q.To = q.From.UTC(), q.To.UTC() // comparable
	m.reels.mu.Lock()                       // one at a time is enough for the disk
	defer m.reels.mu.Unlock()
	if i := slices.IndexFunc(m.reels.list, func(r *madeReel) bool { return r.q == q }); i >= 0 {
		found := m.reels.list[i]
		m.reels.list = append(slices.Delete(m.reels.list, i, i+1), found)
		return found.reel, nil
	}
	before, after := 0.0, 0.0
	snap := m.cfg.Snapshot()
	for _, cam := range snap.Cameras {
		if cam.ID == q.CameraID {
			eff := snap.Effective(cam)
			before, after = float64(eff.PreBufferSeconds), float64(eff.PostRecordSeconds)
		}
	}
	reel, err := m.store.reel(ctx, q, before, after)
	if err != nil {
		return nil, err
	}
	if len(m.reels.list) >= maxReels {
		m.reels.list = slices.Delete(m.reels.list, 0, 1)
	}
	m.reels.list = append(m.reels.list, &madeReel{q, reel})
	return reel, nil
}

// reel leaves out the seconds before and after the motion, in which nothing happens.
func (s *Store) reel(ctx context.Context, q ReelQuery, before, after float64) (*Reel, error) {
	clips := slices.DeleteFunc(s.List(RecordingFilter{CameraIDs: []string{q.CameraID}, From: q.From, To: q.To, Trigger: q.Trigger}),
		func(r Recording) bool { return r.FalseAlarm })
	out := &Reel{Times: []int64{}, Every: q.Every, Stills: &fmp4.Stills{}}
	if len(clips) > maxReel {
		out.SomeClips = true
		some := make([]Recording, maxReel)
		for i := range some {
			some[i] = clips[i*len(clips)/maxReel]
		}
		clips = some
	}
	if out.Every > 0 {
		seconds := 0.0
		for _, rec := range clips {
			seconds += rec.DurationSec
		}
		// Every clip has at least one picture.
		if room := maxReel - len(clips); seconds > float64(room*out.Every) {
			out.Every = 0
			if room > 0 {
				out.Every = int(seconds/float64(room)) + 1
			}
		}
	}
	slices.Reverse(clips)
	// A video has a single picture format. After a change of the camera's settings
	// the one with the most pictures is used.
	var formats []*Reel
	last := int64(0)
	for _, rec := range clips {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		path, _, ok := s.Seekable(rec.ID)
		if !ok {
			continue // deleted meanwhile
		}
		index, err := readPictures(path)
		if err != nil {
			out.LeftOut++
			continue
		}
		from, to := 0.0, index.VideoDuration()
		if rec.Trigger == triggerMotion && to > before+after {
			from, to = before, to-after
		}
		times := index.Keyframes()
		wanted := choosePictures(times, from, to, out.Every)
		wanted = slices.DeleteFunc(wanted, func(i int) bool { // clips may overlap
			at := rec.StartTime.UnixMilli() + int64(times[i]*1000)
			return at <= last || at < q.From.UnixMilli() || at >= q.To.UnixMilli()
		})
		if len(wanted) == 0 {
			continue
		}
		into := -1
		for i, r := range formats {
			if err := r.Stills.Add(index, path, wanted); err == nil {
				into = i
				break
			}
		}
		if into < 0 {
			r := &Reel{Stills: &fmp4.Stills{}}
			if err := r.Stills.Add(index, path, wanted); err != nil {
				return nil, err
			}
			into, formats = len(formats), append(formats, r)
		}
		for _, i := range wanted {
			last = rec.StartTime.UnixMilli() + int64(times[i]*1000)
			formats[into].Times = append(formats[into].Times, last)
		}
		formats[into].Clips++
	}
	if len(formats) == 0 {
		return out, nil
	}
	best := slices.MaxFunc(formats, func(a, b *Reel) int { return len(a.Times) - len(b.Times) })
	for _, r := range formats {
		if r != best {
			out.LeftOut += r.Clips
		}
	}
	out.Times, out.Clips, out.Stills, out.SizeBytes = best.Times, best.Clips, best.Stills, best.Stills.Size()
	return out, nil
}

func readPictures(path string) (*fmp4.Index, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return fmp4.ReadPictures(f)
}

// choosePictures returns which keyframes to take between two times: one in so many
// seconds, or for 0 the one closest to the middle. There is always one.
func choosePictures(times []float64, from, to float64, every int) []int {
	if len(times) == 0 {
		return nil
	}
	var out []int
	if every > 0 {
		next := from
		for i, at := range times {
			if at >= next && at <= to {
				out = append(out, i)
				next = at + float64(every) - .25 // keyframes are not quite regular
			}
		}
	}
	if len(out) > 0 {
		return out
	}
	middle, best := (from+to)/2, 0
	for i, at := range times {
		if math.Abs(at-middle) < math.Abs(times[best]-middle) {
			best = i
		}
	}
	return []int{best}
}
