package nvr

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"iter"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go2rtc-nvr/internal/config"
)

// The integration "Tapo: Cameras Control" copies recordings from the SD cards
// of the cameras to <folder>/videos/[<device>-]<start>-<end>.mp4, with times in
// Unix seconds, and pictures to <folder>/thumbs. This program only reads them:
// the integration downloads and deletes them on its own.

const (
	triggerTapo  = "tapo"
	tapoVideos   = "videos"
	tapoThumbs   = "thumbs"
	tapoInterval = time.Minute
	tapoDepth    = 3 // below the media folders, when searching
	// More new files at once are not announced one by one.
	tapoAnnounce = 20
)

// ErrReadOnly is returned for changes of recordings that belong to somebody else.
var ErrReadOnly = errors.New("recordings of Tapo cameras are managed by their integration")

var tapoName = regexp.MustCompile(`^(?:([A-Za-z0-9_-]+)-)?([0-9]{9,11})-([0-9]{9,11})\.mp4$`)

type tapoFile struct {
	stem, child string
	start, end  time.Time
	entry       fs.DirEntry
}

func parseTapo(e fs.DirEntry) (tapoFile, bool) {
	m := tapoName.FindStringSubmatch(e.Name())
	if m == nil || e.IsDir() {
		return tapoFile{}, false
	}
	start, _ := strconv.ParseInt(m[2], 10, 64)
	end, _ := strconv.ParseInt(m[3], 10, 64)
	if end <= start || end-start > 24*3600 {
		return tapoFile{}, false
	}
	return tapoFile{stem: strings.TrimSuffix(e.Name(), extVideo), child: m[1], start: time.Unix(start, 0), end: time.Unix(end, 0), entry: e}, true
}

// FolderStatus describes a configured folder.
type FolderStatus struct {
	config.Folder
	Clips  int       `json:"clips"`
	Bytes  int64     `json:"bytes"`
	Oldest time.Time `json:"oldest,omitzero"`
	Newest time.Time `json:"newest,omitzero"`
	Error  string    `json:"error,omitempty"`
}

// tapoArchive keeps the index of all configured folders up to date.
type tapoArchive struct {
	store *Store

	mu     sync.Mutex
	known  map[string]map[string]*Recording // by folder and file, never changed once shared
	status []FolderStatus
}

// scan lists the folders and returns the clips that were not there before. A
// folder that cannot be read, such as on a NAS that restarts, keeps its clips.
func (a *tapoArchive) scan(snap config.Data) (added []Recording) {
	a.mu.Lock()
	defer a.mu.Unlock()
	known := make(map[string]map[string]*Recording, len(snap.Folders))
	status := make([]FolderStatus, 0, len(snap.Folders))
	all := []*Recording{}
	for _, f := range snap.Folders {
		if i := slices.IndexFunc(snap.Cameras, func(c config.Camera) bool { return c.ID == f.ID }); i >= 0 {
			f.Name = snap.Cameras[i].Name
		}
		key := strings.Join([]string{f.ID, f.Name, f.Path, f.Child}, "\x00")
		st := FolderStatus{Folder: f}
		clips, fresh, err := readFolder(f, a.known[key])
		if err != nil {
			st.Error = err.Error()
			clips = a.known[key]
		}
		for _, r := range clips {
			st.Clips++
			st.Bytes += r.SizeBytes
			if st.Oldest.IsZero() || r.StartTime.Before(st.Oldest) {
				st.Oldest = r.StartTime
			}
			if r.EndTime.After(st.Newest) {
				st.Newest = r.EndTime
			}
			all = append(all, r)
		}
		added = append(added, fresh...)
		known[key] = clips
		status = append(status, st)
	}
	a.known, a.status = known, status
	a.store.setForeign(all)
	return added
}

