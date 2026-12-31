package nvr

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/motion"
	"go2rtc-nvr/internal/safefile"
	"go2rtc-nvr/internal/vision"
)

const (
	dateLayout = "2006-01-02"

	extVideo = ".mp4"
	extTemp  = ".mp4.tmp"
	extMeta  = ".json"
	extThumb = ".jpg"
)

// Recording is one finished clip. Its files share the stem
// <camera>/<date>/<time>_<trigger> below the recordings directory.
type Recording struct {
	ID          string    `json:"id"`
	CameraID    string    `json:"camera_id"`
	CameraName  string    `json:"camera_name"`
	Trigger     string    `json:"trigger"` // "motion", "manual", "continuous", "tapo"
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	DurationSec float64   `json:"duration_sec"`
	SizeBytes   int64     `json:"size_bytes"`
	MotionScore float64   `json:"motion_score"`
	HasThumb    bool      `json:"has_thumb"`
	NoAudio     bool      `json:"no_audio,omitempty"`    // unknown for clips before 2.1.2
	Locked      bool      `json:"locked,omitempty"`      // kept until it is unlocked
	FalseAlarm  bool      `json:"false_alarm,omitempty"` // marked by the user, see Tuning
	External    bool      `json:"external,omitempty"`    // from a Tapo folder, see tapo.go
	Source      string    `json:"source,omitempty"`      // the external clip this is a copy of, see Keep
	SectionOf   string    `json:"section_of,omitempty"`  // the clip this is a part of, see KeepSection
	DeletedAt   time.Time `json:"deleted_at,omitzero"`   // only in the bin

	// The strongest motion of the clip, as far as it was measured.
	MotionSize  float64    `json:"motion_size,omitempty"`  // largest moving thing in percent of the picture
	MotionRatio float64    `json:"motion_ratio,omitempty"` // bitrate compared to a quiet scene
	MotionMap   motion.Map `json:"motion_map,omitempty"`

	Seen // what the pictures show, see recognize.go

	Stem string `json:"-"` // slash separated, without extension

	folder string // of external recordings
}

func (r *Recording) end() time.Time {
	return r.StartTime.Add(time.Duration(r.DurationSec * float64(time.Second)))
}

type StorageStats struct {
	TotalRecordings int   `json:"total_recordings"`
	TotalBytes      int64 `json:"total_bytes"`
	LockedBytes     int64 `json:"locked_bytes"` // not limited by the quota
	BinBytes        int64 `json:"bin_bytes"`    // of deleted clips that can be restored
	BinClips        int   `json:"bin_clips"`
}

// RecordingFilter selects recordings; zero fields match everything.
type RecordingFilter struct {
	CameraIDs []string
	Date      string // YYYY-MM-DD in local time, by clip start
	From, To  time.Time
	Trigger   string // or a thing that was seen, also with its colour like "vehicle:red"; "motion" also finds the clips of Tapo cameras
	Locked    bool   // only locked clips
	False     bool   // only false alarms
	Limit     int
}

var (
	// ErrLocked is returned for clips that are protected from deleting.
	ErrLocked = errors.New("the recording is locked")
	// ErrDiskFull is returned instead of starting a clip that would fill the disk.
	ErrDiskFull = errors.New("the disk is full, recording is paused")
)

// Store indexes the recordings directory in memory.
type Store struct {
	mu    sync.RWMutex
	base  string       // <data_dir>/recordings
	items []*Recording // newest first
	byID  map[string]*Recording
	bytes int64

	bin   []*Recording // deleted ones, see bin.go
	binMu sync.Mutex   // one change of the bin at a time

	foreign     []*Recording // from Tapo folders, newest first; never changed or deleted
	foreignByID map[string]*Recording
	kept        map[string]string // foreign clips with a copy in items, and its ID
	keeping     sync.Mutex        // one copy at a time
	seen        map[string]Seen   // what foreign clips show, by ID; an empty one was looked at, too

	interrupted []string   // stems of clips cut off by a crash, found on start
	indexing    sync.Mutex // serializes adding seek indexes to old clips
	full        atomic.Bool
}

func NewStore(dataDir string) (*Store, error) {
	s := &Store{}
	interrupted, err := s.open(dataDir)
	if err != nil {
		return nil, err
	}
	s.interrupted = interrupted
	return s, nil
}

