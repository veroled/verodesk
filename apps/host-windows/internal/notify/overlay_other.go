//go:build !windows && !darwin

package notify

import "time"

type noopOverlay struct{}

func newPlatformOverlay() SessionOverlay { return &noopOverlay{} }
func (n *noopOverlay) Start(func())      {}
func (n *noopOverlay) Stop()             {}
func (n *noopOverlay) SetPrivacyCurtain(bool) bool {
	return false
}

func requestPlatformConsent(string, time.Duration) ConsentDecision { return ConsentDeny }
