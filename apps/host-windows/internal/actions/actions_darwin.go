//go:build darwin

package actions

import (
	"fmt"
	"os/exec"
)

func executePlatform(action string) (string, error) {
	switch action {
	case ActionTaskManager:
		if err := exec.Command("/usr/bin/open", "-a", "Activity Monitor").Start(); err != nil {
			return "", err
		}
		return "Monitoraggio Attività aperto sul Mac.", nil

	case ActionTerminal:
		if err := exec.Command("/usr/bin/open", "-a", "Terminal").Start(); err != nil {
			return "", err
		}
		return "Terminale aperto sul Mac.", nil

	case ActionRestartShell:
		if err := exec.Command("/usr/bin/killall", "Finder").Run(); err != nil {
			return "", err
		}
		return "Finder riavviato.", nil

	case ActionLockScreen:
		if err := exec.Command("/usr/bin/pmset", "displaysleepnow").Start(); err != nil {
			return "", err
		}
		return "Schermo Mac messo in blocco/stop.", nil

	case ActionDisplayOff:
		if err := exec.Command("/usr/bin/pmset", "displaysleepnow").Start(); err != nil {
			return "", err
		}
		return "Monitor Mac spento (standby display, Mac acceso).", nil
	}
	return "", fmt.Errorf("azione non supportata: %s", action)
}
