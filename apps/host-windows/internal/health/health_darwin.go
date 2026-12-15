//go:build darwin

package health

import (
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"verodesk/host-windows/internal/protocol"
	"verodesk/host-windows/internal/wol"
)

// Collector raccoglie metriche reali di sistema su macOS.
type Collector struct {
	cpuModel string
	hostName string
	ramTotal float64
}

func resolveMacTool(absPath, fallback string) string {
	if _, err := os.Stat(absPath); err == nil {
		return absPath
	}
	return fallback
}

func NewCollector() *Collector {
	hn, _ := os.Hostname()
	if hn == "" {
		hn = "Mac"
	}
	sysctl := resolveMacTool("/usr/sbin/sysctl", "sysctl")
	cpuModel := "Apple Silicon"
	if out, err := exec.Command(sysctl, "-n", "machdep.cpu.brand_string").Output(); err == nil {
		if s := strings.TrimSpace(string(out)); s != "" {
			cpuModel = s
		}
	}
	var ramTotal float64
	if out, err := exec.Command(sysctl, "-n", "hw.memsize").Output(); err == nil {
		if b, err := strconv.ParseUint(strings.TrimSpace(string(out)), 10, 64); err == nil {
			ramTotal = round1(float64(b) / (1024 * 1024 * 1024))
		}
	}
	return &Collector{
		cpuModel: cpuModel,
		hostName: hn,
		ramTotal: ramTotal,
	}
}

var macCPUIdleRe = regexp.MustCompile(`(\d+(?:\.\d+)?)%\s+idle`)

func sampleCPUMac() float64 {
	out, err := exec.Command(resolveMacTool("/usr/bin/top", "top"), "-l", "1", "-n", "0").Output()
	if err != nil {
		return 0
	}
	if m := macCPUIdleRe.FindStringSubmatch(string(out)); len(m) == 2 {
		if idle, err := strconv.ParseFloat(m[1], 64); err == nil {
			pct := 100.0 - idle
			if pct < 0 {
				pct = 0
			}
			return round1(pct)
		}
	}
	return 0
}

func sampleDiskMac() []DiskStat {
	var st syscall.Statfs_t
	if err := syscall.Statfs("/", &st); err != nil || st.Blocks == 0 {
		return nil
	}
	const gb = 1024.0 * 1024.0 * 1024.0
	total := float64(st.Blocks) * float64(st.Bsize)
	avail := float64(st.Bavail) * float64(st.Bsize)
	usedPct := round1((total - avail) * 100.0 / total)
	return []DiskStat{{
		Mount:       "Macintosh HD",
		FreeGB:      round1(avail / gb),
		TotalGB:     round1(total / gb),
		UsedPercent: usedPct,
		Status:      EvaluateDiskStatus(usedPct),
	}}
}

func sampleUptimeMac() uint64 {
	out, err := exec.Command(resolveMacTool("/usr/sbin/sysctl", "sysctl"), "-n", "kern.boottime").Output()
	if err != nil {
		return 0
	}
	re := regexp.MustCompile(`sec\s*=\s*(\d+)`)
	if m := re.FindStringSubmatch(string(out)); len(m) == 2 {
		if sec, err := strconv.ParseInt(m[1], 10, 64); err == nil {
			now := time.Now().Unix()
			if now > sec {
				return uint64(now - sec)
			}
		}
	}
	return 0
}

// Collect restituisce lo stato di salute istantaneo del Mac.
func (c *Collector) Collect() Snapshot {
	cpuPct := sampleCPUMac()
	disks := sampleDiskMac()
	wolInfo := wol.DetectCached()
	return Snapshot{
		Type:       "health",
		Status:     EvaluateOverallStatus(cpuPct, 0, disks),
		HostName:   c.hostName,
		OS:         "macOS (" + runtime.GOARCH + ")",
		Version:    protocol.HostVersion,
		CPUModel:   c.cpuModel,
		CPUCores:   runtime.NumCPU(),
		CPUPercent: cpuPct,
		GPUName:    "Apple GPU (VideoToolbox)",
		RAMUsedGB:  0,
		RAMTotalGB: c.ramTotal,
		RAMPercent: 0,
		UptimeSec:  sampleUptimeMac(),
		LANIPs:     collectLANIPs(),
		Disks:      disks,
		WOL:        &wolInfo,
	}
}

