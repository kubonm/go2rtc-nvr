// Package nvr records camera streams, detects motion and manages the clips.
package nvr

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/go2rtc"
)

const (
	retentionInterval = time.Minute // cheap: one look at the free space
	statusAgain       = 30 * time.Second
)

// Manager runs one CameraWorker per configured camera.
type Manager struct {
	cfg     *config.Config
	store   *Store
	client  *go2rtc.Client
	events  broker
	history *History
	notify  *Notifier
	look    *recognizer
	tapo    tapoArchive
	fast    fastRuns
	reels   reels

	searched atomic.Int64 // directories, see FindFolders

	mu      sync.RWMutex
	syncMu  sync.Mutex // serializes SyncCameras and Stop
	workers map[string]*CameraWorker

	ctx     context.Context
	cancel  context.CancelFunc
	cleanup chan struct{} // requests a retention run

	talkCheck   chan struct{} // requests a look for speakers
	statusCheck chan struct{} // requests to tell the statuses at once

	retention sync.Mutex // guards space and serializes retention runs
	space     spaceGuard
}

func NewManager(cfg *config.Config, store *Store, client *go2rtc.Client) *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	history := OpenHistory(cfg.Sibling("history.json"))
	return &Manager{
		cfg:     cfg,
		store:   store,
		client:  client,
		history: history,
		notify:  newNotifier(ctx, cfg, history),
		look:    newRecognizer(cfg, store),
		tapo:    tapoArchive{store: store},
		fast:    fastRuns{stop: make(map[string]context.CancelFunc), now: make(map[string]*FastProgress)},
		workers: make(map[string]*CameraWorker),
		ctx:     ctx,
		cancel:  cancel,
		cleanup: make(chan struct{}, 1),

		talkCheck:   make(chan struct{}, 1),
		statusCheck: make(chan struct{}, 1),
	}
}

// History lists outages, errors and deletions, newest first.
func (m *Manager) History() []HistoryEntry { return m.history.List() }

func (m *Manager) Notifier() *Notifier { return m.notify }

// Changed remembers what a user changed in the settings.
func (m *Manager) Changed(user, what, name string) { m.history.changed(user, what, name) }

// DeleteRecordings moves clips to the bin on behalf of a user and returns how many.
func (m *Manager) DeleteRecordings(user string, ids ...string) (int, error) {
	var sizes int64
	for _, id := range ids {
		if _, rec, found := m.store.VideoPath(id); found && !rec.Locked && !rec.External {
			sizes += rec.SizeBytes
		}
	}
	n, err := m.store.Discard(ids...)
	m.history.deleted("user", user, n, sizes)
	return n, err
}

func (m *Manager) Start() {
	m.history.add(HistoryEntry{Kind: HistoryStarted})
	m.SyncCameras()
	go m.retentionLoop()
	go m.folderLoop()
	go m.timelapseLoop()
	go m.resumeFast()
	go m.talkLoop()
	go m.statusLoop()
	go func() {
		if m.store.RecoverInterrupted() > 0 {
			m.Publish(Event{Type: EventRecordingSaved})
		}
	}()
}

// Stop finishes all recordings before it returns.
func (m *Manager) Stop() {
	m.syncMu.Lock()
	defer m.syncMu.Unlock()
	m.cancel()
	var wg sync.WaitGroup
	for _, w := range m.list() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w.Stop()
		}()
	}
	wg.Wait()
	m.fast.mu.Lock()   // whoever holds it is starting one
	m.fast.mu.Unlock() //nolint:staticcheck
	m.fast.wg.Wait()
	m.history.Save()
}

