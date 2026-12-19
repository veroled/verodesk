//go:build windows

package capture

import (
	"os/exec"
	"testing"

	"golang.org/x/sys/windows"
)

func TestPrioritaWindows(t *testing.T) {
	cmd := exec.Command("cmd")
	configureCmdWindow(cmd)
	if !cmd.SysProcAttr.HideWindow || cmd.SysProcAttr.CreationFlags&windows.ABOVE_NORMAL_PRIORITY_CLASS == 0 {
		t.Fatal("la cattura deve partire nascosta e sopra la priorità normale")
	}
	prima, err := windows.GetPriorityClass(windows.CurrentProcess())
	if err != nil {
		t.Fatal(err)
	}
	defer windows.SetPriorityClass(windows.CurrentProcess(), prima)
	if err := AlzaPriorita(); err != nil {
		t.Fatal(err)
	}
	if p, _ := windows.GetPriorityClass(windows.CurrentProcess()); p != windows.HIGH_PRIORITY_CLASS {
		t.Fatalf("priorità dell'host = %#x", p)
	}
}
