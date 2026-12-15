//go:build windows

package health

import (
	"os"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows/registry"
	"verodesk/host-windows/internal/protocol"
	"verodesk/host-windows/internal/wol"
)

var (
	kernel32                 = syscall.NewLazyDLL("kernel32.dll")
	procGetSystemTimes       = kernel32.NewProc("GetSystemTimes")
	procGlobalMemoryStatusEx = kernel32.NewProc("GlobalMemoryStatusEx")
	procGetLogicalDrives     = kernel32.NewProc("GetLogicalDrives")
	procGetDriveTypeW        = kernel32.NewProc("GetDriveTypeW")
	procGetDiskFreeSpaceExW  = kernel32.NewProc("GetDiskFreeSpaceExW")
	procGetTickCount64       = kernel32.NewProc("GetTickCount64")
)

const driveFixed = 3

type fileTime struct {
	Low  uint32
	High uint32
}

func ftToUint64(ft fileTime) uint64 {
	return (uint64(ft.High) << 32) | uint64(ft.Low)
}

type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

// Collector raccoglie metriche reali di sistema su Windows tramite syscall native (0 subprocess).
type Collector struct {
	mu       sync.Mutex
	hasPrev  bool
	prevIdle uint64
	prevKern uint64
	prevUser uint64
	cpuModel string
	gpuName  string
	hostName string
}

func NewCollector() *Collector {
	hn, _ := os.Hostname()
	if hn == "" {
		hn = "Windows PC"
	}
	c := &Collector{
		cpuModel: readCPUModelWin(),
		gpuName:  readGPUNameWin(),
		hostName: hn,
	}
	// Prima lettura baseline CPU per avere delta pulito subito
	c.sampleCPU()
	return c
}

func readCPUModelWin() string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\CentralProcessor\0`, registry.QUERY_VALUE)
	if err != nil {
		return "CPU Windows"
	}
	defer k.Close()
	s, _, err := k.GetStringValue("ProcessorNameString")
	if err != nil {
		return "CPU Windows"
	}
	return strings.TrimSpace(s)
}

func readGPUNameWin() string {
	for _, idx := range []string{"0000", "0001", "0002"} {
		k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Class\{4d36e968-e325-11ce-bfc1-08002be10318}\`+idx, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		s, _, err := k.GetStringValue("DriverDesc")
		k.Close()
		if err == nil && strings.TrimSpace(s) != "" && !strings.Contains(strings.ToLower(s), "microsoft basic") {
			return strings.TrimSpace(s)
		}
	}
	return "GPU Windows"
}

func (c *Collector) sampleCPU() float64 {
	var idle, kern, user fileTime
	r, _, _ := procGetSystemTimes.Call(
		uintptr(unsafe.Pointer(&idle)),
		uintptr(unsafe.Pointer(&kern)),
		uintptr(unsafe.Pointer(&user)),
	)
	if r == 0 {
		return 0
	}
	idleU := ftToUint64(idle)
	kernU := ftToUint64(kern)
	userU := ftToUint64(user)

	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.hasPrev {
		c.prevIdle, c.prevKern, c.prevUser = idleU, kernU, userU
		c.hasPrev = true
		return 0
	}
	dIdle := idleU - c.prevIdle
	dKern := kernU - c.prevKern
	dUser := userU - c.prevUser
	c.prevIdle, c.prevKern, c.prevUser = idleU, kernU, userU

	total := dKern + dUser
	if total == 0 || dIdle > total {
		return 0
	}
	pct := float64(total-dIdle) * 100.0 / float64(total)
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	return round1(pct)
}

func sampleMemoryWin() (usedGB, totalGB, pct float64) {
	var ms memoryStatusEx
	ms.Length = uint32(unsafe.Sizeof(ms))
	r, _, _ := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&ms)))
	if r == 0 || ms.TotalPhys == 0 {
		return 0, 0, 0
	}
	const gb = 1024.0 * 1024.0 * 1024.0
	totalGB = round1(float64(ms.TotalPhys) / gb)
	usedBytes := ms.TotalPhys - ms.AvailPhys
	usedGB = round1(float64(usedBytes) / gb)
	pct = round1(float64(usedBytes) * 100.0 / float64(ms.TotalPhys))
	return
}

func sampleDisksWin() []DiskStat {
	mask, _, _ := procGetLogicalDrives.Call()
	var disks []DiskStat
	const gb = 1024.0 * 1024.0 * 1024.0

	for i := 0; i < 26; i++ {
		if (mask & (1 << uint(i))) == 0 {
			continue
		}
		letter := string(rune('A'+i)) + `:\`
		ptr, err := syscall.UTF16PtrFromString(letter)
		if err != nil {
			continue
		}
		dt, _, _ := procGetDriveTypeW.Call(uintptr(unsafe.Pointer(ptr)))
		if dt != driveFixed {
			continue
		}
		var freeAvail, totalBytes, totalFree uint64
		ok, _, _ := procGetDiskFreeSpaceExW.Call(
			uintptr(unsafe.Pointer(ptr)),
			uintptr(unsafe.Pointer(&freeAvail)),
			uintptr(unsafe.Pointer(&totalBytes)),
			uintptr(unsafe.Pointer(&totalFree)),
		)
		if ok == 0 || totalBytes == 0 {
			continue
		}
		freeGB := round1(float64(freeAvail) / gb)
		totalGB := round1(float64(totalBytes) / gb)
		usedPct := round1(float64(totalBytes-freeAvail) * 100.0 / float64(totalBytes))
		disks = append(disks, DiskStat{
			Mount:       string(rune('A'+i)) + ":",
			FreeGB:      freeGB,
			TotalGB:     totalGB,
			UsedPercent: usedPct,
			Status:      EvaluateDiskStatus(usedPct),
		})
	}
	return disks
}

// Collect restituisce lo stato di salute istantaneo del PC Windows.
func (c *Collector) Collect() Snapshot {
	cpuPct := c.sampleCPU()
	ramUsed, ramTotal, ramPct := sampleMemoryWin()
	disks := sampleDisksWin()
	ticks, _, _ := procGetTickCount64.Call()

	wolInfo := wol.DetectCached()
	return Snapshot{
		Type:       "health",
		Status:     EvaluateOverallStatus(cpuPct, ramPct, disks),
		HostName:   c.hostName,
		OS:         "Windows (" + runtime.GOARCH + ")",
		Version:    protocol.HostVersion,
		CPUModel:   c.cpuModel,
		CPUCores:   runtime.NumCPU(),
		CPUPercent: cpuPct,
		GPUName:    c.gpuName,
		RAMUsedGB:  ramUsed,
		RAMTotalGB: ramTotal,
		RAMPercent: ramPct,
		UptimeSec:  uint64(ticks) / 1000,
		LANIPs:     collectLANIPs(),
		Disks:      disks,
		WOL:        &wolInfo,
	}
}

