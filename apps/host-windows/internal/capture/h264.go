package capture

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ErrCaptureStalled segnala che FFmpeg non ha prodotto fotogrammi entro la finestra del watchdog.
var ErrCaptureStalled = errors.New("cattura video bloccata (watchdog 0 frame)")

var (
	ffmpegPathMu     sync.Mutex
	cachedFFmpegPath string
)

// SetFFmpegPath aggiorna esplicitamente il percorso di ffmpeg (usato dopo auto-bootstrap).
func SetFFmpegPath(p string) {
	ffmpegPathMu.Lock()
	cachedFFmpegPath = p
	ffmpegPathMu.Unlock()
}

// ResolveFFmpegPath trova ffmpeg nel PATH oppure nei percorsi standard Windows/macOS (VeroDesk AppData, WinGet, Chocolatey, Homebrew).
func ResolveFFmpegPath() string {
	ffmpegPathMu.Lock()
	defer ffmpegPathMu.Unlock()

	if cachedFFmpegPath != "" && cachedFFmpegPath != "ffmpeg" {
		if st, err := os.Stat(cachedFFmpegPath); err == nil && !st.IsDir() {
			return cachedFFmpegPath
		}
	}

	if p, err := exec.LookPath("ffmpeg"); err == nil && p != "" {
		cachedFFmpegPath = p
		return cachedFFmpegPath
	}
	var candidates []string
	if runtime.GOOS == "windows" {
		if exe, err := os.Executable(); err == nil {
			candidates = append(candidates, filepath.Join(filepath.Dir(exe), "ffmpeg.exe"))
		}
		if la := os.Getenv("LOCALAPPDATA"); la != "" {
			candidates = append(candidates, filepath.Join(la, "VeroDesk", "ffmpeg.exe"))
			candidates = append(candidates, filepath.Join(la, "Microsoft", "WinGet", "Links", "ffmpeg.exe"))
			if matches, err := filepath.Glob(filepath.Join(la, "Microsoft", "WinGet", "Packages", "*FFmpeg*", "*", "bin", "ffmpeg.exe")); err == nil {
				candidates = append(candidates, matches...)
			}
			if matches, err := filepath.Glob(filepath.Join(la, "Microsoft", "WinGet", "Packages", "*FFmpeg*", "*", "*", "bin", "ffmpeg.exe")); err == nil {
				candidates = append(candidates, matches...)
			}
		}
		candidates = append(candidates,
			`C:\ffmpeg\bin\ffmpeg.exe`,
			`C:\Program Files\ffmpeg\bin\ffmpeg.exe`,
			`C:\ProgramData\chocolatey\bin\ffmpeg.exe`,
		)
	} else if runtime.GOOS == "darwin" {
		candidates = append(candidates, "/opt/homebrew/bin/ffmpeg", "/usr/local/bin/ffmpeg")
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			cachedFFmpegPath = c
			return cachedFFmpegPath
		}
	}
	cachedFFmpegPath = "ffmpeg"
	return cachedFFmpegPath
}

// AccessUnit rappresenta un fotogramma H.264 Annex-B pronto per WebRTC RTP.
type AccessUnit struct {
	Data       []byte
	Duration   time.Duration
	IsKeyFrame bool
}

// NALSplitter separa uno stream H.264 Annex-B in unità di accesso (fotogrammi),
// memorizzando SPS/PPS per premetterli sempre ai keyframe IDR.
type NALSplitter struct {
	buf      []byte
	lastSPS  []byte
	lastPPS  []byte
	pending  []byte
	hasSlice bool
	isIDR    bool
}

