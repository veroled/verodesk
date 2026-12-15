//go:build windows

package actions

import (
	"fmt"
	"os/exec"
	"syscall"
	"time"
)

var (
	user32Actions       = syscall.NewLazyDLL("user32.dll")
	procLockWorkStation = user32Actions.NewProc("LockWorkStation")
	procPostMessageW    = user32Actions.NewProc("PostMessageW")
)

const (
	hwndBroadcast  = 0xFFFF
	wmSysCommand   = 0x0112
	scMonitorPower = 0xF170
)

func executePlatform(action string) (string, error) {
	switch action {
	case ActionTaskManager:
		cmd := exec.Command("cmd.exe", "/C", "start", "", "taskmgr.exe")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
		if err := cmd.Start(); err != nil {
			return "", err
		}
		return "Gestione Attività aperta sul PC Windows.", nil

	case ActionTerminal:
		// Prova Windows Terminal (wt.exe), fallback PowerShell
		if path, err := exec.LookPath("wt.exe"); err == nil && path != "" {
			cmd := exec.Command(path)
			if err := cmd.Start(); err == nil {
				return "Windows Terminal aperto sul PC Windows.", nil
			}
		}
		cmd := exec.Command("cmd.exe", "/C", "start", "", "powershell.exe")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
		if err := cmd.Start(); err != nil {
			return "", err
		}
		return "PowerShell aperta sul PC Windows.", nil

	case ActionRestartShell:
		kill := exec.Command("taskkill.exe", "/F", "/IM", "explorer.exe")
		kill.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
		_ = kill.Run()
		time.Sleep(350 * time.Millisecond)
		start := exec.Command("cmd.exe", "/C", "start", "", "explorer.exe")
		start.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
		if err := start.Start(); err != nil {
			return "", err
		}
		return "Esplora Risorse riavviato.", nil

	case ActionLockScreen:
		r, _, err := procLockWorkStation.Call()
		if r == 0 {
			return "", fmt.Errorf("LockWorkStation fallita: %v", err)
		}
		return "Schermo Windows bloccato.", nil

	case ActionDisplayOff:
		r, _, err := procPostMessageW.Call(
			uintptr(hwndBroadcast),
			uintptr(wmSysCommand),
			uintptr(scMonitorPower),
			uintptr(2), // 2 = spegnimento DPMS monitor (il PC resta acceso)
		)
		if r == 0 {
			return "", fmt.Errorf("spegnimento monitor DPMS fallito: %v", err)
		}
		return "Monitor messo in standby DPMS (il PC resta acceso).", nil
	}
	return "", fmt.Errorf("azione non supportata: %s", action)
}
