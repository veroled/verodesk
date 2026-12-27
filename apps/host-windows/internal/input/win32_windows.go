//go:build windows

package input

import (
	"math"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32                         = syscall.NewLazyDLL("user32.dll")
	kernel32                       = syscall.NewLazyDLL("kernel32.dll")
	ole32                          = syscall.NewLazyDLL("ole32.dll")
	procSendInput                  = user32.NewProc("SendInput")
	procGetSystemMetrics           = user32.NewProc("GetSystemMetrics")
	procOpenClipboard              = user32.NewProc("OpenClipboard")
	procCloseClipboard             = user32.NewProc("CloseClipboard")
	procEmptyClipboard             = user32.NewProc("EmptyClipboard")
	procSetClipboardData           = user32.NewProc("SetClipboardData")
	procGetClipboardData           = user32.NewProc("GetClipboardData")
	procIsClipboardFormatAvailable = user32.NewProc("IsClipboardFormatAvailable")
	procGetCursorInfo              = user32.NewProc("GetCursorInfo")
	procGetAsyncKeyState           = user32.NewProc("GetAsyncKeyState")
	procLoadCursorW                = user32.NewProc("LoadCursorW")
	procGetGUIThreadInfo           = user32.NewProc("GetGUIThreadInfo")
	procCoInitializeEx             = ole32.NewProc("CoInitializeEx")
	procCoUninitialize             = ole32.NewProc("CoUninitialize")
	procCoCreateInstance           = ole32.NewProc("CoCreateInstance")
	procGlobalAlloc                = kernel32.NewProc("GlobalAlloc")
	procGlobalLock                 = kernel32.NewProc("GlobalLock")
	procGlobalUnlock               = kernel32.NewProc("GlobalUnlock")
	procGlobalSize                 = kernel32.NewProc("GlobalSize")
	procSetThreadExecutionState    = kernel32.NewProc("SetThreadExecutionState")
)

const (
	inputMouse    = 0
	inputKeyboard = 1

	mouseEventMove       = 0x0001
	mouseEventLeftDown   = 0x0002
	mouseEventLeftUp     = 0x0004
	mouseEventRightDown  = 0x0008
	mouseEventRightUp    = 0x0010
	mouseEventMiddleDown = 0x0020
	mouseEventMiddleUp   = 0x0040
	mouseEventWheel      = 0x0800
	mouseEventHWheel     = 0x1000
	mouseEventAbsolute   = 0x8000

	keyEventExtended = 0x0001
	keyEventKeyUp    = 0x0002
	keyEventScanCode = 0x0008

	smCXScreen = 0
	smCYScreen = 1

	cfUnicodeText = 13
	gmemMoveable  = 0x0002

	idcIBeam      = 32513
	cursorShowing = 0x00000001
)

type winPoint struct {
	x int32
	y int32
}

type winRect struct {
	left   int32
	top    int32
	right  int32
	bottom int32
}

type cursorInfo struct {
	cbSize      uint32
	flags       uint32
	hCursor     uintptr
	ptScreenPos winPoint
}

type guiThreadInfo struct {
	cbSize        uint32
	flags         uint32
	hwndActive    uintptr
	hwndFocus     uintptr
	hwndCapture   uintptr
	hwndMenuOwner uintptr
	hwndMoveSize  uintptr
	hwndCaret     uintptr
	rcCaret       winRect
}

var inputRifiutati atomic.Int64

func inviaInput(in unsafe.Pointer, dim uintptr) {
	if n, _, _ := procSendInput.Call(1, uintptr(in), dim); n == 0 {
		inputRifiutati.Add(1)
	}
}

