package screenshot

import (
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// fintoGoogle imita accesso e Drive quanto basta: rifiuta le richieste che Google rifiuterebbe.
type fintoGoogle struct {
	mu        sync.Mutex
	base      string
	nega      bool   // l'utente preme «Annulla»
	senzaOK   bool   // l'utente toglie la spunta al permesso
	revocato  bool   // consenso tolto da myaccount.google.com
	errore    string // motivo da restituire all'invio
	perdi     bool   // l'immagine arriva ma la risposta si perde
	scaduto   bool   // il primo token risulta scaduto
	sfida     string
	richieste []string
	cartelle  int
	file      map[string][]byte
	inArrivo  string
	revoche   int
}

const pngFinto = "\x89PNG\r\n\x1a\nimmagine"

func (g *fintoGoogle) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.richieste = append(g.richieste, r.Method+" "+r.URL.Path)
	js := func(stato int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(stato)
		_ = json.NewEncoder(w).Encode(v)
	}
	switch r.URL.Path {
	case "/auth":
		q := r.URL.Query()
		if q.Get("scope") != permessoDrive || q.Get("access_type") != "offline" || q.Get("code_challenge_method") != "S256" ||
			!strings.HasPrefix(q.Get("redirect_uri"), "http://127.0.0.1:") {
			http.Error(w, "richiesta non valida", 400)
			return
		}
		g.sfida = q.Get("code_challenge")
		v := url.Values{"state": {q.Get("state")}}
		if g.nega {
			v.Set("error", "access_denied")
		} else {
			v.Set("code", "codice")
		}
		http.Redirect(w, r, q.Get("redirect_uri")+"?"+v.Encode(), http.StatusFound)
		return
	case "/token":
		_ = r.ParseForm()
		if r.Form.Get("grant_type") == "authorization_code" {
			h := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
			if base64.RawURLEncoding.EncodeToString(h[:]) != g.sfida || r.Form.Get("code") != "codice" {
				js(400, map[string]string{"error": "invalid_grant"})
				return
			}
			g.revocato = false
			scope := permessoDrive
			if g.senzaOK {
				scope = ""
			}
			js(200, map[string]any{"access_token": "acc", "refresh_token": "rinnovo", "expires_in": 3600, "scope": scope})
			return
		}
		if g.revocato || r.Form.Get("refresh_token") != "rinnovo" {
			js(400, map[string]string{"error": "invalid_grant"})
			return
		}
		g.scaduto = false
		js(200, map[string]any{"access_token": "acc", "expires_in": 3600})
		return
	case "/revoke":
		g.revoche++
		return
	}
	if r.Header.Get("Authorization") != "Bearer acc" || g.scaduto {
		js(401, map[string]any{})
		return
	}
	corpo, _ := io.ReadAll(r.Body)
	switch {
	case strings.Contains(r.URL.Path, "/permissions"):
		js(500, nil)
	case r.Method == "GET" && r.URL.Path == "/drive/v3/files":
		q := r.URL.Query().Get("q")
		trovati := []map[string]string{}
		if strings.Contains(q, "appProperties has") {
			if g.cartelle > 0 {
				trovati = append(trovati, map[string]string{"id": "cart", "webViewLink": "https://drive.google.com/cart"})
			}
		} else {
			for n, b := range g.file {
				if strings.Contains(q, "name='"+n+"'") {
					m := md5.Sum(b)
					trovati = append(trovati, map[string]string{"id": "f", "webViewLink": link(n), "md5Checksum": hex.EncodeToString(m[:])})
				}
			}
		}
		js(200, map[string]any{"files": trovati})
	case r.Method == "POST" && r.URL.Path == "/drive/v3/files":
		g.cartelle++
		js(200, map[string]string{"id": "cart", "webViewLink": "https://drive.google.com/cart"})
	case r.Method == "POST" && r.URL.Path == "/upload/drive/v3/files":
		if g.errore != "" {
			js(403, map[string]any{"error": map[string]any{"errors": []map[string]string{{"reason": g.errore}}}})
			return
		}
		var m struct {
			Name    string
			Parents []string
		}
		_ = json.Unmarshal(corpo, &m)
		if len(m.Parents) != 1 || m.Parents[0] != "cart" {
			js(400, nil)
			return
		}
		g.inArrivo = m.Name
		w.Header().Set("Location", g.base+"/invio")
	case r.Method == "PUT" && r.URL.Path == "/invio":
		g.file[g.inArrivo] = corpo
		if g.perdi {
			g.perdi = false
			panic(http.ErrAbortHandler)
		}
		js(200, map[string]string{"id": "f", "webViewLink": link(g.inArrivo)})
	default:
		http.NotFound(w, r)
	}
}

