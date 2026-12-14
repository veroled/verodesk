package health

import "testing"

func TestEvaluateStatuses(t *testing.T) {
	if got := EvaluateDiskStatus(70); got != "ok" {
		t.Fatalf("atteso ok, ottenuto %s", got)
	}
	if got := EvaluateDiskStatus(88); got != "warn" {
		t.Fatalf("atteso warn, ottenuto %s", got)
	}
	if got := EvaluateDiskStatus(95); got != "critical" {
		t.Fatalf("atteso critical, ottenuto %s", got)
	}

	overall := EvaluateOverallStatus(25, 40, []DiskStat{{Mount: "C:", Status: "warn"}})
	if overall != "warn" {
		t.Fatalf("atteso warn, ottenuto %s", overall)
	}
}

func TestCollectorCollectsRealMetrics(t *testing.T) {
	c := NewCollector()
	snap := c.Collect()
	if snap.Type != "health" {
		t.Fatalf("type atteso health, ottenuto %q", snap.Type)
	}
	if snap.CPUCores <= 0 {
		t.Fatalf("CPUCores non valido: %d", snap.CPUCores)
	}
	if snap.RAMTotalGB <= 0 {
		t.Fatalf("RAMTotalGB non valido: %v", snap.RAMTotalGB)
	}
	if len(snap.Disks) == 0 {
		t.Fatal("atteso almeno un disco locale rilevato")
	}
}

