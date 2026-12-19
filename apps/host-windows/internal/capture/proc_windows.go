//go:build windows

package capture

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// La cattura passa davanti ai programmi comuni, altrimenti a CPU piena il video scende a 1-2 fps.
// Non «alta»: con la codifica software toglierebbe respiro al PC.
func configureCmdWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: windows.ABOVE_NORMAL_PRIORITY_CLASS,
	}
}

// AlzaPriorita tiene pronti mouse, tastiera e rete dell'host anche a CPU piena. Serve esplicita:
// un'attività pianificata di Windows parte, se non si indica altro, sotto la priorità normale.
func AlzaPriorita() error {
	return windows.SetPriorityClass(windows.CurrentProcess(), windows.HIGH_PRIORITY_CLASS)
}
