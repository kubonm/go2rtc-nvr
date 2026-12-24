package nvr

import (
	"os"
	"path/filepath"
)

// StorageLocation is a place the web UI offers for recordings.
type StorageLocation struct {
	Label      string `json:"label"`
	Path       string `json:"path"`
	FreeBytes  uint64 `json:"free_bytes"`
	TotalBytes uint64 `json:"total_bytes"`
}

const storageFolder = "go2rtc-nvr"

// DiskSpace returns the space on the volume holding path, which need not exist yet.
func DiskSpace(path string) (free, total uint64, ok bool) {
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	for {
		if _, err := os.Stat(path); err == nil {
			break
		}
		parent := filepath.Dir(path)
		if parent == path {
			break
		}
		path = parent
	}
	return volumeSpace(path)
}

// Reserve is the space on a volume that recordings must leave free. Without it a
// full disk would also stop Home Assistant and other programs.
func Reserve(total uint64) uint64 {
	const gb = 1 << 30
	return min(max(total/50, gb), 10*gb, total/10)
}

// StorageLocations suggests the current folder and all mounted volumes.
func StorageLocations(current string) []StorageLocation {
	out := []StorageLocation{}
	seen := make(map[string]bool)
	add := func(label, path string) {
		path = filepath.Clean(path)
		if seen[path] {
			return
		}
		seen[path] = true
		if free, total, ok := DiskSpace(path); ok {
			out = append(out, StorageLocation{Label: label, Path: path, FreeBytes: free, TotalBytes: total})
		}
	}
	if current != "" {
		add(current, current)
	}
	for _, root := range volumeRoots() {
		add(root, filepath.Join(root, storageFolder))
	}
	return out
}
