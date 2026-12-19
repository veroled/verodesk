//go:build darwin

package screenshot

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

// macUI guida l'helper AppKit «verodesk-screenshot», che sta accanto al programma nel bundle.
type macUI struct {
	scrittura sync.Mutex
	stdin     io.WriteCloser

	mu     sync.Mutex
	n      int
	attese map[int]chan rispostaMac
	fine   chan struct{}
}

type rispostaMac struct {
	Tipo     string   `json:"tipo"`
	ID       string   `json:"id"`
	N        int      `json:"n"`
	OK       bool     `json:"ok"`
	Motivo   string   `json:"motivo"`
	Versione int64    `json:"versione"`
	Lingua   string   `json:"lingua"`
	Occupate []string `json:"occupate"`
}

func nuovaPiattaforma() (piattaforma, error) {
	return &macUI{attese: map[int]chan rispostaMac{}, fine: make(chan struct{})}, nil
}

func (m *macUI) Fine() <-chan struct{} { return m.fine }

func (m *macUI) Avvia(ctx context.Context, evento func(string)) (string, []string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", nil, err
	}
	if vero, err := filepath.EvalSymlinks(exe); err == nil {
		exe = vero
	}
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(exe), "verodesk-screenshot"))
	if m.stdin, err = cmd.StdinPipe(); err != nil {
		return "", nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return "", nil, err
	}
	if err := cmd.Start(); err != nil {
		return "", nil, err
	}
	pronto := make(chan rispostaMac, 1)
	go func() {
		sc := bufio.NewScanner(out)
		for sc.Scan() {
			var r rispostaMac
			if json.Unmarshal(sc.Bytes(), &r) != nil {
				continue
			}
			switch r.Tipo {
			case "pronto":
				pronto <- r
			case "comando":
				evento(r.ID)
			case "esito":
				m.mu.Lock()
				ch := m.attese[r.N]
				delete(m.attese, r.N)
				m.mu.Unlock()
				if ch != nil {
					ch <- r
				}
			}
		}
		_ = cmd.Wait()
		close(m.fine)
	}()
	select {
	case r := <-pronto:
		return r.Lingua, r.Occupate, nil
	case <-m.fine:
		return "", nil, errors.New("helper screenshot non avviato")
	case <-time.After(15 * time.Second):
		_ = m.stdin.Close()
		return "", nil, errors.New("helper screenshot senza risposta")
	}
}

func (m *macUI) manda(v map[string]any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	m.scrittura.Lock()
	defer m.scrittura.Unlock()
	_, err = m.stdin.Write(append(b, '\n'))
	return err
}

func (m *macUI) chiedi(v map[string]any) (rispostaMac, error) {
	ch := make(chan rispostaMac, 1)
	m.mu.Lock()
	m.n++
	v["n"] = m.n
	m.attese[m.n] = ch
	m.mu.Unlock()
	if err := m.manda(v); err != nil {
		return rispostaMac{}, err
	}
	select {
	case r := <-ch:
		return r, nil
	case <-m.fine:
		return rispostaMac{}, errors.New("helper screenshot interrotto")
	}
}

func (m *macUI) Menu(voci []voceMenu) { _ = m.manda(map[string]any{"tipo": "menu", "voci": voci}) }

func (m *macUI) Avviso(esito, titolo, testo string) {
	_ = m.manda(map[string]any{"tipo": "avviso", "esito": esito, "titolo": titolo, "testo": testo})
}

func (m *macUI) Cattura(zona bool, percorso string) error {
	r, err := m.chiedi(map[string]any{"tipo": "cattura", "zona": zona, "percorso": percorso})
	switch {
	case err != nil:
		return err
	case r.OK:
		return nil
	case r.Motivo == "annullata":
		return errAnnullata
	case r.Motivo == "permesso":
		return errPermessoSchermo
	}
	return errors.New("screencapture non riuscito")
}

func (m *macUI) CopiaImmagine(percorso string) (int64, error) {
	r, err := m.chiedi(map[string]any{"tipo": "immagine", "percorso": percorso})
	if err == nil && !r.OK {
		err = errors.New("appunti non scritti")
	}
	if err != nil {
		return -1, err
	}
	return r.Versione, nil
}

func (m *macUI) CopiaTesto(testo string, versione int64) (bool, error) {
	r, err := m.chiedi(map[string]any{"tipo": "testo", "testo": testo, "versione": versione})
	return r.OK, err
}

func (m *macUI) ApriLink(link string) error { return exec.Command("/usr/bin/open", link).Run() }
func (m *macUI) ApriCartella(percorso string) error {
	return exec.Command("/usr/bin/open", percorso).Run()
}
