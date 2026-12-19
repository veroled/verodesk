package webrtcagent

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestArrestoConSignalingInAttesa(t *testing.T) {
	collegato := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer c.Close()
		close(collegato)
		_, _, _ = c.ReadMessage()
	}))
	defer srv.Close()

	ctx, ferma := context.WithCancel(context.Background())
	defer ferma()
	a := NewHostAgent(Options{
		SignalingURL:   "ws" + strings.TrimPrefix(srv.URL, "http"),
		Code:           "100200300",
		DisableOverlay: true,
		TrustStorePath: filepath.Join(t.TempDir(), "trust.json"),
	})
	finito := make(chan error, 1)
	go func() { finito <- a.Run(ctx) }()
	<-collegato
	ferma()
	select {
	case err := <-finito:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("l'host non si chiude mentre attende il signaling")
	}
}
