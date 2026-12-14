//go:build windows

package capture

import (
	"os/exec"
	"syscall"
)

func configureCmdWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
	}
}

