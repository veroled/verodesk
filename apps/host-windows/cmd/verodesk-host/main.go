package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"verodesk/host-windows/internal/capture"
	"verodesk/host-windows/internal/diag"
	"verodesk/host-windows/internal/input"
	"verodesk/host-windows/internal/protocol"
	"verodesk/host-windows/internal/screenshot"
	"verodesk/host-windows/internal/signaling"
	webrtcagent "verodesk/host-windows/internal/webrtc"
)

const defaultRemoteSignalingURL = "wss://desk.verotek.io/ws"

func generateRandomPIN6() string {
	n, err := rand.Int(rand.Reader, big.NewInt(900_000))
	if err != nil {
		return "482917"
	}
	return fmt.Sprintf("%06d", 100_000+n.Int64())
}

func formatPINDisplay(p string) string {
	if len(p) == 6 {
		return p[:3] + " " + p[3:]
	}
	return p
}

func saveConfigFile(path string, cfg savedConfig) {
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(path, append(data, '\n'), 0o600)
}

type savedConfig struct {
	Signaling string `json:"signaling,omitempty"`
	PIN       string `json:"pin,omitempty"`
	Code      string `json:"code,omitempty"`
	FPS       int    `json:"fps,omitempty"`
	Bitrate   string `json:"bitrate,omitempty"`
	Encoder   string `json:"encoder,omitempty"`
	Local          *bool  `json:"local,omitempty"`
	Port           int    `json:"port,omitempty"`
	LogFile        string `json:"logFile,omitempty"`
	RequireConsent *bool  `json:"requireConsent,omitempty"`
	Unattended     *bool  `json:"unattended,omitempty"`
	DisableOverlay *bool  `json:"disableOverlay,omitempty"`
	// Diagnostica invia errori tecnici a log.verotek.io: solo se l'utente la attiva.
	Diagnostica *bool `json:"diagnostica,omitempty"`
	// Screenshot attiva icona e scorciatoie per salvare lo schermo su Google Drive: spento di partenza.
	Screenshot *bool `json:"screenshot,omitempty"`
}

func defaultConfigDir() string {
	if runtime.GOOS == "windows" {
		if base := os.Getenv("LOCALAPPDATA"); base != "" {
			return filepath.Join(base, "VeroDesk")
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".config", "verodesk")
	}
	return "."
}

func loadSavedConfig(path string) savedConfig {
	var cfg savedConfig
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if err := json.Unmarshal(data, &cfg); err != nil {
		log.Printf("[config] Errore lettura %s: %v", path, err)
	}
	return cfg
}

func getLocalIPs() []string {
	var ips []string
	ifaces, err := net.Interfaces()
	if err != nil {
		return ips
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			if ipnet, ok := a.(*net.IPNet); ok && ipnet.IP.To4() != nil {
				ips = append(ips, ipnet.IP.String())
			}
		}
	}
	return ips
}

func resolveWebDir(custom string) string {
	if custom != "" {
		return custom
	}
	candidates := []string{
		filepath.Join("apps", "web-viewer"),
		filepath.Join("..", "web-viewer"),
		filepath.Join("..", "..", "apps", "web-viewer"),
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(dir, "web-viewer"),
			filepath.Join(dir, "..", "apps", "web-viewer"),
		)
	}
	for _, c := range candidates {
		if st, err := os.Stat(filepath.Join(c, "index.html")); err == nil && !st.IsDir() {
			return c
		}
	}
	return filepath.Join("apps", "web-viewer")
}

