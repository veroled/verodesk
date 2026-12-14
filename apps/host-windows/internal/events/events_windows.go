//go:build windows

package events

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

type psEventRow struct {
	Time     string `json:"time"`
	ID       int    `json:"id"`
	LevelNum int    `json:"levelNum"`
	Source   string `json:"source"`
	LogName  string `json:"logName"`
	Message  string `json:"message"`
}

func mapWinLevel(levelNum, id int) string {
	switch id {
	case 41, 6008, 1001:
		return "critical"
	case 1074, 42, 107, 109, 6006:
		return "power"
	}
	switch levelNum {
	case 1:
		return "critical"
	case 2:
		return "error"
	case 3:
		return "warn"
	default:
		return "info"
	}
}

func collectPlatformEvents(filter string, hours int) ([]Entry, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	defer cancel()

	var queryBlock string
	switch filter {
	case "errors":
		queryBlock = fmt.Sprintf(`
$since = (Get-Date).AddHours(-%d)
$raw = @(Get-WinEvent -FilterHashtable @{LogName=@('System','Application'); Level=@(1,2); StartTime=$since} -MaxEvents 120 -ErrorAction SilentlyContinue)
`, hours)
	case "system":
		queryBlock = fmt.Sprintf(`
$since = (Get-Date).AddHours(-%d)
$raw = @(Get-WinEvent -FilterHashtable @{LogName='System'; Level=@(1,2,3); StartTime=$since} -MaxEvents 100 -ErrorAction SilentlyContinue)
`, hours)
	default: // "crash"
		queryBlock = fmt.Sprintf(`
$since = (Get-Date).AddHours(-%d)
$a = @(Get-WinEvent -FilterHashtable @{LogName='System'; Id=@(41,6008,1001,1074,42,107,109,6006,7031,4101,18,19,20); StartTime=$since} -MaxEvents 90 -ErrorAction SilentlyContinue)
$b = @(Get-WinEvent -FilterHashtable @{LogName=@('System','Application'); Level=1; StartTime=$since} -MaxEvents 30 -ErrorAction SilentlyContinue)
$raw = @($a + $b) | Sort-Object TimeCreated -Descending | Select-Object -First 120
`, hours)
	}

	script := `
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$OutputEncoding = [System.Text.Encoding]::UTF8
$ErrorActionPreference = 'SilentlyContinue'
` + queryBlock + `
$out = @()
foreach ($e in $raw) {
  if ($null -eq $e) { continue }
  $msg = ''
  if ($e.Message) {
    $msg = ($e.Message -replace '\r?\n', ' ' -replace '\s+', ' ').Trim()
    if ($msg.Length -gt 320) { $msg = $msg.Substring(0, 319) + '...' }
  }
  $out += [ordered]@{
    time     = $e.TimeCreated.ToString('yyyy-MM-dd HH:mm:ss')
    id       = [int]$e.Id
    levelNum = [int]$e.Level
    source   = [string]$e.ProviderName
    logName  = [string]$e.LogName
    message  = $msg
  }
}
if ($out.Count -eq 0) { '[]' } else { ConvertTo-Json -InputObject @($out) -Compress -Depth 3 }
`

	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("timeout lettura Registro Eventi Windows (7s)")
		}
		return nil, fmt.Errorf("errore lettura PowerShell Get-WinEvent: %w", err)
	}

	trimmed := strings.TrimSpace(string(out))
	if trimmed == "" || trimmed == "null" || trimmed == "[]" {
		return nil, nil
	}

	var rows []psEventRow
	if err := json.Unmarshal([]byte(trimmed), &rows); err != nil {
		// Se ConvertTo-Json ha emesso un singolo oggetto invece di array
		var single psEventRow
		if err2 := json.Unmarshal([]byte(trimmed), &single); err2 != nil {
			return nil, fmt.Errorf("parsing JSON eventi non riuscito: %w", err)
		}
		rows = []psEventRow{single}
	}

	entries := make([]Entry, 0, len(rows))
	for _, r := range rows {
		entries = append(entries, Entry{
			Time:    r.Time,
			ID:      r.ID,
			Level:   mapWinLevel(r.LevelNum, r.ID),
			Source:  r.Source,
			LogName: r.LogName,
			Message: r.Message,
			Count:   1,
		})
	}
	return entries, nil
}
