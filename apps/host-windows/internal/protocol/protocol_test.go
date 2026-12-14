package protocol

import "testing"

func TestNormalizeAndFormatCode(t *testing.T) {
	c, ok := NormalizeCode("482-917-305")
	if !ok || c != "482917305" {
		t.Fatalf("atteso 482917305, ottenuto %q (ok=%v)", c, ok)
	}
	if got := FormatCode(c); got != "482-917-305" {
		t.Fatalf("atteso 482-917-305, ottenuto %q", got)
	}
	if _, ok := NormalizeCode("12345"); ok {
		t.Fatal("codice corto non deve essere valido")
	}
}

func TestGenerateCode(t *testing.T) {
	c, err := GenerateCode()
	if err != nil {
		t.Fatalf("errore generazione codice: %v", err)
	}
	if _, ok := NormalizeCode(c); !ok {
		t.Fatalf("codice generato non valido: %q", c)
	}
	if c[0] == '0' {
		t.Fatalf("prima cifra non deve essere 0: %q", c)
	}
}

