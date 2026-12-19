package screenshot

// Nome della voce nel deposito protetto; la build di prova ne usa un altro per non toccare quello vero.
var nomeArchivio = "VeroDesk Screenshot"

var cartellaImmaginiProva string

func cartellaImmagini() string {
	if cartellaImmaginiProva != "" {
		return cartellaImmaginiProva
	}
	return cartellaImmaginiSistema()
}
