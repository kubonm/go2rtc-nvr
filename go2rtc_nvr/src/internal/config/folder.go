package config

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

// Folder holds recordings made by the Home Assistant integration "Tapo: Cameras
// Control". They are shown next to the clips of the NVR and never changed.
type Folder struct {
	ID    string `json:"id"` // the camera they belong to; of its own when there is no such camera
	Name  string `json:"name"`
	Path  string `json:"path"`
	Child string `json:"child,omitempty"` // device behind a hub, when several share the folder
}

// SetFolder adds a folder or, with the ID it had, replaces it. A folder without
// an ID becomes a camera of its own, without a live view.
func (d *Data) SetFolder(oldID string, f Folder) (Folder, error) {
	f.Path, f.Name = strings.TrimSpace(f.Path), strings.TrimSpace(f.Name)
	if !filepath.IsAbs(f.Path) {
		return Folder{}, fmt.Errorf("folder %q: %w", f.Path, ErrInvalid)
	}
	f.Path = filepath.Clean(f.Path)
	if filepath.Base(f.Path) == "videos" {
		f.Path = filepath.Dir(f.Path)
	}
	cam := d.camera(f.ID)
	if f.Name == "" && cam != nil {
		f.Name = cam.Name
	}
	if f.Name == "" {
		f.Name = filepath.Base(f.Path)
	}

	at := slices.IndexFunc(d.Folders, func(o Folder) bool { return o.ID == oldID })
	if oldID != "" && at < 0 {
		return Folder{}, fmt.Errorf("folder %q: %w", oldID, ErrNotFound)
	}
	for i, o := range d.Folders {
		if i != at && (o.ID == f.ID || (o.Path == f.Path && o.Child == f.Child)) {
			return Folder{}, fmt.Errorf("folder %q: %w", o.Name, ErrConflict)
		}
	}
	if cam == nil && (f.ID == "" || f.ID != oldID) {
		f.ID = uniqueID("tapo_"+SanitizeID(f.Name), func(id string) bool {
			return d.camera(id) != nil || slices.ContainsFunc(d.Folders, func(o Folder) bool { return o.ID == id })
		})
	}
	// A camera that was not used so far is only looked at: the recordings are here.
	if cam != nil && !cam.Enabled {
		cam.Enabled, cam.MotionMode = true, ModeLive
	}
	if at < 0 {
		d.Folders = append(d.Folders, f)
	} else {
		d.Folders[at] = f
	}
	return f, nil
}

func (d *Data) RemoveFolder(id string) error {
	n := len(d.Folders)
	d.Folders = slices.DeleteFunc(d.Folders, func(f Folder) bool { return f.ID == id })
	if len(d.Folders) == n {
		return fmt.Errorf("folder %q: %w", id, ErrNotFound)
	}
	return nil
}