func readFolder(f config.Folder, known map[string]*Recording) (clips map[string]*Recording, added []Recording, err error) {
	entries, err := os.ReadDir(filepath.Join(f.Path, tapoVideos))
	if err != nil && (len(known) > 0 || !isEmptyDir(f.Path)) {
		return nil, nil, err
	}
	thumbs := make(map[string]bool)
	if files, err := os.ReadDir(filepath.Join(f.Path, tapoThumbs)); err == nil {
		for _, e := range files {
			thumbs[strings.TrimSuffix(e.Name(), extThumb)] = true
		}
	}
	clips = make(map[string]*Recording, len(entries))
	for _, e := range entries {
		file, ok := parseTapo(e)
		if !ok || file.child != f.Child {
			continue
		}
		if old := known[file.stem]; old != nil && old.HasThumb == thumbs[file.stem] {
			clips[file.stem] = old // finished files never change
			continue
		}
		info, err := e.Info()
		if err != nil || info.Size() == 0 {
			continue
		}
		rec := &Recording{
			ID:         "tapo__" + f.ID + "__" + file.stem,
			CameraID:   f.ID,
			CameraName: f.Name,
			Trigger:    triggerTapo,
			External:   true,
			StartTime:  file.start, EndTime: file.end, DurationSec: file.end.Sub(file.start).Seconds(),
			SizeBytes: info.Size(),
			HasThumb:  thumbs[file.stem],
			Stem:      file.stem,
			folder:    f.Path,
		}
		clips[file.stem] = rec
		if known[file.stem] == nil {
			added = append(added, *rec)
		}
	}
	return clips, added, nil
}

// isEmptyDir reports a folder that waits for the first recordings. With clips
// known before it is rather a drive that is not mounted.
func isEmptyDir(dir string) bool {
	entries, err := os.ReadDir(dir)
	return err == nil && len(entries) == 0
}

func (a *tapoArchive) statuses() []FolderStatus {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.status)
}

// foreignPath returns a file of a recording from a Tapo folder.
func (r *Recording) foreignPath(ext string) string {
	dir := tapoVideos
	if ext == extThumb {
		dir = tapoThumbs
	}
	return filepath.Join(r.folder, dir, r.Stem+ext)
}

