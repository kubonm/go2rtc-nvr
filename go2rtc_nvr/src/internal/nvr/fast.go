package nvr

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"go2rtc-nvr/internal/config"
)

// A fast timelapse takes a picture every few seconds for some hours, of a storm or
// of building work, and ends by itself. It may begin later. Its folder is next to the days of the usual
// one: <data_dir>/timelapse/<camera>/fast-<start>/<time>.jpg. It stays until
// somebody deletes it.
const (
	fastInfo        = "info.json"
	fastPicture     = "2006-01-02T15-04-05"
	fastMinSeconds  = 5
	fastMaxSeconds  = 600
	fastMaxMinutes  = 3 * 24 * 60
	fastMaxPictures = 20000
	fastMaxAhead    = 30 * 24 * time.Hour
)

var (
	fastRun  = regexp.MustCompile(`^fast-\d{8}-\d{6}$`)
	fastName = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}-\d{2}-\d{2}$`)
)

// FastTimelapse is one run. Only the first three fields are stored.
type FastTimelapse struct {
	From    time.Time `json:"from"`
	To      time.Time `json:"to"`
	Seconds int       `json:"seconds"`

	ID       string `json:"id,omitempty"`
	Pictures int    `json:"pictures"`
	Bytes    int64  `json:"bytes"` // estimated from some of them
	Running  bool   `json:"running"`
	Planned  bool   `json:"planned"` // it has not begun yet
}

// FastProgress tells how the run of a camera is doing, also of one that waits for
// its beginning.
type FastProgress struct {
	ID       string    `json:"id"`
	From     time.Time `json:"from"`
	To       time.Time `json:"to"`
	Seconds  int       `json:"seconds"`
	Pictures int       `json:"pictures"`
	Planned  bool      `json:"planned"` // it has not begun yet
	Failing  bool      `json:"failing"` // the last picture did not come
	Error    string    `json:"error,omitempty"`
}

// fastRuns are the runs in progress or planned, by camera ID.
type fastRuns struct {
	mu   sync.Mutex
	stop map[string]context.CancelFunc
	now  map[string]*FastProgress
	wg   sync.WaitGroup
}

func (s *Store) fastDir(cameraID, run string) (string, bool) {
	dir := s.timelapseDir(cameraID)
	if dir == "" || !fastRun.MatchString(run) {
		return "", false
	}
	return filepath.Join(dir, run), true
}

func readFast(dir string) (f FastTimelapse, err error) {
	raw, err := os.ReadFile(filepath.Join(dir, fastInfo))
	if err == nil {
		err = json.Unmarshal(raw, &f)
	}
	f.ID = filepath.Base(dir)
	return f, err
}

func writeFast(dir string, f FastTimelapse) error {
	raw, err := json.Marshal(FastTimelapse{From: f.From, To: f.To, Seconds: f.Seconds})
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, fastInfo), raw, 0o644)
}

// FastPictures lists the pictures of a run, oldest first.
func (s *Store) FastPictures(cameraID, run string) ([]string, error) {
	dir, ok := s.fastDir(cameraID, run)
	if !ok {
		return nil, config.ErrNotFound
	}
	files, err := os.ReadDir(dir) // sorted by name
	if err != nil {
		return nil, config.ErrNotFound
	}
	names := []string{}
	for _, file := range files {
		if name, isPicture := strings.CutSuffix(file.Name(), extThumb); isPicture && fastName.MatchString(name) {
			names = append(names, name)
		}
	}
	return names, nil
}

// FastPath returns the file of a picture of a run.
func (s *Store) FastPath(cameraID, run, name string) (string, bool) {
	dir, ok := s.fastDir(cameraID, run)
	return filepath.Join(dir, name+extThumb), ok && fastName.MatchString(name)
}

// FastTimelapses lists the runs of a camera, the latest first.
func (s *Store) FastTimelapses(cameraID string) []FastTimelapse {
	out := []FastTimelapse{}
	root := s.timelapseDir(cameraID)
	if root == "" {
		return out
	}
	entries, _ := os.ReadDir(root)
	for _, entry := range slices.Backward(entries) {
		if !entry.IsDir() || !fastRun.MatchString(entry.Name()) {
			continue
		}
		dir := filepath.Join(root, entry.Name())
		f, err := readFast(dir)
		if err != nil {
			continue
		}
		names, _ := s.FastPictures(cameraID, f.ID)
		now := time.Now()
		f.Pictures, f.Planned = len(names), now.Before(f.From)
		f.Running = !f.Planned && now.Before(f.To)
		f.Bytes = averageSize(dir, names) * int64(len(names))
		out = append(out, f)
	}
	return out
}

// averageSize looks at a few pictures only: a network share answers slowly.
func averageSize(dir string, names []string) int64 {
	var total, n int64
	for i := 0; i < len(names); i += max(1, len(names)/5) {
		if info, err := os.Stat(filepath.Join(dir, names[i]+extThumb)); err == nil {
			total += info.Size()
			n++
		}
	}
	return total / max(n, 1)
}

// FastProgress returns the run of a camera that is in progress or planned, or nil.
func (m *Manager) FastProgress(cameraID string) *FastProgress {
	m.fast.mu.Lock()
	defer m.fast.mu.Unlock()
	if m.fast.stop[cameraID] == nil || m.fast.now[cameraID] == nil {
		return nil
	}
	p := *m.fast.now[cameraID]
	p.Planned = time.Now().Before(p.From)
	return &p
}

// StartFast begins a run of a camera that is turned on, at once or at the given
// moment. There is one at a time.
func (m *Manager) StartFast(cameraID string, from time.Time, seconds, minutes int) (FastTimelapse, error) {
	if seconds < fastMinSeconds || seconds > fastMaxSeconds || minutes < 1 || minutes > fastMaxMinutes || minutes*60/seconds > fastMaxPictures {
		return FastTimelapse{}, fmt.Errorf("every %d s for %d min: %w", seconds, minutes, config.ErrInvalid)
	}
	now := time.Now()
	if !from.After(now) {
		from = now
	} else if from.Sub(now) > fastMaxAhead {
		return FastTimelapse{}, fmt.Errorf("begins at %s: %w", from.Format(time.RFC3339), config.ErrInvalid)
	}
	from = from.Local()
	snap := m.cfg.Snapshot()
	if !slices.ContainsFunc(snap.Cameras, func(c config.Camera) bool { return c.ID == cameraID && c.Enabled }) {
		return FastTimelapse{}, config.ErrNotFound
	}
	if m.store.full.Load() {
		return FastTimelapse{}, ErrDiskFull
	}
	m.fast.mu.Lock()
	defer m.fast.mu.Unlock()
	if m.fast.stop[cameraID] != nil {
		return FastTimelapse{}, fmt.Errorf("a fast timelapse of this camera: %w", config.ErrConflict)
	}
	f := FastTimelapse{ID: "fast-" + from.Format("20060102-150405"), From: from, To: from.Add(time.Duration(minutes) * time.Minute), Seconds: seconds}
	f.Planned = now.Before(from)
	f.Running = !f.Planned
	dir, ok := m.store.fastDir(cameraID, f.ID)
	if !ok {
		return FastTimelapse{}, config.ErrNotFound
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return FastTimelapse{}, err
	}
	if err := writeFast(dir, f); err != nil {
		return FastTimelapse{}, err
	}
	m.runFastLocked(cameraID, dir, f)
	return f, nil
}

// StopFast ends a run early. Its pictures stay. Nothing stays of one that has not
// begun yet.
func (m *Manager) StopFast(cameraID, run string) error {
	dir, ok := m.store.fastDir(cameraID, run)
	if !ok {
		return config.ErrNotFound
	}
	f, err := readFast(dir)
	if err != nil {
		return config.ErrNotFound
	}
	now := time.Now()
	if !now.Before(f.To) {
		return nil // it has ended already
	}
	m.fast.mu.Lock()
	if stop := m.fast.stop[cameraID]; stop != nil {
		stop()
		delete(m.fast.stop, cameraID)
	}
	m.fast.mu.Unlock()
	if now.Before(f.From) {
		return os.RemoveAll(dir)
	}
	f.To = now
	return writeFast(dir, f)
}

// DeleteFast removes a run with all its pictures.
func (m *Manager) DeleteFast(cameraID, run string) error {
	if err := m.StopFast(cameraID, run); err != nil {
		return err
	}
	dir, _ := m.store.fastDir(cameraID, run)
	return os.RemoveAll(dir)
}

// resumeFast continues the runs that a restart has interrupted, and waits for the
// planned ones.
func (m *Manager) resumeFast() {
	m.fast.mu.Lock()
	defer m.fast.mu.Unlock()
	for _, cam := range m.cfg.Snapshot().Cameras {
		for _, f := range m.store.FastTimelapses(cam.ID) {
			if dir, ok := m.store.fastDir(cam.ID, f.ID); ok && (f.Running || f.Planned) && m.fast.stop[cam.ID] == nil {
				m.runFastLocked(cam.ID, dir, f)
			}
		}
	}
}

func (m *Manager) runFastLocked(cameraID, dir string, f FastTimelapse) {
	if m.ctx.Err() != nil {
		return // Stop waits for those that it knows
	}
	ctx, cancel := context.WithCancel(m.ctx)
	m.fast.stop[cameraID] = cancel
	progress := &FastProgress{ID: f.ID, From: f.From, To: f.To, Seconds: f.Seconds, Pictures: f.Pictures}
	m.fast.now[cameraID] = progress
	m.fast.wg.Add(1)
	go func() {
		defer m.fast.wg.Done()
		defer cancel()
		if !waitUntil(ctx, f.From) {
			return
		}
		running, done := context.WithDeadline(ctx, f.To)
		defer done()
		m.takeFast(running, cameraID, dir, progress)
		if ctx.Err() == nil { // nobody has ended it early
			m.fast.mu.Lock()
			delete(m.fast.stop, cameraID)
			m.fast.mu.Unlock()
		}
	}()
}

// waitUntil returns whether the moment came. It looks at the clock again and
// again: that of a small computer may be set only some time after the start.
func waitUntil(ctx context.Context, at time.Time) bool {
	for {
		left := time.Until(at.Round(0)) // by the wall clock
		if left <= 0 {
			return ctx.Err() == nil
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(min(left, time.Minute)):
		}
	}
}

func (m *Manager) takeFast(ctx context.Context, cameraID, dir string, progress *FastProgress) {
	ticker := time.NewTicker(time.Duration(progress.Seconds) * time.Second)
	defer ticker.Stop()
	failing := false
	for {
		err := m.fastPicture(ctx, cameraID, dir)
		if err != nil && !failing && ctx.Err() == nil {
			log.Printf("[cam:%s] no picture for the fast timelapse: %v", cameraID, err)
		}
		failing = err != nil
		m.fast.mu.Lock()
		progress.Failing, progress.Error = failing, ""
		if failing {
			progress.Error = err.Error()
		} else {
			progress.Pictures++
		}
		m.fast.mu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// fastPicture takes one, unless the camera is turned off or the disk is full.
func (m *Manager) fastPicture(ctx context.Context, cameraID, dir string) error {
	snap := m.cfg.Snapshot()
	i := slices.IndexFunc(snap.Cameras, func(c config.Camera) bool { return c.ID == cameraID && c.Enabled })
	if i < 0 {
		return errors.New("the camera is turned off")
	}
	if m.store.full.Load() {
		return ErrDiskFull
	}
	at := time.Now()
	jpeg, err := m.client.Snapshot(ctx, snap.Effective(snap.Cameras[i]).Server, snap.Cameras[i].Stream, timelapseWidth)
	if err != nil {
		return err
	}
	if !bytes.HasPrefix(jpeg, []byte{0xFF, 0xD8}) {
		return errors.New("not a JPEG picture")
	}
	if ctx.Err() != nil {
		return ctx.Err() // it may have been deleted meanwhile
	}
	return os.WriteFile(filepath.Join(dir, at.Format(fastPicture)+extThumb), jpeg, 0o644)
}
