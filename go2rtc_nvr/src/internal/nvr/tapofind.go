package nvr

import (
	"cmp"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"go2rtc-nvr/internal/config"
)

const (
	tapoSearchers  = 8                // directories read at once, a NAS answers slowly
	tapoSearchTime = 60 * time.Second // then what was found has to do
	tapoMaxEntries = 2000             // more are not the folder of cameras but an archive
)

// Archives of other programs, sorted by days and hours, and folders of a NAS.
var tapoSkip = regexp.MustCompile(`^([.@#].*|\d{1,8}|\d{4}-\d{2}(-\d{2})?|lost\+found)$`)

// FoundFolder is a folder for Tapo recordings that is not used yet. It may
// still be empty.
type FoundFolder struct {
	Path   string    `json:"path"`
	Child  string    `json:"child,omitempty"`
	Clips  int       `json:"clips"`
	Newest time.Time `json:"newest,omitzero"`
}

// FindFolders searches the folders that Home Assistant shares with add-ons. It
// is not complete when that takes too long.
func (m *Manager) FindFolders(ctx context.Context) (found []FoundFolder, complete bool) {
	return m.findFolders(ctx, "/media", "/share")
}

// FoldersSearched counts the directories the last search has gone through.
func (m *Manager) FoldersSearched() int64 { return m.searched.Load() }

func (m *Manager) findFolders(ctx context.Context, roots ...string) ([]FoundFolder, bool) {
	ctx, cancel := context.WithTimeout(ctx, tapoSearchTime)
	defer cancel()
	m.searched.Store(0)
	used, own := m.cfg.Snapshot().Folders, m.store.BaseDir()

	var (
		mu    sync.Mutex
		wg    sync.WaitGroup
		found = []FoundFolder{}
		slots = make(chan struct{}, tapoSearchers)
	)
	var search func(dir string, depth int, named bool)
	search = func(dir string, depth int, named bool) {
		defer wg.Done()
		select {
		case slots <- struct{}{}:
		case <-ctx.Done():
			return
		}
		// Below a folder of this name nothing is skipped.
		named = named || strings.Contains(strings.ToLower(filepath.Base(dir)), "tapo")
		here, below := lookForTapo(dir, named, used)
		<-slots
		m.searched.Add(1)
		mu.Lock()
		found = append(found, here...)
		mu.Unlock()
		if depth == 0 {
			return
		}
		for _, sub := range below {
			if sub != own {
				wg.Add(1)
				go search(sub, depth-1, named)
			}
		}
	}
	for _, root := range roots {
		wg.Add(1)
		go search(root, tapoDepth, false)
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-ctx.Done(): // a drive that does not answer cannot be interrupted
	}
	mu.Lock()
	defer mu.Unlock()
	out := slices.Clone(found)
	slices.SortFunc(out, func(a, b FoundFolder) int {
		return cmp.Or(strings.Compare(a.Path, b.Path), strings.Compare(a.Child, b.Child))
	})
	return out, ctx.Err() == nil
}

// lookForTapo reads one directory: what it holds itself, and where to go on.
func lookForTapo(dir string, named bool, used []config.Folder) (found []FoundFolder, below []string) {
	f, err := os.Open(dir)
	if err != nil {
		return nil, nil
	}
	entries, err := f.ReadDir(tapoMaxEntries)
	f.Close()
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, nil
	}
	if len(entries) == 0 && named {
		return tapoIn(dir, nil, used), nil
	}
	for _, e := range entries {
		name := e.Name()
		switch {
		case !e.IsDir() || name == tapoThumbs || (!named && tapoSkip.MatchString(name)):
		case name == tapoVideos:
			if clips, err := os.ReadDir(filepath.Join(dir, name)); err == nil {
				found = append(found, tapoIn(dir, clips, used)...)
			}
		default:
			below = append(below, filepath.Join(dir, name))
		}
	}
	return found, below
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
