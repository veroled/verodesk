//go:build windows

package wol

import (
	"context"
	"encoding/json"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

type psWolProbe struct {
	MAC         string `json:"mac"`
	AdapterName string `json:"adapterName"`
	IsEthernet  bool   `json:"isEthernet"`
	NICWol      string `json:"nicWol"`
	ULPMode     int    `json:"ulpMode"`
	EEEMode     int    `json:"eeeMode"`
	Hiberboot   int    `json:"hiberboot"`
	BoardVendor string `json:"boardVendor"`
	BoardModel  string `json:"boardModel"`
}

func evaluateWindowsProbe(p psWolProbe) Info {
	info := Info{}
	if norm, ok := NormalizeMAC(p.MAC); ok {
		info.MAC = norm
	}
	info.AdapterName = strings.TrimSpace(p.AdapterName)
	info.IsEthernet = p.IsEthernet
	info.BoardVendor = strings.TrimSpace(p.BoardVendor)
	info.BoardModel = strings.TrimSpace(p.BoardModel)

	nw := strings.ToLower(strings.TrimSpace(p.NICWol))
	if nw == "enabled" || nw == "true" {
		v := true
		info.NICWolEnabled = &v
	} else if nw == "disabled" || nw == "false" || nw == "unsupported" {
		v := false
		info.NICWolEnabled = &v
	}
	if p.ULPMode == 0 {
		v := true
		info.ULPDisabled = &v
	} else if p.ULPMode > 0 {
		v := false
		info.ULPDisabled = &v
	}
	if p.EEEMode == 0 {
		v := true
		info.EEEDisabled = &v
	} else if p.EEEMode > 0 {
		v := false
		info.EEEDisabled = &v
	}
	if p.Hiberboot == 0 {
		v := true
		info.FastStartupDisabled = &v
	} else if p.Hiberboot == 1 {
		v := false
		info.FastStartupDisabled = &v
	}
	return finalizeWindowsInfo(info)
}

func finalizeWindowsInfo(info Info) Info {
	info.BIOSHint = biosHintForVendor(info.BoardVendor)
	if info.MAC == "" {
		info.Issues = append(info.Issues, "Nessuna scheda di rete con MAC address rilevata.")
	}
	if !info.IsEthernet {
		info.Issues = append(info.Issues, "PC collegato in Wi-Fi: per accenderlo da spento collega il cavo di rete Ethernet.")
	}
	if info.NICWolEnabled != nil && !*info.NICWolEnabled {
		info.Issues = append(info.Issues, "Wake on Magic Packet disattivato sulla scheda di rete Windows.")
	}
	if info.ULPDisabled != nil && !*info.ULPDisabled {
		info.Issues = append(info.Issues, "Modalità Ultra Low Power (ULP) attiva sulla scheda Ethernet (spegne il Wake-on-LAN da PC spento).")
	}
	if info.EEEDisabled != nil && !*info.EEEDisabled {
		info.Issues = append(info.Issues, "Ethernet a basso consumo energetico (EEE) attiva: consigliato disattivarla per Wake-on-LAN stabile.")
	}
	if info.FastStartupDisabled != nil && !*info.FastStartupDisabled {
		info.Issues = append(info.Issues, "Avvio Rapido di Windows attivo (impedisce il Wake-on-LAN da PC spento).")
	}

	nicOK := info.NICWolEnabled == nil || *info.NICWolEnabled
	ulpOK := info.ULPDisabled == nil || *info.ULPDisabled
	fastOK := info.FastStartupDisabled == nil || *info.FastStartupDisabled
	info.Ready = info.MAC != "" && info.IsEthernet && nicOK && ulpOK && fastOK
	return info
}

func detectPlatform() Info {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()

	script := `
$ErrorActionPreference = 'SilentlyContinue'
$up = Get-NetAdapter | Where-Object { $_.Status -eq 'Up' -and $_.HardwareInterface -eq $true -and $_.MacAddress }
$eth = $up | Where-Object { $_.PhysicalMediaType -match '802\.3' -or $_.Name -match 'Ethernet' } | Select-Object -First 1
$nic = if ($eth) { $eth } else { $up | Select-Object -First 1 }
$wolState = 'unknown'
$ulpMode = -1
$eeeMode = -1
if ($nic) {
  $pm = Get-NetAdapterPowerManagement -Name $nic.Name
  if ($pm -and $pm.WakeOnMagicPacket) { $wolState = [string]$pm.WakeOnMagicPacket }
  $adv = Get-NetAdapterAdvancedProperty -Name $nic.Name
  if ($adv) {
    $ulp = $adv | Where-Object { $_.RegistryKeyword -eq 'ULPMode' } | Select-Object -First 1
    if ($ulp -and $null -ne $ulp.RegistryValue) { $ulpMode = [int](@($ulp.RegistryValue)[0]) }
    $eee = $adv | Where-Object { $_.RegistryKeyword -in @('EEELinkAdvertisement','*EEE') } | Select-Object -First 1
    if ($eee -and $null -ne $eee.RegistryValue) { $eeeMode = [int](@($eee.RegistryValue)[0]) }
  }
}
$hib = -1
$reg = Get-ItemProperty -Path 'HKLM:\SYSTEM\CurrentControlSet\Control\Session Manager\Power' -Name 'HiberbootEnabled'
if ($null -ne $reg.HiberbootEnabled) { $hib = [int]$reg.HiberbootEnabled }
$bb = Get-CimInstance Win32_BaseBoard | Select-Object -First 1
[ordered]@{
  mac = if ($nic) { [string]$nic.MacAddress } else { '' }
  adapterName = if ($nic) { [string]$nic.Name } else { '' }
  isEthernet = [bool]($null -ne $eth)
  nicWol = $wolState
  ulpMode = $ulpMode
  eeeMode = $eeeMode
  hiberboot = $hib
  boardVendor = if ($bb) { [string]$bb.Manufacturer } else { '' }
  boardModel = if ($bb) { [string]$bb.Product } else { '' }
} | ConvertTo-Json -Compress
`
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	out, err := cmd.Output()
	if err == nil && len(out) > 0 {
		var p psWolProbe
		if json.Unmarshal(out, &p) == nil {
			info := evaluateWindowsProbe(p)
			if info.MAC != "" {
				return info
			}
		}
	}

	info := Info{}
	info.MAC, info.AdapterName, info.IsEthernet = firstPhysicalMAC()
	return finalizeWindowsInfo(info)
}
