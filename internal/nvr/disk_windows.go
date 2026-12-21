//go:build windows

package nvr

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	kernel32               = syscall.NewLazyDLL("kernel32.dll")
	procGetDiskFreeSpaceEx = kernel32.NewProc("GetDiskFreeSpaceExW")
)

func DiskSpace(path string) (freeBytes, totalBytes uint64, ok bool) {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	// Walk up until an existing directory is found (works for new subdirs & UNC paths).
	cur := abs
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
	ptr, err := syscall.UTF16PtrFromString(cur)
	if err != nil {
		return 0, 0, false
	}
	var avail, total, free uint64
	r1, _, _ := procGetDiskFreeSpaceEx.Call(
		uintptr(unsafe.Pointer(ptr)),
		uintptr(unsafe.Pointer(&avail)),
		uintptr(unsafe.Pointer(&total)),
		uintptr(unsafe.Pointer(&free)),
	)
	if r1 == 0 {
		return 0, 0, false
	}
	return avail, total, true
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
	for ch := 'C'; ch <= 'Z'; ch++ {
		root := string(ch) + `:\`
		if _, err := os.Stat(root); err == nil {
			add(string(ch)+`: Drive`, filepath.Join(root, "go2rtc-nvr"))
		}
	}
	return out
}
