//go:build windows

package input

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	dxgiDLL                = syscall.NewLazyDLL("dxgi.dll")
	procCreateDXGIFactory1 = dxgiDLL.NewProc("CreateDXGIFactory1")
	iidIDXGIFactory1       = comGUID{0x770aae78, 0xf26f, 0x4dba, [8]byte{0xa8, 0x29, 0x25, 0x3c, 0x83, 0xd1, 0xb3, 0x87}}
)

// dxgiOutputDesc replica DXGI_OUTPUT_DESC (Win64: 96 byte).
type dxgiOutputDesc struct {
	DeviceName        [32]uint16
	Left, Top         int32
	Right, Bottom     int32
	AttachedToDesktop int32
	Rotation          int32
	Monitor           uintptr
}

func comCall(obj uintptr, idx int, args ...uintptr) uintptr {
	vtbl := *(*uintptr)(unsafe.Pointer(obj))
	fn := *(*uintptr)(unsafe.Pointer(vtbl + uintptr(idx)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, args...)...)
	return r
}

func comRelease(obj uintptr) {
	if obj != 0 {
		comCall(obj, 2)
	}
}

// ListMonitors enumera gli schermi tramite DXGI. Gli output dell'adattatore 0 hanno
// Output = output_idx usato da FFmpeg ddagrab; quelli su altre GPU vengono catturati con gdigrab.
func ListMonitors() []Monitor {
	if err := procCreateDXGIFactory1.Find(); err != nil {
		return nil
	}
	var factory uintptr
	if r, _, _ := procCreateDXGIFactory1.Call(uintptr(unsafe.Pointer(&iidIDXGIFactory1)), uintptr(unsafe.Pointer(&factory))); r != 0 || factory == 0 {
		return nil
	}
	defer comRelease(factory)

	var out []Monitor
	for ai := 0; ai < 8; ai++ {
		var adapter uintptr
		if r := comCall(factory, 7, uintptr(ai), uintptr(unsafe.Pointer(&adapter))); r != 0 || adapter == 0 { // IDXGIFactory::EnumAdapters
			break
		}
		for oi := 0; oi < 16; oi++ {
			var output uintptr
			if r := comCall(adapter, 7, uintptr(oi), uintptr(unsafe.Pointer(&output))); r != 0 || output == 0 { // IDXGIAdapter::EnumOutputs
				break
			}
			var d dxgiOutputDesc
			r := comCall(output, 7, uintptr(unsafe.Pointer(&d))) // IDXGIOutput::GetDesc
			comRelease(output)
			if r != 0 || d.AttachedToDesktop == 0 {
				continue
			}
			w, h := int(d.Right-d.Left), int(d.Bottom-d.Top)
			if w <= 0 || h <= 0 {
				continue
			}
			primary := d.Left == 0 && d.Top == 0
			idx := len(out)
			name := fmt.Sprintf("Schermo %d", idx+1)
			if primary {
				name += " (principale)"
			}
			out = append(out, Monitor{
				Index: idx, Name: name,
				X: int(d.Left), Y: int(d.Top), Width: w, Height: h,
				Primary: primary, Adapter: ai, Output: oi,
			})
		}
		comRelease(adapter)
	}
	return out
}

const (
	smXVirtualScreen      = 76
	smYVirtualScreen      = 77
	smCXVirtualScreen     = 78
	smCYVirtualScreen     = 79
	mouseEventVirtualDesk = 0x4000
)

// absoluteMouseCoords restituisce dx/dy (0..65535) e i flag per SendInput.
// Con un monitor attivo usa il desktop virtuale (MOUSEEVENTF_VIRTUALDESK), altrimenti il principale.
func absoluteMouseCoords(x, y float64) (int32, int32, uint32) {
	m := ActiveMonitor()
	if m == nil {
		return int32(clamp01(x)*65535.0 + 0.5), int32(clamp01(y)*65535.0 + 0.5), 0
	}
	vx, _, _ := procGetSystemMetrics.Call(smXVirtualScreen)
	vy, _, _ := procGetSystemMetrics.Call(smYVirtualScreen)
	vw, _, _ := procGetSystemMetrics.Call(smCXVirtualScreen)
	vh, _, _ := procGetSystemMetrics.Call(smCYVirtualScreen)
	vxi, vyi, vwi, vhi := int(int32(vx)), int(int32(vy)), int(int32(vw)), int(int32(vh))
	if vwi < 2 || vhi < 2 {
		return int32(clamp01(x)*65535.0 + 0.5), int32(clamp01(y)*65535.0 + 0.5), 0
	}
	px, py := mapToRect(x, y, m.X, m.Y, m.Width, m.Height)
	nx := (px - float64(vxi)) * 65535.0 / float64(vwi-1)
	ny := (py - float64(vyi)) * 65535.0 / float64(vhi-1)
	return int32(nx + 0.5), int32(ny + 0.5), mouseEventVirtualDesk
}
