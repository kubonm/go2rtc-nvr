//go:build !windows

package nvr

import (
	"os"
	"path/filepath"
	"syscall"
)

func DiskSpace(path string) (freeBytes, totalBytes uint64, ok bool) {
	cur := path
	for {
		if _, err := os.Stat(cur); err == nil {
			break
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	var st syscall.Statfs_t
	if err := syscall.Statfs(cur, &st); err != nil {
		return 0, 0, false
	}
	return st.Bavail * uint64(st.Bsize), st.Blocks * uint64(st.Bsize), true
}

func DiscoverStorageLocations(current string) []StorageLocation {
	var out []StorageLocation
	seen := make(map[string]bool)
	add := func(label, path string) {
		clean := filepath.Clean(path)
		if seen[clean] {
			return
		}
		seen[clean] = true
		free, total, ok := DiskSpace(clean)
		if ok {
			out = append(out, StorageLocation{
				Label:      label,
				Path:       clean,
				FreeBytes:  free,
				TotalBytes: total,
			})
		}
	}
	if current != "" {
		add("Current", current)
	}
	// Standard Home Assistant & Linux mounts (including HA Network Storage under /media & /share)
	for _, base := range []string{"/media", "/share", "/mnt", "/data"} {
		if info, err := os.Stat(base); err == nil && info.IsDir() {
			add(base, filepath.Join(base, "go2rtc-nvr"))
			entries, err := os.ReadDir(base)
			if err == nil {
				for _, e := range entries {
					if e.IsDir() && e.Name() != "go2rtc-nvr" {
						sub := filepath.Join(base, e.Name())
						add(sub, filepath.Join(sub, "go2rtc-nvr"))
					}
				}
			}
		}
	}
	return out
}