// BloccoInput restituisce "finestra-amministratore" o "input-rifiutato" se i clic non arrivano, "" se e' tutto a posto.
func BloccoInput() string {
	if inputRifiutati.Swap(0) > 0 {
		return "input-rifiutato"
	}
	if windows.GetCurrentProcessToken().IsElevated() {
		return ""
	}
	hwnd := windows.GetForegroundWindow()
	if hwnd == 0 {
		return ""
	}
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(hwnd, &pid); err != nil || pid == 0 {
		return ""
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	var tok windows.Token
	if err := windows.OpenProcessToken(h, windows.TOKEN_QUERY, &tok); err != nil {
		// Il token di un processo amministratore non e' leggibile da uno normale.
		if err == windows.ERROR_ACCESS_DENIED {
			return "finestra-amministratore"
		}
		return ""
	}
	defer tok.Close()
	if tok.IsElevated() {
		return "finestra-amministratore"
	}
	return ""
}

// CheckAccessibilityPermission su Windows non richiede consenso TCC dedicato.
func CheckAccessibilityPermission(prompt bool) bool {
	return true
}

// CheckScreenCapturePermission su Windows non richiede consenso TCC dedicato.
func CheckScreenCapturePermission() bool {
	return true
}

type comGUID struct {
	data1 uint32
	data2 uint16
	data3 uint16
	data4 [8]byte
}

var (
	clsidCUIAutomation = comGUID{0xFF48DBA4, 0x60EF, 0x4201, [8]byte{0xAA, 0x87, 0x54, 0x10, 0x3E, 0xEF, 0x59, 0x4E}}
	iidIUIAutomation   = comGUID{0x30CBE57D, 0xD9D0, 0x452A, [8]byte{0xAB, 0x13, 0x7A, 0xC5, 0xAC, 0x48, 0x25, 0xEE}}
)

func isUIAEditFocused() bool {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	const clsctxInprocServer = 1
	const coinitMultithreaded = 0
	const uiaComboBoxControlTypeID = 50003
	const uiaEditControlTypeID = 50004
	const uiaDocumentControlTypeID = 50030
	const uiaValuePatternID = 10002

	hr, _, _ := procCoInitializeEx.Call(0, coinitMultithreaded)
	if hr == 0 || hr == 1 {
		defer procCoUninitialize.Call()
	}

	var uiaPtr uintptr
	r, _, _ := procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidCUIAutomation)),
		0,
		clsctxInprocServer,
		uintptr(unsafe.Pointer(&iidIUIAutomation)),
		uintptr(unsafe.Pointer(&uiaPtr)),
	)
	if r != 0 || uiaPtr == 0 {
		return false
	}
	vtblUIA := *(*[16]uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(uiaPtr))))
	defer syscall.SyscallN(vtblUIA[2], uiaPtr) // IUnknown::Release

	var elemPtr uintptr
	r2, _, _ := syscall.SyscallN(vtblUIA[8], uiaPtr, uintptr(unsafe.Pointer(&elemPtr))) // IUIAutomation::GetFocusedElement
	if r2 != 0 || elemPtr == 0 {
		return false
	}
	vtblElem := *(*[24]uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(elemPtr))))
	defer syscall.SyscallN(vtblElem[2], elemPtr) // IUnknown::Release

	var controlType int32
	r3, _, _ := syscall.SyscallN(vtblElem[21], elemPtr, uintptr(unsafe.Pointer(&controlType))) // get_CurrentControlType
	if r3 != 0 {
		return false
	}
	if controlType == uiaEditControlTypeID {
		return true
	}
	// Chrome/Electron/Antigravity/VS Code rich text box (Document o ComboBox editabile con ValuePattern non read-only)
	if controlType == uiaDocumentControlTypeID || controlType == uiaComboBoxControlTypeID {
		var patPtr uintptr
		r4, _, _ := syscall.SyscallN(vtblElem[16], elemPtr, uiaValuePatternID, uintptr(unsafe.Pointer(&patPtr))) // GetCurrentPattern
		if r4 == 0 && patPtr != 0 {
			vtblPat := *(*[8]uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(patPtr))))
			defer syscall.SyscallN(vtblPat[2], patPtr) // IUnknown::Release
			var isReadOnly int32
			r5, _, _ := syscall.SyscallN(vtblPat[5], patPtr, uintptr(unsafe.Pointer(&isReadOnly))) // get_CurrentIsReadOnly
			if r5 == 0 && isReadOnly == 0 {
				return true
			}
		}
	}
	return false
}

// IsTextInputFocused restituisce true se su Windows il cursore e' un I-Beam, e' attivo un caret o il focus UIA e' su un Edit (Chrome/Electron/Antigravity/VS Code).
func IsTextInputFocused() bool {
	var ci cursorInfo
	ci.cbSize = uint32(unsafe.Sizeof(ci))
	if r, _, _ := procGetCursorInfo.Call(uintptr(unsafe.Pointer(&ci))); r != 0 && (ci.flags&cursorShowing) != 0 {
		if ibeam, _, _ := procLoadCursorW.Call(0, uintptr(idcIBeam)); ibeam != 0 && ci.hCursor == ibeam {
			return true
		}
	}
	var gti guiThreadInfo
	gti.cbSize = uint32(unsafe.Sizeof(gti))
	if r, _, _ := procGetGUIThreadInfo.Call(0, uintptr(unsafe.Pointer(&gti))); r != 0 && gti.hwndCaret != 0 {
		return true
	}
	return isUIAEditFocused()
}