// Feed accetta byte grezzi Annex-B e restituisce eventuali AccessUnit completi.
func (s *NALSplitter) Feed(chunk []byte, frameDuration time.Duration) []AccessUnit {
	s.buf = append(s.buf, chunk...)
	var out []AccessUnit

	for {
		start, startLen := findStartCode(s.buf, 0)
		if start < 0 {
			break
		}
		next, _ := findStartCode(s.buf, start+startLen)
		if next < 0 {
			// Mantiene solo dallo start code in avanti
			if start > 0 {
				s.buf = append(s.buf[:0], s.buf[start:]...)
			}
			break
		}

		nal := s.buf[start : next]
		body := s.buf[start+startLen : next]
		if len(body) > 0 {
			nalType := body[0] & 0x1F
			switch nalType {
			case 7: // SPS: precede sempre una nuova immagine
				if s.hasSlice {
					out = append(out, s.flush(frameDuration))
				}
				s.lastSPS = append([]byte(nil), nal...)
			case 8: // PPS: precede sempre una nuova immagine
				if s.hasSlice {
					out = append(out, s.flush(frameDuration))
				}
				s.lastPPS = append([]byte(nil), nal...)
			case 6, 9: // SEI / AUD: chiude il frame precedente se presente
				if s.hasSlice {
					out = append(out, s.flush(frameDuration))
				}
			case 5: // IDR slice (keyframe)
				// ISO 14496-10 §7.3.3: il primo campo dello slice header è first_mb_in_slice (ue(v)).
				// Vale 0 (inizio nuovo fotogramma) se e solo se il bit MSB di body[1] è 1.
				// Gli encoder multi-slice (es. libx264 -tune zerolatency / sliced-threads) emettono
				// più slice per lo stesso fotogramma: vanno accodate nello stesso AccessUnit.
				isFirstSlice := len(body) > 1 && (body[1]&0x80) != 0
				if s.hasSlice && (isFirstSlice || !s.isIDR) {
					out = append(out, s.flush(frameDuration))
				}
				if !s.hasSlice {
					if len(s.lastSPS) > 0 {
						s.pending = append(s.pending, s.lastSPS...)
					}
					if len(s.lastPPS) > 0 {
						s.pending = append(s.pending, s.lastPPS...)
					}
					s.hasSlice = true
					s.isIDR = true
				}
				s.pending = append(s.pending, nal...)
			case 1: // Non-IDR slice
				isFirstSlice := len(body) > 1 && (body[1]&0x80) != 0
				if s.hasSlice && (isFirstSlice || s.isIDR) {
					out = append(out, s.flush(frameDuration))
				}
				if !s.hasSlice {
					s.hasSlice = true
					s.isIDR = false
				}
				s.pending = append(s.pending, nal...)
			}
		}

		// Avanza il buffer
		remaining := len(s.buf) - next
		copy(s.buf, s.buf[next:])
		s.buf = s.buf[:remaining]
	}

	return out
}

func (s *NALSplitter) flush(dur time.Duration) AccessUnit {
	data := append([]byte(nil), s.pending...)
	au := AccessUnit{
		Data:       data,
		Duration:   dur,
		IsKeyFrame: s.isIDR,
	}
	s.pending = s.pending[:0]
	s.hasSlice = false
	s.isIDR = false
	return au
}

func findStartCode(b []byte, offset int) (int, int) {
	n := len(b)
	for i := offset; i+2 < n; i++ {
		if b[i] == 0x00 && b[i+1] == 0x00 {
			if b[i+2] == 0x01 {
				return i, 3
			}
			if i+3 < n && b[i+2] == 0x00 && b[i+3] == 0x01 {
				return i, 4
			}
		}
	}
	return -1, 0
}

// Config definisce i parametri della cattura schermo.
type Config struct {
	FPS     int
	Bitrate string
	Encoder string // auto | amf | nvenc | qsv | videotoolbox | x264
	Input   string // auto | amf | ddagrab | gdigrab | avfoundation
	GOOS    string // vuoto = runtime.GOOS (utile per test cross-platform)
	// Monitor da catturare: Screen = "Capture screen N" (macOS) / output_idx ddagrab (Windows, adattatore 0).
	Screen int
	// Rettangolo del monitor nel desktop virtuale Windows (solo per gdigrab, Width>0 = attivo).
	OffsetX, OffsetY, Width, Height int
}

