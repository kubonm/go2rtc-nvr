package nvr

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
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
	f, err := os.Open(dir)
	if err != nil {
		return false
	}
	defer f.Close()
	_, err = f.Readdirnames(1)
	return errors.Is(err, io.EOF)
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
	for id, seen := range s.seen {
		if rec := byID[id]; rec != nil {
			rec.Seen = seen
		}
	}
	s.foreign, s.foreignByID = items, byID
}

// everything yields the clips of this program and the foreign ones, newest first.
// Of a clip that was kept it yields only the copy.
func (s *Store) everything() iter.Seq[*Recording] {
	return func(yield func(*Recording) bool) {
		own, foreign := s.items, s.foreign
		for len(own) > 0 || len(foreign) > 0 {
			if len(foreign) > 0 && s.kept[foreign[0].ID] != "" {
				foreign = foreign[1:] // its copy is among the own ones
				continue
			}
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
		m.Publish(Event{Type: EventRecordingSaved})
		return
	}
	for _, rec := range added {
		m.Publish(RecordingEvent(EventRecordingSaved, rec))
	}
}

func (m *Manager) Folders() []FolderStatus { return m.tapo.statuses() }

func (m *Manager) folderLoop() {
	ticker := time.NewTicker(tapoInterval)
	defer ticker.Stop()
	for {
		m.ScanFolders()
		ctx, cancel := context.WithTimeout(m.ctx, tapoInterval) // new clips must not wait for the old ones
		lessons := m.Lessons()
		more := m.look.catchUp(ctx, func(rec Recording) {
			m.Publish(RecordingEvent(EventRecordingChanged, rec))
		})
		cancel()
		if m.Lessons() != lessons {
			m.Publish(Event{Type: EventRecordingSaved}) // older clips were corrected, too
		}
		if more && m.ctx.Err() == nil {
			continue
		}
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
	m.SyncCameras()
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
