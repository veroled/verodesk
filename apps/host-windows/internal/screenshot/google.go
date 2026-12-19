package screenshot

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Client OAuth di tipo «App desktop», inserito in compilazione dagli script di build (-ldflags -X).
// Per Google il valore "secret" di un'app desktop non è riservato, ma non va comunque nel repository.
var (
	googleClientID     string
	googleClientSecret string
)

// Permesso minimo: il programma vede solo i file che crea lui.
const permessoDrive = "https://www.googleapis.com/auth/drive.file"

const attesaAccesso = 5 * time.Minute

var (
	ErrNonConfigurato = errors.New("client Google non configurato")
	ErrNonCollegato   = errors.New("Google Drive non collegato")
	ErrPermesso       = errors.New("permesso Google negato o revocato")
	ErrSpazio         = errors.New("spazio di Google Drive esaurito")
	ErrRete           = errors.New("rete non disponibile")
	ErrGoogle         = errors.New("risposta inattesa di Google")
)

// indirizziGoogle si cambia solo nei test (e nella build con tag "prova").
type indirizziGoogle struct {
	Autorizza, Token, Revoca, API, Upload string
}

var indirizzi = indirizziGoogle{
	Autorizza: "https://accounts.google.com/o/oauth2/v2/auth",
	Token:     "https://oauth2.googleapis.com/token",
	Revoca:    "https://oauth2.googleapis.com/revoke",
	API:       "https://www.googleapis.com/drive/v3",
	Upload:    "https://www.googleapis.com/upload/drive/v3",
}

// archivio conserva il token di aggiornamento nel deposito protetto del sistema operativo.
type archivio interface {
	Leggi() (string, error) // "" se assente
	Scrivi(token string) error
	Cancella() error
}

type accesso struct {
	id, segreto string
	url         indirizziGoogle
	http        *http.Client
	archivio    archivio

	mu       sync.Mutex
	token    string
	scadenza time.Time
}

func nuovoClientHTTP() *http.Client {
	return &http.Client{Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: 10 * time.Second}).DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 60 * time.Second,
		ForceAttemptHTTP2:     true,
	}}
}

func (a *accesso) Configurato() bool { return a.id != "" }

func (a *accesso) Collegato() bool {
	t, err := a.archivio.Leggi()
	return err == nil && t != ""
}

func casuale(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// Collega apre il consenso Google nel browser e attende il ritorno su 127.0.0.1 (RFC 8252 + PKCE).
func (a *accesso) Collega(ctx context.Context, apri func(string) error, tx func(string) string) error {
	if !a.Configurato() {
		return ErrNonConfigurato
	}
	ctx, annulla := context.WithTimeout(ctx, attesaAccesso)
	defer annulla()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	ritorno := fmt.Sprintf("http://%s/google", ln.Addr())
	stato, verifica := casuale(24), casuale(48)
	impronta := sha256.Sum256([]byte(verifica))

	type esito struct {
		codice string
		err    error
	}
	arrivo := make(chan esito, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /google", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		// Una richiesta senza lo stato giusto non viene da Google: si ignora e si continua ad attendere.
		if q.Get("state") != stato {
			http.Error(w, "state", http.StatusBadRequest)
			return
		}
		e := esito{codice: q.Get("code")}
		testo := tx("pagina_ok")
		if e.codice == "" {
			e.err = ErrPermesso
			if c := q.Get("error"); c != "" && c != "access_denied" {
				e.err = fmt.Errorf("%w: %s", ErrGoogle, codiceBreve(c))
			}
			testo = tx("pagina_no")
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		fmt.Fprintf(w, paginaRitorno, tx("_lang"), tx("_dir"), html.EscapeString(testo))
		select {
		case arrivo <- e:
		default:
		}
	})
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = srv.Serve(ln) }()
	defer func() {
		c, fine := context.WithTimeout(context.Background(), 2*time.Second)
		defer fine()
		_ = srv.Shutdown(c)
	}()

	q := url.Values{
		"client_id":             {a.id},
		"redirect_uri":          {ritorno},
		"response_type":         {"code"},
		"scope":                 {permessoDrive},
		"state":                 {stato},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(impronta[:])},
		"code_challenge_method": {"S256"},
		"access_type":           {"offline"},
		"prompt":                {"consent select_account"},
	}
	if err := apri(a.url.Autorizza + "?" + q.Encode()); err != nil {
		return err
	}

	var e esito
	select {
	case <-ctx.Done():
		return ctx.Err()
	case e = <-arrivo:
	}
	if e.err != nil {
		return e.err
	}
	r, err := a.chiediToken(ctx, url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {e.codice},
		"redirect_uri":  {ritorno},
		"code_verifier": {verifica},
	})
	if err != nil {
		return err
	}
	// Nella schermata di consenso l'utente può togliere la spunta al singolo permesso.
	if r.RefreshToken == "" || !contienePermesso(r.Scope) {
		return ErrPermesso
	}
	if err := a.archivio.Scrivi(r.RefreshToken); err != nil {
		return err
	}
	a.ricorda(r)
	return nil
}

