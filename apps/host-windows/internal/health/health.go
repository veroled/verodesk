package health

import (
	"math"
	"net"

	"verodesk/host-windows/internal/wol"
)

// DiskStat descrive lo stato di una partizione locale.
type DiskStat struct {
	Mount       string  `json:"mount"`
	FreeGB      float64 `json:"freeGB"`
	TotalGB     float64 `json:"totalGB"`
	UsedPercent float64 `json:"usedPercent"`
	Status      string  `json:"status"` // ok | warn | critical
}

// Snapshot contiene la telemetria istantanea di salute del PC host.
type Snapshot struct {
	Type        string     `json:"type"`
	Status      string     `json:"status"` // ok | warn | critical
	HostName    string     `json:"hostName"`
	OS          string     `json:"os"`
	Version     string     `json:"version,omitempty"`
	CPUModel    string     `json:"cpuModel"`
	CPUCores    int        `json:"cpuCores"`
	CPUPercent  float64    `json:"cpuPercent"`
	GPUName     string     `json:"gpuName"`
	RAMUsedGB   float64    `json:"ramUsedGB"`
	RAMTotalGB  float64    `json:"ramTotalGB"`
	RAMPercent  float64    `json:"ramPercent"`
	UptimeSec   uint64     `json:"uptimeSec"`
	LANIPs      []string   `json:"lanIPs"`
	Disks       []DiskStat `json:"disks"`
	WOL         *wol.Info  `json:"wol,omitempty"`
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

// EvaluateDiskStatus classifica una partizione in base allo spazio libero residuo.
func EvaluateDiskStatus(usedPct float64) string {
	if usedPct >= 92 {
		return "critical"
	}
	if usedPct >= 85 {
		return "warn"
	}
	return "ok"
}

// EvaluateOverallStatus calcola lo stato sintetico del PC (ok / warn / critical).
func EvaluateOverallStatus(cpuPct, ramPct float64, disks []DiskStat) string {
	level := 0
	if cpuPct >= 95 || ramPct >= 95 {
		level = 2
	} else if cpuPct >= 85 || ramPct >= 85 {
		level = 1
	}
	for _, d := range disks {
		if d.Status == "critical" && level < 2 {
			level = 2
		} else if d.Status == "warn" && level < 1 {
			level = 1
		}
	}
	switch level {
	case 2:
		return "critical"
	case 1:
		return "warn"
	default:
		return "ok"
	}
}

func collectLANIPs() []string {
	var ips []string
	ifaces, err := net.Interfaces()
	if err != nil {
		return ips
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			if ipnet, ok := a.(*net.IPNet); ok && ipnet.IP.To4() != nil {
				ips = append(ips, ipnet.IP.String())
			}
		}
	}
	return ips
}