func (s *Store) setForeign(items []*Recording) {
	slices.SortFunc(items, func(a, b *Recording) int {
		return cmp.Or(b.StartTime.Compare(a.StartTime), strings.Compare(a.ID, b.ID))
	})
	byID := make(map[string]*Recording, len(items))
	for _, r := range items {
		byID[r.ID] = r
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.foreign, s.foreignByID = items, byID
}

// everything yields the clips of this program and the foreign ones, newest first.
func (s *Store) everything() iter.Seq[*Recording] {
	return func(yield func(*Recording) bool) {
		own, foreign := s.items, s.foreign
		for len(own) > 0 || len(foreign) > 0 {
			from := &own
			if len(own) == 0 || (len(foreign) > 0 && foreign[0].StartTime.After(own[0].StartTime)) {
				from = &foreign
			}
			if !yield((*from)[0]) {
				return
			}
			*from = (*from)[1:]
		}
	}
}

// --- Manager ---

// ScanFolders reads the Tapo folders again and announces new recordings.
func (m *Manager) ScanFolders() {
	added := m.tapo.scan(m.cfg.Snapshot())
	if len(added) > tapoAnnounce {
		m.events.publish(Event{Type: EventRecordingSaved})
		return
	}
	for _, rec := range added {
		m.events.publish(Event{Type: EventRecordingSaved, CameraID: rec.CameraID, Recording: &rec})
	}
}

func (m *Manager) Folders() []FolderStatus { return m.tapo.statuses() }

func (m *Manager) folderLoop() {
	ticker := time.NewTicker(tapoInterval)
	defer ticker.Stop()
	for {
		m.ScanFolders()
		select {
		case <-m.ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// SetFolder adds or changes a Tapo folder, see config.Data.SetFolder.
func (m *Manager) SetFolder(oldID string, f config.Folder) (config.Folder, error) {
	err := m.cfg.Update(func(d *config.Data) (err error) {
		if f, err = d.SetFolder(oldID, f); err != nil {
			return err
		}
		// What lies among the clips of this program would be taken for its own.
		if rel, err := filepath.Rel(m.store.BaseDir(), f.Path); err == nil && filepath.IsLocal(rel) {
			return fmt.Errorf("%s belongs to this NVR: %w", f.Path, config.ErrInvalid)
		}
		if _, err := os.ReadDir(filepath.Join(f.Path, tapoVideos)); err != nil && !isEmptyDir(f.Path) {
			return fmt.Errorf("%s has no readable folder %q: %w", f.Path, tapoVideos, config.ErrInvalid)
		}
		return nil
	})
	if err != nil {
		return f, err
	}
	m.SyncCameras()
	m.ScanFolders()
	return f, nil
}

func (m *Manager) RemoveFolder(id string) error {
	if err := m.cfg.Update(func(d *config.Data) error { return d.RemoveFolder(id) }); err != nil {
		return err
	}
	m.ScanFolders()
	return nil
}

// MakeFolder creates an empty folder for the recordings of one camera. The
// integration accepts only a storage path that exists.
func (m *Manager) MakeFolder(name string) (string, error) { return makeFolder("/media", name) }

func makeFolder(root, name string) (string, error) {
	if strings.TrimSpace(name) == "" {
		return "", fmt.Errorf("folder name is empty: %w", config.ErrInvalid)
	}
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		return "", fmt.Errorf("there is no folder %s: %w", root, config.ErrInvalid)
	}
	dir := filepath.Join(root, "tapo_control", config.SanitizeID(name))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// FoundFolder is a folder for Tapo recordings that is not used yet. It may
// still be empty.
type FoundFolder struct {
	Path   string    `json:"path"`
	Child  string    `json:"child,omitempty"`
	Clips  int       `json:"clips"`
	Newest time.Time `json:"newest,omitzero"`
}

// NewCameras lists cameras that go2rtc offers and the NVR does not have, ready to
// be added. Servers that do not answer are left out.
func (m *Manager) NewCameras(ctx context.Context) []config.Camera {
	snap := m.cfg.Snapshot() // a copy, nothing is saved
	known := len(snap.Cameras)
	for _, srv := range snap.Servers {
		if streams, err := m.client.Streams(ctx, srv); err == nil {
			snap.MergeStreams(srv.ID, streams, false)
		}
	}
	return append([]config.Camera{}, snap.Cameras[known:]...)
}

// FindFolders searches the folders that Home Assistant shares with add-ons.
func (m *Manager) FindFolders() []FoundFolder { return m.findFolders("/media", "/share") }

func (m *Manager) findFolders(roots ...string) []FoundFolder {
	used := m.cfg.Snapshot().Folders
	own := m.store.BaseDir()
	found := []FoundFolder{}
	var search func(dir string, depth int)
	search = func(dir string, depth int) {
		if dir == own {
			return
		}
		if entries, err := os.ReadDir(filepath.Join(dir, tapoVideos)); err == nil {
			found = append(found, tapoIn(dir, entries, used)...)
		}
		entries, _ := os.ReadDir(dir)
		waiting := len(entries) == 0 && strings.Contains(strings.ToLower(dir), "tapo")
		if waiting && !slices.ContainsFunc(used, func(f config.Folder) bool { return f.Path == dir }) {
			found = append(found, FoundFolder{Path: dir})
		}
		if depth == 0 {
			return
		}
		for _, e := range entries {
			if e.IsDir() && e.Name() != tapoVideos && e.Name() != tapoThumbs {
				search(filepath.Join(dir, e.Name()), depth-1)
			}
		}
	}
	for _, root := range roots {
		search(root, tapoDepth)
	}
	return found
}

func tapoIn(dir string, entries []fs.DirEntry, used []config.Folder) (found []FoundFolder) {
	if len(entries) == 0 && !slices.ContainsFunc(used, func(f config.Folder) bool { return f.Path == dir }) {
		return []FoundFolder{{Path: dir}}
	}
	index := make(map[string]int)
	for _, e := range entries {
		file, ok := parseTapo(e)
		if !ok || slices.ContainsFunc(used, func(f config.Folder) bool { return f.Path == dir && f.Child == file.child }) {
			continue
		}
		i, seen := index[file.child]
		if !seen {
			i = len(found)
			index[file.child] = i
			found = append(found, FoundFolder{Path: dir, Child: file.child})
		}
		found[i].Clips++
		if file.end.After(found[i].Newest) {
			found[i].Newest = file.end
		}
	}
	return found
}
