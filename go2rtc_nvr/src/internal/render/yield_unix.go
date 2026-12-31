//go:build !windows

package render

import (
	"os/exec"
	"slices"
)

var nice, _ = exec.LookPath("nice")

// yield gives the program the lowest priority from its first moment on, which its
// threads would not get later.
func yield(cmd *exec.Cmd) {
	if nice != "" {
		cmd.Args = slices.Concat([]string{"nice", "-n", "19", cmd.Path}, cmd.Args[1:])
		cmd.Path = nice
	}
}