// SetDataDir switches to another directory. Clips still being written finish in
// the old one.
func (s *Store) SetDataDir(dataDir string) error {
	_, err := s.open(dataDir)
	return err
}

func (s *Store) open(dataDir string) (interrupted []string, err error) {
	base := filepath.Join(dataDir, "recordings")
	if err := os.MkdirAll(base, 0o755); err != nil {
		return nil, err
	}
	known := readCatalog(base)
	items, interrupted, now, read, err := scan(base, known)
	if err != nil {
		return nil, err
	}
	if read > 0 || len(now.Days) != len(known.Days) {
		now.save(base)
	}
	bin := openBin(base)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.base, s.items, s.bin = base, items, bin
	s.byID = make(map[string]*Recording, len(items))
	s.kept = make(map[string]string)
	s.bytes = 0
	for _, r := range items {
		s.byID[r.ID] = r
		s.bytes += r.SizeBytes
		if r.Source != "" {
			s.kept[r.Source] = r.ID
		}
	}
	return interrupted, nil
}

// scan reads the metadata of all clips, as far as they are not in a catalog, and
// returns a new catalog and how many had to be read. It relies on directory
// listings instead of one stat per file, which matters on network shares.
func scan(base string, old *catalog) (items []*Recording, interrupted []string, now *catalog, read int, err error) {
	now = newCatalog()
	var walk func(rel string) error
	walk = func(rel string) error {
		dir := filepath.Join(base, filepath.FromSlash(rel))
		var changed time.Time
		if info, err := os.Stat(dir); err == nil { // before the listing, so that a later change shows
			changed = info.ModTime()
		}
		known, clips := old.known(rel, changed), make(map[string]*Recording)
		entries, err := os.ReadDir(dir)
		if err != nil {
			if rel == "" {
				return err
			}
			log.Printf("[store] skipping %s: %v", rel, err)
			return nil
		}
		files := make(map[string]fs.DirEntry, len(entries))
		for _, e := range entries {
			if e.IsDir() {
				_ = walk(path.Join(rel, e.Name()))
			} else {
				files[e.Name()] = e
			}
		}
		for name, e := range files {
			if stem, ok := strings.CutSuffix(name, extTemp); ok {
				interrupted = append(interrupted, path.Join(rel, stem))
				continue
			}
			if removeLeftover(filepath.Join(base, filepath.FromSlash(rel), name)) {
				continue
			}
			stem, ok := strings.CutSuffix(name, extVideo)
			if !ok {
				continue
			}
			full := path.Join(rel, stem)
			if files[stem+extMeta] == nil {
				interrupted = append(interrupted, full)
				continue
			}
			if rec := known[stem]; rec != nil {
				rec.Stem, rec.ID, rec.HasThumb = full, encodeID(full), files[stem+extThumb] != nil
				clips[stem] = rec
				items = append(items, rec)
				continue
			}
			read++
			rec, err := readMeta(base, full)
			if errors.Is(err, errDamaged) { // cut off by older versions, so begin again from the video
				interrupted = append(interrupted, full)
				continue
			}
			if err != nil {
				log.Printf("[store] skipping %s: %v", full, err)
				continue
			}
			if info, err := e.Info(); err == nil {
				rec.SizeBytes = info.Size()
			}
			rec.HasThumb = files[stem+extThumb] != nil
			clips[stem] = rec
			items = append(items, rec)
		}
		now.add(rel, changed, clips)
		return nil
	}
	if err := walk(""); err != nil {
		return nil, nil, nil, 0, err
	}
	sort.Slice(items, func(i, j int) bool { return items[i].StartTime.After(items[j].StartTime) })
	return items, interrupted, now, read, nil
}

var errDamaged = errors.New("damaged metadata")

func readMeta(base, stem string) (*Recording, error) {
	raw, err := os.ReadFile(stemPath(base, stem, extMeta))
	if err != nil {
		return nil, err
	}
	rec := &Recording{}
	if err := json.Unmarshal(raw, rec); err != nil {
		return nil, fmt.Errorf("%w: %v", errDamaged, err)
	}
	rec.Stem, rec.ID = stem, encodeID(stem)
	return rec, nil
}

