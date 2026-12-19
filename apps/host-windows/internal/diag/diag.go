// Package diag invia gli errori tecnici al registro eventi VEROTEK (log.verotek.io).
// Spento finche' non si chiama Avvia. Non blocca mai la sessione: se la coda e' piena, l'evento si perde.
package diag

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"time"
)

var indirizzo = "https://log.verotek.io/v1/eventi"

const (
	maxCoda  = 200
	maxLotto = 25
)

type evento struct {
	ID        string         `json:"id"`
	TS        int64          `json:"ts"`
	Livello   string         `json:"livello"`
	Codice    string         `json:"codice"`
	Messaggio string         `json:"messaggio,omitempty"`
	Dettagli  map[string]any `json:"dettagli,omitempty"`
}

var coda atomic.Pointer[chan evento]

func casuale() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func idInstallazione(dir string) string {
	p := filepath.Join(dir, "diagnostica_id.txt")
	if b, err := os.ReadFile(p); err == nil {
		if s := strings.TrimSpace(string(b)); len(s) == 32 {
			return s
		}
	}
	s := casuale()
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(p, []byte(s), 0o600)
	return s
}

// Invia mette in coda un evento. Senza Avvia non fa nulla.
func Invia(livello, codice, messaggio string, dettagli map[string]any) {
	c := coda.Load()
	if c == nil {
		return
	}
	select {
	case *c <- evento{ID: casuale(), TS: time.Now().UnixMilli(), Livello: livello, Codice: codice, Messaggio: messaggio, Dettagli: dettagli}:
	default:
	}
}

// Avvia accende l'invio e restituisce la funzione che spedisce gli ultimi eventi e lo spegne.
func Avvia(dir, versione string) func() {
	c := make(chan evento, maxCoda)
	base := map[string]any{
		"app": "verodesk-host", "versione": versione, "piattaforma": runtime.GOOS + "/" + runtime.GOARCH,
		"installazione": idInstallazione(dir), "sessione": casuale(),
	}
	ctx, ferma := context.WithCancel(context.Background())
	finito := make(chan struct{})
	coda.Store(&c)
	go func() {
		defer close(finito)
		cliente := &http.Client{Timeout: 8 * time.Second}
		var attesa []evento
		pausa := 5 * time.Second
		for {
			chiusura := false
			select {
			case <-ctx.Done():
				chiusura = true
			case <-time.After(pausa):
			}
		svuota:
			for {
				select {
				case e := <-c:
					attesa = append(attesa, e)
				default:
					break svuota
				}
			}
			if len(attesa) > maxCoda {
				attesa = attesa[len(attesa)-maxCoda:]
			}
			if chiusura {
				cliente.Timeout = 2 * time.Second
			}
			for len(attesa) > 0 {
				n := min(len(attesa), maxLotto)
				if !spedisci(cliente, base, attesa[:n]) {
					break
				}
				attesa = attesa[n:]
			}
			if chiusura {
				return
			}
			// Senza rete si riprova sempre piu' di rado, fino a 5 minuti.
			if len(attesa) > 0 {
				pausa = min(pausa*2, 5*time.Minute)
			} else {
				pausa = 5 * time.Second
			}
		}
	}()
	return func() {
		coda.Store(nil)
		ferma()
		<-finito
	}
}

// spedisci restituisce true se il lotto non va ritentato (accettato, oppure rifiutato per sempre).
func spedisci(cliente *http.Client, base map[string]any, lotto []evento) bool {
	corpo := map[string]any{"eventi": lotto}
	for k, v := range base {
		corpo[k] = v
	}
	b, err := json.Marshal(corpo)
	if err != nil {
		return true
	}
	r, err := cliente.Post(indirizzo, "application/json", bytes.NewReader(b))
	if err != nil {
		return false
	}
	_ = r.Body.Close()
	return r.StatusCode < 500 && r.StatusCode != http.StatusTooManyRequests
}