func link(n string) string { return "https://drive.google.com/file/" + url.PathEscape(n) }

type memoria struct {
	mu sync.Mutex
	t  string
}

func (m *memoria) Leggi() (string, error) { m.mu.Lock(); defer m.mu.Unlock(); return m.t, nil }
func (m *memoria) Scrivi(t string) error  { m.mu.Lock(); defer m.mu.Unlock(); m.t = t; return nil }
func (m *memoria) Cancella() error        { return m.Scrivi("") }

type fintaUI struct {
	mu       sync.Mutex
	appunti  string
	versione int64
	avvisi   []string
	voci     []voceMenu
	cattura  error
	dopo     func() // eseguita subito dopo la copia dell'immagine
}

func (u *fintaUI) Avvia(context.Context, func(string)) (string, []string, error) {
	return "it-IT", nil, nil
}
func (u *fintaUI) Menu(v []voceMenu) { u.mu.Lock(); u.voci = v; u.mu.Unlock() }
func (u *fintaUI) Avviso(e, t, x string) {
	u.mu.Lock()
	u.avvisi = append(u.avvisi, e+"|"+t+"|"+x)
	u.mu.Unlock()
}
func (u *fintaUI) Cattura(_ bool, p string) error {
	if u.cattura != nil {
		return u.cattura
	}
	return os.WriteFile(p, []byte(pngFinto), 0o600)
}
func (u *fintaUI) copia(s string) int64 {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.versione++
	u.appunti = s
	return u.versione
}
func (u *fintaUI) CopiaImmagine(string) (int64, error) {
	v := u.copia("IMMAGINE")
	if u.dopo != nil {
		u.dopo()
	}
	return v, nil
}
func (u *fintaUI) CopiaTesto(s string, v int64) (bool, error) {
	u.mu.Lock()
	ok := v < 0 || v == u.versione
	u.mu.Unlock()
	if ok {
		u.copia(s)
	}
	return ok, nil
}

// ApriLink fa la parte del browser: segue il consenso fino al ritorno su 127.0.0.1.
func (u *fintaUI) ApriLink(l string) error {
	go func() {
		if r, err := http.Get(l); err == nil {
			_ = r.Body.Close()
		}
	}()
	return nil
}
func (u *fintaUI) ApriCartella(string) error { return nil }
func (u *fintaUI) Fine() <-chan struct{}     { return nil }
func (u *fintaUI) ultimo() string {
	u.mu.Lock()
	defer u.mu.Unlock()
	if len(u.avvisi) == 0 {
		return ""
	}
	return u.avvisi[len(u.avvisi)-1]
}
func (u *fintaUI) ha(id string) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	for _, v := range u.voci {
		if v.ID == id {
			return true
		}
	}
	return false
}

func banco(t *testing.T) (*servizio, *fintoGoogle, *fintaUI) {
	g := &fintoGoogle{file: map[string][]byte{}}
	srv := httptest.NewServer(g)
	t.Cleanup(srv.Close)
	g.base = srv.URL
	b := srv.URL
	u := &fintaUI{}
	a := &accesso{id: "id", http: nuovoClientHTTP(), archivio: &memoria{},
		url: indirizziGoogle{b + "/auth", b + "/token", b + "/revoke", b + "/drive/v3", b + "/upload/drive/v3"}}
	return &servizio{p: u, accesso: a, drive: &drive{a}, cartella: filepath.Join(t.TempDir(), "VeroDesk"), lingua: "it", inCorso: map[string]bool{}}, g, u
}

func collegato(t *testing.T) (*servizio, *fintoGoogle, *fintaUI) {
	s, g, u := banco(t)
	s.comando(t.Context(), "collega")
	if !s.accesso.Collegato() || !strings.Contains(u.ultimo(), "Google Drive collegato") {
		t.Fatalf("accesso non riuscito: %s", u.ultimo())
	}
	return s, g, u
}

func (g *fintoGoogle) imposta(f func())     { g.mu.Lock(); defer g.mu.Unlock(); f() }
func (g *fintoGoogle) conta(n *int) (v int) { g.imposta(func() { v = *n }); return }
func (g *fintoGoogle) arrivati() (n int)    { g.imposta(func() { n = len(g.file) }); return }
func (g *fintoGoogle) elenco() (r []string) {
	g.imposta(func() { r = append(r, g.richieste...) })
	return
}