type mouseInput struct {
	dx          int32
	dy          int32
	mouseData   uint32
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

type keybdInput struct {
	wVk         uint16
	wScan       uint16
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

// inputUnion replica esattamente la dimensione Win64 di INPUT (40 byte).
type winInput struct {
	itype uint32
	_     uint32
	mi    mouseInput
}

type winKeyInput struct {
	itype uint32
	_     uint32
	ki    keybdInput
	_     [8]byte
}

// GetScreenSize restituisce la risoluzione del monitor principale.
func GetScreenSize() (int, int) {
	w, _, _ := procGetSystemMetrics.Call(smCXScreen)
	h, _, _ := procGetSystemMetrics.Call(smCYScreen)
	return int(w), int(h)
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// MoveMouse sposta il cursore alle coordinate normalizzate (0..1, 0..1).
func MoveMouse(x, y float64) {
	nx, ny, extra := absoluteMouseCoords(x, y)
	in := winInput{
		itype: inputMouse,
		mi: mouseInput{
			dx:      nx,
			dy:      ny,
			dwFlags: mouseEventMove | mouseEventAbsolute | extra,
		},
	}
	inviaInput(unsafe.Pointer(&in), unsafe.Sizeof(in))
}

// MouseButton invia pressione o rilascio di un tasto del mouse (0=sx, 1=centro, 2=dx).
func MouseButton(x, y float64, button int, down bool) {
	MoveMouse(x, y)
	var flag uint32
	switch button {
	case 0:
		if down {
			flag = mouseEventLeftDown
		} else {
			flag = mouseEventLeftUp
		}
	case 1:
		if down {
			flag = mouseEventMiddleDown
		} else {
			flag = mouseEventMiddleUp
		}
	case 2:
		if down {
			flag = mouseEventRightDown
		} else {
			flag = mouseEventRightUp
		}
	default:
		return
	}
	in := winInput{
		itype: inputMouse,
		mi: mouseInput{
			dwFlags: flag,
		},
	}
	inviaInput(unsafe.Pointer(&in), unsafe.Sizeof(in))
}

// MouseWheel invia lo scorrimento verticale/orizzontale della rotella.
func MouseWheel(deltaX, deltaY float64) {
	if deltaY != 0 {
		// In browser deltaY > 0 scorre in basso; su Win32 negativo = basso.
		amount := int32(-math.Round(deltaY))
		if amount == 0 {
			if deltaY > 0 {
				amount = -120
			} else {
				amount = 120
			}
		}
		in := winInput{
			itype: inputMouse,
			mi: mouseInput{
				mouseData: uint32(amount),
				dwFlags:   mouseEventWheel,
			},
		}
		inviaInput(unsafe.Pointer(&in), unsafe.Sizeof(in))
	}
	if deltaX != 0 {
		amount := int32(math.Round(deltaX))
		if amount != 0 {
			in := winInput{
				itype: inputMouse,
				mi: mouseInput{
					mouseData: uint32(amount),
					dwFlags:   mouseEventHWheel,
				},
			}
			inviaInput(unsafe.Pointer(&in), unsafe.Sizeof(in))
		}
	}
}

// SendKey invia pressione o rilascio di un tasto tramite ScanCode W3C.
func SendKey(w3cCode string, down bool) {
	sk, ok := LookupScanKey(w3cCode)
	if !ok {
		return
	}
	flags := uint32(keyEventScanCode)
	if sk.Extended {
		flags |= keyEventExtended
	}
	if !down {
		flags |= keyEventKeyUp
	}
	in := winKeyInput{
		itype: inputKeyboard,
		ki: keybdInput{
			wScan:   sk.Code,
			dwFlags: flags,
		},
	}
	inviaInput(unsafe.Pointer(&in), unsafe.Sizeof(in))
}

// SetClipboardText copia testo UTF-16 negli appunti di Windows (con retry su lock temporaneo).
func SetClipboardText(text string) error {
	if len(text) == 0 {
		return nil
	}
	var opened bool
	var lastErr error
	for i := 0; i < 4; i++ {
		r, _, err := procOpenClipboard.Call(0)
		if r != 0 {
			opened = true
			break
		}
		lastErr = err
		time.Sleep(15 * time.Millisecond)
	}
	if !opened {
		return lastErr
	}
	defer procCloseClipboard.Call()
	procEmptyClipboard.Call()

	u16 := utf16.Encode([]rune(text + "\x00"))
	size := uintptr(len(u16) * 2)
	hMem, _, err := procGlobalAlloc.Call(gmemMoveable, size)
	if hMem == 0 {
		return err
	}
	ptr, _, err := procGlobalLock.Call(hMem)
	if ptr == 0 {
		return err
	}
	dst := unsafe.Slice((*uint16)(unsafe.Pointer(ptr)), len(u16))
	copy(dst, u16)
	procGlobalUnlock.Call(hMem)
	procSetClipboardData.Call(cfUnicodeText, hMem)
	return nil
}

// GetClipboardText legge testo UTF-16 dagli appunti di Windows (max 256 KB).
func GetClipboardText() (string, error) {
	avail, _, _ := procIsClipboardFormatAvailable.Call(cfUnicodeText)
	if avail == 0 {
		return "", nil
	}
	r, _, err := procOpenClipboard.Call(0)
	if r == 0 {
		return "", err
	}
	defer procCloseClipboard.Call()

	hMem, _, err := procGetClipboardData.Call(cfUnicodeText)
	if hMem == 0 {
		return "", err
	}
	byteSize, _, _ := procGlobalSize.Call(hMem)
	if byteSize < 2 {
		return "", nil
	}
	const maxBytes = 256 * 1024
	if byteSize > maxBytes {
		byteSize = maxBytes
	}
	ptr, _, err := procGlobalLock.Call(hMem)
	if ptr == 0 {
		return "", err
	}
	defer procGlobalUnlock.Call(hMem)

	n := int(byteSize / 2)
	u16 := unsafe.Slice((*uint16)(unsafe.Pointer(ptr)), n)
	end := 0
	for end < len(u16) && u16[end] != 0 {
		end++
	}
	return string(utf16.Decode(u16[:end])), nil
}

// WakeDisplay risveglia il monitor fisico da stato DPMS/standby prima di avviare DXGI ddagrab.
func WakeDisplay() {
	const (
		esSystemRequired  = 0x00000001
		esDisplayRequired = 0x00000002
	)
	if procSetThreadExecutionState.Find() == nil {
		procSetThreadExecutionState.Call(esSystemRequired | esDisplayRequired)
	}
	inPlus := winInput{
		itype: inputMouse,
		mi:    mouseInput{dx: 1, dy: 0, dwFlags: mouseEventMove},
	}
	inMinus := winInput{
		itype: inputMouse,
		mi:    mouseInput{dx: -1, dy: 0, dwFlags: mouseEventMove},
	}
	procSendInput.Call(1, uintptr(unsafe.Pointer(&inPlus)), unsafe.Sizeof(inPlus))
	procSendInput.Call(1, uintptr(unsafe.Pointer(&inMinus)), unsafe.Sizeof(inMinus))
	time.Sleep(180 * time.Millisecond)
}

// ReleaseAllInput rilascia eventuali pulsanti del mouse o tasti modificatori rimasti premuti
// alla chiusura/riconnessione della sessione, impedendo che Windows resti bloccato su un tasto DOWN.
func ReleaseAllInput() {
	type mouseCheck struct {
		vk     uintptr
		upFlag uint32
	}
	for _, mc := range []mouseCheck{
		{0x01, mouseEventLeftUp},
		{0x02, mouseEventRightUp},
		{0x04, mouseEventMiddleUp},
	} {
		st, _, _ := procGetAsyncKeyState.Call(mc.vk)
		if int16(st)&-32768 != 0 {
			in := winInput{itype: inputMouse, mi: mouseInput{dwFlags: mc.upFlag}}
			procSendInput.Call(1, uintptr(unsafe.Pointer(&in)), unsafe.Sizeof(in))
		}
	}
	type modCheck struct {
		vk   uintptr
		code string
	}
	for _, k := range []modCheck{
		{0xA0, "ShiftLeft"}, {0xA1, "ShiftRight"},
		{0xA2, "ControlLeft"}, {0xA3, "ControlRight"},
		{0xA4, "AltLeft"}, {0xA5, "AltRight"},
		{0x5B, "MetaLeft"}, {0x5C, "MetaRight"},
	} {
		st, _, _ := procGetAsyncKeyState.Call(k.vk)
		if int16(st)&-32768 != 0 {
			SendKey(k.code, false)
		}
	}
}
