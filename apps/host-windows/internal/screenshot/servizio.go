// Package screenshot cattura lo schermo locale con una scorciatoia e lo salva nel Google Drive
// dell'utente. Immagini e token vanno dal PC a Google: non passano mai dai server VeroDesk.
package screenshot

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var (
	errAnnullata       = errors.New("cattura annullata")
	errPermessoSchermo = errors.New("registrazione schermo non consentita")
)

type voceMenu struct {
	ID     string `json:"id"` // "" = separatore
	Testo  string `json:"testo,omitempty"`
	Attiva bool   `json:"attiva"`
}

const (
	avvisoOK     = "ok"
	avvisoAttesa = "attesa"
	avvisoErrore = "errore"
)

// piattaforma è ciò che cambia tra macOS e Windows. Ogni metodo è chiamabile da più goroutine.
type piattaforma interface {
	// Avvia mostra l'icona, attiva le scorciatoie e chiama evento(id) a ogni comando.
	// Restituisce la lingua del sistema e le scorciatoie già occupate da altri programmi.
	Avvia(ctx context.Context, evento func(id string)) (lingua string, occupate []string, err error)
	Menu(voci []voceMenu)
	Avviso(esito, titolo, testo string)
	Cattura(zona bool, percorso string) error
	// CopiaImmagine restituisce il numero di versione degli appunti dopo la copia.
	CopiaImmagine(percorso string) (int64, error)
	// CopiaTesto con versione >= 0 copia solo se gli appunti non sono cambiati da allora.
	CopiaTesto(testo string, versione int64) (bool, error)
	ApriLink(link string) error
	ApriCartella(percorso string) error
	// Fine si chiude se l'interfaccia si interrompe da sola.
	Fine() <-chan struct{}
}

type servizio struct {
	p        piattaforma
	accesso  *accesso
	drive    *drive
	cartella string // immagini non ancora su Drive
	lingua   string

	cattura sync.Mutex // una cattura alla volta
	ripresa sync.Mutex // un solo invio delle immagini in attesa

	mu         sync.Mutex
	inCorso    map[string]bool
	ultimoLink string
	annullaLog context.CancelFunc // accesso Google in attesa nel browser
	accessoN   int
	invii      sync.WaitGroup
}

// Avvia tiene attiva la funzione finché ctx non finisce. cartellaDati contiene il token su Windows.
func Avvia(ctx context.Context, cartellaDati string) error {
	p, err := nuovaPiattaforma()
	if err != nil {
		return err
	}
	a := &accesso{id: googleClientID, segreto: googleClientSecret, url: indirizzi, http: nuovoClientHTTP(), archivio: nuovoArchivio(cartellaDati)}
	s := &servizio{p: p, accesso: a, drive: &drive{a}, cartella: filepath.Join(cartellaImmagini(), "VeroDesk")}
	return s.esegui(ctx)
}

func (s *servizio) esegui(ctx context.Context) error {
	s.inCorso = map[string]bool{}
	eventi := make(chan string, 8)
	lingua, occupate, err := s.p.Avvia(ctx, func(id string) {
		select {
		case eventi <- id:
		default: // una raffica di tasti non mette in coda catture
		}
	})
	if err != nil {
		return err
	}
	s.lingua = linguaSupportata(lingua)
	log.Printf("[screenshot] Attivo (lingua=%s, scorciatoie occupate=%v)", s.lingua, occupate)
	s.aggiornaMenu()
	if len(occupate) > 0 {
		s.p.Avviso(avvisoErrore, s.t("tasti_occupati"), strings.Join(occupate, " · "))
	}
	for {
		select {
		case <-ctx.Done():
			s.invii.Wait()
			return nil
		case <-s.p.Fine():
			s.invii.Wait()
			if ctx.Err() != nil {
				return nil
			}
			return errors.New("interfaccia screenshot interrotta")
		case id := <-eventi:
			go s.comando(ctx, id)
		}
	}
}

func (s *servizio) t(chiave string) string { return testo(s.lingua, chiave) }