func writeMeta(base string, rec *Recording) error {
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	return safefile.Write(stemPath(base, rec.Stem, extMeta), raw, 0o644)
}

func stemPath(base, stem, ext string) string {
	return filepath.Join(base, filepath.FromSlash(stem)+ext)
}

func encodeID(stem string) string { return strings.ReplaceAll(stem, "/", "__") }

func (s *Store) BaseDir() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.base
}

// Add indexes a finished clip.
func (s *Store) Add(rec Recording) { s.addFrom(s.BaseDir(), rec) }

// addFrom ignores clips written to a directory that is no longer in use.
func (s *Store) addFrom(base string, rec Recording) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if base != s.base {
		return
	}
	if rec.ID == "" {
		rec.ID = encodeID(rec.Stem)
	}
	if old, ok := s.byID[rec.ID]; ok {
		s.bytes += rec.SizeBytes - old.SizeBytes
		*old = rec
		return
	}
	at := sort.Search(len(s.items), func(i int) bool { return !s.items[i].StartTime.After(rec.StartTime) })
	s.items = slices.Insert(s.items, at, &rec)
	s.byID[rec.ID] = &rec
	s.bytes += rec.SizeBytes
	if rec.Source != "" {
		s.kept[rec.Source] = rec.ID
	}
}

// Marks are what a user can note on a clip; nil leaves a mark as it is.
type Marks struct {
	Locked     *bool `json:"locked"` // protects the clip from being deleted
	FalseAlarm *bool `json:"false_alarm"`
}

// SetMarks changes and saves the marks of a clip.
func (s *Store) SetMarks(id string, m Marks) (Recording, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.byID[id]
	if s.foreignByID[id] != nil {
		return Recording{}, ErrReadOnly
	}
	if !ok {
		return Recording{}, fmt.Errorf("recording %q: %w", id, config.ErrNotFound)
	}
	changed := *rec
	if m.Locked != nil {
		changed.Locked = *m.Locked
	}
	if m.FalseAlarm != nil {
		changed.FalseAlarm = *m.FalseAlarm
	}
	if err := writeMeta(s.base, &changed); err != nil {
		return *rec, err
	}
	*rec = changed
	return changed, nil
}

func (s *Store) setSize(id string, size int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rec, ok := s.byID[id]; ok {
		s.bytes += size - rec.SizeBytes
		rec.SizeBytes = size
	}
}

// AttachThumb stores a thumbnail that arrived after the clip was finished.
func (s *Store) AttachThumb(id string, jpeg []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.byID[id]
	if !ok || rec.HasThumb {
		return
	}
	if err := os.WriteFile(stemPath(s.base, rec.Stem, extThumb), jpeg, 0o644); err != nil {
		return
	}
	rec.HasThumb = true
	_ = writeMeta(s.base, rec)
}

// VideoPath returns the file of a clip.
func (s *Store) VideoPath(id string) (string, Recording, bool) {
	return s.file(id, extVideo)
}

func (s *Store) ThumbPath(id string) (string, bool) {
	p, rec, ok := s.file(id, extThumb)
	if rec.Within {
		if within := s.withinPath(id); exists(within) {
			p = within
		}
	}
	return p, ok && rec.HasThumb
}

func (s *Store) file(id, ext string) (string, Recording, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if rec, ok := s.foreignByID[id]; ok {
		return rec.foreignPath(ext), *rec, true
	}
	rec, ok := s.byID[id]
	if !ok {
		return "", Recording{}, false
	}
	return stemPath(s.base, rec.Stem, ext), *rec, true
}

// List returns matching clips, newest first.
func (s *Store) List(f RecordingFilter) []Recording {
	if day, err := time.ParseInLocation(dateLayout, f.Date, time.Local); err == nil {
		next := day.AddDate(0, 0, 1)
		return s.list(f, func(r *Recording) bool { return !r.StartTime.Before(day) && r.StartTime.Before(next) })
	}
	return s.list(f, func(*Recording) bool { return true })
}

