package webrtcagent

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"github.com/pion/interceptor"
	"github.com/pion/rtcp"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
	"verodesk/host-windows/internal/actions"
	"verodesk/host-windows/internal/capture"
	"verodesk/host-windows/internal/diag"
	"verodesk/host-windows/internal/events"
	"verodesk/host-windows/internal/health"
	"verodesk/host-windows/internal/input"
	"verodesk/host-windows/internal/notify"
	"verodesk/host-windows/internal/protocol"
	"verodesk/host-windows/internal/wol"
)

// Options configura l'agente WebRTC lato Host Windows/macOS.
type Options struct {
	SignalingURL   string
	Code           string
	PIN            string
	FPS            int
	Bitrate        string
	Encoder        string
	RequireConsent bool
	Unattended     bool
	DisableOverlay bool
	TrustStorePath string
}

// HostAgent mantiene il collegamento al signaling e gestisce la sessione WebRTC P2P con il Viewer.
type HostAgent struct {
	opts         Options
	wsMu         sync.Mutex
	ws           *websocket.Conn
	sessMu       sync.Mutex
	pc           *webrtc.PeerConnection
	videoTrack   *webrtc.TrackLocalStaticSample
	capStop      context.CancelFunc
	parentCtx    context.Context
	authed       bool
	hostName     string
	healthCol    *health.Collector
	overlay      notify.SessionOverlay
	trust        *notify.TrustStore
	curFPS       int
	curBitrate   string
	lastKeyNs    atomic.Int64
	lastPliRecNs atomic.Int64
	clipMu       sync.Mutex
	lastClipText string
	controlDC    *webrtc.DataChannel
	activeScreen int // indice monitor catturato (0 = principale / primo)
	pendingICE   []webrtc.ICECandidateInit
	capAvvio     time.Time // avvio della cattura in corso
	capAttiva    bool      // ha gia' inviato almeno un fotogramma
	capTentativo int       // posizione nella catena dei metodi, conservata fra i riavvii
	capMonitor   int
	capFPS       int           // qualità con cui gira la cattura in corso
	capBitrate   string
	capFine      chan struct{} // chiuso quando l'ultima cattura ha rilasciato la scheda video
	ultimoBlocco atomic.Int64
	flusso       func(context.Context, capture.Config, func(capture.AccessUnit)) error
}

// attesaPrimoFrame: entro questo tempo una cattura appena avviata non si interrompe. Il watchdog di
// capture.Stream (4,5 s / 7,5 s) decide da solo quando passare al metodo successivo.
const attesaPrimoFrame = 9 * time.Second

// attesaQualita raccoglie in un solo avvio le richieste ravvicinate (connessione, qualità, schermo).
const attesaQualita = 200 * time.Millisecond

// catturaInAvvio dice se un riavvio chiesto dal viewer ucciderebbe una cattura che sta ancora partendo.
func catturaInAvvio(inCorso, attiva bool, avvio, adesso time.Time) bool {
	return inCorso && !attiva && adesso.Sub(avvio) < attesaPrimoFrame
}

func NewHostAgent(opts Options) *HostAgent {
	hn, _ := os.Hostname()
	if hn == "" {
		hn = "Windows PC"
	}
	return &HostAgent{
		opts:      opts,
		hostName:  hn,
		healthCol: health.NewCollector(),
		overlay:   notify.NewSessionOverlay(),
		trust:     notify.NewTrustStore(opts.TrustStorePath),
		flusso:    capture.Stream,
	}
}

func (a *HostAgent) sendSignal(msg protocol.SignalMessage) error {
	a.wsMu.Lock()
	defer a.wsMu.Unlock()
	if a.ws == nil {
		return fmt.Errorf("websocket non connesso")
	}
	return a.ws.WriteJSON(msg)
}

// Run si connette al signaling (con riconnessione automatica) finché ctx non viene cancellato.
func (a *HostAgent) Run(ctx context.Context) error {
	for {
		if ctx.Err() != nil {
			return nil
		}
		err := a.connectOnce(ctx)
		if ctx.Err() != nil {
			return nil
		}
		log.Printf("[host] Signaling disconnesso (%v). Riconnessione tra 2s...", err)
		diag.Invia("avviso", "signaling-caduto", fmt.Sprint(err), nil)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(2 * time.Second):
		}
	}
}

func (a *HostAgent) connectOnce(ctx context.Context) error {
	url := fmt.Sprintf("%s?code=%s&role=host", a.opts.SignalingURL, a.opts.Code)
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, url, nil)
	if err != nil {
		return err
	}

	a.wsMu.Lock()
	a.ws = conn
	a.wsMu.Unlock()

	log.Printf("[host] Registrato su signaling con codice %s", protocol.FormatCode(a.opts.Code))

	defer func() {
		a.closeSession()
		a.wsMu.Lock()
		a.ws = nil
		a.wsMu.Unlock()
		_ = conn.Close()
	}()

	// Keepalive ping ogni 25s
	pingCtx, cancelPing := context.WithCancel(ctx)
	defer cancelPing()
	go func() {
		t := time.NewTicker(25 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-pingCtx.Done():
				// Sblocca la lettura in attesa: senza, l'host non si chiude alla richiesta di arresto.
				_ = conn.Close()
				return
			case <-t.C:
				_ = a.sendSignal(protocol.SignalMessage{Type: "ping"})
			}
		}
	}()

	for {
		var msg protocol.SignalMessage
		if err := conn.ReadJSON(&msg); err != nil {
			return err
		}
		a.handleSignal(ctx, msg)
	}
}

