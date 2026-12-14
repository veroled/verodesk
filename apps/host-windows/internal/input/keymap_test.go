package input

import "testing"

func TestLookupScanKey(t *testing.T) {
	k, ok := LookupScanKey("Enter")
	if !ok || k.Code != 0x1C || k.Extended {
		t.Fatalf("Enter non valido: %+v ok=%v", k, ok)
	}
	arr, ok := LookupScanKey("ArrowUp")
	if !ok || arr.Code != 0x48 || !arr.Extended {
		t.Fatalf("ArrowUp deve avere Extended=true: %+v ok=%v", arr, ok)
	}
	if _, ok := LookupScanKey("TastoInesistente"); ok {
		t.Fatal("tasto inesistente non deve fare match")
	}
}

