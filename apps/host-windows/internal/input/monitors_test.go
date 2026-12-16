package input

import "testing"

func TestMapToRectSecondoMonitor(t *testing.T) {
	// Monitor 2 a destra del principale 1920x1080, sfalsato in alto di 200 px
	x, y := mapToRect(0, 0, 1920, -200, 2560, 1440)
	if x != 1920 || y != -200 {
		t.Fatalf("angolo alto-sx errato: %v,%v", x, y)
	}
	x, y = mapToRect(1, 1, 1920, -200, 2560, 1440)
	if x != 1920+2559 || y != -200+1439 {
		t.Fatalf("angolo basso-dx errato: %v,%v", x, y)
	}
	x, _ = mapToRect(1.7, 0.5, 0, 0, 100, 100)
	if x != 99 {
		t.Fatalf("clamp mancante: %v", x)
	}
}

func TestActiveMonitorCopia(t *testing.T) {
	SetActiveMonitor(&Monitor{Index: 1, X: 10, Width: 100, Height: 50})
	m := ActiveMonitor()
	if m == nil || m.Index != 1 {
		t.Fatal("monitor attivo non impostato")
	}
	m.X = 999
	if ActiveMonitor().X != 10 {
		t.Fatal("ActiveMonitor deve restituire una copia")
	}
	SetActiveMonitor(nil)
	if ActiveMonitor() != nil {
		t.Fatal("reset al principale non riuscito")
	}
	if FindMonitor([]Monitor{{Index: 0}, {Index: 2}}, 2) == nil || FindMonitor(nil, 1) != nil {
		t.Fatal("FindMonitor errato")
	}
}
