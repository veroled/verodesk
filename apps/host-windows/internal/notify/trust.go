package notify

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// ConsentDecision rappresenta la risposta dell'utente locale a una richiesta di connessione.
type ConsentDecision int

const (
	ConsentDeny   ConsentDecision = 0
	ConsentOnce   ConsentDecision = 1
	ConsentAlways ConsentDecision = 2
)

// TrustedViewer rappresenta un operatore/dispositivo già approvato dall'utente locale.
type TrustedViewer struct {
	ViewerID   string `json:"viewerId"`
	ViewerName string `json:"viewerName"`
	ApprovedAt string `json:"approvedAt"`
}

// TrustStore persiste su disco l'elenco degli operatori già autorizzati su questo PC (TOFU).
type TrustStore struct {
	mu      sync.Mutex
	path    string
	viewers map[string]TrustedViewer
}

// SanitizeViewerID accetta solo identificativi alfanumerici/trattini (8..64 caratteri).
func SanitizeViewerID(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) < 8 || len(s) > 64 {
		return ""
	}
	for _, r := range s {
		ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-'
		if !ok {
			return ""
		}
	}
	return s
}

// SanitizeViewerName ripulisce il nome dell'operatore mostrato nel popup OS (previene injection e caratteri di controllo).
func SanitizeViewerName(raw string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(raw) {
		if r < 32 || r == 127 || r == '"' || r == '\'' || r == '\\' || r == '`' {
			continue
		}
		b.WriteRune(r)
		if b.Len() >= 64 {
			break
		}
	}
	out := strings.TrimSpace(b.String())
	if out == "" {
		return "Nuovo operatore remoto"
	}
	return out
}

// NewTrustStore carica (o inizializza vuota) la rubrica fidati dal percorso indicato.
func NewTrustStore(path string) *TrustStore {
	ts := &TrustStore{
		path:    path,
		viewers: make(map[string]TrustedViewer),
	}
	ts.load()
	return ts
}

func (t *TrustStore) load() {
	if t.path == "" {
		return
	}
	data, err := os.ReadFile(t.path)
	if err != nil {
		return
	}
	var list []TrustedViewer
	if err := json.Unmarshal(data, &list); err != nil {
		return
	}
	for _, v := range list {
		if id := SanitizeViewerID(v.ViewerID); id != "" {
			v.ViewerID = id
			v.ViewerName = SanitizeViewerName(v.ViewerName)
			t.viewers[id] = v
		}
	}
}

func (t *TrustStore) saveLocked() error {
	if t.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(t.path), 0o755); err != nil {
		return err
	}
	list := make([]TrustedViewer, 0, len(t.viewers))
	for _, v := range t.viewers {
		list = append(list, v)
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	tmp := t.path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, t.path)
}

// IsTrusted ritorna true SOLO se viewerID è valido e già approvato in precedenza (fail-closed per utenti nuovi).
func (t *TrustStore) IsTrusted(viewerID string) bool {
	if t == nil {
		return false
	}
	id := SanitizeViewerID(viewerID)
	if id == "" {
		return false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	_, ok := t.viewers[id]
	return ok
}

// ApproveAlways memorizza l'operatore come fidato su questo PC.
func (t *TrustStore) ApproveAlways(viewerID, viewerName string) error {
	if t == nil {
		return nil
	}
	id := SanitizeViewerID(viewerID)
	if id == "" {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.viewers[id] = TrustedViewer{
		ViewerID:   id,
		ViewerName: SanitizeViewerName(viewerName),
		ApprovedAt: time.Now().UTC().Format(time.RFC3339),
	}
	return t.saveLocked()
}

// Revoke rimuove un operatore dalla lista fidati.
func (t *TrustStore) Revoke(viewerID string) error {
	if t == nil {
		return nil
	}
	id := SanitizeViewerID(viewerID)
	if id == "" {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.viewers, id)
	return t.saveLocked()
}
