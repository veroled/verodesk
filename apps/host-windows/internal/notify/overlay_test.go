package notify

import "testing"

func TestNewSessionOverlayIsSafeToStopWithoutStart(t *testing.T) {
	ov := NewSessionOverlay()
	if ov == nil {
		t.Fatal("NewSessionOverlay() ha restituito nil")
	}
	ov.Stop()
	if ov.SetPrivacyCurtain(false) {
		// su darwin senza helper o senza sessione deve degradare pulitamente
	}
}
