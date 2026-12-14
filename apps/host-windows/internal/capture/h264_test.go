package capture

import (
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

