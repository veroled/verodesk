package capture

import (
	"bytes"
	"os/exec"
	"slices"
	"testing"
	"time"
)

func TestNALSplitterPrependsSPSPPSOnIDR(t *testing.T) {
	s := &NALSplitter{}
	// SPS (type 7) + PPS (type 8) + IDR (type 5) + Non-IDR (type 1) + AUD (type 9)
	stream := []byte{
		0x00, 0x00, 0x00, 0x01, 0x67, 0x42, 0xE0, 0x1F,
		0x00, 0x00, 0x00, 0x01, 0x68, 0xCE, 0x3C, 0x80,
		0x00, 0x00, 0x00, 0x01, 0x65, 0x88, 0x84,
		0x00, 0x00, 0x00, 0x01, 0x41, 0x9A, 0x22,
		0x00, 0x00, 0x00, 0x01, 0x09, 0x10,
		0x00, 0x00, 0x00, 0x01, 0x09, 0x10,
	}

	units := s.Feed(stream, 16*time.Millisecond)
	if len(units) < 2 {
		t.Fatalf("attesi almeno 2 frame, ottenuti %d", len(units))
	}
	if !units[0].IsKeyFrame {
		t.Fatal("primo frame doveva essere keyframe IDR")
	}
	if len(units[0].Data) != 8+8+7 {
		t.Fatalf("atteso SPS+PPS+IDR (23 byte), ottenuto %d byte", len(units[0].Data))
	}
	if units[1].IsKeyFrame {
		t.Fatal("secondo frame non doveva essere keyframe")
	}
}

func TestNALSplitterReassemblesMultiSliceFrames(t *testing.T) {
	s := &NALSplitter{}
	sps := []byte{0x00, 0x00, 0x00, 0x01, 0x67, 0x42, 0xE0, 0x1F}
	pps := []byte{0x00, 0x00, 0x00, 0x01, 0x68, 0xCE, 0x3C, 0x80}
	aud := []byte{0x00, 0x00, 0x00, 0x01, 0x09, 0x10}

	// Frame 1: IDR con 3 slice (first_mb=0 -> 0x88, first_mb>0 -> 0x02, 0x04)
	idr0 := []byte{0x00, 0x00, 0x00, 0x01, 0x65, 0x88, 0x84}
	idr1 := []byte{0x00, 0x00, 0x00, 0x01, 0x65, 0x02, 0x11}
	idr2 := []byte{0x00, 0x00, 0x00, 0x01, 0x65, 0x04, 0x22}

	// Frame 2: Non-IDR con 3 slice (first_mb=0 -> 0x9A, first_mb>0 -> 0x20, 0x10)
	p0 := []byte{0x00, 0x00, 0x00, 0x01, 0x41, 0x9A, 0x22}
	p1 := []byte{0x00, 0x00, 0x00, 0x01, 0x41, 0x20, 0x33}
	p2 := []byte{0x00, 0x00, 0x00, 0x01, 0x41, 0x10, 0x44}

	var stream []byte
	for _, part := range [][]byte{aud, sps, pps, idr0, idr1, idr2, aud, p0, p1, p2, aud, aud} {
		stream = append(stream, part...)
	}

	units := s.Feed(stream, 16*time.Millisecond)
	if len(units) != 2 {
		t.Fatalf("attesi esattamente 2 AccessUnit per 2 frame multi-slice, ottenuti %d", len(units))
	}
	if !units[0].IsKeyFrame {
		t.Fatal("frame 0 doveva essere keyframe IDR")
	}
	wantIDR := append(append(append(append(append([]byte(nil), sps...), pps...), idr0...), idr1...), idr2...)
	if !bytes.Equal(units[0].Data, wantIDR) {
		t.Fatalf("frame 0 IDR multi-slice non riassemblato correttamente: got %d byte, want %d byte", len(units[0].Data), len(wantIDR))
	}
	if bytes.Count(units[0].Data, sps) != 1 {
		t.Fatalf("SPS deve comparire una sola volta nel keyframe multi-slice, trovato %d volte", bytes.Count(units[0].Data, sps))
	}

	if units[1].IsKeyFrame {
		t.Fatal("frame 1 non doveva essere keyframe")
	}
	wantP := append(append(append([]byte(nil), p0...), p1...), p2...)
	if !bytes.Equal(units[1].Data, wantP) {
		t.Fatalf("frame 1 Non-IDR multi-slice non riassemblato correttamente: got %d byte, want %d byte", len(units[1].Data), len(wantP))
	}
}

func TestNALSplitterMultiSliceWithoutAUD(t *testing.T) {
	s := &NALSplitter{}
	sps := []byte{0x00, 0x00, 0x00, 0x01, 0x67, 0x42, 0xE0, 0x1F}
	pps := []byte{0x00, 0x00, 0x00, 0x01, 0x68, 0xCE, 0x3C, 0x80}
	idr0 := []byte{0x00, 0x00, 0x00, 0x01, 0x65, 0x88, 0x84}
	idr1 := []byte{0x00, 0x00, 0x00, 0x01, 0x65, 0x02, 0x11}
	p0 := []byte{0x00, 0x00, 0x00, 0x01, 0x41, 0x9A, 0x22}
	p1 := []byte{0x00, 0x00, 0x00, 0x01, 0x41, 0x20, 0x33}
	pNext0 := []byte{0x00, 0x00, 0x00, 0x01, 0x41, 0x9A, 0x55}

	var stream []byte
	for _, part := range [][]byte{sps, pps, idr0, idr1, p0, p1, pNext0, sps} {
		stream = append(stream, part...)
	}

	units := s.Feed(stream, 16*time.Millisecond)
	if len(units) != 2 {
		t.Fatalf("senza AUD attesi 2 frame completi prima del 3° frame, ottenuti %d", len(units))
	}
	if !units[0].IsKeyFrame || len(units[0].Data) != len(sps)+len(pps)+len(idr0)+len(idr1) {
		t.Fatalf("frame 0 senza AUD incompleto: keyframe=%v len=%d", units[0].IsKeyFrame, len(units[0].Data))
	}
	if units[1].IsKeyFrame || len(units[1].Data) != len(p0)+len(p1) {
		t.Fatalf("frame 1 senza AUD incompleto: keyframe=%v len=%d", units[1].IsKeyFrame, len(units[1].Data))
	}
}