func TestScattoArrivaSuDriveELinkNegliAppunti(t *testing.T) {
	s, g, u := collegato(t)
	s.comando(t.Context(), "schermo")
	s.comando(t.Context(), "zona")
	if g.arrivati() != 2 || g.conta(&g.cartelle) != 1 {
		t.Fatalf("file=%d cartelle=%d, attesi 2 e 1", g.arrivati(), g.conta(&g.cartelle))
	}
	if !strings.HasPrefix(u.appunti, "https://drive.google.com/file/") {
		t.Fatalf("appunti: %q", u.appunti)
	}
	if n := s.inAttesa(); len(n) != 0 {
		t.Fatalf("copie locali rimaste: %v", n)
	}
	for _, r := range g.elenco() {
		if strings.Contains(r, "permissions") {
			t.Fatal("il file non va mai condiviso")
		}
	}
}

func TestSenzaGoogleRestaNegliAppunti(t *testing.T) {
	s, g, u := banco(t)
	s.comando(t.Context(), "schermo")
	if u.appunti != "IMMAGINE" || len(s.inAttesa()) != 1 || len(g.elenco()) != 0 {
		t.Fatalf("appunti=%q attesa=%v richieste=%v", u.appunti, s.inAttesa(), g.elenco())
	}
	if !u.ha("collega") || u.ha("attesa") {
		t.Fatal("menu: serve «Collega», non «Invia in attesa»")
	}
}

func TestSenzaReteNonSiPerdeEPoiRiparte(t *testing.T) {
	s, g, u := collegato(t)
	vero := s.accesso.http
	s.accesso.http = &http.Client{Transport: &http.Transport{DialContext: func(context.Context, string, string) (net.Conn, error) {
		return nil, errors.New("network is unreachable")
	}}}
	s.comando(t.Context(), "schermo")
	if u.appunti != "IMMAGINE" || len(s.inAttesa()) != 1 {
		t.Fatalf("appunti=%q attesa=%v", u.appunti, s.inAttesa())
	}
	if a := u.ultimo(); !strings.HasPrefix(a, "errore|") || !strings.Contains(a, "connessione a internet") || !strings.Contains(a, "Immagini › VeroDesk") {
		t.Fatalf("avviso: %s", a)
	}
	if !u.ha("attesa") {
		t.Fatal("manca «Invia le immagini in attesa»")
	}
	s.accesso.http = vero
	s.comando(t.Context(), "attesa")
	if g.arrivati() != 1 || len(s.inAttesa()) != 0 {
		t.Fatalf("file=%d attesa=%v", g.arrivati(), s.inAttesa())
	}
}

func TestPermessoNegato(t *testing.T) {
	for nome, prepara := range map[string]func(*fintoGoogle){
		"annulla":      func(g *fintoGoogle) { g.nega = true },
		"senza spunta": func(g *fintoGoogle) { g.senzaOK = true },
	} {
		t.Run(nome, func(t *testing.T) {
			s, g, u := banco(t)
			prepara(g)
			s.comando(t.Context(), "collega")
			if s.accesso.Collegato() || !strings.Contains(u.ultimo(), "Permesso non concesso") {
				t.Fatalf("avviso: %s", u.ultimo())
			}
			s.comando(t.Context(), "schermo")
			if u.appunti != "IMMAGINE" {
				t.Fatalf("appunti: %q", u.appunti)
			}
		})
	}
}

func TestConsensoRevocatoChiedeDiRicollegare(t *testing.T) {
	s, g, u := collegato(t)
	g.imposta(func() { g.revocato = true })
	s.accesso.token = ""
	s.comando(t.Context(), "schermo")
	if s.accesso.Collegato() || !strings.Contains(u.ultimo(), "collegato di nuovo") || !u.ha("collega") || len(s.inAttesa()) != 1 {
		t.Fatalf("avviso: %s", u.ultimo())
	}
}

func TestSpazioEsaurito(t *testing.T) {
	s, g, u := collegato(t)
	g.imposta(func() { g.errore = "storageQuotaExceeded" })
	s.comando(t.Context(), "schermo")
	if !strings.Contains(u.ultimo(), "spazio") || len(s.inAttesa()) != 1 || !s.accesso.Collegato() {
		t.Fatalf("avviso: %s", u.ultimo())
	}
}

func TestTokenScadutoSiRinnovaDaSolo(t *testing.T) {
	s, g, _ := collegato(t)
	g.imposta(func() { g.scaduto = true })
	s.comando(t.Context(), "schermo")
	if g.arrivati() != 1 {
		t.Fatal("immagine non arrivata dopo il rinnovo")
	}
}

