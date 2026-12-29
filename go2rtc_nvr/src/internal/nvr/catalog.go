package nvr

import (
	"compress/gzip"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"time"

	"go2rtc-nvr/internal/safefile"
)

// The catalog remembers the descriptions of clips in one file, so that a start
// does not have to open every one of them, which takes minutes on a memory card
// or a network share. It is only a shortcut: folders are listed anyway, and
// without the file, or when it is wrong, the descriptions are read again.
type catalog struct {
	Version int                   `json:"version"`
	Days    map[string]catalogDay `json:"days"` // by folder
}

type catalogDay struct {
	// Descriptions are always replaced as whole files, which changes the time of
	// their folder.
	Changed time.Time             `json:"changed"`
	Clips   map[string]*Recording `json:"clips"` // by stem
}

const (
	catalogVersion = 1
	catalogFile    = "recordings-catalog.json.gz"

	// Some file systems store times in steps of 2 s. A folder that changed a
	// moment ago could change once more without showing it.
	catalogSettle = 10 * time.Second
	catalogEvery  = 24 * time.Hour
)

func catalogOf(base string) string { return filepath.Join(filepath.Dir(base), catalogFile) }

func newCatalog() *catalog {
	return &catalog{Version: catalogVersion, Days: make(map[string]catalogDay)}
}

func readCatalog(base string) *catalog {
	f, err := os.Open(catalogOf(base))
	if err != nil {
		return newCatalog()
	}
	defer f.Close()
	c := &catalog{}
	zr, err := gzip.NewReader(f)
	if err == nil {
		err = json.NewDecoder(zr).Decode(c)
	}
	if err != nil || c.Version != catalogVersion || c.Days == nil {
		return newCatalog()
	}
	return c
}

func (c *catalog) save(base string) {
	err := safefile.WriteTo(catalogOf(base), 0o644, func(f *os.File) error {
		zw, _ := gzip.NewWriterLevel(f, gzip.BestSpeed)
		if err := json.NewEncoder(zw).Encode(c); err != nil {
			return err
		}
		return zw.Close()
	})
	if err != nil {
		log.Printf("[store] the next start will take longer: %v", err)
	}
}

// known returns the clips of a folder that are still the same.
func (c *catalog) known(folder string, changed time.Time) map[string]*Recording {
	if day, ok := c.Days[folder]; ok && !changed.IsZero() && day.Changed.Equal(changed) {
		return day.Clips
	}
	return nil
}

// add remembers a folder, unless it could still change unnoticed.
func (c *catalog) add(folder string, changed time.Time, clips map[string]*Recording) {
	if len(clips) > 0 && time.Since(changed) > catalogSettle {
		c.Days[folder] = catalogDay{changed, clips}
	}
}

// RefreshCatalog brings the file up to date for the next start.
func (s *Store) RefreshCatalog() {
	base := s.BaseDir()
	old := readCatalog(base)
	if _, _, now, read, err := scan(base, old); err == nil && (read > 0 || len(now.Days) != len(old.Days)) {
		now.save(base)
	}
}