// SyncCameras makes the running workers match the configuration.
func (m *Manager) SyncCameras() {
	m.syncMu.Lock()
	defer m.syncMu.Unlock()
	if m.ctx.Err() != nil {
		return
	}
	snap := m.cfg.Snapshot()
	want := make(map[string]config.EffectiveCamera, len(snap.Cameras))
	for _, c := range snap.Cameras {
		want[c.ID] = snap.Effective(c)
	}

	// Stopping and restarting can take seconds, so it happens outside m.mu.
	var removed, kept []*CameraWorker
	m.mu.Lock()
	for id, w := range m.workers {
		if _, ok := want[id]; ok {
			kept = append(kept, w)
		} else {
			removed = append(removed, w)
			delete(m.workers, id)
		}
	}
	var wg sync.WaitGroup
	for id, eff := range want {
		if m.workers[id] == nil {
			w := NewCameraWorker(eff, m.client, m.store)
			w.history, w.notify, w.look = m.history, m.notify, m.look
			w.changed = func() { request(m.statusCheck) }
			w.saved = func(rec Recording) {
				m.RequestRetention()
				m.Publish(RecordingEvent(EventRecordingSaved, rec))
			}
			m.workers[id] = w
			w.Start()
		}
	}
	m.mu.Unlock()
	for _, w := range removed {
		wg.Add(1)
		go func() { defer wg.Done(); w.Stop() }()
	}
	for _, w := range kept {
		eff := want[w.config().ID]
		wg.Add(1)
		go func() { defer wg.Done(); w.UpdateConfig(eff) }()
	}
	wg.Wait()
	m.Publish(Event{Type: EventCamerasChanged})
	request(m.talkCheck)
}

// request wakes a loop that has nothing to do; one request may be waiting already.
func request(c chan<- struct{}) {
	select {
	case c <- struct{}{}:
	default:
	}
}

// SetDataDir moves recording to another directory. Existing clips stay behind.
func (m *Manager) SetDataDir(dir string) error {
	if err := CheckWritable(dir); err != nil {
		return fmt.Errorf("storage path is not writable: %w", err)
	}
	if err := m.store.SetDataDir(dir); err != nil {
		return err
	}
	for _, w := range m.list() {
		w.CutClip()
	}
	return m.cfg.SetDataDir(dir)
}

// Discover adds cameras for new streams of one server and returns their number.
func (m *Manager) Discover(ctx context.Context, serverID string, enableActive bool) (int, error) {
	srv, err := m.cfg.Server(serverID)
	if err != nil {
		return 0, err
	}
	streams, err := m.client.Streams(ctx, srv)
	if err != nil {
		return 0, err
	}
	added := 0
	err = m.cfg.Update(func(d *config.Data) error {
		added = d.MergeStreams(serverID, streams, enableActive)
		return nil
	})
	if err == nil && added > 0 {
		m.SyncCameras()
	}
	return added, err
}

// DiscoverAll queries every server. It fails only if no server answered.
func (m *Manager) DiscoverAll(ctx context.Context, enableActive bool) (int, error) {
	servers := m.cfg.Snapshot().Servers
	if len(servers) == 0 {
		return 0, fmt.Errorf("no go2rtc servers configured: %w", config.ErrNotFound)
	}
	total, answered := 0, 0
	var errs []error
	for _, srv := range servers {
		added, err := m.Discover(ctx, srv.ID, enableActive)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", srv.Name, err))
			continue
		}
		answered++
		total += added
	}
	if answered == 0 {
		return 0, errors.Join(errs...)
	}
	return total, nil
}

func (m *Manager) Worker(id string) (*CameraWorker, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if w, ok := m.workers[id]; ok {
		return w, nil
	}
	return nil, fmt.Errorf("camera %q: %w", id, config.ErrNotFound)
}

func (m *Manager) list() []*CameraWorker {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*CameraWorker, 0, len(m.workers))
	for _, w := range m.workers {
		out = append(out, w)
	}
	return out
}

// Status returns everything that is known about a camera.
func (m *Manager) Status(id string) (CameraStatus, error) {
	w, err := m.Worker(id)
	if err != nil {
		return CameraStatus{}, err
	}
	return m.status(w), nil
}

func (m *Manager) status(w *CameraWorker) CameraStatus {
	st := w.Status()
	st.Fast, st.Vehicles = m.FastProgress(st.ID), m.look.parked(st.ID)
	return st
}

// Statuses lists all cameras: enabled ones first, then in the order chosen by the
// user, by server and name.
func (m *Manager) Statuses() []CameraStatus {
	out := []CameraStatus{}
	for _, w := range m.list() {
		out = append(out, m.status(w))
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Enabled != b.Enabled {
			return a.Enabled
		}
		if a.Order != b.Order {
			// 0 means not chosen and comes last.
			return b.Order == 0 || (a.Order != 0 && a.Order < b.Order)
		}
		if a.ServerName != b.ServerName {
			return a.ServerName < b.ServerName
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.ID < b.ID
	})
	return out
}