func TestNonCancellaCioCheHaCopiatoLUtente(t *testing.T) {
	s, _, u := collegato(t)
	u.dopo = func() { u.copia("testo dell'utente") }
	s.comando(t.Context(), "schermo")
	if u.appunti != "testo dell'utente" {
		t.Fatalf("appunti sovrascritti: %q", u.appunti)
	}
	s.comando(t.Context(), "link")
	if !strings.HasPrefix(u.appunti, "https://") {
		t.Fatalf("«Copia l'ultimo link»: %q", u.appunti)
	}
}

func TestRispostaPersaNonDuplica(t *testing.T) {
	s, g, _ := collegato(t)
	g.imposta(func() { g.perdi = true })
	s.comando(t.Context(), "schermo")
	if len(s.inAttesa()) != 1 || g.arrivati() != 1 {
		t.Fatalf("attesa=%v file=%d", s.inAttesa(), g.arrivati())
	}
	prima := len(g.elenco())
	s.comando(t.Context(), "attesa")
	if len(s.inAttesa()) != 0 {
		t.Fatal("immagine già arrivata ma ancora in attesa")
	}
	for _, r := range g.elenco()[prima:] {
		if strings.HasPrefix(r, "PUT") {
			t.Fatal("immagine inviata due volte")
		}
	}
}

func TestAnnullareNonLasciaTracce(t *testing.T) {
	s, _, u := collegato(t)
	u.avvisi, u.cattura = nil, errAnnullata
	s.comando(t.Context(), "zona")
	if len(u.avvisi) != 0 || u.appunti != "" || len(s.inAttesa()) != 0 {
		t.Fatalf("avvisi=%v appunti=%q", u.avvisi, u.appunti)
	}
}

func TestScollegaRevocaEDimentica(t *testing.T) {
	s, g, _ := collegato(t)
	s.comando(t.Context(), "scollega")
	if s.accesso.Collegato() || g.conta(&g.revoche) != 1 {
		t.Fatalf("collegato=%v revoche=%d", s.accesso.Collegato(), g.conta(&g.revoche))
	}
}

func TestRitornoConStatoSbagliatoIgnorato(t *testing.T) {
	s, _, _ := banco(t)
	ctx, fine := context.WithTimeout(t.Context(), 400*time.Millisecond)
	defer fine()
	stato := 0
	err := s.accesso.Collega(ctx, func(l string) error {
		u, _ := url.Parse(l)
		r, err := http.Get(u.Query().Get("redirect_uri") + "?state=altro&code=rubato")
		if err == nil {
			stato = r.StatusCode
			_ = r.Body.Close()
		}
		return err
	}, s.t)
	if stato != 400 || !errors.Is(err, context.DeadlineExceeded) || s.accesso.Collegato() {
		t.Fatalf("stato=%d err=%v", stato, err)
	}
}

func TestTestiCompletiNelleQuattroLingue(t *testing.T) {
	for k, v := range testi {
		for i, s := range v {
			if s == "" {
				t.Errorf("%s: manca %s", k, lingue[i])
			}
		}
	}
	for in, out := range map[string]string{"it-IT": "it", "zh-Hans-CN": "zh", "ar_EG": "ar", "de-DE": "en", "": "en"} {
		if l := linguaSupportata(in); l != out {
			t.Errorf("%q → %s, atteso %s", in, l, out)
		}
	}
}

// Finto Google per la prova a mano: VERODESK_FINTO_GOOGLE=127.0.0.1:8799 go test -run TestFintoGoogleAcceso -timeout 1h
func TestFintoGoogleAcceso(t *testing.T) {
	dove := os.Getenv("VERODESK_FINTO_GOOGLE")
	if dove == "" {
		t.Skip("solo per la prova a mano")
	}
	g := &fintoGoogle{file: map[string][]byte{}, base: "http://" + dove}
	mux := http.NewServeMux()
	mux.Handle("/", g)
	mux.HandleFunc("/prova", func(w http.ResponseWriter, r *http.Request) {
		g.mu.Lock()
		defer g.mu.Unlock()
		if r.URL.Query().Has("nega") {
			g.nega = r.URL.Query().Get("nega") == "1"
		}
		for n, b := range g.file {
			fmt.Fprintf(w, "%s %d %x\n", n, len(b), md5.Sum(b))
		}
		fmt.Fprintf(w, "cartelle=%d nega=%v\n", g.cartelle, g.nega)
	})
	t.Fatal(http.ListenAndServe(dove, mux))
}
