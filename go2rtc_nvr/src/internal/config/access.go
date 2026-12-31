package config

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Level is what a user may do with a camera. Each level includes the ones before.
type Level string

const (
	LevelNone    Level = "none"
	LevelLive    Level = "live"    // live view only
	LevelView    Level = "view"    // also watch and download recordings
	LevelControl Level = "control" // also record by hand, lock clips, mark false alarms
	LevelDelete  Level = "delete"  // also delete recordings
)

var levels = []Level{LevelNone, LevelLive, LevelView, LevelControl, LevelDelete}

// Allows reports whether the level is enough for something that needs another.
// An unknown level allows nothing.
func (l Level) Allows(need Level) bool {
	return slices.Index(levels, l) >= slices.Index(levels, need)
}

// User is a Home Assistant user or, outside of it, an account of this NVR.
// Users who are not listed have no access; administrators of Home Assistant and
// the owner of the NVR need no entry.
type User struct {
	ID      string           `json:"id"`
	Name    string           `json:"name"`
	Hash    string           `json:"hash,omitempty"` // of the password, only outside of Home Assistant
	Code    string           `json:"code,omitempty"` // secret of the codes from the phone, see web/totp.go
	Admin   bool             `json:"admin,omitempty"`
	Level   Level            `json:"level"`             // for cameras without a level of their own
	Cameras map[string]Level `json:"cameras,omitempty"` // by camera ID
}

// CameraLevel returns what the user may do with one camera.
func (u User) CameraLevel(cameraID string) Level {
	switch level, own := u.Cameras[cameraID]; {
	case u.Admin:
		return LevelDelete
	case own:
		return level
	}
	return u.Level
}

// Sees reports whether the user may do anything at all.
func (u User) Sees() bool {
	if u.Admin || u.Level.Allows(LevelLive) {
		return true
	}
	for _, level := range u.Cameras {
		if level.Allows(LevelLive) {
			return true
		}
	}
	return false
}

func (u User) clone() User {
	u.Cameras = maps.Clone(u.Cameras)
	return u
}

func (u User) validate() error {
	if u.ID == "" || u.Name == "" {
		return fmt.Errorf("a user needs a name: %w", ErrInvalid)
	}
	if !slices.Contains(levels, u.Level) {
		return fmt.Errorf("access level %q: %w", u.Level, ErrInvalid)
	}
	for id, level := range u.Cameras {
		if !slices.Contains(levels, level) {
			return fmt.Errorf("access level %q of camera %q: %w", level, id, ErrInvalid)
		}
	}
	return nil
}

// User returns a listed user.
func (c *Config) User(id string) (User, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, u := range c.data.Users {
		if u.ID == id {
			return u.clone(), true
		}
	}
	return User{}, false
}

// SetUser adds a user or replaces the one with the same ID.
func (d *Data) SetUser(u User) error {
	u.Name = strings.TrimSpace(u.Name)
	if err := u.validate(); err != nil {
		return err
	}
	d.Users = slices.DeleteFunc(d.Users, func(o User) bool { return o.ID == u.ID })
	d.Users = append(d.Users, u.clone())
	slices.SortFunc(d.Users, func(a, b User) int {
		return cmp.Or(cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.ID, b.ID))
	})
	return nil
}

func (d *Data) RemoveUser(id string) error {
	n := len(d.Users)
	d.Users = slices.DeleteFunc(d.Users, func(u User) bool { return u.ID == id })
	if len(d.Users) == n {
		return fmt.Errorf("user %q: %w", id, ErrNotFound)
	}
	return nil
}
