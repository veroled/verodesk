//go:build windows

package wol

import "testing"

func TestEvaluateWindowsProbeULPBlocksReady(t *testing.T) {
	info := evaluateWindowsProbe(psWolProbe{
		MAC:         "B4-2E-99-A8-FE-4A",
		AdapterName: "Ethernet 2",
		IsEthernet:  true,
		NICWol:      "Enabled",
		ULPMode:     1,
		EEEMode:     1,
		Hiberboot:   0,
		BoardVendor: "Gigabyte Technology Co., Ltd.",
		BoardModel:  "X299X AORUS XTREME WF",
	})
	if info.Ready {
		t.Fatal("atteso Ready=false quando ULPMode=1 su scheda Ethernet")
	}
	if info.ULPDisabled == nil || *info.ULPDisabled {
		t.Fatal("atteso ULPDisabled=false quando ULPMode=1")
	}
	if info.EEEDisabled == nil || *info.EEEDisabled {
		t.Fatal("atteso EEEDisabled=false quando EEEMode=1")
	}
	if len(info.Issues) < 2 {
		t.Fatalf("attesi almeno 2 issues (ULP + EEE), ottenuti %v", info.Issues)
	}
}

func TestEvaluateWindowsProbeReadyWhenULPAndEEEDisabled(t *testing.T) {
	info := evaluateWindowsProbe(psWolProbe{
		MAC:         "B4-2E-99-A8-FE-4A",
		AdapterName: "Ethernet 2",
		IsEthernet:  true,
		NICWol:      "Enabled",
		ULPMode:     0,
		EEEMode:     0,
		Hiberboot:   0,
		BoardVendor: "Gigabyte Technology Co., Ltd.",
	})
	if !info.Ready {
		t.Fatalf("atteso Ready=true, ottenuti issues=%v", info.Issues)
	}
	if info.ULPDisabled == nil || !*info.ULPDisabled {
		t.Fatal("atteso ULPDisabled=true")
	}
	if info.EEEDisabled == nil || !*info.EEEDisabled {
		t.Fatal("atteso EEEDisabled=true")
	}
	if len(info.Issues) != 0 {
		t.Fatalf("attesi 0 issues, ottenuti %v", info.Issues)
	}
}

