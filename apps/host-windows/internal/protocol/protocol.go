package protocol

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
)

// HostVersion identifica la release corrente di VeroDesk Host (Windows/macOS).
const HostVersion = "0.5.0"

// NormalizeCode estrae esattamente 9 cifre dal codice VeroDesk.
func NormalizeCode(raw string) (string, bool) {
	var b strings.Builder
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	s := b.String()
	if len(s) != 9 {
		return "", false
	}
	return s, true
}

// FormatCode trasforma "482917305" in "482-917-305".
func FormatCode(code string) string {
	n, ok := NormalizeCode(code)
	if !ok {
		return code
	}
	return fmt.Sprintf("%s-%s-%s", n[0:3], n[3:6], n[6:9])
}

// GenerateCode crea un ID VeroDesk casuale a 9 cifre (prima cifra 1..9).
func GenerateCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(900_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%09d", 100_000_000+n.Int64()), nil
}

// LoadOrCreateHostCode carica o genera un ID persistente in %LOCALAPPDATA%\VeroDesk\host_id.txt.
func LoadOrCreateHostCode() (string, error) {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		var err error
		base, err = os.UserConfigDir()
		if err != nil {
			return GenerateCode()
		}
	}
	dir := filepath.Join(base, "VeroDesk")
	file := filepath.Join(dir, "host_id.txt")
	if data, err := os.ReadFile(file); err == nil {
		if norm, ok := NormalizeCode(string(data)); ok {
			return norm, nil
		}
	}
	code, err := GenerateCode()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err == nil {
		_ = os.WriteFile(file, []byte(code+"\n"), 0o600)
	}
	return code, nil
}

// SignalMessage rappresenta un messaggio JSON scambiato sul WebSocket di signaling.
type SignalMessage struct {
	Type          string          `json:"type"`
	Peer          string          `json:"peer,omitempty"`
	PIN           string          `json:"pin,omitempty"`
	ViewerID      string          `json:"viewerId,omitempty"`
	ViewerName    string          `json:"viewerName,omitempty"`
	RequesterName string          `json:"requesterName,omitempty"`
	Reason        string          `json:"reason,omitempty"`
	SDP           string          `json:"sdp,omitempty"`
	Candidate     json.RawMessage `json:"candidate,omitempty"`
	HostName             string          `json:"hostName,omitempty"`
	OS                   string          `json:"os,omitempty"`
	Version              string          `json:"version,omitempty"`
	Width                int             `json:"width,omitempty"`
	Height               int             `json:"height,omitempty"`
	Encoder              string          `json:"encoder,omitempty"`
	FPS                  int             `json:"fps,omitempty"`
	AccessibilityMissing bool            `json:"accessibilityMissing,omitempty"`
	MAC                  string          `json:"mac,omitempty"`
	Broadcast            string          `json:"broadcast,omitempty"`
}

// ControlMessage rappresenta un evento di controllo ricevuto via WebRTC DataChannel.
type ControlMessage struct {
	Type    string  `json:"type"`
	X       float64 `json:"x,omitempty"`
	Y       float64 `json:"y,omitempty"`
	Button  int     `json:"button,omitempty"`
	DeltaX  float64 `json:"deltaX,omitempty"`
	DeltaY  float64 `json:"deltaY,omitempty"`
	Code    string  `json:"code,omitempty"`
	Text    string  `json:"text,omitempty"`
	Preset  string  `json:"preset,omitempty"`
	Enabled bool    `json:"enabled,omitempty"`
	Filter  string  `json:"filter,omitempty"`
	Hours   int     `json:"hours,omitempty"`
	Action  string  `json:"action,omitempty"`
	Monitor int     `json:"monitor,omitempty"`
}

