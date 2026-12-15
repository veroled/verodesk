package actions

import "testing"

func TestWhitelistStrict(t *testing.T) {
	allowed := []string{ActionTaskManager, ActionTerminal, ActionRestartShell, ActionLockScreen, ActionDisplayOff}
	for _, a := range allowed {
		if !IsAllowed(a) {
			t.Fatalf("azione legittima rifiutata: %s", a)
		}
	}
	blocked := []string{"", "shutdown", "rm -rf /", "powershell -c whoami", "cmd", "reboot"}
	for _, b := range blocked {
		if IsAllowed(b) {
			t.Fatalf("azione non consentita accettata: %s", b)
		}
		if _, err := Execute(b); err == nil {
			t.Fatalf("Execute avrebbe dovuto rifiutare %q", b)
		}
	}
}
