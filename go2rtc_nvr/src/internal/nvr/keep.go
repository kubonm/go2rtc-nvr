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
	if free, total, ok := volumeSpace(base); ok && total > 0 && free < Reserve(total)/2+uint64(src.SizeBytes) {
		return Recording{}, ErrDiskFull
	}

	rec := *src
	rec.ID, rec.folder, rec.External = "", "", false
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
		_, err := copyFile(src.foreignPath(extThumb), stemPath(base, rec.Stem, extThumb))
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

// removeCopy deletes an unfinished copy and reports whether the file was one.
func removeCopy(name string) bool {
	if !strings.HasSuffix(name, extCopy) {
		return false
	}
	if info, err := os.Stat(name); err == nil && time.Since(info.ModTime()) > time.Hour {
		_ = os.Remove(name)
	}
	return true
}
