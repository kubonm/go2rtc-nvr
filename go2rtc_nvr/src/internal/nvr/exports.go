package nvr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/render"
	"go2rtc-nvr/internal/safefile"
)

// Exports are videos and GIFs made of the recordings, by the NVR or by a browser, and
// copies of sections of the recordings. They lie in a folder of their own and stay until somebody deletes them.
type Exports struct {
	dir  func() string
	full func() bool // no room on the disk

	mu      sync.Mutex
	uploads map[string]*upload
	jobs    []*exportJob // that the NVR makes itself, in their order
	busy    bool
}

// ExportJob is a file that the NVR is making.
type ExportJob struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Cameras []string `json:"cameras"`
	Owner   string   `json:"-"`
	State   string   `json:"state"` // waits, runs or failed
	Part    float64  `json:"part"`  // from 0 to 1
	Error   string   `json:"error,omitempty"`
}

// ExportWork writes the file to out. progress gets the finished part, from 0 to 1.
type ExportWork func(ctx context.Context, out string, progress func(part float64)) error

type exportJob struct {
	ExportJob
	info   ExportFile
	work   ExportWork
	cancel context.CancelFunc
	failed time.Time
}

const (
	jobWaits  = "waits"
	jobRuns   = "runs"
	jobFailed = "failed"
	maxJobs   = 10
	keepError = time.Hour
)

// ExportFile describes a file of the folder. Its ID is its name.
type ExportFile struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Cameras   []string  `json:"cameras"` // whose picture is in it
	Owner     string    `json:"owner,omitempty"`
	SizeBytes int64     `json:"size_bytes"`
	Created   time.Time `json:"created"`
	Renamed   bool      `json:"renamed,omitempty"` // the title is from a user, so it is also the name for a download
}

type upload struct {
	info   ExportFile
	got    int64
	active time.Time
}

const (
	maxExportFile = 1 << 30 // one file
	MaxExports    = 5 << 30 // all of them, as nothing deletes them by itself
	maxUploads    = 8
	maxTitle      = 200              // bytes, of one from a user
	uploadExpire  = 10 * time.Minute // without another part
	extPart       = ".part"
	extInfo       = ".json"
)

// ErrExportsFull means that somebody has to delete old exports first.
var ErrExportsFull = errors.New("the folder with exports is full, delete some of them")

var exportTypes = []string{".gif", ".mp4", ".webm"}

// NewExports keeps the files next to the recordings of the store.
func NewExports(s *Store) *Exports {
	return &Exports{
		dir:     func() string { return filepath.Join(filepath.Dir(s.BaseDir()), "exports") },
		full:    s.full.Load,
		uploads: make(map[string]*upload),
	}
}

// exportName makes a safe name of a file out of a wish, or "".
func exportName(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	if !slices.Contains(exportTypes, ext) || len(name) > 120 {
		return ""
	}
	stem := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' {
			return r
		}
		return '_'
	}, name[:len(name)-len(ext)])
	if strings.Trim(stem, "_-") == "" {
		return ""
	}
	return stem + ext
}

// Begin prepares the folder for a file that comes in parts. The ID may differ
// from the wanted name when there is such a file already.
func (e *Exports) Begin(name string, info ExportFile) (ExportFile, error) {
	name = exportName(name)
	if name == "" || info.SizeBytes <= 0 || info.SizeBytes > maxExportFile {
		return info, fmt.Errorf("name or size of the export: %w", config.ErrInvalid)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.uploads) >= maxUploads {
		e.expire()
		if len(e.uploads) >= maxUploads {
			return info, errTooMany
		}
	}
	info, err := e.reserve(name, info)
	if err != nil {
		return info, err
	}
	f, err := os.Create(filepath.Join(e.dir(), info.ID+extPart))
	if err != nil {
		return info, err
	}
	e.uploads[info.ID] = &upload{info: info, active: time.Now()}
	return info, f.Close()
}

var errTooMany = fmt.Errorf("too many exports at once: %w", config.ErrConflict)

// reserve looks for room in the folder and for a name that nobody has.
func (e *Exports) reserve(name string, info ExportFile) (ExportFile, error) {
	if e.full() {
		return info, ErrDiskFull
	}
	e.expire()
	total := info.SizeBytes
	for _, file := range e.list() {
		total += file.SizeBytes
	}
	for _, up := range e.uploads {
		total += up.info.SizeBytes
	}
	for _, job := range e.jobs {
		total += job.info.SizeBytes
	}
	if total > MaxExports {
		return info, ErrExportsFull
	}
	dir := e.dir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return info, err
	}
	ext := filepath.Ext(name)
	info.ID = name
	for n := 2; e.taken(info.ID); n++ {
		info.ID = fmt.Sprintf("%s-%d%s", strings.TrimSuffix(name, ext), n, ext)
	}
	info.Created = time.Now()
	return info, nil
}

