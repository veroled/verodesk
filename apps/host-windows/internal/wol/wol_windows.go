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
	MAC             string `json:"mac"`
	AdapterName     string `json:"adapterName"`
	IsEthernet      bool   `json:"isEthernet"`
	NICWol          string `json:"nicWol"`
	Hiberboot       int    `json:"hiberboot"`
	BoardVendor     string `json:"boardVendor"`
	BoardModel      string `json:"boardModel"`
}

func detectPlatform() Info {
	info := Info{}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()

	script := `
$ErrorActionPreference = 'SilentlyContinue'
$up = Get-NetAdapter | Where-Object { $_.Status -eq 'Up' -and $_.HardwareInterface -eq $true -and $_.MacAddress }
$eth = $up | Where-Object { $_.PhysicalMediaType -match '802\.3' -or $_.Name -match 'Ethernet' } | Select-Object -First 1
$nic = if ($eth) { $eth } else { $up | Select-Object -First 1 }
$wolState = 'unknown'
if ($nic) {
  $pm = Get-NetAdapterPowerManagement -Name $nic.Name
  if ($pm -and $pm.WakeOnMagicPacket) { $wolState = [string]$pm.WakeOnMagicPacket }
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
			if p.Hiberboot == 0 {
				v := true
				info.FastStartupDisabled = &v
			} else if p.Hiberboot == 1 {
				v := false
				info.FastStartupDisabled = &v
			}
		}
	}

	if info.MAC == "" {
		info.MAC, info.AdapterName, info.IsEthernet = firstPhysicalMAC()
	}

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
	if info.FastStartupDisabled != nil && !*info.FastStartupDisabled {
		info.Issues = append(info.Issues, "Avvio Rapido di Windows attivo (impedisce il Wake-on-LAN da PC spento).")
	}

	nicOK := info.NICWolEnabled == nil || *info.NICWolEnabled
	fastOK := info.FastStartupDisabled == nil || *info.FastStartupDisabled
	info.Ready = info.MAC != "" && info.IsEthernet && nicOK && fastOK
	return info
}
