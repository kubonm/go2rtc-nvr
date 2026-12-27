package nvr

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/fmp4"
)

// maxExport is the most video in one export. It keeps the sample tables small
// enough for a Raspberry Pi.
const maxExport = 3 * time.Hour

// Export is one MP4 file put together from the clips of a camera. Gaps between
// the clips are left out.
type Export struct {
	StartTime   time.Time `json:"start_time"`
	DurationSec float64   `json:"duration_sec"`
	SizeBytes   int64     `json:"size_bytes"`
	Clips       int       `json:"clips"`

	cut   *fmp4.Cut
	paths []string // source file of each range
}

// Export prepares the recordings of a camera between two times. The result has
// more than one file only if the video format changed in between.
func (s *Store) Export(cameraID string, from, to time.Time) ([]*Export, error) {
	if !to.After(from) {
		return nil, fmt.Errorf("the end must be after the start: %w", config.ErrInvalid)
	}
	clips := s.List(RecordingFilter{CameraIDs: []string{cameraID}, From: from, To: to})
	slices.Reverse(clips)
	total := time.Duration(0)
	for _, rec := range clips {
		if part := minTime(rec.end(), to).Sub(maxTime(rec.StartTime, from)); part > 0 {
			total += part
		}
	}
	if total > maxExport {
		return nil, fmt.Errorf("choose at most %d hours of recordings: %w", int(maxExport.Hours()), config.ErrInvalid)
	}

	var out []*Export
	var current *Export
	done := from // clips of old versions may overlap
	for _, rec := range clips {
		begin, end := done.Sub(rec.StartTime).Seconds(), to.Sub(rec.StartTime).Seconds()
		if min(end, rec.DurationSec)-max(begin, 0) < 0.05 {
			continue
		}
		path, _, ok := s.Seekable(rec.ID)
		if !ok {
			continue // deleted meanwhile
		}
		index, err := readClip(path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", rec.ID, err)
		}
		if current == nil {
			current = &Export{cut: &fmp4.Cut{}}
		}
		added, err := current.cut.Add(index, begin, end)
		if errors.Is(err, fmp4.ErrFormatChanged) {
			current = &Export{cut: &fmp4.Cut{}}
			added, err = current.cut.Add(index, begin, end)
		}
		if err != nil {
			return nil, err
		}
		if !added {
			continue
		}
		if len(current.paths) == 0 {
			current.StartTime = rec.StartTime.Add(time.Duration(max(begin, 0) * float64(time.Second)))
			out = append(out, current)
		}
		current.paths = append(current.paths, path)
		done = rec.end()
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no recordings in this range: %w", config.ErrNotFound)
	}
	for _, e := range out {
		e.Clips, e.DurationSec, e.SizeBytes = len(e.paths), e.cut.Seconds(), e.cut.Size()
	}
	return out, nil
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

func maxTime(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func readClip(path string) (*fmp4.Index, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	index, err := fmp4.ReadClip(f)
	if !errors.Is(err, fmp4.ErrNoVideo) {
		return index, err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil { // saved in fragments
		return nil, err
	}
	return fmp4.ReadIndex(f)
}

// WriteTo streams the file. Nothing is stored on the disk of the NVR.
func (e *Export) WriteTo(w io.Writer) (int64, error) {
	total := int64(0)
	write := func(b []byte) error {
		n, err := w.Write(b)
		total += int64(n)
		return err
	}
	if err := write(e.cut.Header()); err != nil {
		return total, err
	}
	for i, part := range e.cut.Ranges() {
		n, err := copyRange(w, e.paths[i], part)
		total += n
		if err != nil {
			return total, err
		}
	}
	return total, write(e.cut.Trailer())
}

func copyRange(w io.Writer, path string, part fmp4.Range) (int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	if _, err := f.Seek(part.From, io.SeekStart); err != nil {
		return 0, err
	}
	return io.CopyN(w, f, part.To-part.From)
}
