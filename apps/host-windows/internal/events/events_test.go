package events

import (
	"strings"
	"testing"
)

func TestDeduplicateAndSummaryUnexpectedPower(t *testing.T) {
	raw := []Entry{
		{Time: "2026-12-14 23:55:26", ID: 6008, Level: "critical", Source: "EventLog", LogName: "System", Message: "L'ultimo arresto imprevisto del sistema si è verificato in data 22:51:10."},
		{Time: "2026-12-14 22:54:09", ID: 7031, Level: "error", Source: "Service Control Manager", LogName: "System", Message: "Il servizio APC PBE Agent è stato arrestato in modo imprevisto."},
		{Time: "2026-12-14 22:53:08", ID: 7031, Level: "error", Source: "Service Control Manager", LogName: "System", Message: "Il servizio APC PBE Agent è stato arrestato in modo imprevisto."},
		{Time: "2026-12-14 22:52:06", ID: 7031, Level: "error", Source: "Service Control Manager", LogName: "System", Message: "Il servizio APC PBE Agent è stato arrestato in modo imprevisto."},
		{Time: "2026-12-14 22:51:05", ID: 7031, Level: "error", Source: "Service Control Manager", LogName: "System", Message: "Il servizio APC PBE Agent è stato arrestato in modo imprevisto."},
		{Time: "2026-12-14 22:50:04", ID: 7031, Level: "error", Source: "Service Control Manager", LogName: "System", Message: "Il servizio APC PBE Agent è stato arrestato in modo imprevisto."},
	}

	dedup := DeduplicateEntries(raw, 40)
	if len(dedup) != 2 {
		t.Fatalf("attesi 2 gruppi deduplicati, ottenuti %d", len(dedup))
	}
	if dedup[1].Count != 5 {
		t.Fatalf("atteso Count=5 per APC PBE Agent, ottenuto %d", dedup[1].Count)
	}

	sev, sum := BuildSummary(dedup, 72)
	if sev != "critical" {
		t.Fatalf("attesa severity critical, ottenuta %s", sev)
	}
	if !strings.Contains(sum, "senza BSOD") {
		t.Fatalf("atteso diagnosi senza BSOD, ottenuto: %s", sum)
	}
	if !strings.Contains(sum, "APC PBE Agent ×5") {
		t.Fatalf("atteso rilevamento loop APC PBE Agent ×5, ottenuto: %s", sum)
	}
}

func TestBuildSummaryHealthy(t *testing.T) {
	sev, sum := BuildSummary(nil, 48)
	if sev != "ok" {
		t.Fatalf("attesa severity ok, ottenuta %s", sev)
	}
	if !strings.Contains(sum, "Nessun crash") {
		t.Fatalf("summary inattesa: %s", sum)
	}
}

func TestNormalizeFilterAndHours(t *testing.T) {
	if NormalizeFilter("ERRORS") != "errors" {
		t.Fatal("filter errors non normalizzato")
	}
	if NormalizeFilter("bogus") != "crash" {
		t.Fatal("filter fallback deve essere crash")
	}
	if NormalizeHours("crash", 0) != 72 {
		t.Fatal("default hours crash deve essere 72")
	}
	if NormalizeHours("errors", 999) != 168 {
		t.Fatal("clamp max hours deve essere 168")
	}
}
