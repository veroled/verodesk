//go:build darwin

package events

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func resolveMacBin(absPath, fallback string) string {
	if _, err := os.Stat(absPath); err == nil {
		return absPath
	}
	return fallback
}

func collectPlatformEvents(filter string, hours int) ([]Entry, error) {
	cutoff := time.Now().Add(-time.Duration(hours) * time.Hour)
	var entries []Entry

	// 1. Report di crash/panic reali su disco (veloce, zero sudo)
	home, _ := os.UserHomeDir()
	reportDirs := []string{"/Library/Logs/DiagnosticReports"}
	if home != "" {
		reportDirs = append(reportDirs, filepath.Join(home, "Library", "Logs", "DiagnosticReports"))
	}
	for _, dir := range reportDirs {
		items, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, it := range items {
			if it.IsDir() {
				continue
			}
			name := it.Name()
			low := strings.ToLower(name)
			if !strings.HasSuffix(low, ".panic") && !strings.HasSuffix(low, ".ips") && !strings.HasSuffix(low, ".crash") {
				continue
			}
			info, err := it.Info()
			if err != nil || info.ModTime().Before(cutoff) {
				continue
			}
			lvl := "error"
			src := "DiagnosticReports"
			if strings.Contains(low, "panic") || strings.Contains(low, "kernel") {
				lvl = "critical"
				src = "Kernel Panic"
			} else if idx := strings.IndexAny(name, "-_."); idx > 0 {
				src = name[:idx]
			}
			entries = append(entries, Entry{
				Time:    info.ModTime().Format("2006-01-02 15:04:05"),
				ID:      0,
				Level:   lvl,
				Source:  src,
				LogName: "DiagnosticReports",
				Message: "Report diagnostico macOS generato: " + name,
				Count:   1,
			})
		}
	}

	// 2. Eventi di spegnimento / sleep / wake da pmset (veloce)
	if filter == "crash" || filter == "system" {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		out, err := exec.CommandContext(ctx, resolveMacBin("/usr/bin/pmset", "pmset"), "-g", "log").Output()
		cancel()
		if err == nil && len(out) > 0 {
			lines := strings.Split(string(out), "\n")
			found := 0
			for i := len(lines) - 1; i >= 0 && found < 20; i-- {
				line := strings.TrimSpace(lines[i])
				if line == "" {
					continue
				}
				low := strings.ToLower(line)
				if !strings.Contains(low, "shutdown cause") && !strings.Contains(low, "entering sleep") && !strings.Contains(low, "wake from") && !strings.Contains(low, "darkwake") {
					continue
				}
				ts := ""
				msg := line
				if len(line) >= 19 && line[4] == '-' && line[7] == '-' {
					ts = line[:19]
					if t, perr := time.ParseInLocation("2006-01-02 15:04:05", ts, time.Local); perr == nil && t.Before(cutoff) {
						continue
					}
					if len(line) > 26 {
						msg = strings.TrimSpace(line[26:])
					}
				}
				lvl := "power"
				if strings.Contains(low, "shutdown cause") && !strings.Contains(low, "cause: 5") && !strings.Contains(low, "cause: 0") {
					lvl = "critical"
				}
				entries = append(entries, Entry{
					Time:    ts,
					ID:      0,
					Level:   lvl,
					Source:  "macOS Power",
					LogName: "Power",
					Message: msg,
					Count:   1,
				})
				found++
			}
		}
	}

	// 3. Errori di sistema recenti da Unified Logging (solo per "errors" o "system", finestra limitata per velocità)
	if filter == "errors" || filter == "system" {
		logHours := hours
		if logHours > 6 {
			logHours = 6 // macOS unified log oltre 6h può richiedere molti secondi
		}
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		cmd := exec.CommandContext(
			ctx,
			resolveMacBin("/usr/bin/log", "log"),
			"show",
			"--last",
			fmt.Sprintf("%dh", logHours),
			"--style", "ndjson",
			"--predicate", "messageType == 17",
		)
		out, _ := cmd.Output()
		cancel()
		if len(out) > 0 {
			sc := bufio.NewScanner(bytes.NewReader(out))
			sc.Buffer(make([]byte, 0, 64*1024), 512*1024)
			var logRows []Entry
			for sc.Scan() {
				var row struct {
					Timestamp        string `json:"timestamp"`
					ProcessImagePath string `json:"processImagePath"`
					Subsystem        string `json:"subsystem"`
					EventMessage     string `json:"eventMessage"`
				}
				if json.Unmarshal(sc.Bytes(), &row) != nil || strings.TrimSpace(row.EventMessage) == "" {
					continue
				}
				ts := row.Timestamp
				if len(ts) >= 19 {
					ts = ts[:19]
				}
				src := filepath.Base(row.ProcessImagePath)
				if src == "" || src == "." {
					src = row.Subsystem
				}
				if src == "" {
					src = "macOS"
				}
				logRows = append(logRows, Entry{
					Time:    ts,
					ID:      0,
					Level:   "error",
					Source:  src,
					LogName: "UnifiedLog",
					Message: row.EventMessage,
					Count:   1,
				})
			}
			// Prende i più recenti (gli ultimi emessi da log show)
			for i := len(logRows) - 1; i >= 0 && len(entries) < 80; i-- {
				entries = append(entries, logRows[i])
			}
		}
	}

	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].Time > entries[j].Time
	})
	return entries, nil
}