// DetectEncoder rileva il miglior encoder H.264 disponibile su FFmpeg per il sistema corrente.
func DetectEncoder(preferred string) string {
	if preferred != "" && preferred != "auto" {
		return preferred
	}
	type cand struct {
		name string
		args []string
	}
	var candidates []cand
	if runtime.GOOS == "darwin" {
		candidates = []cand{
			{"videotoolbox", []string{"-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "color=c=black:s=320x180:d=0.1", "-pix_fmt", "nv12", "-c:v", "h264_videotoolbox", "-realtime", "true", "-f", "null", "-"}},
		}
	} else {
		// Priorita': nvenc (GPU dedicata NVIDIA) -> amf (AMD) -> qsv (Intel) -> x264
		// Evita che su workstation Ryzen (iGPU AMD) + NVIDIA dedicata venga scelta vsrc_amf sulla iGPU vuota.
		candidates = []cand{
			{"nvenc", []string{"-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "color=c=black:s=320x180:d=0.1", "-pix_fmt", "nv12", "-c:v", "h264_nvenc", "-preset", "p1", "-tune", "ull", "-f", "null", "-"}},
			{"amf", []string{"-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "color=c=black:s=320x180:d=0.1", "-pix_fmt", "nv12", "-c:v", "h264_amf", "-usage", "ultralowlatency", "-f", "null", "-"}},
			{"qsv", []string{"-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "color=c=black:s=320x180:d=0.1", "-pix_fmt", "nv12", "-c:v", "h264_qsv", "-preset", "veryfast", "-f", "null", "-"}},
		}
	}
	ffmpegBin := ResolveFFmpegPath()
	for _, c := range candidates {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		cmd := exec.CommandContext(ctx, ffmpegBin, c.args...)
		configureCmdWindow(cmd)
		err := cmd.Run()
		cancel()
		if err == nil {
			return c.name
		}
	}
	return "x264"
}

// BuildFFmpegArgs costruisce gli argomenti FFmpeg ottimizzati per bassa latenza WebRTC (Windows + macOS).
func BuildFFmpegArgs(cfg Config) []string {
	fps := cfg.FPS
	if fps <= 0 {
		fps = 60
	}
	bitrate := cfg.Bitrate
	if bitrate == "" {
		bitrate = "6M"
	}
	goos := cfg.GOOS
	if goos == "" {
		goos = runtime.GOOS
	}
	fpsStr := fmt.Sprintf("%d", fps)

	var base []string
	enc := strings.ToLower(cfg.Encoder)
	inp := strings.ToLower(cfg.Input)
	if goos == "darwin" {
		// Usa direttamente il nome logico "Capture screen 0:none": immune agli spostamenti di indice Continuity Camera
		// e azzera i 5s di blocco sincrono di ffmpeg -list_devices sui dispositivi Apple vicini.
		base = []string{
			"-hide_banner",
			"-loglevel", "warning",
			"-fflags", "nobuffer",
			"-flags", "low_delay",
			"-f", "avfoundation",
			"-framerate", fpsStr,
			"-pixel_format", "uyvy422",
			"-capture_cursor", "1",
			"-i", fmt.Sprintf("Capture screen %d:none", max(cfg.Screen, 0)),
		}
	} else if inp == "gdigrab" {
		// Fallback universale Windows GDI (funziona anche quando DXGI/AMF fallisce o va in stallo)
		base = []string{
			"-hide_banner",
			"-loglevel", "warning",
			"-fflags", "nobuffer",
			"-flags", "low_delay",
			"-f", "gdigrab",
			"-framerate", fpsStr,
			"-draw_mouse", "1",
		}
		if cfg.Width > 0 && cfg.Height > 0 {
			base = append(base,
				"-offset_x", fmt.Sprintf("%d", cfg.OffsetX),
				"-offset_y", fmt.Sprintf("%d", cfg.OffsetY),
				"-video_size", fmt.Sprintf("%dx%d", cfg.Width, cfg.Height),
			)
		}
		base = append(base, "-i", "desktop")
	} else if enc == "amf" && inp != "ddagrab" && cfg.Screen <= 0 {
		// Cattura 100% GPU zero-copy AMD AMF (VRAM -> h264_amf, 60.0 fps fissi, 0% CPU)
		base = []string{
			"-hide_banner",
			"-loglevel", "warning",
			"-fflags", "nobuffer",
			"-flags", "low_delay",
			"-f", "lavfi",
			"-i", fmt.Sprintf("vsrc_amf=framerate=%s", fpsStr),
		}
	} else {
		base = []string{
			"-hide_banner",
			"-loglevel", "warning",
			"-fflags", "nobuffer",
			"-flags", "low_delay",
			"-f", "lavfi",
			"-i", fmt.Sprintf("ddagrab=output_idx=%d:framerate=%s:draw_mouse=1:dup_frames=1,hwdownload,format=bgra", max(cfg.Screen, 0), fpsStr),
		}
	}

	switch enc {
	case "videotoolbox":
		return append(base,
			"-vf", fmt.Sprintf("setpts=PTS-STARTPTS,scale=min(1920\\,iw):-2,fps=%d,format=nv12", fps),
			"-c:v", "h264_videotoolbox",
			"-realtime", "true",
			"-allow_sw", "1",
			"-profile:v", "baseline",
			"-b:v", bitrate,
			"-maxrate", bitrate,
			"-bf", "0",
			"-g", fmt.Sprintf("%d", fps),
			"-force_key_frames", "expr:gte(t,n_forced*1)",
			"-flush_packets", "1",
			"-f", "h264",
			"pipe:1",
		)
	case "amf":
		return append(base,
			"-c:v", "h264_amf",
			"-usage", "ultralowlatency",
			"-quality", "speed",
			"-profile:v", "constrained_baseline",
			"-rc", "cbr",
			"-b:v", bitrate,
			"-maxrate", bitrate,
			"-bufsize", "2M",
			"-bf", "0",
			"-g", fmt.Sprintf("%d", fps*2),
			"-forced_idr", "true",
			"-force_key_frames", "expr:gte(t,n_forced*2)",
			"-aud", "1",
			"-flush_packets", "1",
			"-f", "h264",
			"pipe:1",
		)
	case "nvenc":
		return append(base,
			"-pix_fmt", "nv12",
			"-c:v", "h264_nvenc",
			"-preset", "p1",
			"-tune", "ull",
			"-profile:v", "baseline",
			"-rc", "cbr",
			"-b:v", bitrate,
			"-maxrate", bitrate,
			"-bufsize", "2M",
			"-bf", "0",
			"-g", fmt.Sprintf("%d", fps*2),
			"-forced-idr", "1",
			"-force_key_frames", "expr:gte(t,n_forced*2)",
			"-aud", "1",
			"-flush_packets", "1",
			"-f", "h264",
			"pipe:1",
		)
	case "qsv":
		return append(base,
			"-pix_fmt", "nv12",
			"-c:v", "h264_qsv",
			"-preset", "veryfast",
			"-profile:v", "baseline",
			"-b:v", bitrate,
			"-bf", "0",
			"-g", fmt.Sprintf("%d", fps*2),
			"-force_key_frames", "expr:gte(t,n_forced*2)",
			"-aud", "1",
			"-flush_packets", "1",
			"-f", "h264",
			"pipe:1",
		)
	default:
		if inp == "gdigrab" {
			return append(base,
				"-vf", "scale=trunc(iw/2)*2:trunc(ih/2)*2,format=yuv420p",
				"-c:v", "libx264",
				"-preset", "ultrafast",
				"-tune", "zerolatency",
				"-profile:v", "baseline",
				"-b:v", bitrate,
				"-maxrate", bitrate,
				"-bufsize", "2M",
				"-bf", "0",
				"-g", fmt.Sprintf("%d", fps*2),
				"-force_key_frames", "expr:gte(t,n_forced*2)",
				"-x264-params", "aud=1:repeat-headers=1",
				"-flush_packets", "1",
				"-f", "h264",
				"pipe:1",
			)
		}
		if goos == "darwin" {
			return append(base,
				"-vf", fmt.Sprintf("setpts=PTS-STARTPTS,scale=min(1920\\,iw):-2,fps=%d,format=yuv420p", fps),
				"-c:v", "libx264",
				"-preset", "ultrafast",
				"-tune", "zerolatency",
				"-profile:v", "baseline",
				"-b:v", bitrate,
				"-maxrate", bitrate,
				"-bufsize", "2M",
				"-bf", "0",
				"-g", fmt.Sprintf("%d", fps*2),
				"-force_key_frames", "expr:gte(t,n_forced*2)",
				"-x264-params", "aud=1:repeat-headers=1",
				"-flush_packets", "1",
				"-f", "h264",
				"pipe:1",
			)
		}
		return append(base,
			"-pix_fmt", "yuv420p",
			"-c:v", "libx264",
			"-preset", "ultrafast",
			"-tune", "zerolatency",
			"-profile:v", "baseline",
			"-b:v", bitrate,
			"-maxrate", bitrate,
			"-bufsize", "2M",
			"-bf", "0",
			"-g", fmt.Sprintf("%d", fps*2),
			"-force_key_frames", "expr:gte(t,n_forced*2)",
			"-x264-params", "aud=1:repeat-headers=1",
			"-flush_packets", "1",
			"-f", "h264",
			"pipe:1",
		)
	}
}

// Stream avvia la cattura FFmpeg e invia ogni AccessUnit al callback onFrame fino alla cancellazione di ctx.
func Stream(ctx context.Context, cfg Config, onFrame func(AccessUnit)) error {
	args := BuildFFmpegArgs(cfg)
	cmd := exec.CommandContext(ctx, ResolveFFmpegPath(), args...)
	configureCmdWindow(cmd)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("stdout pipe: %w", err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("avvio ffmpeg (%s): %w", cfg.Encoder, err)
	}

	log.Printf("[capture] Avviata cattura GPU (%s, input=%s, %d fps, %s)", cfg.Encoder, cfg.Input, cfg.FPS, cfg.Bitrate)

	frameDur := time.Second / time.Duration(max(cfg.FPS, 1))
	splitter := &NALSplitter{}
	tmp := make([]byte, 32*1024)
	startedAt := time.Now()
	lastFrameAt := startedAt
	var frameCount atomic.Int64
	var bytesRead atomic.Int64
	var lastFrameNs atomic.Int64
	var stalled atomic.Bool

	// Watchdog: se FFmpeg non produce il 1° frame entro la finestra iniziale (7.5s su macOS avfoundation, 4.5s altrove) o si blocca per >6s, termina subito
	firstFrameTimeout := 4500 * time.Millisecond
	if runtime.GOOS == "darwin" || strings.EqualFold(cfg.Input, "avfoundation") {
		firstFrameTimeout = 7500 * time.Millisecond
	}
	wdDone := make(chan struct{})
	go func() {
		t := time.NewTicker(400 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-wdDone:
				return
			case <-t.C:
				fc := frameCount.Load()
				if fc == 0 && time.Since(startedAt) > firstFrameTimeout {
					log.Printf("[capture] Watchdog: 0 frame dopo %v (%s/%s, bytes=%d), forzo riavvio/fallback", firstFrameTimeout, cfg.Encoder, cfg.Input, bytesRead.Load())
					stalled.Store(true)
					if cmd.Process != nil {
						_ = cmd.Process.Kill()
					}
					return
				}
				if fc > 0 {
					last := time.Unix(0, lastFrameNs.Load())
					if time.Since(last) > 6*time.Second {
						log.Printf("[capture] Watchdog: stream fermo da >6s (%s/%s), forzo riavvio", cfg.Encoder, cfg.Input)
						stalled.Store(true)
						if cmd.Process != nil {
							_ = cmd.Process.Kill()
						}
						return
					}
				}
			}
		}
	}()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			n, rerr := stdout.Read(tmp)
			if n > 0 {
				bytesRead.Add(int64(n))
				units := splitter.Feed(tmp[:n], frameDur)
				for _, u := range units {
					now := time.Now()
					dt := now.Sub(lastFrameAt)
					lastFrameAt = now
					frameCount.Add(1)
					lastFrameNs.Store(now.UnixNano())
					// Durata reale tra due fotogrammi: tagliarla (es. a 120 ms dopo una pausa) disallinea
					// l'orologio RTP dal tempo reale e il browser gonfia il buffer di riproduzione (cursore "fermo" per secondi).
					if dt < 4*time.Millisecond {
						dt = frameDur
					} else if dt > 5*time.Second {
						dt = 5 * time.Second
					}
					u.Duration = dt
					onFrame(u)
				}
			}
			if rerr != nil {
				if rerr != io.EOF && ctx.Err() == nil && !stalled.Load() {
					log.Printf("[capture] Lettura interrotta: %v", rerr)
				}
				return
			}
		}
	}()

	wg.Wait()
	close(wdDone)
	waitErr := cmd.Wait()
	if ctx.Err() != nil {
		return nil
	}
	if stalled.Load() {
		return fmt.Errorf("%w (%s/%s): %s", ErrCaptureStalled, cfg.Encoder, cfg.Input, strings.TrimSpace(stderr.String()))
	}
	if waitErr != nil {
		return fmt.Errorf("ffmpeg terminato (%v): %s", waitErr, stderr.String())
	}
	return nil
}

