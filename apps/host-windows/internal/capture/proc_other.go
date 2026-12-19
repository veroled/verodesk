//go:build !windows

package capture

import "os/exec"

func configureCmdWindow(cmd *exec.Cmd) {}

// AlzaPriorita vale solo su Windows.
func AlzaPriorita() error { return nil }
