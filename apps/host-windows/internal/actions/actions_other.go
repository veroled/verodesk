//go:build !windows && !darwin

package actions

import "fmt"

func executePlatform(action string) (string, error) {
	return "", fmt.Errorf("azioni rapide non supportate su questo sistema operativo")
}
