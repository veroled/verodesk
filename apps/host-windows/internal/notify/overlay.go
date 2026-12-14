package notify

import "time"

// SessionOverlay gestisce l'avviso visivo sul PC controllato (bordo perimetrale pulsante,
// micro-barra "Disconnetti" in 1 clic e tendina opzionale Schermo Privacy).
type SessionOverlay interface {
	Start(onDisconnect func())
	Stop()
	SetPrivacyCurtain(enabled bool) bool
}

// NewSessionOverlay crea l'implementazione nativa per il sistema operativo corrente.
func NewSessionOverlay() SessionOverlay {
	return newPlatformOverlay()
}

// RequestConsentWithDecision mostra un dialogo nativo a 3 scelte sul PC host
// ("Consenti sempre", "Solo questa sessione", "Rifiuta") con timeout automatico.
func RequestConsentWithDecision(viewerName string, timeout time.Duration) ConsentDecision {
	if timeout <= 0 {
		timeout = 45 * time.Second
	}
	return requestPlatformConsent(SanitizeViewerName(viewerName), timeout)
}
