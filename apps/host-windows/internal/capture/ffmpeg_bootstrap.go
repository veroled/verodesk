package capture

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const defaultFFmpegWinURL = "https://desk.verotek.io/download/ffmpeg-win64.zip"

// HasUsableFFmpeg verifica se ResolveFFmpegPath punta a un eseguibile realmente presente.
func HasUsableFFmpeg() bool {
	p := ResolveFFmpegPath()
	if p == "" {
		return false
	}
	if p == "ffmpeg" {
		_, err := exec.LookPath("ffmpeg")
		return err == nil
	}
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// EnsureFFmpeg garantisce la presenza di ffmpeg.exe su Windows senza richiedere PowerShell o WinGet:
// se assente, lo scarica automaticamente da desk.verotek.io in %LOCALAPPDATA%\VeroDesk\ffmpeg.exe.
func EnsureFFmpeg(ctx context.Context, onStatus func(string)) (string, error) {
	if HasUsableFFmpeg() {
		return ResolveFFmpegPath(), nil
	}
	if runtime.GOOS != "windows" {
		return ResolveFFmpegPath(), fmt.Errorf("ffmpeg non trovato nel sistema")
	}

	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			base = home
		} else {
			base = "."
		}
	}
	dir := filepath.Join(base, "VeroDesk")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("creazione cartella %s: %w", dir, err)
	}
	targetExe := filepath.Join(dir, "ffmpeg.exe")
	if st, err := os.Stat(targetExe); err == nil && !st.IsDir() && st.Size() > 1_000_000 {
		SetFFmpegPath(targetExe)
		return targetExe, nil
	}

	if onStatus != nil {
		onStatus("Preparazione motore video (primo avvio)...")
	}

	dlURL := os.Getenv("VERODESK_FFMPEG_URL")
	if dlURL == "" {
		dlURL = defaultFFmpegWinURL
	}

	tmpZip := filepath.Join(dir, "ffmpeg-win64.zip.tmp")
	defer os.Remove(tmpZip)

	if err := downloadFileWithProgress(ctx, dlURL, tmpZip, func(pct int) {
		if onStatus != nil {
			onStatus(fmt.Sprintf("Preparazione motore video (primo avvio): %d%%", pct))
		}
	}); err != nil {
		return "", fmt.Errorf("download motore video: %w", err)
	}

	if onStatus != nil {
		onStatus("Installazione motore video...")
	}
	if err := extractSingleExeFromZip(tmpZip, targetExe); err != nil {
		return "", fmt.Errorf("estrazione motore video: %w", err)
	}

	SetFFmpegPath(targetExe)
	if onStatus != nil {
		onStatus("Motore video pronto.")
	}
	return targetExe, nil
}

func downloadFileWithProgress(ctx context.Context, urlStr, dstPath string, onPct func(int)) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, urlStr, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "VeroDeskHost/0.4.0")

	client := &http.Client{Timeout: 180 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d da %s", resp.StatusCode, urlStr)
	}

	out, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer out.Close()

	total := resp.ContentLength
	var written int64
	lastPct := -1
	buf := make([]byte, 64*1024)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := out.Write(buf[:n]); werr != nil {
				return werr
			}
			written += int64(n)
			if total > 0 && onPct != nil {
				pct := int((written * 100) / total)
				if pct > 100 {
					pct = 100
				}
				if pct != lastPct && (pct%5 == 0 || pct == 100) {
					lastPct = pct
					onPct(pct)
				}
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return rerr
		}
	}
	return out.Close()
}

func extractSingleExeFromZip(zipPath, targetExe string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()

	var exeFile *zip.File
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		lower := strings.ToLower(filepath.Base(f.Name))
		if lower == "ffmpeg.exe" || strings.HasSuffix(lower, ".exe") {
			exeFile = f
			if lower == "ffmpeg.exe" {
				break
			}
		}
	}
	if exeFile == nil {
		return fmt.Errorf("nessun file .exe trovato nell'archivio")
	}

	rc, err := exeFile.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	tmpExe := targetExe + ".tmp"
	out, err := os.OpenFile(tmpExe, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, rc); err != nil {
		out.Close()
		os.Remove(tmpExe)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmpExe)
		return err
	}
	_ = os.Remove(targetExe)
	return os.Rename(tmpExe, targetExe)
}
