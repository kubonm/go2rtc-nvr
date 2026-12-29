package nvr

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"go2rtc-nvr/internal/config"
)

// The timelapse is a picture of every camera each hour, or each 15 or 30 minutes,
// in local time, at <data_dir>/timelapse/<camera>/<date>/<hour>.jpg or, between
// the hours, <hour>-<minute>.jpg. It needs no encoder: the browser plays the
// pictures one after another.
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
	timelapseFile = regexp.MustCompile(`^([01]\d|2[0-3])(-[1-5]\d)?\.jpg$`)
	timelapseName = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})T((?:[01]\d|2[0-3])(?:-[1-5]\d)?)$`)
)

// timelapseDir is empty for a camera whose ID is not safe as a file name.
func (s *Store) timelapseDir(cameraID string) string {
	if cameraID == "" || config.SanitizeID(cameraID) != cameraID {
		return ""
	}
	return filepath.Join(filepath.Dir(s.BaseDir()), "timelapse", cameraID)
}

// pictureName is the name of the picture that belongs to this time.
func pictureName(at time.Time, minutes int) string {
	if minutes > 0 {
		if m := at.Minute() / minutes * minutes; m > 0 {
			return at.Format("2006-01-02T15") + fmt.Sprintf("-%02d", m)
		}
	}
	return at.Format("2006-01-02T15")
}

// Timelapse lists the pictures of a camera as 2006-01-02T15 or 2006-01-02T15-30,
// oldest first.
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
		files, _ := os.ReadDir(filepath.Join(dir, day.Name()))
		for _, file := range files {
			if timelapseFile.MatchString(file.Name()) {
				names = append(names, day.Name()+"T"+strings.TrimSuffix(file.Name(), extThumb))
			}
		}
	}
	slices.Sort(names) // the files of an hour are not in order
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

// LastPicture returns the file of the latest picture of a camera and its time:
// of the timelapse, or of the last recording.
func (s *Store) LastPicture(cameraID string) (name string, at time.Time, found bool) {
	if dir := s.timelapseDir(cameraID); dir != "" {
		days, _ := os.ReadDir(dir) // sorted by name
		for _, day := range slices.Backward(days) {
			if !day.IsDir() || !timelapseDay.MatchString(day.Name()) {
				continue
			}
			files, _ := os.ReadDir(filepath.Join(dir, day.Name()))
			for _, file := range files {
				m := timelapseFile.FindStringSubmatch(file.Name())
				if m == nil {
					continue
				}
				minute := cmp.Or(m[2], "-00")
				if t, err := time.ParseInLocation("2006-01-02T15-04", day.Name()+"T"+m[1]+minute, time.Local); err == nil && t.After(at) {
					name, at, found = filepath.Join(dir, day.Name(), file.Name()), t, true
				}
			}
			if found {
				break
			}
		}
	}
	for _, rec := range s.List(RecordingFilter{CameraIDs: []string{cameraID}, Limit: 1}) {
		if thumb, ok := s.ThumbPath(rec.ID); ok && rec.StartTime.After(at) {
			return thumb, rec.StartTime, true
		}
	}
	return name, at, found
}

func (s *Store) addTimelapse(cameraID, picture string, jpeg []byte) error {
	name, ok := s.TimelapsePath(cameraID, picture)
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
			files, _ := os.ReadDir(dir)
			for _, file := range files {
				m := timelapseFile.FindStringSubmatch(file.Name())
				if m != nil && (day.Name() < gone || m[2] != "" || (int(m[1][0]-'0')*10+int(m[1][1]-'0'))%timelapseStep != 0) {
					_ = os.Remove(filepath.Join(dir, file.Name()))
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

// takePictures adds the picture of this hour, or part of it, for all cameras that
// miss it, one after another, because go2rtc starts ffmpeg for each of them.
func (m *Manager) takePictures(t *timelapse, now time.Time) {
	if today := now.Format(dateLayout); t.thinned != today {
		m.store.thinTimelapse(now)
		t.thinned = today
	}
	looked := false
	snap := m.cfg.Snapshot()
	for _, cam := range snap.Cameras {
		eff := snap.Effective(cam)
		if !cam.Enabled || !eff.TakesPictures || m.store.full.Load() || m.ctx.Err() != nil {
			continue
		}
		picture := pictureName(now, eff.TimelapseMinutes)
		name, ok := m.store.TimelapsePath(cam.ID, picture)
		if !ok || now.Sub(t.tried[cam.ID]) < timelapseRetry {
			continue
		}
		if _, err := os.Stat(name); !errors.Is(err, fs.ErrNotExist) {
			continue
		}
		t.tried[cam.ID] = now
		jpeg, err := m.picture(m.ctx, eff)
		if err == nil {
			err = m.store.addTimelapse(cam.ID, picture, jpeg)
		}
		if watch := m.cfg.Recognition(cam.ID); err == nil && watch.Enabled && watch.Vehicles && m.look.caughtUp.Load() { // whether it still stands there
			m.look.look(cam.ID, now, jpeg, nil, true)
			looked = true
		}
		if err != nil && !t.failing[cam.ID] && m.ctx.Err() == nil {
			log.Printf("[cam:%s] no picture for the timelapse: %v", cam.ID, err)
		}
		t.failing[cam.ID] = err != nil
	}
	if looked {
		m.look.rest()
	}
}

// picture asks go2rtc for one of the size that a timelapse has.
func (m *Manager) picture(ctx context.Context, cam config.EffectiveCamera) ([]byte, error) {
	jpeg, err := m.client.Snapshot(ctx, cam.Server, cam.Stream, timelapseWidth)
	if err == nil && !bytes.HasPrefix(jpeg, []byte{0xFF, 0xD8}) {
		err = errors.New("not a JPEG picture")
	}
	return jpeg, err
}