func (a *HostAgent) handleSignal(ctx context.Context, msg protocol.SignalMessage) {
	switch msg.Type {
	case "peer_joined", "peer_ready":
		log.Printf("[host] Viewer connesso al signaling, in attesa di autenticazione...")
		a.closeSession()
	case "auth":
		if a.opts.PIN != "" && msg.PIN != a.opts.PIN {
			log.Printf("[host] Tentativo di connessione rifiutato: PIN errato")
			_ = a.sendSignal(protocol.SignalMessage{Type: "auth_fail", Reason: "PIN non corretto"})
			return
		}
		viewerID := notify.SanitizeViewerID(msg.ViewerID)
		rawName := msg.ViewerName
		if rawName == "" {
			rawName = msg.RequesterName
		}
		viewerName := notify.SanitizeViewerName(rawName)
		hasPIN := a.opts.PIN != ""
		isTrusted := a.trust != nil && a.trust.IsTrusted(viewerID)
		// Policy approvata:
		// 1) Se l'operatore è già memorizzato come fidato ("Consenti sempre"), non richiedere di nuovo conferma.
		// 2) Se l'host ha un PIN personale configurato e RequireConsent=false, il PIN corretto autorizza subito.
		// 3) In tutti gli altri casi (nuovo utente senza PIN o RequireConsent=true), mostra popup TOFU.
		needsConsent := !isTrusted && (a.opts.RequireConsent || (!hasPIN && !a.opts.Unattended))

		if needsConsent {
			log.Printf("[host] Utente nuovo o conferma richiesta (%s, id=%q): chiedo autorizzazione all'utente locale...", viewerName, viewerID)
			_ = a.sendSignal(protocol.SignalMessage{
				Type:   "auth_pending",
				Reason: fmt.Sprintf("Nuovo accesso (%s): in attesa di conferma sul PC remoto…", viewerName),
			})
			go func(vID, vName string) {
				decision := notify.RequestConsentWithDecision(vName, 45*time.Second)
				switch decision {
				case notify.ConsentAlways:
					if a.trust != nil && vID != "" {
						if err := a.trust.ApproveAlways(vID, vName); err != nil {
							log.Printf("[host] Avviso salvataggio operatore fidato: %v", err)
						} else {
							log.Printf("[host] Operatore memorizzato come fidato: %s (%s)", vName, vID)
						}
					} else {
						log.Printf("[host] Avviso: 'Consenti sempre' scelto per %s ma viewerId assente (aggiornare client viewer).", vName)
					}
					a.approveViewerAuth()
				case notify.ConsentOnce:
					log.Printf("[host] Accesso consentito solo per questa sessione: %s", vName)
					a.approveViewerAuth()
				default:
					log.Printf("[host] Richiesta di accesso rifiutata o scaduta dall'utente locale (%s).", vName)
					_ = a.sendSignal(protocol.SignalMessage{
						Type:   "auth_fail",
						Reason: "Accesso rifiutato o non confermato dall'utente sul PC remoto.",
					})
				}
			}(viewerID, viewerName)
			return
		}
		log.Printf("[host] Operatore già autorizzato (%s): avvio immediato sessione.", viewerName)
		a.approveViewerAuth()
	case "offer":
		a.sessMu.Lock()
		authed := a.authed
		a.sessMu.Unlock()
		if !authed {
			_ = a.sendSignal(protocol.SignalMessage{Type: "auth_fail", Reason: "Autenticazione e conferma richieste"})
			return
		}
		if err := a.startWebRTC(ctx, msg.SDP); err != nil {
			log.Printf("[host] Errore avvio WebRTC: %v", err)
			diag.Invia("errore", "webrtc-avvio", err.Error(), nil)
			_ = a.sendSignal(protocol.SignalMessage{Type: "bye", Reason: err.Error()})
		}
	case "ice":
		if len(msg.Candidate) > 0 {
			var cand webrtc.ICECandidateInit
			if err := json.Unmarshal(msg.Candidate, &cand); err == nil && cand.Candidate != "" {
				a.sessMu.Lock()
				pc := a.pc
				if pc == nil {
					a.pendingICE = append(a.pendingICE, cand)
				}
				a.sessMu.Unlock()
				if pc != nil {
					if err := pc.AddICECandidate(cand); err != nil {
						log.Printf("[host] Avviso ICE candidate: %v", err)
					}
				}
			}
		}
	case "wol_send":
		if norm, ok := wol.NormalizeMAC(msg.MAC); ok {
			go func(targetMAC, bcast string) {
				n, err := wol.SendMagicPacket(targetMAC, bcast)
				if err != nil {
					log.Printf("[wol] Errore invio Magic Packet per %s: %v", targetMAC, err)
				} else {
					log.Printf("[wol] Relay Magic Packet inviato per %s (%d pacchetti UDP LAN)", targetMAC, n)
				}
			}(norm, msg.Broadcast)
		}
	case "peer_left", "bye":
		log.Printf("[host] Sessione remota chiusa dal viewer (cattura GPU arrestata).")
		a.closeSession()
	}
}

