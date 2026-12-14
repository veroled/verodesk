//go:build darwin

package notify

import (
	"bufio"
	"context"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type darwinOverlay struct {
	mu           sync.Mutex
	cmd          *exec.Cmd
	stdin        io.WriteCloser
	onDisconnect func()
	privacyOn    bool
}

func newPlatformOverlay() SessionOverlay {
	return &darwinOverlay{}
}

func findDarwinOverlayHelper() string {
	candidates := []string{}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(dir, "verodesk-overlay"),
			filepath.Join(dir, "..", "MacOS", "verodesk-overlay"),
		)
	}
	candidates = append(candidates,
		"/Applications/VeroDeskHost.app/Contents/MacOS/verodesk-overlay",
		"/Users/veroled/Applications/VeroDeskHost.app/Contents/MacOS/verodesk-overlay",
		"/Users/veroled/verodesk/dist/verodesk-overlay",
	)
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	return ""
}

func (o *darwinOverlay) Start(onDisconnect func()) {
	o.Stop()

	helper := findDarwinOverlayHelper()
	if helper == "" {
		// Fallback leggero: notifica nativa macOS se l'helper AppKit non è presente
		go func() {
			_ = exec.Command("osascript", "-e", `display notification "Sessione di controllo remoto attiva." with title "VeroDesk"`).Run()
		}()
		return
	}

	cmd := exec.Command(helper)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return
	}
	if err := cmd.Start(); err != nil {
		log.Printf("[notify] Avvio helper overlay macOS fallito: %v", err)
		_ = stdin.Close()
		return
	}

	o.mu.Lock()
	o.cmd = cmd
	o.stdin = stdin
	o.onDisconnect = onDisconnect
	o.privacyOn = false
	o.mu.Unlock()

	go func() {
		sc := bufio.NewScanner(stdout)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "disconnect" {
				o.mu.Lock()
				cb := o.onDisconnect
				o.mu.Unlock()
				if cb != nil {
					go cb()
				}
			}
		}
		_ = cmd.Wait()
	}()
}

func (o *darwinOverlay) Stop() {
	o.mu.Lock()
	cmd := o.cmd
	stdin := o.stdin
	o.cmd = nil
	o.stdin = nil
	o.privacyOn = false
	o.mu.Unlock()

	if stdin != nil {
		_, _ = io.WriteString(stdin, "quit\n")
		_ = stdin.Close()
	}
	if cmd != nil && cmd.Process != nil {
		go func(p *os.Process) {
			time.Sleep(400 * time.Millisecond)
			_ = p.Kill()
		}(cmd.Process)
	}
}

func (o *darwinOverlay) SetPrivacyCurtain(enabled bool) bool {
	o.mu.Lock()
	stdin := o.stdin
	o.mu.Unlock()
	if stdin == nil {
		return false
	}
	line := "privacy off\n"
	if enabled {
		line = "privacy on\n"
	}
	if _, err := io.WriteString(stdin, line); err != nil {
		return false
	}
	o.mu.Lock()
	o.privacyOn = enabled
	o.mu.Unlock()
	return true
}

func requestPlatformConsent(viewerName string, timeout time.Duration) ConsentDecision {
	secs := int(timeout.Seconds())
	if secs < 5 {
		secs = 45
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(secs+3)*time.Second)
	defer cancel()

	safeName := SanitizeViewerName(viewerName)
	script := `display dialog "` + safeName + ` sta chiedendo di collegarsi a questo Mac tramite VeroDesk. Consentire l'accesso remoto?" with title "VeroDesk · Nuovo utente" buttons {"Rifiuta", "Solo ora", "Consenti sempre"} default button "Solo ora" giving up after ` + itoa(secs)
	out, err := exec.CommandContext(ctx, "osascript", "-e", script).Output()
	if err != nil {
		return ConsentDeny
	}
	s := string(out)
	if strings.Contains(s, "gave up:true") {
		return ConsentDeny
	}
	if strings.Contains(s, "button returned:Consenti sempre") {
		return ConsentAlways
	}
	if strings.Contains(s, "button returned:Solo ora") {
		return ConsentOnce
	}
	return ConsentDeny
}

func itoa(n int) string {
	if n <= 0 {
		return "45"
	}
	buf := [16]byte{}
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