// Make lets the NVR make the file itself. They are made one after another.
func (e *Exports) Make(name string, info ExportFile, work ExportWork) (ExportFile, error) {
	name = exportName(name)
	if name == "" {
		return info, fmt.Errorf("name of the export: %w", config.ErrInvalid)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.jobs) >= maxJobs {
		return info, errTooMany
	}
	info, err := e.reserve(name, info)
	if err != nil {
		return info, err
	}
	e.jobs = append(e.jobs, &exportJob{
		ExportJob: ExportJob{ID: info.ID, Title: info.Title, Cameras: info.Cameras, Owner: info.Owner, State: jobWaits},
		info:      info, work: work, cancel: func() {},
	})
	if !e.busy {
		e.busy = true
		go e.work()
	}
	return info, nil
}

func (e *Exports) work() {
	for {
		e.mu.Lock()
		i := slices.IndexFunc(e.jobs, func(j *exportJob) bool { return j.State == jobWaits })
		if i < 0 {
			e.busy = false
			e.mu.Unlock()
			return
		}
		job := e.jobs[i]
		ctx, cancel := context.WithCancel(context.Background())
		job.State, job.cancel = jobRuns, cancel
		path := filepath.Join(e.dir(), job.ID)
		e.mu.Unlock()

		begun := time.Now()
		err := job.work(ctx, path+extPart, func(part float64) {
			e.mu.Lock()
			job.Part = part
			e.mu.Unlock()
		})
		cancelled := ctx.Err() != nil
		cancel()

		e.mu.Lock()
		if err == nil {
			err = finish(path, job.info)
		}
		if err != nil {
			_ = os.Remove(path + extPart)
		}
		if err == nil || cancelled {
			e.jobs = slices.DeleteFunc(e.jobs, func(j *exportJob) bool { return j == job })
		} else {
			job.State, job.Error, job.failed = jobFailed, err.Error(), time.Now()
		}
		e.mu.Unlock()
		if err != nil && !cancelled {
			log.Printf("[export] %s: %v", job.ID, err)
		} else if err == nil {
			log.Printf("[export] %s made in %s", job.ID, time.Since(begun).Round(time.Second))
		}
	}
}

// Jobs returns the files that are not finished yet.
func (e *Exports) Jobs() []ExportJob {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.jobs = slices.DeleteFunc(e.jobs, func(j *exportJob) bool { return j.State == jobFailed && time.Since(j.failed) > keepError })
	out := make([]ExportJob, 0, len(e.jobs))
	for _, job := range e.jobs {
		out = append(out, job.ExportJob)
	}
	return out
}

// Cancel stops a job, or forgets one that has failed.
func (e *Exports) Cancel(id string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for i, job := range e.jobs {
		if job.ID == id {
			job.cancel()
			if job.State != jobRuns { // that one ends by itself
				e.jobs = slices.Delete(e.jobs, i, i+1)
			}
			return
		}
	}
}

// Copy is the work of putting an original section of the recordings in the folder.
func (e *Exports) Copy(file *Export) ExportWork {
	return func(ctx context.Context, out string, progress func(float64)) error {
		f, err := os.Create(out)
		if err != nil {
			return err
		}
		_, err = file.WriteTo(&copying{Writer: f, check: func(written int64) error {
			progress(float64(written) / float64(max(1, file.SizeBytes)))
			if e.full() {
				return ErrDiskFull
			}
			return ctx.Err()
		}})
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		return err
	}
}

// copying asks before every part whether to go on.
type copying struct {
	io.Writer
	written int64
	check   func(written int64) error
}

func (c *copying) Write(b []byte) (int, error) {
	if err := c.check(c.written); err != nil {
		return 0, err
	}
	n, err := c.Writer.Write(b)
	c.written += int64(n)
	return n, err
}

// ExportClips are the recordings of a camera for a video that the NVR makes.
func (s *Store) ExportClips(cameraID string, from, to time.Time) []render.Clip {
	var out []render.Clip
	for _, rec := range slices.Backward(s.List(RecordingFilter{CameraIDs: []string{cameraID}, From: from, To: to})) {
		if path, _, ok := s.VideoPath(rec.ID); ok {
			out = append(out, render.Clip{Path: path, Start: rec.StartTime.UnixMilli(), End: rec.end().UnixMilli()})
		}
	}
	return out
}

