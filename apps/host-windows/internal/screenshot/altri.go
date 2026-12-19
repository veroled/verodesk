//go:build !windows && !darwin

package screenshot

import "errors"

func nuovaPiattaforma() (piattaforma, error) {
	return nil, errors.New("screenshot disponibile solo su Windows e macOS")
}

type senzaArchivio struct{}

func (senzaArchivio) Leggi() (string, error) { return "", nil }
func (senzaArchivio) Scrivi(string) error    { return errors.New("archivio non disponibile") }
func (senzaArchivio) Cancella() error        { return nil }

func nuovoArchivio(string) archivio   { return senzaArchivio{} }
func cartellaImmaginiSistema() string { return "" }
