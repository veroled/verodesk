//go:build !windows

package capture

import "os/exec"

func configureCmdWindow(cmd *exec.Cmd) {}

