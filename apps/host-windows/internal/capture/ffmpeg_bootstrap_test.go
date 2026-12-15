package capture

import (
	"archive/zip"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestExtractSingleExeFromZipAndDownload(t *testing.T) {
	tmp := t.TempDir()
	zipPath := filepath.Join(tmp, "sample.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, err := zw.Create("nested/bin/ffmpeg.exe")
	if err != nil {
		t.Fatal(err)
	}
	payload := []byte("MZ-FAKE-FFMPEG-BINARY-FOR-UNIT-TEST")
	if _, err := w.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, zipPath)
	}))
	defer srv.Close()

	dlZip := filepath.Join(tmp, "dl.zip")
	if err := downloadFileWithProgress(context.Background(), srv.URL, dlZip, nil); err != nil {
		t.Fatalf("downloadFileWithProgress failed: %v", err)
	}

	outExe := filepath.Join(tmp, "ffmpeg.exe")
	if err := extractSingleExeFromZip(dlZip, outExe); err != nil {
		t.Fatalf("extractSingleExeFromZip failed: %v", err)
	}
	got, err := os.ReadFile(outExe)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(payload) {
		t.Fatalf("contenuto estratto non corrispondente: got %q", string(got))
	}
}
