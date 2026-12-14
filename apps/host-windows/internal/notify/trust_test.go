package notify

import (
	"path/filepath"
	"testing"
)

func TestTrustStoreFailClosedAndPersistence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "trusted_viewers.json")

	store := NewTrustStore(path)
	if store.IsTrusted("") {
		t.Fatal("viewerID vuoto non deve mai essere fidato")
	}
	if store.IsTrusted("vw_nuovo_utente_1234") {
		t.Fatal("utente nuovo non deve essere fidato prima dell'approvazione")
	}

	if err := store.ApproveAlways("vw_operatore_abcdef12", "Paolo Chow"); err != nil {
		t.Fatalf("ApproveAlways fallito: %v", err)
	}
	if !store.IsTrusted("vw_operatore_abcdef12") {
		t.Fatal("operatore approvato deve risultare fidato")
	}

	// Verifica persistenza su disco dopo riavvio host
	reloaded := NewTrustStore(path)
	if !reloaded.IsTrusted("vw_operatore_abcdef12") {
		t.Fatal("operatore approvato deve persistere dopo reload da disco")
	}
	if reloaded.IsTrusted("vw_altro_utente_9999") {
		t.Fatal("un altro utente non approvato deve continuare a richiedere conferma")
	}

	if err := reloaded.Revoke("vw_operatore_abcdef12"); err != nil {
		t.Fatalf("Revoke fallito: %v", err)
	}
	if reloaded.IsTrusted("vw_operatore_abcdef12") {
		t.Fatal("operatore revocato non deve piu' essere fidato")
	}
}

func TestSanitizeViewerNameStripsQuotesAndControlChars(t *testing.T) {
	got := SanitizeViewerName(`Mario "hack" 'test' \n` + "\x00\x07")
	if got != "Mario hack test n" {
		t.Fatalf("SanitizeViewerName inatteso: %q", got)
	}
	if SanitizeViewerName("") != "Nuovo operatore remoto" {
		t.Fatal("fallback vuoto non rispettato")
	}
}