func (s *servizio) comando(ctx context.Context, id string) {
	switch id {
	case "schermo":
		s.scatta(ctx, false)
	case "zona":
		s.scatta(ctx, true)
	case "collega":
		s.collega(ctx)
	case "scollega":
		c, fine := context.WithTimeout(ctx, 15*time.Second)
		defer fine()
		err := s.accesso.Scollega(c)
		s.aggiornaMenu()
		if err != nil {
			s.p.Avviso(avvisoErrore, s.t("scollegato"), s.t("scollegato_rete"))
		} else {
			s.p.Avviso(avvisoOK, s.t("scollegato"), "")
		}
	case "attesa":
		s.inviaInAttesa(ctx)
	case "link":
		s.mu.Lock()
		link := s.ultimoLink
		s.mu.Unlock()
		if link != "" {
			if ok, _ := s.p.CopiaTesto(link, -1); ok {
				s.p.Avviso(avvisoOK, s.t("link_copiato"), "")
			}
		}
	case "drive":
		c, fine := context.WithTimeout(ctx, 30*time.Second)
		defer fine()
		f, err := s.drive.Cartella(c)
		if err != nil {
			s.avvisaErrore(err, s.t("drive_no"), false)
			return
		}
		_ = s.p.ApriLink(f.Link)
	case "locale":
		if err := os.MkdirAll(s.cartella, 0o700); err == nil {
			_ = s.p.ApriCartella(s.cartella)
		}
	}
}

func (s *servizio) scatta(ctx context.Context, zona bool) {
	if !s.cattura.TryLock() {
		return
	}
	nome, versione, err := s.catturaLocale(zona)
	s.cattura.Unlock()
	if err != nil {
		switch {
		case errors.Is(err, errAnnullata):
		case errors.Is(err, errPermessoSchermo):
			s.p.Avviso(avvisoErrore, s.t("schermo_no"), s.t("schermo_no_aiuto"))
		default:
			log.Printf("[screenshot] Cattura non riuscita: %v", err)
			s.p.Avviso(avvisoErrore, s.t("cattura_no"), "")
		}
		return
	}
	defer s.libera(nome)
	copiata := s.t("copiata")
	if versione < 0 {
		copiata = s.t("appunti_no")
	}
	if !s.accesso.Configurato() || !s.accesso.Collegato() {
		s.p.Avviso(avvisoOK, copiata, s.t("senza_drive"))
		s.aggiornaMenu()
		return
	}
	s.p.Avviso(avvisoAttesa, s.t("invio"), copiata)
	link, err := s.invia(ctx, nome, false)
	if err != nil {
		s.avvisaErrore(err, s.t("invio_no"), true)
		return
	}
	s.mu.Lock()
	s.ultimoLink = link
	s.mu.Unlock()
	sostituito := false
	if versione >= 0 {
		sostituito, _ = s.p.CopiaTesto(link, versione)
	}
	s.aggiornaMenu()
	if sostituito {
		s.p.Avviso(avvisoOK, s.t("link_copiato"), s.t("link_privato"))
	} else {
		// Nel frattempo l'utente ha copiato altro: non glielo si cancella.
		s.p.Avviso(avvisoOK, s.t("inviata"), s.t("link_menu"))
	}
}

// catturaLocale salva prima il file, poi lo copia: da qui in avanti l'immagine non si perde più.
func (s *servizio) catturaLocale(zona bool) (nome string, versione int64, err error) {
	if err := os.MkdirAll(s.cartella, 0o700); err != nil {
		return "", -1, err
	}
	nome = strings.Replace(time.Now().Format("VeroDesk 2006-01-02 15-04-05.000"), ".", "-", 1) + ".png"
	s.mu.Lock()
	s.inCorso[nome] = true
	s.mu.Unlock()
	percorso := filepath.Join(s.cartella, nome)
	if err := s.p.Cattura(zona, percorso); err != nil {
		s.libera(nome)
		return "", -1, err
	}
	versione, err = s.p.CopiaImmagine(percorso)
	if err != nil {
		log.Printf("[screenshot] Appunti non disponibili: %v", err)
		versione = -1
	}
	return nome, versione, nil
}

func (s *servizio) libera(nome string) {
	s.mu.Lock()
	delete(s.inCorso, nome)
	s.mu.Unlock()
	s.aggiornaMenu()
}

// invia carica un'immagine e ne toglie la copia locale solo quando Google ha confermato.
func (s *servizio) invia(ctx context.Context, nome string, ripresa bool) (string, error) {
	s.invii.Add(1)
	defer s.invii.Done()
	percorso := filepath.Join(s.cartella, nome)
	png, err := os.ReadFile(percorso)
	if err != nil {
		return "", err
	}
	c, fine := context.WithTimeout(ctx, 2*time.Minute)
	defer fine()
	link, err := s.drive.Carica(c, nome, png, ripresa)
	if err != nil {
		log.Printf("[screenshot] Invio a Drive non riuscito: %v", err)
		return "", err
	}
	if err := os.Remove(percorso); err != nil {
		log.Printf("[screenshot] Copia locale non rimossa: %v", err)
	}
	return link, nil
}

