package nvr

import (
	"bufio"
	"errors"
	"math"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/fmp4"
	"go2rtc-nvr/internal/motion"
)

const (
	triggerMotion = "motion"
	triggerManual = "manual"

	// writeQueue holds roughly 15-20 s of fragments while storage is slow.
	writeQueue = 1500

	// emptyEnd is how much after the last motion stays of a clip in which nothing
	// was recognized.
	emptyEnd = 10 * time.Second
)

var errStorageTooSlow = errors.New("storage is too slow, recording interrupted")

// clipRecorder writes one clip. The camera worker feeds it under its own lock;
// all disk access happens in a separate goroutine, so a stalled network share
// never blocks live view or the API.
type clipRecorder struct {
	store *Store
	base  string
	init  *fmp4.InitSegment
	rec   Recording
	queue chan *fmp4.Fragment

	silent bool
	began  time.Time
	moved  time.Time // the last motion of a clip that ended because nothing moved

	timescale       uint32
	firstDT, lastDT uint64 // owned by the worker until the queue is closed

	failure atomic.Pointer[error]

	thumbMu   sync.Mutex
	thumb     shot
	committed bool
	extra     []shot // up to extraMax others that show the most
	extraMax  int
	look      func(rec *Recording, pictures []shot, video string) (better []byte)
	shorten   bool

	empty motion.Scene // before the motion, nil when it is not known; owned by the worker
}

// shot is a picture taken during a clip.
type shot struct {
	jpeg  []byte
	size  float64    // how much of the picture was not there before
	where motion.Map // it changed since the last one, nil when that is not known
}

type clipParams struct {
	cameraID, cameraName string
	trigger              string
	score                float64
	thumb                []byte
	silent               bool // leaves out the sound
	extra                int  // pictures for look besides the thumbnail
	shorten              bool // when look finds nothing

	// look is called before the clip is saved, with the thumbnail first and the file of
	// the video, and returns a better thumbnail or nothing. It may be nil.
	look func(rec *Recording, pictures []shot, video string) (better []byte)
}

// startClip opens a clip beginning with frags, whose first element must be a
// video keyframe. onDone runs once the clip is saved or has failed.
func startClip(store *Store, init *fmp4.InitSegment, p clipParams, frags []*fmp4.Fragment, onDone func(Recording, error)) (*clipRecorder, error) {
	if store.full.Load() {
		return nil, ErrDiskFull
	}
	first := frags[0]
	base := store.BaseDir()
	stem, file, err := createTemp(base, p.cameraID, p.trigger, first.WallTime, extTemp)
	if err != nil {
		return nil, err
	}
	cr := &clipRecorder{
		store: store,
		base:  base,
		init:  init,
		rec: Recording{
			ID:          encodeID(stem),
			CameraID:    p.cameraID,
			CameraName:  p.cameraName,
			Trigger:     p.trigger,
			StartTime:   first.WallTime,
			MotionScore: p.score,
			Stem:        stem,
		},
		queue:   make(chan *fmp4.Fragment, writeQueue),
		firstDT: first.DecodeTime,
		thumb:   shot{jpeg: p.thumb},
		silent:  p.silent,
		began:   time.Now(),
		look:    p.look, extraMax: p.extra, shorten: p.shorten,
	}
	if p.silent {
		frags = slices.DeleteFunc(slices.Clone(frags), func(f *fmp4.Fragment) bool { return !f.IsVideo })
	}
	if cr.timescale = init.Tracks[init.VideoTrackID].Timescale; cr.timescale == 0 {
		cr.timescale = 90000
	}
	for _, f := range frags {
		cr.track(f)
	}
	go func() { onDone(cr.run(file, frags)) }()
	return cr, nil
}

func (cr *clipRecorder) track(f *fmp4.Fragment) {
	if f.IsVideo {
		cr.lastDT = f.DecodeTime
		cr.rec.EndTime = f.WallTime
	}
}

// quiet says when the last motion was, before the clip ends for lack of it.
func (cr *clipRecorder) quiet(moved time.Time) { cr.moved = moved }

// note keeps the strongest motion seen during the clip.
func (cr *clipRecorder) note(ratio float64, c motion.Change) {
	cr.rec.MotionRatio = max(cr.rec.MotionRatio, math.Round(ratio*100)/100)
	cr.rec.MotionSize = max(cr.rec.MotionSize, c.Size)
	cr.rec.MotionMap.Add(c.Where)
}

