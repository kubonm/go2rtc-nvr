//go:build !windows

package nvr

import (
	"os"
	"path/filepath"
	"syscall"
)

func volumeSpace(path string) (free, total uint64, ok bool) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, 0, false
	}
	return st.Bavail * uint64(st.Bsize), st.Blocks * uint64(st.Bsize), true
}

// volumeRoots covers Home Assistant and common Linux mounts. Network storage
// added in Home Assistant appears one level below /media and /share.
func volumeRoots() []string {
	var out []string
	for _, base := range []string{"/media", "/share", "/mnt"} {
		entries, err := os.ReadDir(base)
		if err != nil {
			continue
		}
		out = append(out, base)
		for _, e := range entries {
			if e.IsDir() && e.Name() != storageFolder {
				out = append(out, filepath.Join(base, e.Name()))
			}
		}
	}
	return out
}