func contienePermesso(scope string) bool {
	for _, s := range strings.Fields(scope) {
		if s == permessoDrive {
			return true
		}
	}
	return false
}

type rispostaToken struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	Scope        string `json:"scope"`
	Error        string `json:"error"`
}

func (a *accesso) chiediToken(ctx context.Context, v url.Values) (*rispostaToken, error) {
	v.Set("client_id", a.id)
	if a.segreto != "" {
		v.Set("client_secret", a.segreto)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.url.Token, strings.NewReader(v.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := a.http.Do(req)
	if err != nil {
		return nil, ErrRete
	}
	defer res.Body.Close()
	var r rispostaToken
	errJSON := json.NewDecoder(limitato(res.Body)).Decode(&r)
	if r.Error == "invalid_grant" {
		return nil, ErrPermesso
	}
	if res.StatusCode != http.StatusOK || errJSON != nil || r.AccessToken == "" {
		return nil, fmt.Errorf("%w: token http %d %s", ErrGoogle, res.StatusCode, codiceBreve(r.Error))
	}
	return &r, nil
}

func (a *accesso) ricorda(r *rispostaToken) {
	a.mu.Lock()
	a.token = r.AccessToken
	a.scadenza = time.Now().Add(time.Duration(r.ExpiresIn)*time.Second - time.Minute)
	a.mu.Unlock()
}

// Token dà un token valido. Se Google ha revocato il consenso, dimentica il collegamento.
func (a *accesso) Token(ctx context.Context, nuovo bool) (string, error) {
	if !a.Configurato() {
		return "", ErrNonConfigurato
	}
	a.mu.Lock()
	t, ok := a.token, time.Now().Before(a.scadenza)
	a.mu.Unlock()
	if t != "" && ok && !nuovo {
		return t, nil
	}
	salvato, err := a.archivio.Leggi()
	if err != nil {
		return "", err
	}
	if salvato == "" {
		return "", ErrNonCollegato
	}
	r, err := a.chiediToken(ctx, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {salvato}})
	if err != nil {
		if errors.Is(err, ErrPermesso) {
			a.dimentica()
		}
		return "", err
	}
	a.ricorda(r)
	return r.AccessToken, nil
}

func (a *accesso) dimentica() {
	_ = a.archivio.Cancella()
	a.mu.Lock()
	a.token, a.scadenza = "", time.Time{}
	a.mu.Unlock()
}

// Scollega toglie il consenso presso Google e cancella il token dal PC, anche senza rete.
func (a *accesso) Scollega(ctx context.Context) error {
	salvato, _ := a.archivio.Leggi()
	a.dimentica()
	if salvato == "" {
		return nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.url.Revoca,
		strings.NewReader(url.Values{"token": {salvato}}.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := a.http.Do(req)
	if err != nil {
		return ErrRete
	}
	_ = res.Body.Close()
	return nil
}

// codiceBreve lascia passare nel registro solo un codice, mai testo libero o token.
func codiceBreve(s string) string {
	if len(s) > 48 {
		s = s[:48]
	}
	return strings.Map(func(r rune) rune {
		if r == '_' || r == '-' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
}

const paginaRitorno = `<!doctype html><html lang="%s" dir="%s"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>VeroDesk</title>
<style>:root{color-scheme:light dark}body{margin:0;min-height:100vh;display:grid;place-items:center;font:17px/1.5 -apple-system,"Segoe UI",sans-serif;background:Canvas;color:CanvasText}p{max-width:26em;padding:24px;text-align:center}</style><p>%s</p></html>`
