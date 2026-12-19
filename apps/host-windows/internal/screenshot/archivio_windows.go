//go:build windows

package screenshot

import (
	"errors"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

// fileProtetto cifra il token con DPAPI: si apre solo con lo stesso utente Windows sullo stesso PC.
type fileProtetto struct{ percorso string }

func nuovoArchivio(cartella string) archivio {
	return fileProtetto{filepath.Join(cartella, "google-drive.dat")}
}

func (f fileProtetto) Leggi() (string, error) {
	b, err := os.ReadFile(f.percorso)
	if errors.Is(err, os.ErrNotExist) || err == nil && len(b) == 0 {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	in := windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
	var out windows.DataBlob
	if err := windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out); err != nil {
		return "", err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return string(unsafe.Slice(out.Data, out.Size)), nil
}

func (f fileProtetto) Scrivi(token string) error {
	b := []byte(token)
	in := windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
	var out windows.DataBlob
	if err := windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out); err != nil {
		return err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	if err := os.MkdirAll(filepath.Dir(f.percorso), 0o700); err != nil {
		return err
	}
	return os.WriteFile(f.percorso, unsafe.Slice(out.Data, out.Size), 0o600)
}

func (f fileProtetto) Cancella() error {
	if err := os.Remove(f.percorso); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func cartellaImmaginiSistema() string {
	if p, err := windows.KnownFolderPath(windows.FOLDERID_Pictures, 0); err == nil {
		return p
	}
	casa, _ := os.UserHomeDir()
	return filepath.Join(casa, "Pictures")
}
