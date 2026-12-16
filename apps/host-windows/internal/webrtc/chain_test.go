package webrtcagent

import (
	"testing"

	"verodesk/host-windows/internal/input"
)

func TestChainPrincipaleInvariata(t *testing.T) {
	c := buildCaptureChain("windows", 60, "8M", "nvenc", nil)
	if len(c) != 4 || c[0].Screen != 0 || c[3].Input != "gdigrab" || c[3].Width != 0 {
		t.Fatalf("catena principale cambiata: %+v", c)
	}
}

func TestChainSecondoMonitorWindows(t *testing.T) {
	m := &input.Monitor{Index: 1, X: 1920, Y: 0, Width: 2560, Height: 1440, Adapter: 0, Output: 1}
	c := buildCaptureChain("windows", 60, "8M", "amf", m)
	if c[0].Screen != 1 || c[3].OffsetX != 1920 || c[3].Width != 2560 {
		t.Fatalf("catena secondo monitor errata: %+v", c)
	}
}

func TestChainMonitorSuAltraGPU(t *testing.T) {
	m := &input.Monitor{Index: 2, X: -1280, Width: 1280, Height: 1024, Adapter: 1, Output: 0}
	c := buildCaptureChain("windows", 60, "8M", "nvenc", m)
	if len(c) != 1 || c[0].Input != "gdigrab" || c[0].OffsetX != -1280 {
		t.Fatalf("monitor su altra GPU deve usare solo gdigrab: %+v", c)
	}
}

func TestChainMac(t *testing.T) {
	c := buildCaptureChain("darwin", 60, "8M", "videotoolbox", &input.Monitor{Index: 1})
	if c[0].Screen != 1 || c[1].Screen != 1 {
		t.Fatalf("catena mac errata: %+v", c)
	}
}
