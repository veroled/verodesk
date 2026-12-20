package wol

import (
	"encoding/hex"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

// Info descrive lo stato reale di predisposizione Wake-on-LAN del PC/Mac host.
type Info struct {
	MAC                 string   `json:"mac,omitempty"`
	AdapterName         string   `json:"adapterName,omitempty"`
	IsEthernet          bool     `json:"isEthernet"`
	NICWolEnabled       *bool    `json:"nicWolEnabled,omitempty"`
	ULPDisabled         *bool    `json:"ulpDisabled,omitempty"`
	EEEDisabled         *bool    `json:"eeeDisabled,omitempty"`
	FastStartupDisabled *bool    `json:"fastStartupDisabled,omitempty"`
	BoardVendor         string   `json:"boardVendor,omitempty"`
	BoardModel          string   `json:"boardModel,omitempty"`
	BIOSHint            string   `json:"biosHint,omitempty"`
	Ready               bool     `json:"ready"`
	Issues              []string `json:"issues,omitempty"`
}

// NormalizeMAC normalizza un indirizzo MAC in formato AA:BB:CC:DD:EE:FF.
func NormalizeMAC(raw string) (string, bool) {
	var b strings.Builder
	for _, r := range raw {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F') {
			b.WriteRune(r)
		}
	}
	s := strings.ToUpper(b.String())
	if len(s) != 12 {
		return "", false
	}
	return fmt.Sprintf("%s:%s:%s:%s:%s:%s", s[0:2], s[2:4], s[4:6], s[6:8], s[8:10], s[10:12]), true
}

// BuildMagicPacket genera un pacchetto Wake-on-LAN standard da 102 byte (6x0xFF + 16xMAC).
func BuildMagicPacket(mac string) ([]byte, error) {
	norm, ok := NormalizeMAC(mac)
	if !ok {
		return nil, fmt.Errorf("MAC address non valido: %q", mac)
	}
	rawHex := strings.ReplaceAll(norm, ":", "")
	macBytes, err := hex.DecodeString(rawHex)
	if err != nil || len(macBytes) != 6 {
		return nil, fmt.Errorf("decodifica MAC fallita")
	}
	pkt := make([]byte, 6+16*6)
	for i := 0; i < 6; i++ {
		pkt[i] = 0xFF
	}
	for i := 0; i < 16; i++ {
		copy(pkt[6+i*6:], macBytes)
	}
	return pkt, nil
}

// collectBroadcastTargets raccoglie 255.255.255.255 + tutti gli indirizzi broadcast delle subnet IPv4 locali.
func collectBroadcastTargets(extra string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(addr string) {
		addr = strings.TrimSpace(addr)
		if addr == "" || seen[addr] {
			return
		}
		if net.ParseIP(addr) == nil {
			return
		}
		seen[addr] = true
		out = append(out, addr)
	}

	add("255.255.255.255")
	add(extra)

	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			addrs, err := iface.Addrs()
			if err != nil {
				continue
			}
			for _, a := range addrs {
				ipnet, ok := a.(*net.IPNet)
				if !ok {
					continue
				}
				ip4 := ipnet.IP.To4()
				mask := ipnet.Mask
				if ip4 == nil || len(mask) != 4 {
					continue
				}
				bcast := make(net.IP, 4)
				for i := 0; i < 4; i++ {
					bcast[i] = ip4[i] | ^mask[i]
				}
				add(bcast.String())
			}
		}
	}
	return out
}

// SendMagicPacket invia il Magic Packet UDP (porta 9 e 7) su tutti i broadcast IPv4 locali.
func SendMagicPacket(mac string, extraBroadcast string) (int, error) {
	pkt, err := BuildMagicPacket(mac)
	if err != nil {
		return 0, err
	}
	targets := collectBroadcastTargets(extraBroadcast)
	sent := 0
	var lastErr error
	for _, target := range targets {
		for _, port := range []int{9, 7} {
			raddr, err := net.ResolveUDPAddr("udp4", fmt.Sprintf("%s:%d", target, port))
			if err != nil {
				lastErr = err
				continue
			}
			conn, err := net.DialUDP("udp4", nil, raddr)
			if err != nil {
				lastErr = err
				continue
			}
			_, werr := conn.Write(pkt)
			_ = conn.Close()
			if werr != nil {
				lastErr = werr
				continue
			}
			sent++
		}
	}
	if sent == 0 && lastErr != nil {
		return 0, lastErr
	}
	return sent, nil
}