func (s *Store) list(f RecordingFilter, match func(*Recording) bool) []Recording {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []Recording{}
	for r := range s.everything() {
		if !match(r) ||
			(len(f.CameraIDs) > 0 && !slices.Contains(f.CameraIDs, r.CameraID)) ||
			(f.Trigger != "" && r.Trigger != f.Trigger && (f.Trigger != triggerMotion || r.Trigger != triggerTapo) && !slices.Contains(r.kinds(), f.Trigger)) ||
			(f.Locked && !r.Locked) ||
			(f.False && !r.FalseAlarm) ||
			(!f.To.IsZero() && !r.StartTime.Before(f.To)) ||
			(!f.From.IsZero() && !r.end().After(f.From)) {
			continue
		}
		rec := *r
		rec.Marks = nil // nobody who lists clips needs them
		out = append(out, rec)
		if f.Limit > 0 && len(out) >= f.Limit {
			break
		}
	}
	return out
}

// kinds returns what the clip shows, a vehicle with a colour also as "vehicle:red".
func (s *Seen) kinds() []string {
	out := slices.Clone(s.Things)
	if s.VehicleColor != "" {
		out = append(out, vision.Vehicle+":"+s.VehicleColor)
	}
	return out
}

// Dates lists local days that have clips, newest first.
func (s *Store) Dates(cameraIDs ...string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	dates := []string{}
	for r := range s.everything() {
		if len(cameraIDs) > 0 && !slices.Contains(cameraIDs, r.CameraID) {
			continue
		}
		// Items are sorted by time, so equal days are adjacent.
		if d := r.StartTime.Local().Format(dateLayout); len(dates) == 0 || dates[len(dates)-1] != d {
			dates = append(dates, d)
		}
	}
	return dates
}

// CameraRef describes a camera that has recordings, possibly a removed one.
type CameraRef struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Clips  int    `json:"clips"` // without locked ones
	Bytes  int64  `json:"bytes"` // of these clips
	Locked int    `json:"locked"`
	// Recordings from Tapo folders, which the numbers above leave out.
	External int `json:"external,omitempty"`
	// What the recordings were started by and what they show, sorted.
	Kinds []string `json:"kinds"`
}

func (s *Store) Cameras() []CameraRef {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []CameraRef{}
	index := make(map[string]int)
	for r := range s.everything() {
		i, seen := index[r.CameraID]
		if !seen {
			i = len(out)
			index[r.CameraID] = i
			out = append(out, CameraRef{ID: r.CameraID, Name: r.CameraName})
		}
		for _, kind := range append(r.kinds(), r.Trigger) {
			if at, known := slices.BinarySearch(out[i].Kinds, kind); !known {
				out[i].Kinds = slices.Insert(out[i].Kinds, at, kind)
			}
		}
		if r.External {
			out[i].External++
		} else if r.Locked {
			out[i].Locked++
		} else {
			out[i].Clips++
			out[i].Bytes += r.SizeBytes
		}
	}
	return out
}

func (s *Store) Stats() StorageStats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	st := StorageStats{TotalRecordings: len(s.items), TotalBytes: s.bytes}
	for _, r := range s.items {
		if r.Locked {
			st.LockedBytes += r.SizeBytes
		}
	}
	for _, r := range s.bin {
		st.BinBytes += r.SizeBytes
		st.BinClips++
	}
	return st
}

// Delete removes clips from disk and index and returns how many are gone. Locked
// clips are refused. A clip whose video cannot be removed stays listed, so it
// keeps counting to the quota.
func (s *Store) Delete(ids ...string) (int, error) { return s.take(ids, unlink) }

