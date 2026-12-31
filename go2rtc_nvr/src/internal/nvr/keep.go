package nvr

import (
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/fmp4"
	"go2rtc-nvr/internal/safefile"
)

// extCopy marks a copy that is not finished. One left by a crash is worthless,
// because the original is still in its folder.
const extCopy = ".copy"

// Keep copies a recording from a Tapo folder into the archive and locks it, since
// the integration deletes the original after some days. While the copy exists it
// is shown in place of the original.
func (s *Store) Keep(id string) (Recording, error) {
	s.keeping.Lock()
	defer s.keeping.Unlock()

	s.mu.RLock()
	base := s.base
	src, found := s.foreignByID[id]
	if copyID, ok := s.kept[id]; ok { // by another user meanwhile
		rec := *s.byID[copyID]
		s.mu.RUnlock()
		return rec, nil
	}
	s.mu.RUnlock()
	if !found {
		return Recording{}, fmt.Errorf("recording %q: %w", id, config.ErrNotFound)
	}
	if !roomFor(base, src.SizeBytes) {
		return Recording{}, ErrDiskFull
	}

	rec := *src
	rec.ID, rec.folder, rec.External, rec.Within = "", "", false, false
	rec.Locked, rec.Source = true, id
	rec.Stem = path.Join(config.SanitizeID(rec.CameraID), rec.StartTime.Local().Format(dateLayout),
		rec.StartTime.Local().Format("15-04-05")+"_"+triggerTapo)
	for n, stem := 2, rec.Stem; exists(stemPath(base, rec.Stem, extVideo)); n++ {
		rec.Stem = fmt.Sprintf("%s_%d", stem, n)
	}
	video := stemPath(base, rec.Stem, extVideo)
	if err := os.MkdirAll(filepath.Dir(video), 0o755); err != nil {
		return Recording{}, err
	}
	size, err := copyFile(src.foreignPath(extVideo), video+extCopy)
	if err != nil {
		return Recording{}, fmt.Errorf("copy the recording: %w", err)
	}
	rec.SizeBytes = size
	if rec.HasThumb {
		thumb, _ := s.ThumbPath(id)
		_, err := copyFile(thumb, stemPath(base, rec.Stem, extThumb))
		rec.HasThumb = err == nil
	}
	// The video comes last: without it the other files mean nothing.
	if err = writeMeta(base, &rec); err == nil {
		err = os.Rename(video+extCopy, video)
	}
	if err != nil {
		for _, name := range []string{video + extCopy, stemPath(base, rec.Stem, extThumb), stemPath(base, rec.Stem, extMeta)} {
			_ = os.Remove(name)
		}
		return Recording{}, err
	}
	rec.ID = encodeID(rec.Stem)
	s.addFrom(base, rec)
	return rec, nil
}

// KeepSection copies the part of a clip between two times into a locked clip of
// its own. It begins at the keyframe before from, so nothing has to be encoded.
// The clip itself stays as it is.
func (s *Store) KeepSection(id string, from, to time.Time) (Recording, error) {
	s.keeping.Lock()
	defer s.keeping.Unlock()

	name, src, found := s.Seekable(id)
	if !found {
		return Recording{}, fmt.Errorf("recording %q: %w", id, config.ErrNotFound)
	}
	index, err := readClip(name)
	if err != nil {
		return Recording{}, err
	}
	var cut fmp4.Cut
	added, err := cut.Add(index, from.Sub(src.StartTime).Seconds(), to.Sub(src.StartTime).Seconds())
	if err != nil {
		return Recording{}, err
	}
	if !added {
		return Recording{}, fmt.Errorf("the clip has nothing between these times: %w", config.ErrInvalid)
	}
	begin := cut.ShowAll()

	rec := src
	rec.ID, rec.folder, rec.External, rec.Source, rec.FalseAlarm = "", "", false, "", false
	rec.Locked, rec.SectionOf = true, id
	rec.StartTime = src.StartTime.Add(time.Duration(begin * float64(time.Second)))
	rec.DurationSec, rec.SizeBytes = cut.Seconds(), cut.Size()
	rec.EndTime = rec.end()
	for _, old := range s.List(RecordingFilter{CameraIDs: []string{rec.CameraID}, Locked: true, From: rec.StartTime, To: rec.EndTime}) {
		if old.SectionOf == id && old.StartTime.Equal(rec.StartTime) && old.SizeBytes == rec.SizeBytes {
			return old, nil // asked for twice
		}
	}

	base := s.BaseDir()
	if !roomFor(base, rec.SizeBytes) {
		return Recording{}, ErrDiskFull
	}
	var thumb []byte
	if file, ok := s.ThumbPath(id); ok {
		thumb, _ = os.ReadFile(file) // a clip without a picture is fine, too
	}
	rec.HasThumb = false
	stem, f, err := createTemp(base, config.SanitizeID(rec.CameraID), rec.Trigger, rec.StartTime, extVideo+extCopy)
	if err != nil {
		return Recording{}, err
	}
	rec.Stem = stem
	_, err = (&Export{cut: &cut, paths: []string{name}}).WriteTo(f)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = publishClip(base, f.Name(), &rec, thumb)
	}
	if err != nil {
		_ = os.Remove(f.Name())
		return Recording{}, fmt.Errorf("copy the recording: %w", err)
	}
	rec.ID = encodeID(rec.Stem)
	s.addFrom(base, rec)
	return rec, nil
}

// roomFor tells whether a copy of this size still leaves enough space on the volume.
func roomFor(base string, size int64) bool {
	free, total, ok := volumeSpace(base)
	return !ok || total == 0 || free >= Reserve(total)/2+uint64(size)
}

func exists(name string) bool {
	_, err := os.Stat(name)
	return err == nil
}

// copyFile leaves nothing behind when it fails.
func copyFile(from, to string) (n int64, err error) {
	src, err := os.Open(from)
	if err != nil {
		return 0, err
	}
	defer src.Close()
	dst, err := os.OpenFile(to, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, err
	}
	n, err = io.Copy(dst, src)
	if cerr := dst.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(to)
	}
	return n, err
}

// removeLeftover deletes an unfinished copy or metadata and reports whether the
// file was one.
func removeLeftover(name string) bool {
	if !strings.HasSuffix(name, extCopy) && !strings.HasSuffix(name, extMeta+safefile.Temp) {
		return false
	}
	if info, err := os.Stat(name); err == nil && time.Since(info.ModTime()) > time.Hour {
		_ = os.Remove(name)
	}
	return true
}