func (a *HostAgent) resolveICEServers() []webrtc.ICEServer {
	fallback := []webrtc.ICEServer{
		{URLs: []string{"stun:stun.cloudflare.com:3478", "stun:stun.l.google.com:19302"}},
	}
	u, err := url.Parse(a.opts.SignalingURL)
	if err != nil || u.Host == "" {
		return fallback
	}
	scheme := "https"
	if u.Scheme == "ws" {
		scheme = "http"
	}
	iceURL := fmt.Sprintf("%s://%s/api/ice-servers", scheme, u.Host)
	client := &http.Client{Timeout: 2500 * time.Millisecond}
	resp, err := client.Get(iceURL)
	if err != nil {
		return fallback
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fallback
	}
	var payload struct {
		ICEServers []struct {
			URLs       json.RawMessage `json:"urls"`
			Username   string          `json:"username"`
			Credential string          `json:"credential"`
		} `json:"iceServers"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil || len(payload.ICEServers) == 0 {
		return fallback
	}
	var out []webrtc.ICEServer
	for _, s := range payload.ICEServers {
		var urls []string
		if err := json.Unmarshal(s.URLs, &urls); err != nil {
			var single string
			if err2 := json.Unmarshal(s.URLs, &single); err2 == nil && strings.TrimSpace(single) != "" {
				urls = []string{single}
			}
		}
		if len(urls) == 0 {
			continue
		}
		srv := webrtc.ICEServer{URLs: urls}
		if s.Username != "" {
			srv.Username = s.Username
			srv.Credential = s.Credential
			srv.CredentialType = webrtc.ICECredentialTypePassword
		}
		out = append(out, srv)
	}
	if len(out) == 0 {
		return fallback
	}
	return out
}

func (a *HostAgent) startWebRTC(parentCtx context.Context, offerSDP string) error {
	a.resetPeerOnly()

	m := &webrtc.MediaEngine{}
	if err := m.RegisterDefaultCodecs(); err != nil {
		return err
	}

	i := &interceptor.Registry{}
	if err := webrtc.RegisterDefaultInterceptors(m, i); err != nil {
		return err
	}

	api := webrtc.NewAPI(
		webrtc.WithMediaEngine(m),
		webrtc.WithInterceptorRegistry(i),
	)
	pc, err := api.NewPeerConnection(webrtc.Configuration{
		ICEServers: a.resolveICEServers(),
	})
	if err != nil {
		return err
	}

	videoTrack, err := webrtc.NewTrackLocalStaticSample(
		webrtc.RTPCodecCapability{
			MimeType:  webrtc.MimeTypeH264,
			ClockRate: 90000,
		},
		"verodesk-screen",
		"verodesk-stream",
	)
	if err != nil {
		_ = pc.Close()
		return err
	}

	rtpSender, err := pc.AddTrack(videoTrack)
	if err != nil {
		_ = pc.Close()
		return err
	}

	// Legge i pacchetti RTCP (PLI/FIR/NACK/REMB): se il viewer segnala perdita keyframe e non ne e' partito uno recente, riavvia l'encoder per forzare IDR immediato
	go func() {
		rtcpBuf := make([]byte, 1500)
		for {
			n, _, rerr := rtpSender.Read(rtcpBuf)
			if rerr != nil {
				return
			}
			pkts, err := rtcp.Unmarshal(rtcpBuf[:n])
			if err != nil {
				continue
			}
			for _, p := range pkts {
				switch p.(type) {
				case *rtcp.PictureLossIndication, *rtcp.FullIntraRequest:
					now := time.Now().UnixNano()
					lastKey := a.lastKeyNs.Load()
					lastRec := a.lastPliRecNs.Load()
					// Interviene solo se non c'e' stato un keyframe negli ultimi 6s e nessun recovery PLI negli ultimi 10s
					if (lastKey == 0 || now-lastKey > int64(6*time.Second)) && (now-lastRec > int64(10*time.Second)) {
						if a.lastPliRecNs.CompareAndSwap(lastRec, now) {
							log.Printf("[webrtc] RTCP PLI/FIR ricevuto dal viewer senza keyframe recente: forzo IDR")
							a.sessMu.Lock()
							vt := a.videoTrack
							pctx := a.parentCtx
							fps := a.curFPS
							br := a.curBitrate
							a.sessMu.Unlock()
							if vt != nil && pctx != nil {
								if fps <= 0 {
									fps = a.opts.FPS
								}
								if br == "" {
									br = a.opts.Bitrate
								}
								a.restartCapture(pctx, vt, fps, br)
							}
						}
					}
				}
			}
		}
	}()

	var outIceMu sync.Mutex
	answerSent := false
	var bufferedOutICE []json.RawMessage

	pc.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c == nil {
			return
		}
		raw, err := json.Marshal(c.ToJSON())
		if err != nil {
			return
		}
		outIceMu.Lock()
		if !answerSent {
			bufferedOutICE = append(bufferedOutICE, raw)
			outIceMu.Unlock()
			return
		}
		outIceMu.Unlock()
		_ = a.sendSignal(protocol.SignalMessage{Type: "ice", Candidate: raw})
	})

	var startCaptureOnce sync.Once
	startCapture := func() {
		startCaptureOnce.Do(func() {
			a.sessMu.Lock()
			active := (a.pc == pc)
			a.sessMu.Unlock()
			if !active {
				return
			}
			input.WakeDisplay()
			if !a.opts.DisableOverlay && a.overlay != nil {
				a.overlay.Start(func() {
					log.Printf("[host] Sessione interrotta dall'utente locale tramite barra VeroDesk.")
					_ = a.sendSignal(protocol.SignalMessage{
						Type:   "bye",
						Reason: "Sessione terminata dall'utente sul PC remoto.",
					})
					a.closeSession()
				})
			}
			a.restartCapture(parentCtx, videoTrack, a.opts.FPS, a.opts.Bitrate)
		})
	}

	pc.OnConnectionStateChange(func(state webrtc.PeerConnectionState) {
		log.Printf("[webrtc] Stato connessione P2P: %s", state.String())
		if state == webrtc.PeerConnectionStateFailed || state == webrtc.PeerConnectionStateDisconnected {
			diag.Invia("errore", "p2p-"+state.String(), "", nil)
		}
		if state == webrtc.PeerConnectionStateConnected {
			startCapture()
		} else if state == webrtc.PeerConnectionStateFailed || state == webrtc.PeerConnectionStateClosed || state == webrtc.PeerConnectionStateDisconnected {
			a.stopCaptureOnly()
		}
	})

	pc.OnDataChannel(func(dc *webrtc.DataChannel) {
		log.Printf("[webrtc] DataChannel aperto: %s", dc.Label())
		startCapture()

		// Sul canale affidabile "control" trasmette la salute del PC ogni 2s e sincronizza gli appunti bidirezionali
		if dc.Label() == "control" {
			healthCtx, cancelHealth := context.WithCancel(parentCtx)
			dc.OnOpen(func() {
				a.sessMu.Lock()
				a.controlDC = dc
				a.sessMu.Unlock()
				a.sendMonitors()

				// Baseline iniziale degli appunti remoti (senza sovrascrivere subito il viewer)
				if initialClip, err := input.GetClipboardText(); err == nil {
					a.clipMu.Lock()
					a.lastClipText = initialClip
					a.clipMu.Unlock()
				}

				go func() {
					sendHealth := func() {
						if dc.ReadyState() != webrtc.DataChannelStateOpen {
							return
						}
						snap := a.healthCol.Collect()
						if b, err := json.Marshal(snap); err == nil {
							_ = dc.SendText(string(b))
						}
					}
					sendHealth()
					t := time.NewTicker(2 * time.Second)
					defer t.Stop()
					for {
						select {
						case <-healthCtx.Done():
							return
						case <-t.C:
							sendHealth()
						}
					}
				}()

				// Watcher bidirezionale appunti remoti -> viewer (polling leggero ogni 450ms, anti-eco)
				go func() {
					t := time.NewTicker(450 * time.Millisecond)
					defer t.Stop()
					for {
						select {
						case <-healthCtx.Done():
							return
						case <-t.C:
							if dc.ReadyState() != webrtc.DataChannelStateOpen {
								return
							}
							a.pushClipboardIfChanged(dc, false)
						}
					}
				}()
			})
			dc.OnClose(func() {
				cancelHealth()
				a.sessMu.Lock()
				if a.controlDC == dc {
					a.controlDC = nil
				}
				a.sessMu.Unlock()
			})
		}

		dc.OnMessage(func(msg webrtc.DataChannelMessage) {
			var cm protocol.ControlMessage
			if err := json.Unmarshal(msg.Data, &cm); err != nil {
				return
			}
			a.handleControl(cm)
		})
	})

	if err := pc.SetRemoteDescription(webrtc.SessionDescription{
		Type: webrtc.SDPTypeOffer,
		SDP:  offerSDP,
	}); err != nil {
		_ = pc.Close()
		return err
	}

	answer, err := pc.CreateAnswer(nil)
	if err != nil {
		_ = pc.Close()
		return err
	}

	if err := pc.SetLocalDescription(answer); err != nil {
		_ = pc.Close()
		return err
	}

	a.sessMu.Lock()
	a.pc = pc
	a.videoTrack = videoTrack
	a.parentCtx = parentCtx
	queuedViewerICE := a.pendingICE
	a.pendingICE = nil
	a.sessMu.Unlock()

	if err := a.sendSignal(protocol.SignalMessage{
		Type: "answer",
		SDP:  answer.SDP,
	}); err != nil {
		a.closeSession()
		return err
	}

	// Ora che "answer" e' stato inviato sul WebSocket, rilascia i candidati ICE bufferizzati in ordine!
	outIceMu.Lock()
	answerSent = true
	toFlush := bufferedOutICE
	bufferedOutICE = nil
	outIceMu.Unlock()
	for _, raw := range toFlush {
		_ = a.sendSignal(protocol.SignalMessage{Type: "ice", Candidate: raw})
	}
	for _, cand := range queuedViewerICE {
		if err := pc.AddICECandidate(cand); err != nil {
			log.Printf("[host] Avviso ICE candidate accodato: %v", err)
		}
	}

	return nil
}

func (a *HostAgent) restartCapture(parentCtx context.Context, videoTrack *webrtc.TrackLocalStaticSample, fps int, bitrate string) {
	a.sessMu.Lock()
	if a.pc == nil || a.videoTrack != videoTrack {
		a.sessMu.Unlock()
		return
	}
	stessoMonitor := a.capMonitor == a.activeScreen
	a.curFPS = fps
	a.curBitrate = bitrate
	if stessoMonitor && catturaInAvvio(a.capStop != nil, a.capAttiva, a.capAvvio, time.Now()) {
		a.sessMu.Unlock()
		log.Printf("[capture] Riavvio ignorato: la cattura sta ancora partendo")
		return
	}
	if a.capStop != nil {
		a.capStop()
	}
	if !stessoMonitor {
		a.capTentativo = 0
	}
	a.capMonitor = a.activeScreen
	a.capAvvio = time.Now()
	a.capAttiva = false
	primoTentativo := a.capTentativo
	capCtx, capCancel := context.WithCancel(parentCtx)
	a.capStop = capCancel
	precedente := a.capFine
	fine := make(chan struct{})
	a.capFine = fine
	mon := input.FindMonitor(input.ListMonitors(), a.activeScreen)
	a.sessMu.Unlock()

	go func() {
		defer close(fine)
		// Due catture insieme si contendono la scheda video e la seconda resta a zero fotogrammi.
		if precedente != nil {
			<-precedente
		}
		// Il viewer manda la qualità appena si apre il canale: si parte direttamente con quella.
		select {
		case <-capCtx.Done():
			return
		case <-time.After(attesaQualita):
		}
		for attempt := primoTentativo; capCtx.Err() == nil; attempt++ {
			a.sessMu.Lock()
			// Riletta a ogni tentativo: la qualita' chiesta durante l'avvio vale dal metodo successivo.
			fpsChiesti, bitrateChiesto := a.curFPS, a.curBitrate
			chain := buildCaptureChain(runtime.GOOS, fpsChiesti, bitrateChiesto, a.opts.Encoder, mon)
			cfg := chain[attempt%len(chain)]
			if capCtx.Err() == nil {
				a.capTentativo = attempt
				a.capFPS, a.capBitrate = fpsChiesti, bitrateChiesto
				a.capAvvio = time.Now()
				a.capAttiva = false
			}
			a.sessMu.Unlock()
			frames := 0
			sendFrame := func(au capture.AccessUnit) {
				frames++
				if au.IsKeyFrame {
					a.lastKeyNs.Store(time.Now().UnixNano())
				}
				if frames == 1 {
					a.sessMu.Lock()
					nuoviFPS, nuovoBitrate := a.curFPS, a.curBitrate
					daCambiare := false
					if capCtx.Err() == nil {
						a.capAttiva = true
						daCambiare = nuoviFPS != fpsChiesti || nuovoBitrate != bitrateChiesto
					}
					a.sessMu.Unlock()
					if daCambiare {
						// Qualità chiesta mentre la cattura partiva: si applica ora che funziona.
						go a.restartCapture(parentCtx, videoTrack, nuoviFPS, nuovoBitrate)
					}
					diag.Invia("info", "cattura-avviata", "", map[string]any{"encoder": cfg.Encoder, "input": cfg.Input, "fps": cfg.FPS, "tentativo": attempt})
					log.Printf("[capture] Primo frame inviato su WebRTC (%s/%s, keyframe=%v, %d KB)", cfg.Encoder, cfg.Input, au.IsKeyFrame, len(au.Data)/1024)
					a.sendCaptureStatus("streaming", cfg.Encoder, cfg.Input, "")
				}
				_ = videoTrack.WriteSample(media.Sample{
					Data:     au.Data,
					Duration: au.Duration,
				})
			}
			err := a.flusso(capCtx, cfg, sendFrame)
			if capCtx.Err() != nil {
				return
			}
			errMsg := ""
			if err != nil {
				errMsg = err.Error()
				if len(errMsg) > 180 {
					errMsg = errMsg[:180] + "..."
				}
			}
			log.Printf("[capture] Pipeline %s/%s terminata o in stallo (%v) -> passo al fallback successivo", cfg.Encoder, cfg.Input, err)
			a.sendCaptureStatus("retrying", cfg.Encoder, cfg.Input, errMsg)
			diag.Invia("errore", "cattura-ferma", errMsg, map[string]any{"encoder": cfg.Encoder, "input": cfg.Input, "fps": cfg.FPS, "tentativo": attempt, "fotogrammi": frames})
			select {
			case <-capCtx.Done():
				return
			case <-time.After(350 * time.Millisecond):
			}
		}
	}()
}

// controllaClic avvisa il viewer quando il sistema scarta i clic. Windows non restituisce errore se la
// finestra in primo piano gira come amministratore e VeroDesk no: va riconosciuto a parte.
func (a *HostAgent) controllaClic() {
	time.Sleep(60 * time.Millisecond)
	motivo := input.BloccoInput()
	if motivo == "" {
		return
	}
	adesso := time.Now().UnixNano()
	ultimo := a.ultimoBlocco.Load()
	if adesso-ultimo < int64(15*time.Second) || !a.ultimoBlocco.CompareAndSwap(ultimo, adesso) {
		return
	}
	log.Printf("[input] Clic bloccato dal sistema: %s", motivo)
	diag.Invia("errore", "clic-bloccato", motivo, nil)
	a.sessMu.Lock()
	dc := a.controlDC
	a.sessMu.Unlock()
	if dc == nil || dc.ReadyState() != webrtc.DataChannelStateOpen {
		return
	}
	if b, err := json.Marshal(map[string]string{"type": "input_blocked", "reason": motivo}); err == nil {
		_ = dc.SendText(string(b))
	}
}

// cambiaQualita riavvia la cattura solo se la qualità chiesta è diversa da quella in corso.
func (a *HostAgent) cambiaQualita(fps int, bitrate string) {
	a.sessMu.Lock()
	vt, pctx := a.videoTrack, a.parentCtx
	uguale := a.capStop != nil && a.capAttiva && a.capMonitor == a.activeScreen && a.capFPS == fps && a.capBitrate == bitrate
	a.sessMu.Unlock()
	if uguale {
		return
	}
	if vt != nil && pctx != nil {
		a.restartCapture(pctx, vt, fps, bitrate)
	}
}

func (a *HostAgent) stopCaptureOnly() {
	a.sessMu.Lock()
	cancel := a.capStop
	a.capStop = nil
	a.sessMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (a *HostAgent) handleControl(cm protocol.ControlMessage) {
	switch cm.Type {
	case "mouse_move":
		input.MoveMouse(cm.X, cm.Y)
	case "mouse_down":
		input.MouseButton(cm.X, cm.Y, cm.Button, true)
		go a.controllaClic()
	case "mouse_up":
		input.MouseButton(cm.X, cm.Y, cm.Button, false)
		if cm.Button == 0 {
			go func() {
				time.Sleep(85 * time.Millisecond)
				a.sendCursorState(input.IsTextInputFocused())
			}()
		}
	case "mouse_wheel":
		input.MouseWheel(cm.DeltaX, cm.DeltaY)
	case "key_down":
		input.SendKey(cm.Code, true)
	case "key_up":
		input.SendKey(cm.Code, false)
	case "clipboard_set":
		a.clipMu.Lock()
		a.lastClipText = cm.Text
		a.clipMu.Unlock()
		if err := input.SetClipboardText(cm.Text); err != nil {
			log.Printf("[input] Errore clipboard: %v", err)
		}
	case "clipboard_paste":
		a.clipMu.Lock()
		a.lastClipText = cm.Text
		a.clipMu.Unlock()
		if cm.Text != "" {
			if err := input.SetClipboardText(cm.Text); err != nil {
				log.Printf("[input] Errore clipboard_paste: %v", err)
			}
			time.Sleep(45 * time.Millisecond)
		}
		mod := "ControlLeft"
		if runtime.GOOS == "darwin" {
			mod = "MetaLeft"
		}
		input.SendKey(mod, true)
		input.SendKey("KeyV", true)
		input.SendKey("KeyV", false)
		input.SendKey(mod, false)
	case "clipboard_get":
		a.sessMu.Lock()
		dc := a.controlDC
		a.sessMu.Unlock()
		if dc != nil && dc.ReadyState() == webrtc.DataChannelStateOpen {
			a.pushClipboardIfChanged(dc, true)
		}
	case "keyframe":
		a.sessMu.Lock()
		vt := a.videoTrack
		pctx := a.parentCtx
		fps := a.curFPS
		br := a.curBitrate
		a.sessMu.Unlock()
		if vt == nil || pctx == nil {
			return
		}
		if fps <= 0 {
			fps = a.opts.FPS
		}
		if br == "" {
			br = a.opts.Bitrate
		}
		log.Printf("[capture] Keyframe / riavvio pipeline richiesto dal viewer")
		a.restartCapture(pctx, vt, fps, br)
	case "privacy_screen":
		supported := false
		if !a.opts.DisableOverlay && a.overlay != nil {
			supported = a.overlay.SetPrivacyCurtain(cm.Enabled)
		}
		active := cm.Enabled && supported
		log.Printf("[host] Schermo privacy richiesto=%v -> attivo=%v (supportato=%v)", cm.Enabled, active, supported)
		a.sendPrivacyStatus(active, supported || !cm.Enabled)
	case "quality":
		fps, br := 60, "10M"
		switch cm.Preset {
		case "ultra":
			fps, br = 60, "14M"
		case "balanced":
			fps, br = 60, "8M"
		case "light":
			fps, br = 30, "3M"
		}
		log.Printf("[capture] Cambio qualità live richiesto: %s (%d fps, %s)", cm.Preset, fps, br)
		a.cambiaQualita(fps, br)
	case "select_monitor":
		a.selectMonitor(cm.Monitor)
	case "monitors_get":
		a.sendMonitors()
	case "events_get":
		go a.sendSystemEvents(cm.Filter, cm.Hours)
	case "system_action":
		go a.runSystemAction(cm.Action)
	}
}

func (a *HostAgent) sendSystemEvents(filter string, hours int) {
	rep := events.Query(filter, hours)
	a.sessMu.Lock()
	dc := a.controlDC
	a.sessMu.Unlock()
	if dc == nil || dc.ReadyState() != webrtc.DataChannelStateOpen {
		return
	}
	payload, err := json.Marshal(rep)
	if err != nil {
		return
	}
	// Limite di sicurezza SCTP DataChannel (~60 KB): se supera, riduce il numero di voci
	for len(payload) > 58000 && len(rep.Entries) > 5 {
		rep.Entries = rep.Entries[:len(rep.Entries)-5]
		payload, err = json.Marshal(rep)
		if err != nil {
			return
		}
	}
	if err := dc.SendText(string(payload)); err != nil {
		log.Printf("[events] Errore invio registro eventi su DataChannel: %v", err)
	}
}

func (a *HostAgent) runSystemAction(action string) {
	msg, err := actions.Execute(action)
	if err != nil {
		log.Printf("[actions] Azione %q fallita: %v", action, err)
	} else {
		log.Printf("[actions] Azione %q eseguita: %s", action, msg)
	}
	a.sessMu.Lock()
	dc := a.controlDC
	a.sessMu.Unlock()
	if dc == nil || dc.ReadyState() != webrtc.DataChannelStateOpen {
		return
	}
	resMsg := msg
	if err != nil {
		resMsg = err.Error()
	}
	payload, merr := json.Marshal(map[string]any{
		"type":    "action_result",
		"action":  action,
		"ok":      err == nil,
		"message": resMsg,
	})
	if merr == nil {
		_ = dc.SendText(string(payload))
	}
}

func (a *HostAgent) sendCaptureStatus(state, encoder, inputName, detail string) {
	a.sessMu.Lock()
	dc := a.controlDC
	a.sessMu.Unlock()
	if dc == nil || dc.ReadyState() != webrtc.DataChannelStateOpen {
		return
	}
	payload, err := json.Marshal(map[string]string{
		"type":    "capture_status",
		"state":   state,
		"encoder": encoder,
		"input":   inputName,
		"detail":  detail,
	})
	if err == nil {
		_ = dc.SendText(string(payload))
	}
}

func (a *HostAgent) pushClipboardIfChanged(dc *webrtc.DataChannel, force bool) {
	txt, err := input.GetClipboardText()
	if err != nil || txt == "" {
		return
	}
	a.clipMu.Lock()
	changed := txt != a.lastClipText
	if changed || force {
		a.lastClipText = txt
	}
	a.clipMu.Unlock()
	if !changed && !force {
		return
	}
	payload, err := json.Marshal(map[string]string{
		"type": "clipboard_update",
		"text": txt,
	})
	if err == nil {
		_ = dc.SendText(string(payload))
	}
}

func (a *HostAgent) approveViewerAuth() {
	w, h := input.GetScreenSize()
	axMissing := !input.CheckAccessibilityPermission(false)
	if axMissing {
		log.Printf("[input] ATTENZIONE: Accessibilita macOS non concessa -> mouse/click/tastiera bloccati dal sistema operativo!")
	}
	a.sessMu.Lock()
	a.authed = true
	a.sessMu.Unlock()
	log.Printf("[host] Viewer autenticato. Avvio negoziazione WebRTC P2P (%dx%d @ %dfps, %s, axMissing=%v)...", w, h, a.opts.FPS, a.opts.Encoder, axMissing)
	_ = a.sendSignal(protocol.SignalMessage{
		Type:                 "auth_ok",
		HostName:             a.hostName,
		OS:                   runtime.GOOS,
		Version:              protocol.HostVersion,
		Width:                w,
		Height:               h,
		Encoder:              a.opts.Encoder,
		FPS:                  a.opts.FPS,
		AccessibilityMissing: axMissing,
	})
}

func (a *HostAgent) sendCursorState(textInput bool) {
	a.sessMu.Lock()
	dc := a.controlDC
	a.sessMu.Unlock()
	if dc == nil || dc.ReadyState() != webrtc.DataChannelStateOpen {
		return
	}
	payload, err := json.Marshal(map[string]any{
		"type":      "cursor_state",
		"textInput": textInput,
	})
	if err == nil {
		_ = dc.SendText(string(payload))
	}
}

func (a *HostAgent) sendPrivacyStatus(enabled, supported bool) {
	a.sessMu.Lock()
	dc := a.controlDC
	a.sessMu.Unlock()
	if dc == nil || dc.ReadyState() != webrtc.DataChannelStateOpen {
		return
	}
	payload, err := json.Marshal(map[string]any{
		"type":      "privacy_status",
		"enabled":   enabled,
		"supported": supported,
	})
	if err == nil {
		_ = dc.SendText(string(payload))
	}
}

func (a *HostAgent) resetPeerOnly() {
	a.sessMu.Lock()
	cancel := a.capStop
	pc := a.pc
	a.capStop = nil
	a.capTentativo = 0
	a.capAttiva = false
	a.pc = nil
	a.videoTrack = nil
	a.controlDC = nil
	a.activeScreen = 0
	a.sessMu.Unlock()
	input.SetActiveMonitor(nil)
	input.ReleaseAllInput()

	if a.overlay != nil {
		a.overlay.Stop()
	}
	if cancel != nil {
		cancel()
	}
	if pc != nil {
		_ = pc.Close()
	}
}

func (a *HostAgent) closeSession() {
	a.sessMu.Lock()
	a.authed = false
	a.pendingICE = nil
	a.sessMu.Unlock()
	a.resetPeerOnly()
}


// buildCaptureChain prepara la sequenza di pipeline FFmpeg (con ripieghi) per il monitor scelto.
// mon == nil: monitor principale come nelle versioni precedenti.
func buildCaptureChain(goos string, fps int, bitrate, encoder string, mon *input.Monitor) []capture.Config {
	screen := 0
	if mon != nil {
		screen = mon.Output
	}
	if goos == "darwin" {
		if mon != nil {
			screen = mon.Index
		}
		return []capture.Config{
			{FPS: fps, Bitrate: bitrate, Encoder: encoder, Input: "avfoundation", Screen: screen},
			{FPS: min(fps, 30), Bitrate: bitrate, Encoder: "x264", Input: "avfoundation", Screen: screen},
		}
	}
	gdi := capture.Config{FPS: min(fps, 30), Bitrate: bitrate, Encoder: "x264", Input: "gdigrab"}
	if mon != nil && !mon.Primary {
		gdi.OffsetX, gdi.OffsetY, gdi.Width, gdi.Height = mon.X, mon.Y, mon.Width, mon.Height
	}
	// Monitor collegato a una seconda GPU: ddagrab (adattatore 0) non lo vede, si usa solo gdigrab.
	if mon != nil && mon.Adapter != 0 {
		gdi.FPS = fps
		return []capture.Config{gdi}
	}
	return []capture.Config{
		{FPS: fps, Bitrate: bitrate, Encoder: encoder, Input: "auto", Screen: screen},
		{FPS: fps, Bitrate: bitrate, Encoder: encoder, Input: "ddagrab", Screen: screen},
		{FPS: fps, Bitrate: bitrate, Encoder: "x264", Input: "ddagrab", Screen: screen},
		gdi,
	}
}

// sendMonitors invia al viewer l'elenco degli schermi del PC e quello attualmente trasmesso.
func (a *HostAgent) sendMonitors() {
	a.sessMu.Lock()
	dc := a.controlDC
	active := a.activeScreen
	a.sessMu.Unlock()
	if dc == nil || dc.ReadyState() != webrtc.DataChannelStateOpen {
		return
	}
	list := input.ListMonitors()
	if list == nil {
		list = []input.Monitor{}
	}
	payload, err := json.Marshal(map[string]any{
		"type":     "monitors",
		"monitors": list,
		"active":   active,
	})
	if err == nil {
		_ = dc.SendText(string(payload))
	}
}

// selectMonitor passa la trasmissione (video + mouse) a un altro schermo del PC.
func (a *HostAgent) selectMonitor(index int) {
	list := input.ListMonitors()
	mon := input.FindMonitor(list, index)
	if mon == nil {
		log.Printf("[host] Monitor %d non trovato (%d disponibili)", index, len(list))
		a.sendMonitors()
		return
	}
	a.sessMu.Lock()
	a.activeScreen = mon.Index
	vt := a.videoTrack
	pctx := a.parentCtx
	fps := a.curFPS
	br := a.curBitrate
	a.sessMu.Unlock()
	if mon.Primary && len(list) == 1 {
		input.SetActiveMonitor(nil)
	} else {
		input.SetActiveMonitor(mon)
	}
	log.Printf("[host] Trasmissione spostata su %s (%dx%d @ %d,%d)", mon.Name, mon.Width, mon.Height, mon.X, mon.Y)
	if fps <= 0 {
		fps = a.opts.FPS
	}
	if br == "" {
		br = a.opts.Bitrate
	}
	if vt != nil && pctx != nil {
		a.restartCapture(pctx, vt, fps, br)
	}
	a.sendMonitors()
}
