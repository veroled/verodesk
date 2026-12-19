package webrtcagent

import (
	"testing"
	"time"
)

// Il viewer chiede un riavvio a 3,5 s e a 7 s: non deve uccidere una cattura che sta ancora partendo,
// altrimenti i metodi di riserva non vengono mai provati.
func TestRiavvioNonInterrompeUnaCatturaInAvvio(t *testing.T) {
	t0 := time.Now()
	for _, c := range []struct {
		nome            string
		inCorso, attiva bool
		dopo            time.Duration
		proteggi        bool
	}{
		{"riavvio a 3,5 s", true, false, 3500 * time.Millisecond, true},
		{"riavvio a 7 s", true, false, 7 * time.Second, true},
		{"cattura bloccata oltre il watchdog", true, false, 10 * time.Second, false},
		{"video gia' attivo, cambio qualita'", true, true, time.Second, false},
		{"nessuna cattura", false, false, time.Second, false},
	} {
		if catturaInAvvio(c.inCorso, c.attiva, t0, t0.Add(c.dopo)) != c.proteggi {
			t.Errorf("%s: atteso protezione=%v", c.nome, c.proteggi)
		}
	}
}