func (e *Exports) taken(id string) bool {
	_, err := os.Lstat(filepath.Join(e.dir(), id))
	return err == nil || e.uploads[id] != nil || slices.ContainsFunc(e.jobs, func(j *exportJob) bool { return j.ID == id })
}

// Append adds the part that begins at offset. Only the one who has begun may do so.
// The file is in the folder once it is as large as it was announced.
func (e *Exports) Append(id, owner string, offset int64, part io.Reader) (done bool, err error) {
	// Reading first keeps a part whole when the connection breaks, and lets others work.
	data, err := io.ReadAll(part)
	if err != nil {
		return false, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	up := e.uploads[id]
	if up == nil || up.info.Owner != owner {
		return false, config.ErrNotFound
	}
	if offset != up.got {
		return false, fmt.Errorf("the export continues at %d: %w", up.got, config.ErrConflict)
	}
	path := filepath.Join(e.dir(), id)
	if len(data) == 0 || up.got+int64(len(data)) > up.info.SizeBytes {
		return false, fmt.Errorf("size of the export: %w", config.ErrInvalid)
	}
	f, err := os.OpenFile(path+extPart, os.O_WRONLY, 0o644)
	if err != nil {
		return false, err
	}
	_, err = f.WriteAt(data, offset)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return false, err
	}
	up.got += int64(len(data))
	up.active = time.Now()
	if up.got < up.info.SizeBytes {
		return false, nil
	}
	delete(e.uploads, id)
	return true, finish(path, up.info)
}

// finish gives a file its final name, and a description that says who may see it.
func finish(path string, file ExportFile) error {
	info, err := json.Marshal(file)
	if err == nil {
		err = safefile.Write(path+extInfo, info, 0o644)
	}
	if err == nil {
		err = os.Rename(path+extPart, path)
	}
	if err != nil {
		_ = os.Remove(path + extPart)
		_ = os.Remove(path + extInfo)
	}
	return err
}

// expire removes what was never finished, also before the last start of the NVR.
func (e *Exports) expire() {
	for id, up := range e.uploads {
		if time.Since(up.active) > uploadExpire {
			delete(e.uploads, id)
		}
	}
	parts, _ := filepath.Glob(filepath.Join(e.dir(), "*"+extPart+"*"))
	for _, part := range parts {
		id, _, _ := strings.Cut(filepath.Base(part), extPart)
		making := slices.ContainsFunc(e.jobs, func(j *exportJob) bool { return j.ID == id && j.State == jobRuns })
		if e.uploads[id] == nil && !making {
			_ = os.Remove(part)
		}
	}
}

// List returns all finished files, the latest first.
func (e *Exports) List() []ExportFile {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.list()
}

func (e *Exports) list() []ExportFile {
	entries, _ := os.ReadDir(e.dir())
	out := []ExportFile{}
	for _, entry := range entries {
		if info, ok := e.read(entry.Name()); ok {
			out = append(out, info)
		}
	}
	slices.SortFunc(out, func(a, b ExportFile) int { return b.Created.Compare(a.Created) })
	return out
}

// read returns what is known about a finished file. One without a description
// is not of the NVR, and nobody knows who may see it.
func (e *Exports) read(id string) (ExportFile, bool) {
	var info ExportFile
	if id == "" || exportName(id) != id {
		return info, false
	}
	path := filepath.Join(e.dir(), id)
	stat, err := os.Lstat(path)
	if err != nil || !stat.Mode().IsRegular() {
		return info, false
	}
	data, err := os.ReadFile(path + extInfo)
	if err != nil || json.Unmarshal(data, &info) != nil || len(info.Cameras) == 0 {
		return info, false
	}
	info.ID, info.SizeBytes = id, stat.Size()
	return info, true
}

// Find returns a finished file and its path.
func (e *Exports) Find(id string) (path string, info ExportFile, found bool) {
	info, found = e.read(id)
	return filepath.Join(e.dir(), id), info, found
}

// Rename gives a finished file another title.
func (e *Exports) Rename(id, title string) error {
	title = strings.TrimSpace(title)
	if title == "" || len(title) > maxTitle {
		return fmt.Errorf("title of the export: %w", config.ErrInvalid)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	path, file, found := e.Find(id)
	if !found {
		return config.ErrNotFound
	}
	file.Title, file.Renamed = title, true
	info, err := json.Marshal(file)
	if err != nil {
		return err
	}
	return safefile.Write(path+extInfo, info, 0o644)
}

// Delete removes a finished file for good.
func (e *Exports) Delete(id string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	path, _, found := e.Find(id)
	if !found {
		return config.ErrNotFound
	}
	if err := os.Remove(path); err != nil {
		return err
	}
	return os.Remove(path + extInfo)
}