// Publish sends an event to all subscribers.
func (m *Manager) Publish(ev Event) { m.events.publish(ev) }

// SubscribeEvents returns a channel of events and a function to stop them.
func (m *Manager) SubscribeEvents() (<-chan Event, func()) {
	return m.events.subscribe()
}

// statusLoop tells the statuses that have changed, at once or within a second.
// From time to time it tells all of them, as a slow page may have missed some.
func (m *Manager) statusLoop() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	told, everything := make(map[string]CameraStatus), time.Time{}
	for {
		select {
		case <-m.ctx.Done():
			return
		case <-ticker.C:
		case <-m.statusCheck:
		}
		if !m.events.active() {
			clear(told)
			continue
		}
		if time.Since(everything) > statusAgain {
			clear(told)
			everything = time.Now()
		}
		for _, st := range m.Statuses() {
			if last, known := told[st.ID]; !known || !sameState(last, st) {
				told[st.ID] = st
				if !st.Enabled {
					continue
				}
				m.Publish(Event{Type: EventCameraStatus, CameraID: st.ID, Camera: &st})
			}
		}
	}
}

// RequestRetention schedules a cleanup without waiting for it.
func (m *Manager) RequestRetention() { request(m.cleanup) }

func (m *Manager) retentionLoop() {
	ticker := time.NewTicker(retentionInterval)
	defer ticker.Stop()
	next := time.Now().Add(catalogEvery)
	for {
		m.RunRetention()
		if now := time.Now(); now.After(next) {
			m.store.RefreshCatalog()
			next = now.Add(catalogEvery)
		}
		select {
		case <-m.ctx.Done():
			return
		case <-ticker.C:
		case <-m.cleanup:
		}
	}
}

// RunRetention deletes clips above the configured limits or when the disk is
// running full.
func (m *Manager) RunRetention() int {
	m.retention.Lock()
	defer m.retention.Unlock()
	def := m.cfg.Snapshot().Defaults
	missing := m.checkSpace()
	limits := Limits{
		Days:  def.RetentionDays,
		Bytes: int64(def.MaxStorageGB * (1 << 30)),
		Need:  m.space.allow(missing, time.Now()),
	}
	before := m.store.Stats().TotalBytes
	deleted := m.store.EnforceRetention(limits)
	if deleted == 0 {
		return 0
	}
	after := m.checkSpace()
	freed, reason := before-m.store.Stats().TotalBytes, "limits"
	if limits.Need > 0 {
		reason = "low_space"
		log.Printf("[store] low disk space, deleted %d old recording(s)", deleted)
		if m.space.result(freed, missing, after, time.Now()) {
			log.Printf("[store] deleting did not free the disk (recycle bin, snapshots or other data?), next attempt in an hour")
		}
	}
	m.history.deleted(reason, "", deleted, freed)
	m.Publish(Event{Type: EventRetentionRan})
	return deleted
}

// checkSpace looks at the volume and notes when recording had to pause.
func (m *Manager) checkSpace() (missing int64) {
	was := m.store.full.Load()
	missing = m.store.checkSpace()
	if full := m.store.full.Load(); full && !was {
		m.history.begin(HistoryDiskFull, "", "", "")
	} else if was && !full {
		m.history.end(HistoryDiskFull, "")
	}
	return missing
}

// ClearRecordings deletes everything that is not locked, of one camera or of
// all of them, and returns the number of clips and the space they took.
func (m *Manager) ClearRecordings(user, cameraID string) (count int, freed int64, err error) {
	m.retention.Lock()
	defer m.retention.Unlock()
	before := m.store.Stats().TotalBytes
	count, err = m.store.Clear(cameraID)
	freed = max(before-m.store.Stats().TotalBytes, 0)
	freed += m.store.EmptyBin(func(r Recording) bool { return cameraID == "" || r.CameraID == cameraID })
	if count > 0 {
		log.Printf("[store] the user deleted %d recording(s), %d MB", count, freed>>20)
		m.history.deleted("user", user, count, freed)
		m.checkSpace()
		m.Publish(Event{Type: EventRetentionRan})
	}
	return count, freed, err
}
