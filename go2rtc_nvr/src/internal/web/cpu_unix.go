//go:build !windows

package web

import (
	"syscall"
	"time"
)

// cpuTime is the time processors have spent on this program only, not on the
// rest of the computer.
func cpuTime() time.Duration {
	var u syscall.Rusage
	if syscall.Getrusage(syscall.RUSAGE_SELF, &u) != nil {
		return 0
	}
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}
