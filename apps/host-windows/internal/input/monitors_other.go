//go:build !windows && !darwin

package input

// ListMonitors su piattaforme non supportate restituisce un elenco vuoto.
func ListMonitors() []Monitor { return nil }

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
