//go:build !windows && !darwin

package events

import "fmt"

func collectPlatformEvents(filter string, hours int) ([]Entry, error) {
	return nil, fmt.Errorf("registro eventi non ancora supportato su questo sistema operativo")
}
