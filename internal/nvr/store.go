package nvr

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type Recording struct {
	ID          string    `json:"id"`
	CameraID    string    `json:"camera_id"`
	CameraName  string    `json:"camera_name"`
	Trigger     string    `json:"trigger"` // "motion", "manual", "continuous"
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	DurationSec float64   `json:"duration_sec"`
	SizeBytes   int64     `json:"size_bytes"`
	MotionScore float64   `json:"motion_score"`
	HasThumb    bool      `json:"has_thumb"`
	RelVideo    string    `json:"-"`
	RelThumb    string    `json:"-"`
	RelMeta     string    `json:"-"`
}

type StorageStats struct {
	TotalRecordings int   `json:"total_recordings"`
	TotalBytes      int64 `json:"total_bytes"`
}

type StorageLocation struct {
	Label      string `json:"label"`
	Path       string `json:"path"`
	FreeBytes  uint64 `json:"free_bytes"`
	TotalBytes uint64 `json:"total_bytes"`
}

type RecordingFilter struct {
	CameraID string
	Date     string // YYYY-MM-DD in local time
	Trigger  string
	Limit    int
}

type Store struct {
	mu      sync.RWMutex
	baseDir string // <data_dir>/recordings
	items   []Recording
	byID    map[string]int
}

func NewStore(dataDir string) (*Store, error) {
	baseDir := filepath.Join(dataDir, "recordings")
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, err
	}
	s := &Store{
		baseDir: baseDir,
		byID:    make(map[string]int),
	}
	if err := s.Reload(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) BaseDir() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.baseDir
}

func (s *Store) SetDataDir(dataDir string) error {
	baseDir := filepath.Join(dataDir, "recordings")
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return err
	}
	s.mu.Lock()
	s.baseDir = baseDir
	s.mu.Unlock()
	return s.Reload()
}

func (s *Store) Reload() error {
	s.mu.RLock()
	baseDir := s.baseDir
	s.mu.RUnlock()

	var loaded []Recording
	err := filepath.WalkDir(baseDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".json") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		var rec Recording
		if err := json.Unmarshal(data, &rec); err != nil {
			return nil
		}
		relMeta, err := filepath.Rel(baseDir, path)
		if err != nil {
			return nil
		}
		stem := strings.TrimSuffix(relMeta, ".json")
		videoPath := filepath.Join(baseDir, stem+".mp4")
		info, err := os.Stat(videoPath)
		if err != nil {
			return nil
		}
		rec.RelMeta = relMeta
		rec.RelVideo = stem + ".mp4"
		rec.SizeBytes = info.Size()
		if _, err := os.Stat(filepath.Join(baseDir, stem+".jpg")); err == nil {
			rec.HasThumb = true
			rec.RelThumb = stem + ".jpg"
		}
		if rec.ID == "" {
			rec.ID = encodeID(stem)
		}
		loaded = append(loaded, rec)
		return nil
	})
	if err != nil {
		return err
	}

	sort.Slice(loaded, func(i, j int) bool {
		return loaded[i].StartTime.After(loaded[j].StartTime)
	})

	s.mu.Lock()
	s.items = loaded
	s.rebuildIndexLocked()
	s.mu.Unlock()
	return nil
}

func (s *Store) rebuildIndexLocked() {
	s.byID = make(map[string]int, len(s.items))
	for i, r := range s.items {
		s.byID[r.ID] = i
	}
}

func encodeID(relStem string) string {
	slash := filepath.ToSlash(relStem)
	return strings.ReplaceAll(slash, "/", "__")
}

func (s *Store) Add(rec Recording) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if idx, ok := s.byID[rec.ID]; ok {
		s.items[idx] = rec
		return
	}
	s.items = append([]Recording{rec}, s.items...)
	sort.Slice(s.items, func(i, j int) bool {
		return s.items[i].StartTime.After(s.items[j].StartTime)
	})
	s.rebuildIndexLocked()
}

