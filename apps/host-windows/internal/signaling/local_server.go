package signaling

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"verodesk/host-windows/internal/protocol"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type room struct {
	mu     sync.Mutex
	host   *wsClient
	viewer *wsClient
}

type wsClient struct {
	conn *websocket.Conn
	mu   sync.Mutex
}

func (c *wsClient) sendJSON(v any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.conn.WriteJSON(v)
}

// LocalServer implementa lo stesso protocollo del Cloudflare Worker per test immediati in LAN.
type LocalServer struct {
	mu          sync.Mutex
	rooms       map[string]*room
	webDir      string
	hostCode    string
	pinRequired bool
	encoder     string
	width       int
	height      int
	fps         int
}

func NewLocalServer(webDir, hostCode string, pinRequired bool, encoder string, width, height, fps int) *LocalServer {
	return &LocalServer{
		rooms:       make(map[string]*room),
		webDir:      webDir,
		hostCode:    hostCode,
		pinRequired: pinRequired,
		encoder:     encoder,
		width:       width,
		height:      height,
		fps:         fps,
	}
}

func (s *LocalServer) getRoom(code string) *room {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.rooms[code]
	if !ok {
		r = &room{}
		s.rooms[code] = r
	}
	return r
}

func (s *LocalServer) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":      true,
			"service": "verodesk-local-signaling",
		})
	})
	mux.HandleFunc("/api/info", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"mode":        "local",
			"pinRequired": s.pinRequired,
			"encoder":     s.encoder,
			"width":       s.width,
			"height":      s.height,
			"fps":         s.fps,
		})
	})
	mux.HandleFunc("/ws", s.handleWS)
	mux.Handle("/", http.FileServer(http.Dir(s.webDir)))
	return mux
}

func (s *LocalServer) handleWS(w http.ResponseWriter, req *http.Request) {
	code, ok := protocol.NormalizeCode(req.URL.Query().Get("code"))
	role := req.URL.Query().Get("role")
	if !ok || (role != "host" && role != "viewer") {
		http.Error(w, "Parametri code o role non validi", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, req, nil)
	if err != nil {
		log.Printf("[local-sig] Errore upgrade WS: %v", err)
		return
	}
	client := &wsClient{conn: conn}
	rm := s.getRoom(code)

	rm.mu.Lock()
	var other *wsClient
	if role == "host" {
		if rm.host != nil {
			_ = rm.host.conn.Close()
		}
		rm.host = client
		other = rm.viewer
	} else {
		if rm.viewer != nil {
			_ = rm.viewer.conn.Close()
		}
		rm.viewer = client
		other = rm.host
	}
	rm.mu.Unlock()

	if other != nil {
		otherRole := "viewer"
		if role == "viewer" {
			otherRole = "host"
		}
		_ = client.sendJSON(protocol.SignalMessage{Type: "peer_ready", Peer: otherRole})
		_ = other.sendJSON(protocol.SignalMessage{Type: "peer_joined", Peer: role})
	} else if role == "viewer" {
		_ = client.sendJSON(protocol.SignalMessage{Type: "host_offline"})
	}

	defer func() {
		_ = conn.Close()
		rm.mu.Lock()
		var peer *wsClient
		if role == "host" && rm.host == client {
			rm.host = nil
			peer = rm.viewer
		} else if role == "viewer" && rm.viewer == client {
			rm.viewer = nil
			peer = rm.host
		}
		rm.mu.Unlock()
		if peer != nil {
			_ = peer.sendJSON(protocol.SignalMessage{Type: "peer_left", Peer: role})
		}
	}()

	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		var msg protocol.SignalMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}
		if msg.Type == "ping" {
			_ = client.sendJSON(protocol.SignalMessage{Type: "pong"})
			continue
		}
		rm.mu.Lock()
		var target *wsClient
		if role == "host" {
			target = rm.viewer
		} else {
			target = rm.host
		}
		rm.mu.Unlock()
		if target != nil {
			_ = target.sendJSON(msg)
		}
	}
}

