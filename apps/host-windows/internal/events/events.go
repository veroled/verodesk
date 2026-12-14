package events

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"
)

// Entry rappresenta una singola voce (o un gruppo deduplicato) del Registro Eventi remoto.
type Entry struct {
	Time    string `json:"time"`
	ID      int    `json:"id"`
	Level   string `json:"level"`   // critical | error | warn | power | info
	Source  string `json:"source"`
	LogName string `json:"logName"`
	Message string `json:"message"`
	Count   int    `json:"count"`
}

// Report è il payload JSON restituito al viewer sul DataChannel "control".
type Report struct {
	Type        string  `json:"type"`
	Filter      string  `json:"filter"`
	Hours       int     `json:"hours"`
	OS          string  `json:"os"`
	HostName    string  `json:"hostName"`
	GeneratedAt string  `json:"generatedAt"`
	Severity    string  `json:"severity"` // ok | warn | critical
	Summary     string  `json:"summary"`
	TotalRaw    int     `json:"totalRaw"`
	Entries     []Entry `json:"entries"`
	Error       string  `json:"error,omitempty"`
}

// NormalizeFilter sanitizza il filtro richiesto dal viewer.
func NormalizeFilter(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "errors", "error", "err":
		return "errors"
	case "system", "all", "sys":
		return "system"
	default:
		return "crash"
	}
}

// NormalizeHours limita la finestra temporale in ore (1..168).
func NormalizeHours(filter string, raw int) int {
	if raw <= 0 {
		if filter == "crash" {
			return 72
		}
		return 24
	}
	if raw < 1 {
		return 1
	}
	if raw > 168 {
		return 168
	}
	return raw
}

// CleanMessage normalizza spazi/a capo e tronca in modo sicuro i testi lunghi.
func CleanMessage(raw string, maxLen int) string {
	fields := strings.Fields(strings.TrimSpace(raw))
	s := strings.Join(fields, " ")
	if maxLen <= 0 || len(s) <= maxLen {
		return s
	}
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return strings.TrimSpace(string(runes[:maxLen-1])) + "…"
}

// DeduplicateEntries accorpa eventi ripetitivi identici (es. servizio in crash ogni 60s)
// preservando l'ordine cronologico inverso (dal più recente) e tenendo il conteggio.
func DeduplicateEntries(raw []Entry, limit int) []Entry {
	if len(raw) == 0 {
		return nil
	}
	out := make([]Entry, 0, min(len(raw), limit))
	idxByKey := make(map[string]int, len(raw))

	for _, e := range raw {
		if e.Count <= 0 {
			e.Count = 1
		}
		e.Message = CleanMessage(e.Message, 320)
		e.Source = strings.TrimSpace(e.Source)
		if e.Source == "" {
			e.Source = "Sistema"
		}
		prefix := e.Message
		if len(prefix) > 72 {
			prefix = prefix[:72]
		}
		key := fmt.Sprintf("%s|%d|%s|%s", strings.ToLower(e.LogName), e.ID, strings.ToLower(e.Source), strings.ToLower(prefix))
		if idx, exists := idxByKey[key]; exists {
			out[idx].Count += e.Count
			continue
		}
		if limit > 0 && len(out) >= limit {
			continue
		}
		idxByKey[key] = len(out)
		out = append(out, e)
	}
	return out
}

