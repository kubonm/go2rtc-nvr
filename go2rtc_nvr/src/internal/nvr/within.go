package nvr

import (
	"bytes"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"

	"go2rtc-nvr/internal/safefile"
)

// A Tapo camera makes the thumbnail of a clip before anybody comes. When somebody is
// found inside of it, that picture is kept as a small thumbnail of this program, as the
// folder of the integration is only read.

const withinWidth = 640

func (s *Store) withinDir() string { return filepath.Join(filepath.Dir(s.BaseDir()), "tapo-thumbs") }

// withinPath takes the ID of a clip that exists, which is made of the name of its file.
func (s *Store) withinPath(id string) string { return filepath.Join(s.withinDir(), id+extThumb) }

func (s *Store) putWithin(id string, picture []byte) error {
	src, err := jpeg.Decode(bytes.NewReader(picture))
	if err != nil {
		return err
	}
	var small bytes.Buffer
	if err := jpeg.Encode(&small, shrink(src, withinWidth), &jpeg.Options{Quality: 80}); err != nil {
		return err
	}
	if err := os.MkdirAll(s.withinDir(), 0o755); err != nil {
		return err
	}
	return safefile.Write(s.withinPath(id), small.Bytes(), 0o644)
}

// sweepWithin removes the thumbnails of clips that the integration has deleted.
func (s *Store) sweepWithin() {
	dir := s.withinDir()
	files, _ := os.ReadDir(dir)
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.foreign) == 0 {
		return // the folder may be on a drive that is not there at the moment
	}
	for _, file := range files {
		id, picture := strings.CutSuffix(file.Name(), extThumb)
		if rec := s.foreignByID[id]; picture && (rec == nil || !rec.Within) {
			_ = os.Remove(filepath.Join(dir, file.Name()))
		}
	}
}
