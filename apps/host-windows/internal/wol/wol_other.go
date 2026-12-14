//go:build !windows && !darwin

package wol

func detectPlatform() Info {
	mac, name, isEth := firstPhysicalMAC()
	info := Info{
		MAC:         mac,
		AdapterName: name,
		IsEthernet:  isEth,
		BIOSHint:    biosHintForVendor(""),
		Ready:       mac != "" && isEth,
	}
	if mac == "" {
		info.Issues = append(info.Issues, "Nessun MAC address attivo rilevato.")
	}
	return info
}