// BuildSummary genera una diagnosi sintetica leggibile in italiano e un livello di severità.
func BuildSummary(entries []Entry, hours int) (severity string, summary string) {
	unexpectedPower := 0
	bsodCount := 0
	wheaCount := 0
	gpuResetCount := 0
	criticalCount := 0
	errorCount := 0
	topSpamSource := ""
	topSpamCount := 0

	for _, e := range entries {
		cnt := e.Count
		if cnt <= 0 {
			cnt = 1
		}
		srcLow := strings.ToLower(e.Source)
		msgLow := strings.ToLower(e.Message)

		if e.ID == 41 || e.ID == 6008 || strings.Contains(msgLow, "arresto imprevisto") || strings.Contains(msgLow, "unexpected shutdown") || strings.Contains(srcLow, "panic") {
			unexpectedPower += cnt
		}
		if e.ID == 1001 && (strings.Contains(srcLow, "bugcheck") || strings.Contains(msgLow, "bugcheck") || strings.Contains(msgLow, "controllo di bug")) {
			bsodCount += cnt
		}
		if strings.Contains(srcLow, "whea") {
			wheaCount += cnt
		}
		if e.ID == 4101 || strings.Contains(srcLow, "amdkmdag") || strings.Contains(srcLow, "nvlddmkm") || strings.Contains(srcLow, "display") {
			gpuResetCount += cnt
		}
		if e.Level == "critical" {
			criticalCount += cnt
		} else if e.Level == "error" {
			errorCount += cnt
		}
		if cnt >= 4 && cnt > topSpamCount {
			topSpamCount = cnt
			topSpamSource = e.Source
			if e.ID == 7031 {
				// Estrae il nome del servizio se presente nel messaggio italiano/inglese
				topSpamSource = fmt.Sprintf("Servizio in crash (ID 7031)")
				if i := strings.Index(e.Message, "Il servizio "); i >= 0 {
					rest := e.Message[i+len("Il servizio "):]
					if j := strings.Index(rest, " è stato"); j > 0 && j < 60 {
						topSpamSource = rest[:j]
					}
				} else if i := strings.Index(e.Message, "The "); i >= 0 {
					rest := e.Message[i+4:]
					if j := strings.Index(rest, " service terminated"); j > 0 && j < 60 {
						topSpamSource = rest[:j]
					}
				}
			}
		}
	}

	var parts []string
	if unexpectedPower > 0 {
		if bsodCount == 0 {
			parts = append(parts, fmt.Sprintf("%d spegnimento/i imprevisto/i (ID 41/6008) senza BSOD — possibile calo corrente, UPS o alimentatore", unexpectedPower))
		} else {
			parts = append(parts, fmt.Sprintf("%d spegnimento/i imprevisto/i + %d schermata/e blu (BSOD)", unexpectedPower, bsodCount))
		}
	} else if bsodCount > 0 {
		parts = append(parts, fmt.Sprintf("%d schermata/e blu (BSOD)", bsodCount))
	}
	if wheaCount > 0 {
		parts = append(parts, fmt.Sprintf("%d errore/i hardware CPU/RAM (WHEA)", wheaCount))
	}
	if gpuResetCount > 0 {
		parts = append(parts, fmt.Sprintf("%d reset driver video GPU", gpuResetCount))
	}
	if topSpamCount >= 4 && topSpamSource != "" {
		parts = append(parts, fmt.Sprintf("loop ripetuto: %s ×%d", topSpamSource, topSpamCount))
	}

	if len(parts) > 0 {
		if unexpectedPower > 0 || bsodCount > 0 || wheaCount > 0 {
			return "critical", strings.Join(parts, " · ")
		}
		return "warn", strings.Join(parts, " · ")
	}
	if criticalCount > 0 {
		return "critical", fmt.Sprintf("%d evento/i critico/i nelle ultime %dh.", criticalCount, hours)
	}
	if errorCount > 0 {
		return "warn", fmt.Sprintf("%d errore/i di sistema nelle ultime %dh (nessun riavvio imprevisto).", errorCount, hours)
	}
	return "ok", fmt.Sprintf("Nessun crash, riavvio imprevisto o errore critico nelle ultime %dh.", hours)
}

// Query raccoglie e sintetizza gli eventi del sistema operativo locale.
func Query(filter string, hours int) Report {
	f := NormalizeFilter(filter)
	h := NormalizeHours(f, hours)
	hostName, _ := os.Hostname()
	if hostName == "" {
		hostName = "Host VeroDesk"
	}

	raw, err := collectPlatformEvents(f, h)
	dedup := DeduplicateEntries(raw, 40)
	sev, sum := BuildSummary(dedup, h)

	rep := Report{
		Type:        "events_list",
		Filter:      f,
		Hours:       h,
		OS:          runtime.GOOS,
		HostName:    hostName,
		GeneratedAt: time.Now().Format("2006-01-02 15:04:05"),
		Severity:    sev,
		Summary:     sum,
		TotalRaw:    len(raw),
		Entries:     dedup,
	}
	if err != nil {
		rep.Error = err.Error()
		if len(dedup) == 0 {
			rep.Severity = "warn"
			rep.Summary = "Impossibile leggere il Registro Eventi: " + err.Error()
		}
	}
	if rep.Entries == nil {
		rep.Entries = []Entry{}
	}
	return rep
}
