package input

import "testing"

func TestLookupDarwinKey(t *testing.T) {
	if code, ok := LookupDarwinKey("Enter"); !ok || code != 0x24 {
		t.Fatalf("Enter macOS non valido: 0x%X ok=%v", code, ok)
	}
	if code, ok := LookupDarwinKey("MetaLeft"); !ok || code != 0x37 {
		t.Fatalf("MetaLeft (Command) macOS non valido: 0x%X ok=%v", code, ok)
	}
	if _, ok := LookupDarwinKey("TastoInesistente"); ok {
		t.Fatal("tasto inesistente non deve fare match")
	}
}

