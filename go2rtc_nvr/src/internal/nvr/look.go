package nvr

import (
	"io"
	"os"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/fmp4"
)

// ReadTime is how fast the disk gives a clip. A file that was read lately comes
// from the memory of the system.
type ReadTime struct {
	Bytes      int64   `json:"bytes"`
	OpenMillis float64 `json:"open_ms"` // to read the tables
	ReadMillis float64 `json:"read_ms"` // to read everything
}

// LookInto reads a clip to find out why a player has trouble with it.
func (s *Store) LookInto(id string) (*fmp4.Facts, ReadTime, error) {
	var took ReadTime
	path, _, found := s.VideoPath(id)
	if !found {
		return nil, took, config.ErrNotFound
	}
	begun := time.Now()
	since := func() float64 { return float64(time.Since(begun).Microseconds()) / 1000 }
	f, err := os.Open(path)
	if err != nil {
		return nil, took, err
	}
	defer f.Close()
	facts, err := fmp4.ReadFacts(f)
	took.OpenMillis = since()
	if err != nil {
		return nil, took, err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, took, err
	}
	begun = time.Now()
	took.Bytes, err = io.Copy(io.Discard, f)
	took.ReadMillis = since()
	return facts, took, err
}