func TestNALSplitterRealFFmpegLibx264ZeroLatencyMultiSlice(t *testing.T) {
	ff := ResolveFFmpegPath()
	if _, err := exec.LookPath(ff); err != nil {
		t.Skip("ffmpeg non disponibile per il test reale multi-slice")
	}
	// Genera 10 frame reali 1280x720 con libx264 -tune zerolatency (sliced-threads=1, 8 slice per frame)
	cmd := exec.Command(ff,
		"-hide_banner", "-loglevel", "error",
		"-f", "lavfi", "-i", "testsrc2=s=1280x720:r=30",
		"-frames:v", "10",
		"-pix_fmt", "yuv420p",
		"-c:v", "libx264",
		"-preset", "ultrafast",
		"-tune", "zerolatency",
		"-profile:v", "baseline",
		"-x264-params", "aud=1:repeat-headers=1:slices=8",
		"-f", "h264", "pipe:1",
	)
	raw, err := cmd.Output()
	if err != nil {
		t.Fatalf("ffmpeg libx264 fallito: %v", err)
	}
	rawSlices := countSliceNALs(raw)
	if rawSlices < 20 {
		t.Fatalf("atteso bitstream multi-slice (>=20 slice per 10 frame), ottenute %d slice", rawSlices)
	}
	// Appende un AUD finale per forzare il flush anche del 10° frame
	raw = append(raw, 0x00, 0x00, 0x00, 0x01, 0x09, 0x10, 0x00, 0x00, 0x00, 0x01, 0x09, 0x10)

	// Simula lettura a chunk piccoli (32 KB come in Stream) per coprire anche slice a cavallo dei buffer
	s := &NALSplitter{}
	var units []AccessUnit
	const chunkSize = 4096
	for off := 0; off < len(raw); off += chunkSize {
		end := min(off+chunkSize, len(raw))
		units = append(units, s.Feed(raw[off:end], 33*time.Millisecond)...)
	}
	if len(units) != 10 {
		t.Fatalf("da 10 frame libx264 multi-slice (%d slice totali) attesi 10 AccessUnit, ottenuti %d", rawSlices, len(units))
	}
	if !units[0].IsKeyFrame {
		t.Fatal("il primo AccessUnit reale deve essere keyframe IDR")
	}
	totalOutSlices := 0
	var reassembled bytes.Buffer
	for idx, u := range units {
		sc := countSliceNALs(u.Data)
		if sc < 2 {
			t.Fatalf("frame %d contiene solo %d slice (multi-slice spezzato!)", idx, sc)
		}
		totalOutSlices += sc
		reassembled.Write(u.Data)
	}
	if totalOutSlices != rawSlices {
		t.Fatalf("perse delle slice nel riassemblaggio: in=%d out=%d", rawSlices, totalOutSlices)
	}
	// Verifica decodifica pulita (zero errori H.264) dei 10 AccessUnit riassemblati
	dec := exec.Command(ff, "-hide_banner", "-v", "error", "-xerror", "-f", "h264", "-i", "pipe:0", "-f", "null", "-")
	dec.Stdin = &reassembled
	if decOut, decErr := dec.CombinedOutput(); decErr != nil {
		t.Fatalf("decodifica H.264 dei frame riassemblati fallita (%v): %s", decErr, string(decOut))
	}
}

func countSliceNALs(b []byte) int {
	count := 0
	pos := 0
	for {
		st, sl := findStartCode(b, pos)
		if st < 0 || st+sl >= len(b) {
			break
		}
		nt := b[st+sl] & 0x1F
		if nt == 1 || nt == 5 {
			count++
		}
		pos = st + sl
	}
	return count
}

func TestBuildFFmpegArgsDarwinVideoToolbox(t *testing.T) {
	args := BuildFFmpegArgs(Config{
		FPS:     60,
		Bitrate: "6M",
		Encoder: "videotoolbox",
		GOOS:    "darwin",
	})
	if !slices.Contains(args, "avfoundation") {
		t.Fatalf("atteso input avfoundation su darwin: %v", args)
	}
	if !slices.Contains(args, "h264_videotoolbox") {
		t.Fatalf("atteso encoder h264_videotoolbox su darwin: %v", args)
	}
	if !slices.Contains(args, "uyvy422") {
		t.Fatalf("atteso -pixel_format uyvy422 per avvio rapido su darwin: %v", args)
	}
}

func TestBuildFFmpegArgsWindowsGdiGrabFallback(t *testing.T) {
	args := BuildFFmpegArgs(Config{
		FPS:     30,
		Bitrate: "6M",
		Encoder: "x264",
		Input:   "gdigrab",
		GOOS:    "windows",
	})
	if !slices.Contains(args, "gdigrab") {
		t.Fatalf("atteso fallback gdigrab su windows: %v", args)
	}
	if !slices.Contains(args, "libx264") {
		t.Fatalf("atteso encoder libx264 sul fallback gdigrab: %v", args)
	}
}

