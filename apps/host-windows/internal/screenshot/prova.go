//go:build prova

package screenshot

import "os"

// Solo per la build di prova (-tags prova): punta a un finto Google locale. Mai nelle versioni distribuite.
func init() {
	if b := os.Getenv("VERODESK_PROVA_GOOGLE"); b != "" {
		indirizzi = indirizziGoogle{b + "/auth", b + "/token", b + "/revoke", b + "/drive/v3", b + "/upload/drive/v3"}
		googleClientID, googleClientSecret = "prova", "prova"
	}
	nomeArchivio = "VeroDesk Screenshot (prova)"
	if d := os.Getenv("VERODESK_PROVA_IMMAGINI"); d != "" {
		cartellaImmaginiProva = d
	}
}
