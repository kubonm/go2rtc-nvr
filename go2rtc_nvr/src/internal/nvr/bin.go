package nvr

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"time"

	"go2rtc-nvr/internal/config"
)

// Clips deleted by a user wait in a bin next to the recordings, from which they
// can be brought back. Whatever needs the space takes it from there first.
const (
	binFolder = "recordings-bin"
	binKeeps  = 24 * time.Hour
)

func binOf(base string) string { return filepath.Join(filepath.Dir(base), binFolder) }

// openBin reads the bin, the oldest deletion last.
func openBin(base string) []*Recording {
	dir := binOf(base)
	if !exists(dir) {
		return nil
	}
	items, _, _, _, err := scan(dir, newCatalog())
	if err != nil {
		log.Printf("[store] cannot read the bin: %v", err)
	}
	sortBin(items)
	return items
}

func sortBin(items []*Recording) {
	slices.SortStableFunc(items, func(a, b *Recording) int { return b.DeletedAt.Compare(a.DeletedAt) })
}

// Discard moves clips to the bin and returns how many. Locked ones are refused.
func (s *Store) Discard(ids ...string) (int, error) {
	now := time.Now()
	var moved []*Recording
	n, err := s.take(ids, func(base string, rec Recording) error {
		rec.DeletedAt = now
		if err := move(base, binOf(base), &rec); err != nil {
			return err
		}
		moved = append(moved, &rec)
		return nil
	})
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, rec := range moved {
		s.bin = slices.DeleteFunc(s.bin, func(o *Recording) bool { return o.ID == rec.ID })
	}
	s.bin = append(moved, s.bin...)
	sortBin(s.bin)
	return n, err
}

// move takes the files of a clip to another folder on the same volume. The
// description goes first: a video without one would be repaired as a new clip.
func move(from, to string, rec *Recording) error {
	video := stemPath(to, rec.Stem, extVideo)
	if err := os.MkdirAll(filepath.Dir(video), 0o755); err != nil {
		return err
	}
	if err := writeMeta(to, rec); err != nil {
		return err
	}
	if err := os.Rename(stemPath(from, rec.Stem, extVideo), video); err != nil {
		_ = os.Remove(stemPath(to, rec.Stem, extMeta))
		_ = os.Remove(filepath.Dir(video))
		return err
	}
	_ = os.Rename(stemPath(from, rec.Stem, extThumb), stemPath(to, rec.Stem, extThumb))
	_ = os.Remove(stemPath(from, rec.Stem, extMeta))
	_ = os.Remove(filepath.Dir(stemPath(from, rec.Stem, extVideo))) // succeeds only once the day is empty
	return nil
}

// Bin lists the deleted clips that can still be restored, the last one first.
func (s *Store) Bin() []Recording {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Recording, 0, len(s.bin))
	for _, r := range s.bin {
		out = append(out, *r)
	}
	return out
}

// BinThumb returns the picture of a deleted clip.
func (s *Store) BinThumb(id string) (string, Recording, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, r := range s.bin {
		if r.ID == id {
			return stemPath(binOf(s.base), r.Stem, extThumb), *r, true
		}
	}
	return "", Recording{}, false
}

// Restore brings clips back from the bin and returns how many.
func (s *Store) Restore(ids ...string) (n int, err error) {
	s.binMu.Lock()
	defer s.binMu.Unlock()
	base := s.BaseDir()
	var errs []error
	for _, id := range ids {
		_, rec, found := s.BinThumb(id)
		if !found {
			errs = append(errs, fmt.Errorf("recording %q: %w", id, config.ErrNotFound))
			continue
		}
		if exists(stemPath(base, rec.Stem, extVideo)) { // kept a second time from a Tapo folder
			errs = append(errs, fmt.Errorf("recording %q: %w", id, config.ErrConflict))
			continue
		}
		rec.DeletedAt = time.Time{}
		if err := move(binOf(base), base, &rec); err != nil {
			errs = append(errs, err)
			continue
		}
		s.forget(id)
		s.addFrom(base, rec)
		n++
	}
	return n, errors.Join(errs...)
}

func (s *Store) forget(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bin = slices.DeleteFunc(s.bin, func(r *Recording) bool { return r.ID == id })
}

// EmptyBin deletes the clips in the bin for which the test is true, the oldest
// first, and returns the space they took.
func (s *Store) EmptyBin(match func(Recording) bool) (freed int64) {
	s.binMu.Lock()
	defer s.binMu.Unlock()
	base := binOf(s.BaseDir())
	for _, rec := range slices.Backward(s.Bin()) {
		if !match(rec) {
			continue
		}
		if err := unlink(base, rec); err != nil {
			log.Printf("[store] bin: %v", err)
			continue
		}
		s.forget(rec.ID)
		freed += rec.SizeBytes
	}
	return freed
}

// trimBin deletes what has been in the bin for too long or stands in the way of
// the limits, and returns the space it took.
func (s *Store) trimBin(l Limits) int64 {
	now := time.Now()
	st := s.Stats()
	used, freed := st.TotalBytes-st.LockedBytes+st.BinBytes, int64(0)
	return s.EmptyBin(func(r Recording) bool {
		drop := now.Sub(r.DeletedAt) > binKeeps || (l.Bytes > 0 && used-freed > l.Bytes) || freed < l.Need
		if drop {
			freed += r.SizeBytes
		}
		return drop
	})
}

// unlink deletes the files of a clip. One without a video is gone already.
func unlink(base string, rec Recording) error {
	video := stemPath(base, rec.Stem, extVideo)
	if err := os.Remove(video); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	_ = os.Remove(stemPath(base, rec.Stem, extThumb))
	_ = os.Remove(stemPath(base, rec.Stem, extMeta))
	_ = os.Remove(filepath.Dir(video)) // succeeds only once the day is empty
	return nil
}
