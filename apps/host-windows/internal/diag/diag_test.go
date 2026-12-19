package diag

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestSpentaNonInviaENonBlocca(t *testing.T) {
	for i := 0; i < maxCoda*3; i++ {
		Invia("errore", "prova", "", nil)
	}
}

func TestInviaGliUltimiEventiAllaChiusura(t *testing.T) {
	var ricevuti atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			App, Installazione string
			Eventi             []evento
		}
		_ = json.NewDecoder(r.Body).Decode(&c)
		if c.App != "verodesk-host" || len(c.Installazione) != 32 || len(c.Eventi) > maxLotto {
			t.Errorf("lotto errato: %+v", c)
		}
		ricevuti.Add(int64(len(c.Eventi)))
		w.WriteHeader(202)
	}))
	defer srv.Close()
	prima := indirizzo
	indirizzo = srv.URL
	defer func() { indirizzo = prima }()

	dir := t.TempDir()
	chiudi := Avvia(dir, "test")
	for i := 0; i < 40; i++ {
		Invia("errore", "prova", "x", nil)
	}
	chiudi()
	if ricevuti.Load() != 40 {
		t.Fatalf("ricevuti %d eventi su 40", ricevuti.Load())
	}
	if idInstallazione(dir) != idInstallazione(dir) {
		t.Fatal("id installazione non stabile")
	}
}