func (s *Store) MarkThumb(id, relThumb string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	idx, ok := s.byID[id]
	if !ok {
		return
	}
	s.items[idx].HasThumb = true
	s.items[idx].RelThumb = relThumb
	rec := s.items[idx]
	if rec.RelMeta != "" {
		if data, err := json.MarshalIndent(rec, "", "  "); err == nil {
			_ = os.WriteFile(filepath.Join(s.baseDir, rec.RelMeta), data, 0o644)
		}
	}
}

func (s *Store) Get(id string) (Recording, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	idx, ok := s.byID[id]
	if !ok {
		return Recording{}, false
	}
	return s.items[idx], true
}

func (s *Store) VideoPath(id string) (string, Recording, bool) {
	rec, ok := s.Get(id)
	if !ok || rec.RelVideo == "" {
		return "", Recording{}, false
	}
	return filepath.Join(s.baseDir, rec.RelVideo), rec, true
}

func (s *Store) ThumbPath(id string) (string, bool) {
	rec, ok := s.Get(id)
	if !ok || !rec.HasThumb || rec.RelThumb == "" {
		return "", false
	}
	return filepath.Join(s.baseDir, rec.RelThumb), true
}

func (s *Store) List(f RecordingFilter) []Recording {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Recording, 0, min(len(s.items), 200))
	for _, r := range s.items {
		if f.CameraID != "" && r.CameraID != f.CameraID {
			continue
		}
		if f.Trigger != "" && r.Trigger != f.Trigger {
			continue
		}
		if f.Date != "" && r.StartTime.Local().Format("2006-01-02") != f.Date {
			continue
		}
		out = append(out, r)
		if f.Limit > 0 && len(out) >= f.Limit {
			break
		}
	}
	return out
}

func (s *Store) Dates(cameraID string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	seen := make(map[string]bool)
	var dates []string
	for _, r := range s.items {
		if cameraID != "" && r.CameraID != cameraID {
			continue
		}
		d := r.StartTime.Local().Format("2006-01-02")
		if !seen[d] {
			seen[d] = true
			dates = append(dates, d)
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(dates)))
	return dates
}

func (s *Store) Stats() StorageStats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var st StorageStats
	st.TotalRecordings = len(s.items)
	for _, r := range s.items {
		st.TotalBytes += r.SizeBytes
	}
	return st
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	idx, ok := s.byID[id]
	if !ok {
		s.mu.Unlock()
		return fmt.Errorf("recording %s not found", id)
	}
	rec := s.items[idx]
	baseDir := s.baseDir
	s.items = append(s.items[:idx], s.items[idx+1:]...)
	s.rebuildIndexLocked()
	s.mu.Unlock()

	if rec.RelVideo != "" {
		vp := filepath.Join(baseDir, rec.RelVideo)
		_ = os.Remove(vp)
		_ = os.Remove(filepath.Dir(vp)) // removes empty date dir if no clips remain
	}
	if rec.RelThumb != "" {
		_ = os.Remove(filepath.Join(baseDir, rec.RelThumb))
	}
	if rec.RelMeta != "" {
		_ = os.Remove(filepath.Join(baseDir, rec.RelMeta))
	}
	return nil
}

// EnforceRetention deletes oldest recordings exceeding retentionDays or maxStorageGB.
func (s *Store) EnforceRetention(retentionDays int, maxStorageGB float64) int {
	var toDelete []string

	s.mu.RLock()
	cutoff := time.Now().Add(-time.Duration(retentionDays) * 24 * time.Hour)
	var totalBytes int64
	for _, r := range s.items {
		totalBytes += r.SizeBytes
	}
	maxBytes := int64(maxStorageGB * 1024 * 1024 * 1024)

	// Items are sorted newest-first, so walk from the back (oldest).
	for i := len(s.items) - 1; i >= 0; i-- {
		r := s.items[i]
		expired := retentionDays > 0 && r.StartTime.Before(cutoff)
		overQuota := maxBytes > 0 && totalBytes > maxBytes
		if expired || overQuota {
			toDelete = append(toDelete, r.ID)
			totalBytes -= r.SizeBytes
		}
	}
	s.mu.RUnlock()

	deleted := 0
	for _, id := range toDelete {
		if err := s.Delete(id); err == nil {
			deleted++
		}
	}
	return deleted
}
