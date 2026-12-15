package actions

import (
	"fmt"
	"strings"
)

// Azioni whitelisted eseguibili in sicurezza sul PC remoto (zero shell arbitraria).
const (
	ActionTaskManager  = "task_manager"
	ActionTerminal     = "terminal"
	ActionRestartShell = "restart_shell"
	ActionLockScreen   = "lock_screen"
	ActionDisplayOff   = "display_off"
)

// IsAllowed verifica che l'azione sia nella whitelist rigida.
func IsAllowed(action string) bool {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case ActionTaskManager, ActionTerminal, ActionRestartShell, ActionLockScreen, ActionDisplayOff:
		return true
	default:
		return false
	}
}

// Execute avvia un'azione rapida di sistema strettamente whitelisted.
func Execute(action string) (string, error) {
	norm := strings.ToLower(strings.TrimSpace(action))
	if !IsAllowed(norm) {
		return "", fmt.Errorf("azione non consentita: %q", action)
	}
	return executePlatform(norm)
}
