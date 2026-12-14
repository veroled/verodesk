package wol

import (
	"bytes"
	"testing"
)

func TestNormalizeMAC(t *testing.T) {
	got, ok := NormalizeMAC("b4-2e-99-a8-fe-4a")
	if !ok || got != "B4:2E:99:A8:FE:4A" {
		t.Fatalf("atteso B4:2E:99:A8:FE:4A, ottenuto %q (ok=%v)", got, ok)
	}
	if _, ok := NormalizeMAC("1234"); ok {
		t.Fatal("MAC troppo corto doveva essere rifiutato")
	}
}

func TestBuildMagicPacket(t *testing.T) {
	pkt, err := BuildMagicPacket("B4:2E:99:A8:FE:4A")
	if err != nil {
		t.Fatalf("errore inatteso: %v", err)
	}
	if len(pkt) != 102 {
		t.Fatalf("attesi 102 byte, ottenuti %d", len(pkt))
	}
	if !bytes.Equal(pkt[:6], []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}) {
		t.Fatal("header 6x0xFF non valido")
	}
	wantMac := []byte{0xB4, 0x2E, 0x99, 0xA8, 0xFE, 0x4A}
	for i := 0; i < 16; i++ {
		if !bytes.Equal(pkt[6+i*6:6+(i+1)*6], wantMac) {
			t.Fatalf("blocco MAC #%d non corrispondente", i)
		}
	}
}

func TestDetectCachedDoesNotPanic(t *testing.T) {
	info := DetectCached()
	if info.BIOSHint == "" {
		t.Fatal("atteso BIOSHint valorizzato")
	}
}
