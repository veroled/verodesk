package capture

import (
	"slices"
	"strings"
	"testing"
)

func TestArgsMacSecondoSchermo(t *testing.T) {
	args := BuildFFmpegArgs(Config{FPS: 60, Encoder: "videotoolbox", Input: "avfoundation", GOOS: "darwin", Screen: 1})
	if !slices.Contains(args, "Capture screen 1:none") {
		t.Fatalf("atteso Capture screen 1, args=%v", args)
	}
}

func TestArgsWindowsDdagrabOutputIdx(t *testing.T) {
	args := BuildFFmpegArgs(Config{FPS: 60, Encoder: "nvenc", Input: "ddagrab", GOOS: "windows", Screen: 2})
	if !strings.Contains(strings.Join(args, " "), "ddagrab=output_idx=2:") {
		t.Fatalf("output_idx mancante: %v", args)
	}
}

func TestArgsWindowsAmfSecondoSchermoUsaDdagrab(t *testing.T) {
	j := strings.Join(BuildFFmpegArgs(Config{FPS: 60, Encoder: "amf", Input: "auto", GOOS: "windows", Screen: 1}), " ")
	if strings.Contains(j, "vsrc_amf") || !strings.Contains(j, "output_idx=1") {
		t.Fatalf("su schermo 1 deve usare ddagrab output_idx=1: %s", j)
	}
	j0 := strings.Join(BuildFFmpegArgs(Config{FPS: 60, Encoder: "amf", Input: "auto", GOOS: "windows"}), " ")
	if !strings.Contains(j0, "vsrc_amf") {
		t.Fatalf("schermo principale AMF deve restare vsrc_amf: %s", j0)
	}
}

func TestArgsGdigrabRettangolo(t *testing.T) {
	j := strings.Join(BuildFFmpegArgs(Config{FPS: 30, Encoder: "x264", Input: "gdigrab", GOOS: "windows", OffsetX: -1920, OffsetY: 0, Width: 1920, Height: 1080}), " ")
	if !strings.Contains(j, "-offset_x -1920 -offset_y 0 -video_size 1920x1080 -i desktop") {
		t.Fatalf("rettangolo gdigrab errato: %s", j)
	}
}
