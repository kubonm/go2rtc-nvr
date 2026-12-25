package nvr

import (
	"bytes"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"go2rtc-nvr/internal/config"
)

// The timelapse is one picture an hour of every camera, in local time, at
// <data_dir>/timelapse/<camera>/<date>/<hour>.jpg. It needs no encoder: the
// browser plays the pictures one after another.
const (
	timelapseWidth = 1280
	timelapseRetry = 10 * time.Minute // for a camera that did not answer

	// Pictures of older days are thinned to every third hour, and later deleted.
	timelapseFullDays = 30
	timelapseStep     = 3
	timelapseMaxDays  = 3 * 365
)

var (
	timelapseDay  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	timelapseHour = regexp.MustCompile(`^([01]\d|2[0-3])\.jpg$`)
	timelapseName = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})T([01]\d|2[0-3])$`)
)

// timelapseDir is empty for a camera whose ID is not safe as a file name.
func (s *Store) timelapseDir(cameraID string) string {
	if cameraID == "" || config.SanitizeID(cameraID) != cameraID {
		return ""
	}
	return filepath.Join(filepath.Dir(s.BaseDir()), "timelapse", cameraID)
}

// Timelapse lists the pictures of a camera as 2006-01-02T15, oldest first.
func (s *Store) Timelapse(cameraID string) []string {
	names := []string{}
	dir := s.timelapseDir(cameraID)
	if dir == "" {
		return names
	}
	days, _ := os.ReadDir(dir) // sorted by name
	for _, day := range days {
		if !day.IsDir() || !timelapseDay.MatchString(day.Name()) {
			continue
		}
		hours, _ := os.ReadDir(filepath.Join(dir, day.Name()))
		for _, hour := range hours {
			if timelapseHour.MatchString(hour.Name()) {
				names = append(names, day.Name()+"T"+strings.TrimSuffix(hour.Name(), extThumb))
			}
		}
	}
	return names
}

// TimelapsePath returns the file of a picture named as in Timelapse.
func (s *Store) TimelapsePath(cameraID, name string) (string, bool) {
	m, dir := timelapseName.FindStringSubmatch(name), s.timelapseDir(cameraID)
	if m == nil || dir == "" {
		return "", false
	}
	return filepath.Join(dir, m[1], m[2]+extThumb), true
}

func (s *Store) addTimelapse(cameraID string, at time.Time, jpeg []byte) error {
	name, ok := s.TimelapsePath(cameraID, at.Format("2006-01-02T15"))
	if !ok {
		return errors.New("unusable camera ID")
	}
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	return os.WriteFile(name, jpeg, 0o644)
}

// thinTimelapse removes what is too old, of all cameras.
func (s *Store) thinTimelapse(now time.Time) {
	root := filepath.Join(filepath.Dir(s.BaseDir()), "timelapse")
	thin, gone := now.AddDate(0, 0, -timelapseFullDays).Format(dateLayout), now.AddDate(0, 0, -timelapseMaxDays).Format(dateLayout)
	cameras, _ := os.ReadDir(root)
	for _, cam := range cameras {
		days, _ := os.ReadDir(filepath.Join(root, cam.Name()))
		for _, day := range days {
			if !timelapseDay.MatchString(day.Name()) || day.Name() >= thin {
				continue
			}
			dir := filepath.Join(root, cam.Name(), day.Name())
			hours, _ := os.ReadDir(dir)
			for _, hour := range hours {
				m := timelapseHour.FindStringSubmatch(hour.Name())
				if m != nil && (day.Name() < gone || (int(m[1][0]-'0')*10+int(m[1][1]-'0'))%timelapseStep != 0) {
					_ = os.Remove(filepath.Join(dir, hour.Name()))
				}
			}
			_ = os.Remove(dir) // succeeds only once it is empty
		}
	}
}

// timelapse remembers what the loop has done.
type timelapse struct {
	tried   map[string]time.Time // last attempt of a camera
	failing map[string]bool
	thinned string // day of the last cleanup
}

func (m *Manager) timelapseLoop() {
	t := &timelapse{tried: make(map[string]time.Time), failing: make(map[string]bool)}
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		m.takePictures(t, time.Now())
		select {
		case <-m.ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// takePictures adds the picture of this hour for all cameras that miss it, one
// after another, because go2rtc starts ffmpeg for each of them.
func (m *Manager) takePictures(t *timelapse, now time.Time) {
	if today := now.Format(dateLayout); t.thinned != today {
		m.store.thinTimelapse(now)
		t.thinned = today
	}
	snap := m.cfg.Snapshot()
	for _, cam := range snap.Cameras {
		eff := snap.Effective(cam)
		if !cam.Enabled || !eff.TakesPictures || m.store.full.Load() || m.ctx.Err() != nil {
			continue
		}
		name, ok := m.store.TimelapsePath(cam.ID, now.Format("2006-01-02T15"))
		if !ok || now.Sub(t.tried[cam.ID]) < timelapseRetry {
			continue
		}
		if _, err := os.Stat(name); !errors.Is(err, fs.ErrNotExist) {
			continue
		}
		t.tried[cam.ID] = now
		jpeg, err := m.client.Snapshot(m.ctx, eff.Server, cam.Stream, timelapseWidth)
		if err == nil && !bytes.HasPrefix(jpeg, []byte{0xFF, 0xD8}) {
			err = errors.New("not a JPEG picture")
		}
		if err == nil {
			err = m.store.addTimelapse(cam.ID, now, jpeg)
		}
		if err != nil && !t.failing[cam.ID] && m.ctx.Err() == nil {
			log.Printf("[cam:%s] no picture for the timelapse: %v", cam.ID, err)
		}
		t.failing[cam.ID] = err != nil
	}
}
