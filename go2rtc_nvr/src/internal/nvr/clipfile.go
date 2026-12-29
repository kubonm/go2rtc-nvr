package nvr

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path"
	"strings"
	"time"

	"go2rtc-nvr/internal/fmp4"
)

const stampLayout = "20060102_150405"

// createTemp creates the unfinished file of a new clip, which ends with ext, and
// returns its stem.
func createTemp(base, cameraID, trigger string, start time.Time, ext string) (stem string, f *os.File, err error) {
	start = start.Local()
	dir := path.Join(cameraID, start.Format(dateLayout))
	if err := os.MkdirAll(stemPath(base, dir, ""), 0o755); err != nil {
		return "", nil, err
	}
	name := start.Format(stampLayout) + "_" + trigger
	for n := 0; n < 100; n++ {
		stem = path.Join(dir, name)
		if n > 0 {
			stem = fmt.Sprintf("%s_%d", stem, n)
		}
		if _, err := os.Stat(stemPath(base, stem, extVideo)); err == nil {
			continue
		}
		f, err := os.OpenFile(stemPath(base, stem, ext), os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o644)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		return stem, f, err
	}
	return "", nil, fmt.Errorf("too many clips named %s", name)
}

// commitClip adds the seek index, moves the file to its final name and writes
// thumbnail and metadata.
func commitClip(base string, f *os.File, index *fmp4.Index, rec *Recording, thumb []byte) error {
	size, err := index.Finalize(f)
	if err != nil {
		return err
	}
	rec.SizeBytes, rec.DurationSec, rec.NoAudio = size, index.VideoDuration(), !index.HasAudio()
	if err := f.Close(); err != nil {
		return err
	}
	return publishClip(base, f.Name(), rec, thumb)
}

func publishClip(base, name string, rec *Recording, thumb []byte) error {
	if final := stemPath(base, rec.Stem, extVideo); name != final {
		if err := os.Rename(name, final); err != nil {
			return err
		}
	}
	if len(thumb) > 0 {
		rec.HasThumb = os.WriteFile(stemPath(base, rec.Stem, extThumb), thumb, 0o644) == nil
	}
	return writeMeta(base, rec)
}

// RecoverInterrupted finishes clips that were cut off by a crash or power loss
// before the last start. Fragmented MP4 stays playable up to the last complete
// fragment, so only a torn tail and the metadata are missing.
func (s *Store) RecoverInterrupted() int {
	s.mu.Lock()
	base, stems := s.base, s.interrupted
	s.interrupted = nil
	s.mu.Unlock()

	n := 0
	for _, stem := range stems {
		rec, err := recoverClip(base, stem)
		if err != nil {
			log.Printf("[store] cannot recover %s: %v", stem, err)
			continue
		}
		s.addFrom(base, rec)
		n++
	}
	if n > 0 {
		log.Printf("[store] recovered %d interrupted recording(s)", n)
	}
	return n
}

func recoverClip(base, stem string) (Recording, error) {
	rec, err := recordingFromStem(stem)
	if err != nil {
		return Recording{}, err // not one of our files, leave it alone
	}
	name := stemPath(base, stem, extTemp)
	if _, err := os.Stat(name); err != nil {
		name = stemPath(base, stem, extVideo)
	}
	if _, err := os.Stat(stemPath(base, stem, extThumb)); err == nil {
		rec.HasThumb = true
	}
	f, err := os.OpenFile(name, os.O_RDWR, 0)
	if err != nil {
		return Recording{}, err
	}
	defer f.Close()

	if done, _ := fmp4.IsIndexed(f); done {
		// Only the metadata was lost.
		if rec.DurationSec, err = fmp4.IndexedDuration(f); err != nil {
			return Recording{}, err
		}
		info, err := f.Stat()
		if err != nil {
			return Recording{}, err
		}
		rec.SizeBytes = info.Size()
		rec.EndTime = rec.end()
		_ = f.Close()
		return rec, publishClip(base, name, &rec, nil)
	}

	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return Recording{}, err
	}
	index, err := fmp4.ReadIndex(f)
	if err != nil {
		if errors.Is(err, fmp4.ErrNoVideo) && strings.HasSuffix(name, extTemp) {
			_ = f.Close()
			_ = os.Remove(name)
		}
		return Recording{}, err
	}
	rec.DurationSec = index.VideoDuration()
	rec.EndTime = rec.end()
	err = commitClip(base, f, index, &rec, nil)
	return rec, err
}

// Seekable returns the video file of a clip and makes sure players can seek in
// it. Clips from versions before 1.6 have no index, so they get one when they
// are opened for the first time.
func (s *Store) Seekable(id string) (string, Recording, bool) {
	name, rec, ok := s.VideoPath(id)
	if !ok || rec.External || isIndexed(name) {
		return name, rec, ok
	}
	s.indexing.Lock()
	defer s.indexing.Unlock()
	if isIndexed(name) { // another request was faster
		return s.VideoPath(id)
	}
	size, err := addIndex(name)
	if err != nil {
		log.Printf("[store] %s stays without a seek index: %v", rec.Stem, err)
		return name, rec, true
	}
	rec.SizeBytes = size
	s.setSize(id, size)
	return name, rec, true
}

func isIndexed(name string) bool {
	f, err := os.Open(name)
	if err != nil {
		return false
	}
	defer f.Close()
	done, err := fmp4.IsIndexed(f)
	return done || err != nil // nothing to do for foreign formats
}

func addIndex(name string) (int64, error) {
	f, err := os.OpenFile(name, os.O_RDWR, 0)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	index, err := fmp4.ReadIndex(f)
	if err != nil {
		return 0, err
	}
	return index.Finalize(f)
}

// recordingFromStem rebuilds metadata from <camera>/<date>/<stamp>_<trigger>[_n].
func recordingFromStem(stem string) (Recording, error) {
	parts := strings.Split(stem, "/")
	bad := fmt.Errorf("unexpected file name")
	if len(parts) != 3 || len(parts[2]) <= len(stampLayout)+1 {
		return Recording{}, bad
	}
	name := parts[2]
	start, err := time.ParseInLocation(stampLayout, name[:len(stampLayout)], time.Local)
	trigger, _, _ := strings.Cut(name[len(stampLayout)+1:], "_")
	if err != nil || !validTrigger(trigger) {
		return Recording{}, bad
	}
	return Recording{
		ID:         encodeID(stem),
		CameraID:   parts[0],
		CameraName: parts[0],
		Trigger:    trigger,
		StartTime:  start,
		Stem:       stem,
	}, nil
}