// Write queues a fragment and reports earlier write errors.
func (cr *clipRecorder) Write(f *fmp4.Fragment) error {
	if err := cr.failure.Load(); err != nil {
		return *err
	}
	if cr.silent && !f.IsVideo {
		return nil // the track stays empty and is left out when the clip is finished
	}
	select {
	case cr.queue <- f:
		cr.track(f)
		return nil
	default:
		return errStorageTooSlow
	}
}

// Duration is the recorded length by media time, or by wall time when a camera
// sends unusable timestamps.
func (cr *clipRecorder) Duration() float64 {
	if cr.lastDT > cr.firstDT {
		d := float64(cr.lastDT-cr.firstDT) / float64(cr.timescale)
		if d < 24*3600 {
			return d
		}
	}
	return max(cr.rec.EndTime.Sub(cr.rec.StartTime).Seconds(), 0)
}

// Finish ends the clip; saving continues in the background until onDone.
func (cr *clipRecorder) Finish() {
	cr.rec.DurationSec = cr.Duration()
	close(cr.queue)
}

// SetThumb keeps the thumbnail that shows the most, by the size of what is new in
// the picture. Of equal ones it is the first.
func (cr *clipRecorder) SetThumb(s shot) {
	cr.thumbMu.Lock()
	defer cr.thumbMu.Unlock()
	if cr.committed {
		cr.store.AttachThumb(cr.rec.ID, s.jpeg) // unless it has one
		return
	}
	if cr.thumb.jpeg == nil || s.size > cr.thumb.size {
		s, cr.thumb = cr.thumb, s
	}
	if len(s.jpeg) == 0 || cr.extraMax == 0 {
		return
	}
	at := slices.IndexFunc(cr.extra, func(e shot) bool { return e.size < s.size })
	if at < 0 {
		at = len(cr.extra)
	}
	cr.extra = slices.Insert(cr.extra, at, s)
	cr.extra = cr.extra[:min(len(cr.extra), cr.extraMax)]
}

func (cr *clipRecorder) run(f *os.File, pre []*fmp4.Fragment) (Recording, error) {
	defer f.Close()
	w := bufio.NewWriterSize(f, 64*1024)
	_, err := w.Write(cr.init.Raw)

	index := fmp4.NewIndex(cr.init)
	var rebase fmp4.Rebaser
	write := func(frag *fmp4.Fragment) {
		if err != nil {
			return // keep draining the queue
		}
		moof := rebase.Next(frag)
		if moof == nil {
			return
		}
		if _, err = w.Write(moof); err == nil {
			_, err = w.Write(frag.Mdat)
		}
		if err == nil {
			err = index.Add(moof, len(frag.Mdat))
		}
		if err != nil {
			failure := err
			cr.failure.Store(&failure)
		}
	}
	for _, frag := range pre {
		write(frag)
	}
	for frag := range cr.queue {
		write(frag)
	}
	if err == nil {
		err = w.Flush()
	}

	if err == nil && cr.look != nil {
		cr.thumbMu.Lock()
		pictures := append([]shot{cr.thumb}, cr.extra...)
		cr.thumbMu.Unlock()
		if better := cr.look(&cr.rec, pictures, f.Name()); better != nil {
			cr.thumbMu.Lock()
			cr.thumb.jpeg = better
			cr.thumbMu.Unlock()
		}
	}
	cr.thumbMu.Lock()
	defer cr.thumbMu.Unlock()
	if err == nil {
		rec := cr.rec
		if end := cr.moved.Add(emptyEnd); cr.shorten && !cr.moved.IsZero() && end.Before(rec.EndTime) && rec.Look > 0 && len(rec.Things) == 0 {
			index.Shorten(end.Sub(rec.StartTime).Seconds())
			rec.EndTime = end
		}
		if err = commitClip(cr.base, f, index, &rec, cr.thumb.jpeg); err == nil {
			cr.committed = true
			cr.store.addFrom(cr.base, rec)
			return rec, nil
		}
	}

	// The disk filled up or the share vanished: save what was written so far.
	writeErr := err
	_ = f.Close()
	rec, err := recoverClip(cr.base, cr.rec.Stem)
	if err != nil {
		return Recording{}, writeErr
	}
	rec.CameraName, rec.MotionScore = cr.rec.CameraName, cr.rec.MotionScore
	rec.MotionSize, rec.MotionRatio, rec.MotionMap = cr.rec.MotionSize, cr.rec.MotionRatio, cr.rec.MotionMap
	_ = writeMeta(cr.base, &rec)
	cr.committed = true
	cr.store.addFrom(cr.base, rec)
	return rec, writeErr
}

func isContinuous(mode string) bool { return mode == config.ModeContinuous }