func main() {
	cfgPathFlag := flag.String("config", filepath.Join(defaultConfigDir(), "config.json"), "Percorso file config.json persistente")
	localMode := flag.Bool("local", false, "Avvia server locale integrato (Web Viewer + Signaling su LAN)")
	port := flag.Int("port", 8787, "Porta HTTP/WebSocket in modalità --local")
	signalingURL := flag.String("signaling", "", "URL WebSocket del Cloudflare Worker (default: wss://desk.verotek.io/ws)")
	pin := flag.String("pin", "", "PIN opzionale per accesso immediato")
	codeFlag := flag.String("code", "", "Codice VeroDesk manuale a 9 cifre (default: persistente del PC)")
	fps := flag.Int("fps", 60, "Frame rate cattura schermo (30 o 60)")
	bitrate := flag.String("bitrate", "8M", "Bitrate video H.264 (es. 8M, 10M, 14M)")
	encoderFlag := flag.String("encoder", "auto", "Encoder video: auto, amf, nvenc, qsv, videotoolbox, x264")
	webDirFlag := flag.String("web-dir", "", "Percorso cartella apps/web-viewer")
	logFileFlag := flag.String("log-file", "", "Percorso file di log (usato in modalità background)")
	requireConsent := flag.Bool("require-consent", false, "Chiedi conferma SEMPRE, anche per operatori già autorizzati")
	unattended := flag.Bool("unattended", false, "Modalità server/totem senza operatore: accetta senza popup chi conosce il PIN")
	noOverlay := flag.Bool("no-overlay", false, "Disattiva il bordo perimetrale e la barra sessione attiva sul monitor locale")
	diagnostica := flag.Bool("diagnostica", false, "Invia gli errori tecnici a VEROTEK (nessuna schermata, PIN o contenuto)")
	screenshotFlag := flag.Bool("screenshot", false, "Attiva gli screenshot con scorciatoia e Google Drive")
	soloScreenshot := flag.Bool("solo-screenshot", false, "Solo screenshot: nessun controllo remoto, il PC non va online")
	showVersion := flag.Bool("version", false, "Stampa la versione di VeroDesk Host ed esce")
	flag.Parse()

	if *showVersion {
		fmt.Printf("VeroDesk Host v%s (%s/%s)\n", protocol.HostVersion, runtime.GOOS, runtime.GOARCH)
		return
	}

	// Rileva quali flag sono stati passati esplicitamente da CLI
	passed := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { passed[f.Name] = true })

	// Applica config.json come fallback per i flag non passati esplicitamente
	sc := loadSavedConfig(*cfgPathFlag)
	if !passed["signaling"] && sc.Signaling != "" {
		*signalingURL = sc.Signaling
	}
	if !passed["pin"] && sc.PIN != "" {
		*pin = sc.PIN
	}
	if !passed["code"] && sc.Code != "" {
		*codeFlag = sc.Code
	}
	if !passed["fps"] && sc.FPS > 0 {
		*fps = sc.FPS
	}
	if !passed["bitrate"] && sc.Bitrate != "" {
		*bitrate = sc.Bitrate
	}
	if !passed["encoder"] && sc.Encoder != "" {
		*encoderFlag = sc.Encoder
	}
	if !passed["local"] && sc.Local != nil {
		*localMode = *sc.Local
	}
	if !passed["port"] && sc.Port > 0 {
		*port = sc.Port
	}
	if !passed["log-file"] && sc.LogFile != "" {
		*logFileFlag = sc.LogFile
	}
	if !passed["require-consent"] && sc.RequireConsent != nil {
		*requireConsent = *sc.RequireConsent
	}
	if !passed["unattended"] && sc.Unattended != nil {
		*unattended = *sc.Unattended
	}
	if !passed["diagnostica"] && sc.Diagnostica != nil {
		*diagnostica = *sc.Diagnostica
	}
	if !passed["screenshot"] && sc.Screenshot != nil {
		*screenshotFlag = *sc.Screenshot
	}
	if !passed["no-overlay"] && sc.DisableOverlay != nil {
		*noOverlay = *sc.DisableOverlay
	}

	if *soloScreenshot {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		if err := screenshot.Avvia(ctx, filepath.Dir(*cfgPathFlag)); err != nil {
			log.Fatalf("Screenshot non disponibili: %v", err)
		}
		return
	}

	// Default pronto 1-clic: se non è stato richiesto --local, collegati subito a desk.verotek.io
	// e genera un PIN automatico a 6 cifre salvato in config.json (zero PowerShell per il cliente).
	if !*localMode && *signalingURL == "" {
		*signalingURL = defaultRemoteSignalingURL
	}
	if !*localMode && *pin == "" {
		*pin = generateRandomPIN6()
		sc.Signaling = *signalingURL
		sc.PIN = *pin
		if sc.FPS == 0 {
			sc.FPS = *fps
		}
		if sc.Bitrate == "" {
			sc.Bitrate = *bitrate
		}
		localFalse := false
		sc.Local = &localFalse
		if sc.LogFile == "" {
			sc.LogFile = filepath.Join(filepath.Dir(*cfgPathFlag), "host.log")
		}
		saveConfigFile(*cfgPathFlag, sc)
	}

	// In modalità remota Windows senza --log-file esplicito, instrada i log tecnici su host.log
	// così la finestra resta pulita e leggibile con ID VeroDesk e PIN bene in vista.
	if *logFileFlag == "" && runtime.GOOS == "windows" && !*localMode {
		*logFileFlag = filepath.Join(filepath.Dir(*cfgPathFlag), "host.log")
	}

	if *logFileFlag != "" {
		_ = os.MkdirAll(filepath.Dir(*logFileFlag), 0o755)
		if lf, err := os.OpenFile(*logFileFlag, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
			defer lf.Close()
			log.SetOutput(lf)
		}
	}

	var code string
	var err error
	if *codeFlag != "" {
		var ok bool
		code, ok = protocol.NormalizeCode(*codeFlag)
		if !ok {
			log.Fatalf("Codice non valido: inserire esattamente 9 cifre")
		}
	} else {
		code, err = protocol.LoadOrCreateHostCode()
		if err != nil {
			log.Fatalf("Impossibile generare codice host: %v", err)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := capture.AlzaPriorita(); err != nil {
		log.Printf("[host] Priorità non alzata: %v", err)
	}

	// Auto-bootstrap trasparente di FFmpeg su Windows (zero PowerShell/WinGet per il cliente)
	if runtime.GOOS == "windows" && !capture.HasUsableFFmpeg() {
		fmt.Println("============================================================")
		fmt.Printf("  VERODESK — Controllo Remoto Assistito (v%s)\n", protocol.HostVersion)
		fmt.Println("============================================================")
		_, ffErr := capture.EnsureFFmpeg(ctx, func(status string) {
			fmt.Printf("\r  %-56s", status)
		})
		fmt.Println()
		if ffErr != nil {
			log.Printf("[capture] Auto-bootstrap FFmpeg fallito: %v", ffErr)
			fmt.Printf("  AVVISO: motore video non scaricato (%v).\n", ffErr)
		}
	}

	if *diagnostica {
		chiudi := diag.Avvia(filepath.Dir(*cfgPathFlag), protocol.HostVersion)
		defer chiudi()
	}

	if *screenshotFlag {
		go func() {
			// Un problema qui non deve mai fermare il controllo remoto.
			if err := screenshot.Avvia(ctx, filepath.Dir(*cfgPathFlag)); err != nil {
				log.Printf("[screenshot] Non attivo: %v", err)
			}
		}()
	}

	encoder := capture.DetectEncoder(*encoderFlag)
	w, h := input.GetScreenSize()
	log.Printf("[host] Avvio VeroDesk Host v%s (%s/%s, %dx%d, encoder=%s)", protocol.HostVersion, runtime.GOOS, runtime.GOARCH, w, h, encoder)

	wsTarget := *signalingURL
	if wsTarget == "" && *localMode {
		webDir := resolveWebDir(*webDirFlag)
		srv := signaling.NewLocalServer(webDir, code, *pin != "", encoder, w, h, *fps)
		httpSrv := &http.Server{
			Addr:    fmt.Sprintf("0.0.0.0:%d", *port),
			Handler: srv.Handler(),
		}
		go func() {
			if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("Errore server HTTP locale: %v", err)
			}
		}()
		go func() {
			<-ctx.Done()
			shutCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_ = httpSrv.Shutdown(shutCtx)
		}()
		wsTarget = fmt.Sprintf("ws://127.0.0.1:%d/ws", *port)
		time.Sleep(150 * time.Millisecond)
	}

	osLabel := "Windows"
	if runtime.GOOS == "darwin" {
		osLabel = "macOS"
		scOK := input.CheckScreenCapturePermission()
		axOK := input.CheckAccessibilityPermission(true)
		log.Printf("[input] Registrazione schermo macOS (CGPreflightScreenCaptureAccess): %v", scOK)
		log.Printf("[input] Accessibilita macOS (AXIsProcessTrusted): %v", axOK)
		if !axOK {
			go func() {
				t := time.NewTicker(3 * time.Second)
				defer t.Stop()
				for {
					select {
					case <-ctx.Done():
						return
					case <-t.C:
						if input.CheckAccessibilityPermission(false) {
							log.Printf("[input] Accessibilita macOS ora CONCESSA: riavvio pulito host per attivare subito click e tastiera.")
							os.Exit(0)
						}
					}
				}
			}()
		}
	}
	fmt.Println("============================================================")
	fmt.Printf("  VERODESK — Controllo Remoto P2P 60 fps (v%s · %s)\n", protocol.HostVersion, osLabel)
	fmt.Println("============================================================")
	fmt.Println()
	fmt.Println("  Comunica questi due codici al tecnico:")
	fmt.Println()
	fmt.Printf("    ID VeroDesk :  %s\n", protocol.FormatCode(code))
	if *pin != "" {
		fmt.Printf("    PIN accesso :  %s\n", formatPINDisplay(*pin))
	} else {
		fmt.Println("    PIN accesso :  (nessuno — solo rete locale/test)")
	}
	fmt.Println()
	fmt.Printf("  Schermo       :  %dx%d @ %d fps (%s, %s)\n", w, h, *fps, encoder, *bitrate)
	if *signalingURL == "" && *localMode {
		fmt.Printf("  Viewer PC     :  http://localhost:%d\n", *port)
		for _, ip := range getLocalIPs() {
			fmt.Printf("  Viewer LAN    :  http://%s:%d\n", ip, *port)
		}
	} else {
		fmt.Printf("  Stato         :  Online e pronto (%s)\n", wsTarget)
	}
	fmt.Println()
	fmt.Println("  Lascia aperta questa finestra durante l'assistenza.")
	fmt.Println("  Chiudendola interrompi subito la connessione.")
	fmt.Println("============================================================")

	trustPath := filepath.Join(filepath.Dir(*cfgPathFlag), "trusted_viewers.json")
	agent := webrtcagent.NewHostAgent(webrtcagent.Options{
		SignalingURL:   wsTarget,
		Code:           code,
		PIN:            *pin,
		FPS:            *fps,
		Bitrate:        *bitrate,
		Encoder:        encoder,
		RequireConsent: *requireConsent,
		Unattended:     *unattended,
		DisableOverlay: *noOverlay,
		TrustStorePath: trustPath,
	})

	if err := agent.Run(ctx); err != nil {
		log.Fatalf("Errore fatale host: %v", err)
	}
}