func (s *servizio) avvisaErrore(err error, titolo string, salvata bool) {
	perche := s.t("err_google")
	switch {
	case errors.Is(err, ErrRete), errors.Is(err, context.DeadlineExceeded):
		perche = s.t("err_rete")
	case errors.Is(err, ErrPermesso), errors.Is(err, ErrNonCollegato):
		perche = s.t("err_permesso")
	case errors.Is(err, ErrSpazio):
		perche = s.t("err_spazio")
	}
	if salvata {
		perche += " " + s.t("salvata")
	}
	s.aggiornaMenu()
	s.p.Avviso(avvisoErrore, titolo, perche)
}

func (s *servizio) collega(ctx context.Context) {
	if !s.accesso.Configurato() {
		s.p.Avviso(avvisoErrore, s.t("non_configurato"), "")
		return
	}
	// Un secondo clic riparte da capo: la pagina del browser può essere stata chiusa.
	c, annulla := context.WithCancel(ctx)
	defer annulla()
	s.mu.Lock()
	if s.annullaLog != nil {
		s.annullaLog()
	}
	s.accessoN++
	mio := s.accessoN
	s.annullaLog = annulla
	s.mu.Unlock()

	err := s.accesso.Collega(c, s.p.ApriLink, s.t)

	s.mu.Lock()
	superato := mio != s.accessoN
	s.mu.Unlock()
	if superato || ctx.Err() != nil {
		return
	}
	s.aggiornaMenu()
	switch {
	case err == nil:
		s.p.Avviso(avvisoOK, s.t("collegato"), s.t("collegato_aiuto"))
	case errors.Is(err, ErrPermesso):
		s.p.Avviso(avvisoErrore, s.t("negato"), s.t("negato_aiuto"))
	case errors.Is(err, context.DeadlineExceeded):
		s.p.Avviso(avvisoErrore, s.t("collega_no"), s.t("err_tempo"))
	default:
		log.Printf("[screenshot] Accesso Google non riuscito: %v", err)
		s.avvisaErrore(err, s.t("collega_no"), false)
	}
}

func (s *servizio) inAttesa() []string {
	voci, err := os.ReadDir(s.cartella)
	if err != nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var nomi []string
	for _, v := range voci {
		n := v.Name()
		if v.Type().IsRegular() && strings.HasPrefix(n, "VeroDesk ") && strings.HasSuffix(n, ".png") && !s.inCorso[n] {
			nomi = append(nomi, n)
		}
	}
	return nomi
}

func (s *servizio) inviaInAttesa(ctx context.Context) {
	if !s.ripresa.TryLock() {
		return
	}
	defer s.ripresa.Unlock()
	fatte := 0
	for _, n := range s.inAttesa() {
		if _, err := s.invia(ctx, n, true); err != nil {
			s.avvisaErrore(err, s.t("invio_no"), true)
			return
		}
		fatte++
	}
	s.aggiornaMenu()
	if fatte > 0 {
		s.p.Avviso(avvisoOK, s.t("inviate"), fmt.Sprint(fatte))
	}
}

func (s *servizio) aggiornaMenu() {
	collegato := s.accesso.Configurato() && s.accesso.Collegato()
	voci := []voceMenu{
		{ID: "schermo", Testo: s.t("m_schermo"), Attiva: true},
		{ID: "zona", Testo: s.t("m_zona"), Attiva: true},
		{},
	}
	s.mu.Lock()
	link := s.ultimoLink != ""
	s.mu.Unlock()
	if link {
		voci = append(voci, voceMenu{ID: "link", Testo: s.t("m_link"), Attiva: true})
	}
	n := len(s.inAttesa())
	if n > 0 {
		if collegato {
			voci = append(voci, voceMenu{ID: "attesa", Testo: fmt.Sprintf("%s (%d)", s.t("m_attesa"), n), Attiva: true})
		}
		voci = append(voci, voceMenu{ID: "locale", Testo: s.t("m_locale"), Attiva: true})
	}
	if collegato {
		voci = append(voci,
			voceMenu{ID: "drive", Testo: s.t("m_drive"), Attiva: true},
			voceMenu{},
			voceMenu{ID: "scollega", Testo: s.t("m_scollega"), Attiva: true})
	} else {
		voci = append(voci, voceMenu{ID: "collega", Testo: s.t("m_collega"), Attiva: s.accesso.Configurato()})
	}
	s.p.Menu(voci)
}
