package screenshot

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	nomeCartella = "Screenshot"
	tipoCartella = "application/vnd.google-apps.folder"
	marchio      = "verodesk" // appProperties: riconosce la nostra cartella anche se l'utente la rinomina
)

type drive struct{ accesso *accesso }

type fileDrive struct {
	ID   string `json:"id"`
	Link string `json:"webViewLink"`
	MD5  string `json:"md5Checksum"`
}

func limitato(r io.Reader) io.Reader { return io.LimitReader(r, 1<<20) }

// chiama esegue una richiesta autenticata; se il token è scaduto lo rinnova e riprova una volta.
func (d *drive) chiama(ctx context.Context, metodo, indirizzo string, intestazioni map[string]string, corpo []byte) (*http.Response, error) {
	for giro := 0; ; giro++ {
		tok, err := d.accesso.Token(ctx, giro > 0)
		if err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, metodo, indirizzo, bytes.NewReader(corpo))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+tok)
		for k, v := range intestazioni {
			req.Header.Set(k, v)
		}
		res, err := d.accesso.http.Do(req)
		if err != nil {
			return nil, ErrRete
		}
		if res.StatusCode == http.StatusUnauthorized && giro == 0 {
			_ = res.Body.Close()
			continue
		}
		if res.StatusCode/100 != 2 {
			defer res.Body.Close()
			return nil, erroreDrive(res)
		}
		return res, nil
	}
}

func erroreDrive(res *http.Response) error {
	var e struct {
		Error struct {
			Errors []struct {
				Reason string `json:"reason"`
			} `json:"errors"`
		} `json:"error"`
	}
	_ = json.NewDecoder(limitato(res.Body)).Decode(&e)
	motivo := ""
	if len(e.Error.Errors) > 0 {
		motivo = e.Error.Errors[0].Reason
	}
	switch {
	case motivo == "storageQuotaExceeded":
		return ErrSpazio
	case motivo == "insufficientPermissions" || res.StatusCode == http.StatusUnauthorized:
		return ErrPermesso
	}
	return fmt.Errorf("%w: drive http %d %s", ErrGoogle, res.StatusCode, codiceBreve(motivo))
}

func (d *drive) cerca(ctx context.Context, query string) (*fileDrive, error) {
	q := url.Values{
		"q":        {query},
		"fields":   {"files(id,webViewLink,md5Checksum)"},
		"orderBy":  {"createdTime"},
		"pageSize": {"1"},
		"spaces":   {"drive"},
	}
	res, err := d.chiama(ctx, http.MethodGet, d.accesso.url.API+"/files?"+q.Encode(), nil, nil)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var r struct {
		Files []fileDrive `json:"files"`
	}
	if err := json.NewDecoder(limitato(res.Body)).Decode(&r); err != nil {
		return nil, fmt.Errorf("%w: elenco", ErrGoogle)
	}
	if len(r.Files) == 0 {
		return nil, nil
	}
	return &r.Files[0], nil
}

// Cartella trova la cartella «Screenshot» creata da noi, oppure la crea. Si cerca ogni volta:
// se l'utente l'ha cestinata, un identificativo ricordato farebbe finire le immagini nel cestino.
func (d *drive) Cartella(ctx context.Context) (*fileDrive, error) {
	f, err := d.cerca(ctx, "mimeType='"+tipoCartella+"' and trashed=false and appProperties has { key='"+marchio+"' and value='screenshot' }")
	if err != nil || f != nil {
		return f, err
	}
	corpo, _ := json.Marshal(map[string]any{
		"name": nomeCartella, "mimeType": tipoCartella,
		"appProperties": map[string]string{marchio: "screenshot"},
	})
	res, err := d.chiama(ctx, http.MethodPost, d.accesso.url.API+"/files?fields=id,webViewLink",
		map[string]string{"Content-Type": "application/json; charset=UTF-8"}, corpo)
	if err != nil {
		return nil, err
	}
	return leggiFile(res)
}

func leggiFile(res *http.Response) (*fileDrive, error) {
	defer res.Body.Close()
	var f fileDrive
	if err := json.NewDecoder(limitato(res.Body)).Decode(&f); err != nil || f.ID == "" || !strings.HasPrefix(f.Link, "https://") {
		return nil, fmt.Errorf("%w: file", ErrGoogle)
	}
	return &f, nil
}

// Carica manda l'immagine e restituisce il link privato. Non tocca mai le condivisioni.
// Con ripresa=true controlla prima che non sia già arrivata: un invio può riuscire e perdere la risposta.
func (d *drive) Carica(ctx context.Context, nome string, png []byte, ripresa bool) (string, error) {
	cartella, err := d.Cartella(ctx)
	if err != nil {
		return "", err
	}
	if ripresa {
		gia, err := d.cerca(ctx, fmt.Sprintf("name='%s' and '%s' in parents and trashed=false", virgolette(nome), virgolette(cartella.ID)))
		if err != nil {
			return "", err
		}
		somma := md5.Sum(png)
		if gia != nil && gia.MD5 == hex.EncodeToString(somma[:]) && strings.HasPrefix(gia.Link, "https://") {
			return gia.Link, nil
		}
	}
	corpo, _ := json.Marshal(map[string]any{"name": nome, "mimeType": "image/png", "parents": []string{cartella.ID}})
	res, err := d.chiama(ctx, http.MethodPost, d.accesso.url.Upload+"/files?uploadType=resumable&fields=id,webViewLink",
		map[string]string{
			"Content-Type":            "application/json; charset=UTF-8",
			"X-Upload-Content-Type":   "image/png",
			"X-Upload-Content-Length": fmt.Sprint(len(png)),
		}, corpo)
	if err != nil {
		return "", err
	}
	_ = res.Body.Close()
	dove := res.Header.Get("Location")
	if dove == "" {
		return "", fmt.Errorf("%w: upload", ErrGoogle)
	}
	res, err = d.chiama(ctx, http.MethodPut, dove, map[string]string{"Content-Type": "image/png"}, png)
	if err != nil {
		return "", err
	}
	f, err := leggiFile(res)
	if err != nil {
		return "", err
	}
	return f.Link, nil
}

func virgolette(s string) string {
	return strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(s)
}
