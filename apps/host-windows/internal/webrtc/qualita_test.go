package webrtcagent

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/pion/webrtc/v4"

	"verodesk/host-windows/internal/capture"
)

// cattureFinte registra le catture avviate e quante ne girano insieme.
type cattureFinte struct {
	mu       sync.Mutex
	attive   int
	insieme  int
	avviate  []capture.Config
	avvio    chan capture.Config
	primo    chan struct{}
	chiusura time.Duration
}

func (c *cattureFinte) flusso(ctx context.Context, cfg capture.Config, onFrame func(capture.AccessUnit)) error {
	c.mu.Lock()
	c.attive++
	c.insieme = max(c.insieme, c.attive)
	c.avviate = append(c.avviate, cfg)
	c.mu.Unlock()
	c.avvio <- cfg
	select {
	case <-c.primo:
		onFrame(capture.AccessUnit{Data: []byte{0, 0, 0, 1, 0x65}, IsKeyFrame: true, Duration: time.Millisecond})
	case <-ctx.Done():
	}
	<-ctx.Done()
	time.Sleep(c.chiusura) // ffmpeg impiega un momento a lasciare la scheda video
	c.mu.Lock()
	c.attive--
	c.mu.Unlock()
	return nil
}

func agenteFinto(t *testing.T) (*HostAgent, *cattureFinte, context.Context) {
	t.Helper()
	c := &cattureFinte{avvio: make(chan capture.Config, 20), primo: make(chan struct{}, 20), chiusura: 80 * time.Millisecond}
	a := NewHostAgent(Options{FPS: 60, Bitrate: "8M", Encoder: "x264", DisableOverlay: true, TrustStorePath: filepath.Join(t.TempDir(), "t.json")})
	a.flusso = c.flusso
	pc, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	vt, err := webrtc.NewTrackLocalStaticSample(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeH264}, "video", "prova")
	if err != nil {
		t.Fatal(err)
	}
	ctx, ferma := context.WithCancel(context.Background())
	a.pc, a.videoTrack, a.parentCtx = pc, vt, ctx
	t.Cleanup(func() { ferma(); a.stopCaptureOnly(); _ = pc.Close() })
	return a, c, ctx
}

func (c *cattureFinte) attendi(t *testing.T) capture.Config {
	t.Helper()
	select {
	case cfg := <-c.avvio:
		return cfg
	case <-time.After(3 * time.Second):
		t.Fatal("la cattura non è partita")
		return capture.Config{}
	}
}

func attendiAttiva(t *testing.T, a *HostAgent) {
	t.Helper()
	for fine := time.Now().Add(3 * time.Second); time.Now().Before(fine); time.Sleep(time.Millisecond) {
		a.sessMu.Lock()
		ok := a.capAttiva
		a.sessMu.Unlock()
		if ok {
			return
		}
	}
	t.Fatal("nessun fotogramma")
}

// Sul PC Windows il cambio qualità apriva due catture insieme: la seconda restava a zero fotogrammi.
func TestCambioQualitaUnaCatturaAllaVolta(t *testing.T) {
	a, c, ctx := agenteFinto(t)
	a.restartCapture(ctx, a.videoTrack, 60, "10M")
	c.primo <- struct{}{}
	c.attendi(t)
	attendiAttiva(t, a)
	a.restartCapture(ctx, a.videoTrack, 30, "3M")
	if cfg := c.attendi(t); cfg.Bitrate != "3M" {
		t.Fatalf("qualità = %s", cfg.Bitrate)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.insieme != 1 {
		t.Fatalf("%d catture insieme", c.insieme)
	}
}

// Il viewer manda la qualità appena si apre il canale, mentre la cattura sta partendo.
func TestQualitaSceltaSubitoValeDallaPrimaCattura(t *testing.T) {
	a, c, ctx := agenteFinto(t)
	a.restartCapture(ctx, a.videoTrack, 60, "8M")
	a.restartCapture(ctx, a.videoTrack, 30, "3M")
	if cfg := c.attendi(t); cfg.Bitrate != "3M" {
		t.Fatalf("prima cattura a %s", cfg.Bitrate)
	}
}

func TestQualitaSceltaDuranteAvvioApplicataAlPrimoFotogramma(t *testing.T) {
	a, c, ctx := agenteFinto(t)
	a.restartCapture(ctx, a.videoTrack, 60, "10M")
	c.attendi(t)
	a.restartCapture(ctx, a.videoTrack, 30, "3M")
	c.primo <- struct{}{}
	if cfg := c.attendi(t); cfg.Bitrate != "3M" {
		t.Fatalf("qualità = %s", cfg.Bitrate)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.insieme != 1 || len(c.avviate) != 2 {
		t.Fatalf("insieme=%d avviate=%d", c.insieme, len(c.avviate))
	}
}

func TestStessaQualitaNonRiavvia(t *testing.T) {
	a, c, ctx := agenteFinto(t)
	a.restartCapture(ctx, a.videoTrack, 30, "3M")
	c.primo <- struct{}{}
	c.attendi(t)
	attendiAttiva(t, a)
	a.cambiaQualita(30, "3M")
	a.cambiaQualita(60, "8M")
	if cfg := c.attendi(t); cfg.Bitrate != "8M" {
		t.Fatalf("riavvio inutile a %s", cfg.Bitrate)
	}
}
