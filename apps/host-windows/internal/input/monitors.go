package input

import "sync"

// Monitor descrive uno schermo del PC host, nelle coordinate globali del desktop
// (punti logici su macOS, pixel fisici su Windows per-monitor DPI v2).
type Monitor struct {
	Index   int    `json:"index"`
	Name    string `json:"name"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	Primary bool   `json:"primary"`
	// Solo Windows: adattatore DXGI e output_idx usati da ddagrab (Adapter 0 = cattura GPU diretta).
	Adapter int `json:"-"`
	Output  int `json:"-"`
}

var (
	activeMu  sync.RWMutex
	activeMon *Monitor
)

// SetActiveMonitor imposta il monitor su cui vengono mappate le coordinate normalizzate del mouse.
// nil = monitor principale (comportamento storico).
func SetActiveMonitor(m *Monitor) {
	activeMu.Lock()
	defer activeMu.Unlock()
	if m == nil || m.Width <= 0 || m.Height <= 0 {
		activeMon = nil
		return
	}
	cp := *m
	activeMon = &cp
}

// ActiveMonitor restituisce una copia del monitor attivo (nil = principale).
func ActiveMonitor() *Monitor {
	activeMu.RLock()
	defer activeMu.RUnlock()
	if activeMon == nil {
		return nil
	}
	cp := *activeMon
	return &cp
}

// FindMonitor cerca il monitor con l'indice dato nell'elenco corrente.
func FindMonitor(list []Monitor, index int) *Monitor {
	for i := range list {
		if list[i].Index == index {
			m := list[i]
			return &m
		}
	}
	return nil
}

// mapToRect converte coordinate normalizzate 0..1 nel punto globale del rettangolo indicato.
func mapToRect(x, y float64, rx, ry, rw, rh int) (float64, float64) {
	if rw < 1 {
		rw = 1
	}
	if rh < 1 {
		rh = 1
	}
	return float64(rx) + clamp01(x)*float64(rw-1), float64(ry) + clamp01(y)*float64(rh-1)
}