// firstPhysicalMAC legge il miglior indirizzo MAC attivo dalle interfacce Go come fallback universale.
func firstPhysicalMAC() (string, string, bool) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return "", "", false
	}
	var bestMAC, bestName string
	var bestEth bool
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		mac, ok := NormalizeMAC(iface.HardwareAddr.String())
		if !ok || mac == "00:00:00:00:00:00" {
			continue
		}
		lower := strings.ToLower(iface.Name)
		if strings.Contains(lower, "utun") || strings.Contains(lower, "tailscale") ||
			strings.Contains(lower, "vethernet") || strings.Contains(lower, "docker") ||
			strings.Contains(lower, "vmware") || strings.Contains(lower, "virtual") ||
			strings.Contains(lower, "bridge") || strings.Contains(lower, "awdl") ||
			strings.Contains(lower, "llw") {
			continue
		}
		addrs, _ := iface.Addrs()
		hasIPv4 := false
		for _, a := range addrs {
			if ipnet, ok := a.(*net.IPNet); ok && ipnet.IP.To4() != nil {
				hasIPv4 = true
				break
			}
		}
		if !hasIPv4 {
			continue
		}
		isEth := strings.Contains(lower, "eth") || strings.Contains(lower, "en0") || strings.Contains(lower, "lan")
		if bestMAC == "" || (isEth && !bestEth) {
			bestMAC = mac
			bestName = iface.Name
			bestEth = isEth
		}
	}
	return bestMAC, bestName, bestEth
}

// biosHintForVendor restituisce il tasto e il percorso BIOS semplificato in base alla marca della scheda madre.
func biosHintForVendor(vendor string) string {
	v := strings.ToLower(vendor)
	switch {
	case strings.Contains(v, "asus"):
		return "ASUS: premi Canc o F2 all'avvio -> F7 (Avanzate) -> Configurazione APM -> Accensione da PCI-E = Abilitato (ErP = Disabilitato)."
	case strings.Contains(v, "gigabyte"):
		return "Gigabyte / AORUS: premi Canc all'avvio -> Impostazioni -> Alimentazione (Power) -> Wake on LAN = Abilitato ed ErP = Disabilitato."
	case strings.Contains(v, "msi") || strings.Contains(v, "micro-star"):
		return "MSI: premi Canc all'avvio -> Impostazioni -> Avanzate -> Eventi di riattivazione -> Ripristina da PCI-E = Abilitato (ErP = Disabilitato)."
	case strings.Contains(v, "asrock"):
		return "ASRock: premi F2 o Canc all'avvio -> Avanzate -> Configurazione ACPI -> Accensione dispositivi PCI = Abilitato (Deep Sleep = Disabilitato)."
	case strings.Contains(v, "dell"):
		return "Dell: premi F2 all'avvio -> Gestione alimentazione -> Wake on LAN = Solo LAN (Deep Sleep Control = Disabilitato)."
	case strings.Contains(v, "hp") || strings.Contains(v, "hewlett"):
		return "HP: premi F10 all'avvio -> Avanzate -> Alimentazione -> Wake on LAN = Abilitato (Deep Sleep = Disabilitato)."
	case strings.Contains(v, "lenovo"):
		return "Lenovo: premi F1 o F2 all'avvio -> Alimentazione -> Wake on LAN = Primario / Abilitato (ErP = Disabilitato)."
	case strings.Contains(v, "apple"):
		return "macOS: Impostazioni di Sistema -> Energia / Batteria -> Opzioni -> Attiva «Risveglia per accesso di rete»."
	default:
		return "Premi Canc o F2 all'accensione -> sezione Power / Alimentazione / APM -> abilita Wake on LAN (o Power On By PCI-E) e disabilita ErP / Deep Sleep."
	}
}

var (
	cacheMu     sync.Mutex
	cachedInfo  Info
	cachedAt    time.Time
)

// DetectCached restituisce lo stato WoL locale aggiornandolo al massimo ogni 60 secondi.
func DetectCached() Info {
	cacheMu.Lock()
	if !cachedAt.IsZero() && time.Since(cachedAt) < 60*time.Second {
		out := cachedInfo
		cacheMu.Unlock()
		return out
	}
	cacheMu.Unlock()

	fresh := detectPlatform()
	cacheMu.Lock()
	cachedInfo = fresh
	cachedAt = time.Now()
	cacheMu.Unlock()
	return fresh
}