// take removes clips from the index once "remove" has taken their files away.
func (s *Store) take(ids []string, remove func(base string, rec Recording) error) (int, error) {
	s.binMu.Lock()
	defer s.binMu.Unlock()
	s.mu.RLock()
	base := s.base
	var victims []Recording
	var errs []error
	for _, id := range ids {
		if rec, ok := s.byID[id]; ok && rec.Locked {
			errs = append(errs, ErrLocked)
		} else if s.foreignByID[id] != nil {
			errs = append(errs, ErrReadOnly)
		} else if ok {
			victims = append(victims, *rec)
		}
	}
	s.mu.RUnlock()

	gone := make(map[string]bool, len(victims))
	for _, rec := range victims {
		if err := remove(base, rec); err != nil {
			errs = append(errs, err)
			continue
		}
		gone[rec.ID] = true
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.base == base && len(gone) > 0 {
		s.items = slices.DeleteFunc(s.items, func(r *Recording) bool {
			if !gone[r.ID] {
				return false
			}
			delete(s.byID, r.ID)
			delete(s.kept, r.Source)
			s.bytes -= r.SizeBytes
			return true
		})
	}
	if len(errs) > 0 {
		return len(gone), fmt.Errorf("%d recording(s) could not be deleted: %w", len(errs), errs[0])
	}
	return len(gone), nil
}

// Clear deletes all clips that are not locked, of one camera or of all of them
// for an empty cameraID. Clips being recorded go on.
func (s *Store) Clear(cameraID string) (int, error) {
	var ids []string
	s.mu.RLock()
	for _, r := range s.items {
		if !r.Locked && (cameraID == "" || r.CameraID == cameraID) {
			ids = append(ids, r.ID)
		}
	}
	s.mu.RUnlock()
	return s.Delete(ids...)
}

// Limits decide which clips are too old or too many. Zero fields do not limit.
type Limits struct {
	Days  int
	Bytes int64 // for all clips that are not locked
	Need  int64 // additional space to free because the disk is running full
}

// needKeeps protects the latest clips from Limits.Need. When something else
// fills the disk, deleting the whole archive would not help for long.
const needKeeps = 24 * time.Hour

// EnforceRetention deletes the oldest clips above the limits, but never locked
// ones. The bin goes first. Runs must not overlap.
func (s *Store) EnforceRetention(l Limits) int {
	l.Need = max(0, l.Need-s.trimBin(l))
	now := time.Now()
	cutoff := now.AddDate(0, 0, -l.Days)

	left := s.Stats()
	unlocked := left.TotalBytes - left.LockedBytes
	freed := int64(0)
	var ids []string
	s.mu.RLock()
	for _, r := range slices.Backward(s.items) {
		if r.Locked {
			continue
		}
		expired := l.Days > 0 && r.StartTime.Before(cutoff)
		overQuota := l.Bytes > 0 && unlocked-freed > l.Bytes
		diskFull := freed < l.Need && now.Sub(r.StartTime) > needKeeps
		if !expired && !overQuota && !diskFull {
			break // everything further is newer and within the limits
		}
		ids = append(ids, r.ID)
		freed += r.SizeBytes
	}
	s.mu.RUnlock()

	if len(ids) == 0 {
		return 0
	}
	n, err := s.Delete(ids...)
	if err != nil {
		log.Printf("[store] retention: %v", err)
	}
	return n
}

// spaceGuard decides how much space retention has to free on a full disk.
type spaceGuard struct{ pausedUntil time.Time }

// allow returns how much of the missing space may be freed now.
func (g *spaceGuard) allow(missing int64, now time.Time) int64 {
	if now.Before(g.pausedUntil) {
		return 0
	}
	return missing
}

// result checks whether deleting helped. A NAS with a recycle bin or snapshots
// does not release the space, so going on would only destroy the whole archive.
func (g *spaceGuard) result(deleted, missingBefore, missingAfter int64, now time.Time) (useless bool) {
	if deleted == 0 || missingAfter == 0 || missingBefore-missingAfter >= deleted/2 {
		return false
	}
	g.pausedUntil = now.Add(time.Hour)
	return true
}

// checkSpace returns how many bytes are missing to the reserve of the volume and
// remembers whether there is any room for new clips.
func (s *Store) checkSpace() (missing int64) {
	// Not DiskSpace: when a share is gone, its parent is a different volume.
	free, total, ok := volumeSpace(s.BaseDir())
	if !ok || total == 0 {
		return 0
	}
	reserve := Reserve(total)
	if full := free < reserve/2; s.full.Swap(full) != full {
		if full {
			log.Printf("[store] disk is full (%d MB free), recording is paused", free>>20)
		} else {
			log.Printf("[store] disk has room again, recording continues")
		}
	}
	return max(int64(reserve)-int64(free), 0)
}

// CheckWritable verifies that recordings can be stored under dataDir.
func CheckWritable(dataDir string) error {
	dir := filepath.Join(dataDir, "recordings")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".nvr_write_test")
	if err != nil {
		return err
	}
	_, err = f.WriteString("ok")
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	_ = os.Remove(f.Name())
	return err
}

func validTrigger(t string) bool {
	return t == triggerMotion || t == triggerManual || t == triggerTapo || t == config.ModeContinuous
}
