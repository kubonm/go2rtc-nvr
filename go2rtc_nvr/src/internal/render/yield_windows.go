package render

import (
	"os/exec"
	"syscall"
)

const idlePriority = 0x40

func yield(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: idlePriority}
}
