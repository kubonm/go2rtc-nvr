package nvr

import (
	"context"
	"net/http"
	"sort"
	"sync"
	"time"

	"go2rtc-nvr/internal/config"
)

type Event struct {
	Type      string        `json:"type"`
	CameraID  string        `json:"camera_id,omitempty"`
	Camera    *CameraStatus `json:"camera,omitempty"`
	Recording *Recording    `json:"recording,omitempty"`
}

type Manager struct {
	cfg               *config.Config
	store             *Store
	streamCliSecure   *http.Client
	streamCliInsecure *http.Client
	jpegCliSecure     *http.Client
	jpegCliInsecure   *http.Client

	mu      sync.RWMutex
	workers map[string]*CameraWorker

	evMu sync.Mutex
	subs map[chan Event]struct{}

	ctx    context.Context
	cancel context.CancelFunc
}

func NewManager(cfg *config.Config, store *Store) *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	return &Manager{
		cfg:               cfg,
		store:             store,
		streamCliSecure:   config.HTTPClient(false, 0),
		streamCliInsecure: config.HTTPClient(true, 0),
		jpegCliSecure:     config.HTTPClient(false, 8*time.Second),
		jpegCliInsecure:   config.HTTPClient(true, 8*time.Second),
		workers:           make(map[string]*CameraWorker),
		subs:              make(map[chan Event]struct{}),
		ctx:               ctx,
		cancel:            cancel,
	}
}

func (m *Manager) clientsFor(srv config.ServerConfig) (*http.Client, *http.Client) {
	if srv.InsecureTLS {
		return m.streamCliInsecure, m.jpegCliInsecure
	}
	return m.streamCliSecure, m.jpegCliSecure
}

func (m *Manager) Start() {
	m.SyncCameras()
	go m.retentionLoop()
	go m.periodicBroadcastLoop()
}

func (m *Manager) Stop() {
	m.cancel()
	m.mu.Lock()
	for _, w := range m.workers {
		w.Stop()
	}
	m.mu.Unlock()
}

func (m *Manager) SyncCameras() {
	snap := m.cfg.Snapshot()
	want := make(map[string]config.EffectiveCameraConfig, len(snap.Cameras))
	for _, c := range snap.Cameras {
		want[c.ID] = m.cfg.EffectiveCamera(c)
	}

	m.mu.Lock()
	for id, w := range m.workers {
		if _, ok := want[id]; !ok {
			w.Stop()
			delete(m.workers, id)
		}
	}
	for id, eff := range want {
		sc, jc := m.clientsFor(eff.Server)
		if w, ok := m.workers[id]; ok {
			w.UpdateConfig(eff, sc, jc)
		} else {
			w := NewCameraWorker(eff, sc, jc, m.store, m.publishEvent)
			m.workers[id] = w
			w.Start()
		}
	}
	m.mu.Unlock()
}

func (m *Manager) GetWorker(id string) (*CameraWorker, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	w, ok := m.workers[id]
	return w, ok
}

func (m *Manager) Statuses() []CameraStatus {
	m.mu.RLock()
	list := make([]*CameraWorker, 0, len(m.workers))
	for _, w := range m.workers {
		list = append(list, w)
	}
	m.mu.RUnlock()

	out := make([]CameraStatus, 0, len(list))
	for _, w := range list {
		out = append(out, w.Status())
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Enabled != out[j].Enabled {
			return out[i].Enabled
		}
		if out[i].ServerName != out[j].ServerName {
			return out[i].ServerName < out[j].ServerName
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func (m *Manager) SubscribeEvents() chan Event {
	ch := make(chan Event, 64)
	m.evMu.Lock()
	m.subs[ch] = struct{}{}
	m.evMu.Unlock()
	return ch
}

func (m *Manager) UnsubscribeEvents(ch chan Event) {
	m.evMu.Lock()
	if _, ok := m.subs[ch]; ok {
		delete(m.subs, ch)
		close(ch)
	}
	m.evMu.Unlock()
}

func (m *Manager) publishEvent(ev Event) {
	if ev.Type == "recording_saved" {
		go m.RunRetentionNow()
	}
	m.evMu.Lock()
	for ch := range m.subs {
		select {
		case ch <- ev:
		default:
		}
	}
	m.evMu.Unlock()
}

func (m *Manager) periodicBroadcastLoop() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-m.ctx.Done():
			return
		case <-ticker.C:
			for _, st := range m.Statuses() {
				if st.Enabled {
					s := st
					m.publishEvent(Event{Type: "camera_status", CameraID: st.ID, Camera: &s})
				}
			}
		}
	}
}

func (m *Manager) retentionLoop() {
	m.runRetention()
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-m.ctx.Done():
			return
		case <-ticker.C:
			m.runRetention()
		}
	}
}

func (m *Manager) RunRetentionNow() int {
	snap := m.cfg.Snapshot()
	deleted := m.store.EnforceRetention(snap.Defaults.RetentionDays, snap.Defaults.MaxStorageGB)
	if deleted > 0 {
		m.publishEvent(Event{Type: "retention_ran"})
	}
	return deleted
}

func (m *Manager) runRetention() {
	m.RunRetentionNow()
}
