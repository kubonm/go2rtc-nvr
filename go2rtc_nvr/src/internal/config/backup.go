package config

import (
	"encoding/json"
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const backupApp = "go2rtc-nvr"

// Backup is a file with everything that was set up. What belongs to one
// installation is left out: the folder for recordings, the port and the password
// of the owner.
type Backup struct {
	App        string    `json:"app"`
	Created    time.Time `json:"created"`
	Version    int       `json:"config_version"`
	Secrets    bool      `json:"secrets"` // passwords, tokens and the topic of ntfy are included
	ServerName string    `json:"server_name"`
	Servers    []Server  `json:"servers"`
	Defaults   Defaults  `json:"defaults"`
	Cameras    []Camera  `json:"cameras"`
	Users      []User    `json:"users"`
	Folders    []Folder  `json:"folders"`
	Notify     Notify    `json:"notify"`
}

// UnmarshalJSON gives settings that did not exist when the backup was made their
// default instead of nothing, as when the settings of an older version are read.
func (b *Backup) UnmarshalJSON(raw []byte) error {
	type plain Backup
	p := plain{Defaults: factoryDefaults()}
	if err := json.Unmarshal(raw, &p); err != nil {
		return err
	}
	*b = Backup(p)
	return nil
}

// Backup returns the settings for a file, with passwords only on request.
func (d Data) Backup(secrets bool) Backup {
	d = d.clone()
	b := Backup{
		App: backupApp, Created: time.Now().Truncate(time.Second), Version: currentVersion, Secrets: secrets,
		ServerName: d.ServerName, Servers: d.Servers, Defaults: d.Defaults, Cameras: d.Cameras,
		Users: d.Users, Folders: d.Folders, Notify: d.Notify,
	}
	if !secrets {
		for i := range b.Servers {
			b.Servers[i].Password = ""
		}
		for i := range b.Users {
			b.Users[i].Hash, b.Users[i].Code = "", ""
		}
		// Whoever knows the topic can read the messages.
		b.Notify.URL, b.Notify.Token = "", ""
	}
	return b
}

// Restore replaces the settings by those of a backup. Passwords that are not in
// it stay as they are, as far as they belong to the same server or user.
func (d *Data) Restore(b Backup) error {
	if err := b.validate(); err != nil {
		return err
	}
	for i := range b.Servers {
		s := &b.Servers[i]
		// Never send a password to another address than the one it was meant for.
		if old := d.server(s.ID); s.Password == "" && old != nil && old.URL == s.URL && old.Username == s.Username {
			s.Password = old.Password
		}
	}
	for i := range b.Users {
		if at := slices.IndexFunc(d.Users, func(u User) bool { return u.ID == b.Users[i].ID }); at >= 0 && b.Users[i].Hash == "" {
			b.Users[i].Hash, b.Users[i].Code = d.Users[at].Hash, d.Users[at].Code
		}
	}
	if b.Notify.URL == "" {
		b.Notify.URL, b.Notify.Token = d.Notify.URL, d.Notify.Token
		b.Notify.Enabled = b.Notify.Enabled && b.Notify.URL != ""
	}
	d.Version, d.ServerName, d.Servers, d.Defaults = b.Version, b.ServerName, b.Servers, b.Defaults
	d.Cameras, d.Users, d.Folders, d.Notify = b.Cameras, b.Users, b.Folders, b.Notify
	return nil
}

func (b *Backup) validate() error {
	if b.App != backupApp {
		return fmt.Errorf("this is not a backup of the NVR: %w", ErrInvalid)
	}
	if b.Version > currentVersion {
		return fmt.Errorf("the backup was made by a newer version of the NVR: %w", ErrInvalid)
	}
	// An ID becomes the name of a folder.
	ids := make(map[string]bool)
	id := func(kind, id string) error {
		if id != SanitizeID(id) || ids[kind+id] {
			return fmt.Errorf("%s %q: %w", kind, id, ErrInvalid)
		}
		ids[kind+id] = true
		return nil
	}
	for i := range b.Servers {
		if err := id("server", b.Servers[i].ID); err != nil {
			return err
		}
		if err := b.Servers[i].setURL(b.Servers[i].URL); err != nil {
			return err
		}
	}
	for _, c := range b.Cameras {
		if err := id("camera", c.ID); err != nil {
			return err
		}
		if strings.TrimSpace(c.Stream) == "" {
			return fmt.Errorf("camera %q without a stream: %w", c.ID, ErrInvalid)
		}
	}
	for _, f := range b.Folders {
		if err := id("folder", f.ID); err != nil {
			return err
		}
		if f.Path != strings.TrimSpace(f.Path) || (!path.IsAbs(f.Path) && !filepath.IsAbs(f.Path)) {
			return fmt.Errorf("folder %q: %w", f.Path, ErrInvalid)
		}
	}
	for _, u := range b.Users {
		if err := u.validate(); err != nil {
			return err
		}
		if ids["user"+u.ID] {
			return fmt.Errorf("user %q: %w", u.ID, ErrInvalid)
		}
		ids["user"+u.ID] = true
	}
	if b.Notify.URL == "" {
		return nil
	}
	return b.Notify.Validate()
}
