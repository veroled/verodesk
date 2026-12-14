//go:build windows

package notify

import (
	"log"
	"math"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	u32                           = syscall.NewLazyDLL("user32.dll")
	g32                           = syscall.NewLazyDLL("gdi32.dll")
	k32                           = syscall.NewLazyDLL("kernel32.dll")
	pRegisterClassExW             = u32.NewProc("RegisterClassExW")
	pCreateWindowExW              = u32.NewProc("CreateWindowExW")
	pDestroyWindow                = u32.NewProc("DestroyWindow")
	pShowWindow                   = u32.NewProc("ShowWindow")
	pUpdateWindow                 = u32.NewProc("UpdateWindow")
	pDefWindowProcW               = u32.NewProc("DefWindowProcW")
	pGetMessageW                  = u32.NewProc("GetMessageW")
	pTranslateMessage             = u32.NewProc("TranslateMessage")
	pDispatchMessageW             = u32.NewProc("DispatchMessageW")
	pPostMessageW                 = u32.NewProc("PostMessageW")
	pPostQuitMessage              = u32.NewProc("PostQuitMessage")
	pSetTimer                     = u32.NewProc("SetTimer")
	pKillTimer                    = u32.NewProc("KillTimer")
	pSetLayeredWindowAttributes   = u32.NewProc("SetLayeredWindowAttributes")
	pSetWindowDisplayAffinity     = u32.NewProc("SetWindowDisplayAffinity")
	pGetSystemMetrics             = u32.NewProc("GetSystemMetrics")
	pBeginPaint                   = u32.NewProc("BeginPaint")
	pEndPaint                     = u32.NewProc("EndPaint")
	pFillRect                     = u32.NewProc("FillRect")
	pDrawTextW                    = u32.NewProc("DrawTextW")
	pInvalidateRect               = u32.NewProc("InvalidateRect")
	pMessageBoxTimeoutW           = u32.NewProc("MessageBoxTimeoutW")
	pCreateSolidBrush             = g32.NewProc("CreateSolidBrush")
	pDeleteObject                 = g32.NewProc("DeleteObject")
	pSetBkMode                    = g32.NewProc("SetBkMode")
	pSetTextColor                 = g32.NewProc("SetTextColor")
	pCreateFontW                  = g32.NewProc("CreateFontW")
	pSelectObject                 = g32.NewProc("SelectObject")
	pGetModuleHandleW             = k32.NewProc("GetModuleHandleW")
)

const (
	wsPopup              = 0x80000000
	wsVisible            = 0x10000000
	wsExTopmost          = 0x00000008
	wsExTransparent      = 0x00000020
	wsExToolWindow       = 0x00000080
	wsExLayered          = 0x00080000
	wsExNoActivate       = 0x08000000
	swShowNoActivate     = 4
	lwaAlpha             = 0x00000002
	wdaExcludeFromCapture = 0x00000011
	smCxScreen           = 0
	smCyScreen           = 1
	wmDestroy            = 0x0002
	wmPaint              = 0x000F
	wmClose              = 0x0010
	wmTimer              = 0x0113
	wmLButtonUp          = 0x0202
	wmUserPrivacy        = 0x0401
	wmUserShutdown       = 0x0402
	dtCenter             = 0x00000001
	dtVCenter            = 0x00000004
	dtSingleLine         = 0x00000020
	transparentBk        = 1
	mbYesNoCancel        = 0x00000003
	mbIconQuestion       = 0x00000020
	mbTopmost            = 0x00040000
	mbSetForeground      = 0x00010000
	idYes                = 6
	idNo                 = 7
)

type wndClassExW struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type rect struct {
	Left, Top, Right, Bottom int32
}

type paintStruct struct {
	HDC         uintptr
	Erase       int32
	RcPaint     rect
	Restore     int32
	IncUpdate   int32
	RGBReserved [32]byte
}

type point struct{ X, Y int32 }

type msgStruct struct {
	HWND    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type winOverlay struct {
	mu           sync.Mutex
	running      bool
	pillHWND     uintptr
	borderHWNDs  [4]uintptr
	curtainHWND  uintptr
	privacyOn    bool
	onDisconnect func()
	pulseStep    int
	hInst        uintptr
	doneCh       chan struct{}
}

var (
	activeWinMu  sync.Mutex
	activeWin    *winOverlay
	winClassOnce sync.Once
	winClassErr  error
)

func newPlatformOverlay() SessionOverlay {
	return &winOverlay{}
}

func utf16Ptr(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func registerOverlayClasses(hInst uintptr) error {
	winClassOnce.Do(func() {
		cb := syscall.NewCallback(overlayWndProc)
		for _, name := range []string{"VeroDeskBorder", "VeroDeskPill", "VeroDeskCurtain"} {
			cls := wndClassExW{
				Size:      uint32(unsafe.Sizeof(wndClassExW{})),
				WndProc:   cb,
				Instance:  hInst,
				ClassName: utf16Ptr(name),
			}
			r, _, err := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&cls)))
			if r == 0 {
				winClassErr = err
				return
			}
		}
	})
	return winClassErr
}

func (o *winOverlay) Start(onDisconnect func()) {
	o.Stop()

	o.mu.Lock()
	o.running = true
	o.onDisconnect = onDisconnect
	o.privacyOn = false
	o.pulseStep = 0
	o.doneCh = make(chan struct{})
	readyCh := make(chan struct{})
	o.mu.Unlock()

	activeWinMu.Lock()
	activeWin = o
	activeWinMu.Unlock()

	go o.uiLoop(readyCh)
	select {
	case <-readyCh:
	case <-time.After(1500 * time.Millisecond):
	}
}

func (o *winOverlay) Stop() {
	o.mu.Lock()
	if !o.running {
		o.mu.Unlock()
		return
	}
	pill := o.pillHWND
	done := o.doneCh
	o.running = false
	o.privacyOn = false
	o.mu.Unlock()

	if pill != 0 {
		pPostMessageW.Call(pill, wmUserShutdown, 0, 0)
	}
	if done != nil {
		select {
		case <-done:
		case <-time.After(1500 * time.Millisecond):
		}
	}
}

func (o *winOverlay) SetPrivacyCurtain(enabled bool) bool {
	o.mu.Lock()
	pill := o.pillHWND
	running := o.running
	o.mu.Unlock()
	if !running || pill == 0 {
		return false
	}
	// Verifica disponibilita' SetWindowDisplayAffinity (Windows 10 2004+)
	if err := pSetWindowDisplayAffinity.Find(); err != nil {
		return false
	}
	arg := uintptr(0)
	if enabled {
		arg = 1
	}
	pPostMessageW.Call(pill, wmUserPrivacy, arg, 0)
	return true
}

func (o *winOverlay) uiLoop(readyCh chan struct{}) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer func() {
		o.mu.Lock()
		if o.doneCh != nil {
			close(o.doneCh)
			o.doneCh = nil
		}
		o.pillHWND = 0
		o.borderHWNDs = [4]uintptr{}
		o.curtainHWND = 0
		o.mu.Unlock()
	}()

	hInst, _, _ := pGetModuleHandleW.Call(0)
	if err := registerOverlayClasses(hInst); err != nil {
		log.Printf("[notify] Errore registrazione classi Win32: %v", err)
		close(readyCh)
		return
	}
	o.hInst = hInst

	sw, _, _ := pGetSystemMetrics.Call(smCxScreen)
	sh, _, _ := pGetSystemMetrics.Call(smCyScreen)
	w := int32(sw)
	h := int32(sh)
	if w <= 0 || h <= 0 {
		w, h = 1920, 1080
	}
	const bw int32 = 4

	borderEx := uintptr(wsExTopmost | wsExToolWindow | wsExLayered | wsExTransparent | wsExNoActivate)
	coords := [4][4]int32{
		{0, 0, w, bw},
		{0, h - bw, w, bw},
		{0, bw, bw, h - 2*bw},
		{w - bw, bw, bw, h - 2*bw},
	}
	for i, c := range coords {
		hwnd, _, _ := pCreateWindowExW.Call(
			borderEx,
			uintptr(unsafe.Pointer(utf16Ptr("VeroDeskBorder"))),
			uintptr(unsafe.Pointer(utf16Ptr(""))),
			wsPopup,
			uintptr(c[0]), uintptr(c[1]), uintptr(c[2]), uintptr(c[3]),
			0, 0, hInst, 0,
		)
		if hwnd != 0 {
			pSetLayeredWindowAttributes.Call(hwnd, 0, 220, lwaAlpha)
			if pSetWindowDisplayAffinity.Find() == nil {
				pSetWindowDisplayAffinity.Call(hwnd, wdaExcludeFromCapture)
			}
			pShowWindow.Call(hwnd, swShowNoActivate)
			pUpdateWindow.Call(hwnd)
			o.borderHWNDs[i] = hwnd
		}
	}

	const pillW, pillH int32 = 290, 32
	pillX := (w - pillW) / 2
	pillEx := uintptr(wsExTopmost | wsExToolWindow | wsExLayered | wsExNoActivate)
	pill, _, _ := pCreateWindowExW.Call(
		pillEx,
		uintptr(unsafe.Pointer(utf16Ptr("VeroDeskPill"))),
		uintptr(unsafe.Pointer(utf16Ptr("VeroDesk"))),
		wsPopup,
		uintptr(pillX), 8, uintptr(pillW), uintptr(pillH),
		0, 0, hInst, 0,
	)
	if pill != 0 {
		pSetLayeredWindowAttributes.Call(pill, 0, 240, lwaAlpha)
		if pSetWindowDisplayAffinity.Find() == nil {
			pSetWindowDisplayAffinity.Call(pill, wdaExcludeFromCapture)
		}
		pShowWindow.Call(pill, swShowNoActivate)
		pUpdateWindow.Call(pill)
		pSetTimer.Call(pill, 1, 90, 0)
		o.mu.Lock()
		o.pillHWND = pill
		o.mu.Unlock()
	}

	close(readyCh)

	var m msgStruct
	for {
		ret, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func (o *winOverlay) toggleCurtainOnUIThread(enable bool) {
	if !enable {
		if o.curtainHWND != 0 {
			pDestroyWindow.Call(o.curtainHWND)
			o.curtainHWND = 0
		}
		o.privacyOn = false
		return
	}
	if o.curtainHWND != 0 {
		o.privacyOn = true
		return
	}
	sw, _, _ := pGetSystemMetrics.Call(smCxScreen)
	sh, _, _ := pGetSystemMetrics.Call(smCyScreen)
	curtainEx := uintptr(wsExTopmost | wsExToolWindow | wsExTransparent | wsExNoActivate)
	hwnd, _, _ := pCreateWindowExW.Call(
		curtainEx,
		uintptr(unsafe.Pointer(utf16Ptr("VeroDeskCurtain"))),
		uintptr(unsafe.Pointer(utf16Ptr("VeroDesk Privacy"))),
		wsPopup,
		0, 0, sw, sh,
		0, 0, o.hInst, 0,
	)
	if hwnd == 0 {
		return
	}
	// Fail-safe: mostra la tendina SOLO se WDA_EXCLUDEFROMCAPTURE riesce, cosi' il viewer non resta mai al buio
	r, _, _ := pSetWindowDisplayAffinity.Call(hwnd, wdaExcludeFromCapture)
	if r == 0 {
		pDestroyWindow.Call(hwnd)
		return
	}
	pShowWindow.Call(hwnd, swShowNoActivate)
	pUpdateWindow.Call(hwnd)
	o.curtainHWND = hwnd
	o.privacyOn = true
}

func (o *winOverlay) destroyAllOnUIThread() {
	if o.curtainHWND != 0 {
		pDestroyWindow.Call(o.curtainHWND)
		o.curtainHWND = 0
	}
	for i, bh := range o.borderHWNDs {
		if bh != 0 {
			pDestroyWindow.Call(bh)
			o.borderHWNDs[i] = 0
		}
	}
	if o.pillHWND != 0 {
		pKillTimer.Call(o.pillHWND, 1)
		pDestroyWindow.Call(o.pillHWND)
		o.pillHWND = 0
	}
	pPostQuitMessage.Call(0)
}

func overlayWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	activeWinMu.Lock()
	o := activeWin
	activeWinMu.Unlock()
	if o == nil {
		r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return r
	}

	switch msg {
	case wmTimer:
		o.pulseStep = (o.pulseStep + 1) % 36
		phase := math.Sin(float64(o.pulseStep) * 2 * math.Pi / 36.0)
		alpha := uintptr(175 + int(phase*70)) // 105..245 respiro fluido stile Claude
		for _, bh := range o.borderHWNDs {
			if bh != 0 {
				pSetLayeredWindowAttributes.Call(bh, 0, alpha, lwaAlpha)
			}
		}
		return 0

	case wmUserPrivacy:
		o.toggleCurtainOnUIThread(wParam != 0)
		if o.pillHWND != 0 {
			pInvalidateRect.Call(o.pillHWND, 0, 1)
		}
		return 0

	case wmUserShutdown, wmClose:
		o.destroyAllOnUIThread()
		return 0

	case wmLButtonUp:
		if hwnd == o.pillHWND {
			x := int32(lParam & 0xFFFF)
			if x >= 190 {
				cb := o.onDisconnect
				if cb != nil {
					go cb()
				}
			}
		}
		return 0

	case wmPaint:
		var ps paintStruct
		hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		if hwnd == o.curtainHWND {
			bg, _, _ := pCreateSolidBrush.Call(0x00080605) // #050608 BGR
			pFillRect.Call(hdc, uintptr(unsafe.Pointer(&ps.RcPaint)), bg)
			pDeleteObject.Call(bg)
			pSetBkMode.Call(hdc, transparentBk)
			pSetTextColor.Call(hdc, 0x00F5F6F8)
			font, _, _ := pCreateFontW.Call(28, 0, 0, 0, 600, 0, 0, 0, 0, 0, 0, 0, 0, uintptr(unsafe.Pointer(utf16Ptr("Segoe UI"))))
			old, _, _ := pSelectObject.Call(hdc, font)
			txt := "VERODESK  ·  by VEROLED  ·  Sessione protetta attiva"
			pDrawTextW.Call(hdc, uintptr(unsafe.Pointer(utf16Ptr(txt))), uintptr(len(txt)), uintptr(unsafe.Pointer(&ps.RcPaint)), dtCenter|dtVCenter|dtSingleLine)
			pSelectObject.Call(hdc, old)
			pDeleteObject.Call(font)
		} else if hwnd == o.pillHWND {
			bg, _, _ := pCreateSolidBrush.Call(0x00141210) // #101214 BGR
			pFillRect.Call(hdc, uintptr(unsafe.Pointer(&ps.RcPaint)), bg)
			pDeleteObject.Call(bg)

			// Tasto rosso Disconnetti a destra (x: 196..286)
			btnRect := rect{Left: 196, Top: 4, Right: 286, Bottom: 28}
			btnBg, _, _ := pCreateSolidBrush.Call(0x003B3BFF) // rosso pulito BGR
			pFillRect.Call(hdc, uintptr(unsafe.Pointer(&btnRect)), btnBg)
			pDeleteObject.Call(btnBg)

			pSetBkMode.Call(hdc, transparentBk)
			font, _, _ := pCreateFontW.Call(15, 0, 0, 0, 600, 0, 0, 0, 0, 0, 0, 0, 0, uintptr(unsafe.Pointer(utf16Ptr("Segoe UI"))))
			old, _, _ := pSelectObject.Call(hdc, font)

			pSetTextColor.Call(hdc, 0x00F5F6F8)
			leftRect := rect{Left: 10, Top: 0, Right: 192, Bottom: 32}
			label := "VERODESK · Connesso"
			if o.privacyOn {
				label = "VERODESK · Privacy ON"
			}
			pDrawTextW.Call(hdc, uintptr(unsafe.Pointer(utf16Ptr(label))), uintptr(len(label)), uintptr(unsafe.Pointer(&leftRect)), dtCenter|dtVCenter|dtSingleLine)

			pSetTextColor.Call(hdc, 0x00FFFFFF)
			btnTxt := "Disconnetti"
			pDrawTextW.Call(hdc, uintptr(unsafe.Pointer(utf16Ptr(btnTxt))), uintptr(len(btnTxt)), uintptr(unsafe.Pointer(&btnRect)), dtCenter|dtVCenter|dtSingleLine)

			pSelectObject.Call(hdc, old)
			pDeleteObject.Call(font)
		} else {
			// Bordo perimetrale blu elettrico (#3B82F6 -> BGR 0x00F6823B)
			br, _, _ := pCreateSolidBrush.Call(0x00F6823B)
			pFillRect.Call(hdc, uintptr(unsafe.Pointer(&ps.RcPaint)), br)
			pDeleteObject.Call(br)
		}
		pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0

	case wmDestroy:
		return 0
	}

	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func requestPlatformConsent(viewerName string, timeout time.Duration) ConsentDecision {
	title := utf16Ptr("VeroDesk · Nuovo utente richiede l'accesso")
	body := viewerName + " sta chiedendo di collegarsi a questo PC tramite VeroDesk.\n\n" +
		"• Sì = Consenti sempre questo operatore\n" +
		"• No = Consenti solo per questa sessione\n" +
		"• Annulla = Rifiuta accesso"
	text := utf16Ptr(body)
	ms := uint32(timeout.Milliseconds())
	if ms < 5000 {
		ms = 45000
	}
	if pMessageBoxTimeoutW.Find() == nil {
		r, _, _ := pMessageBoxTimeoutW.Call(
			0,
			uintptr(unsafe.Pointer(text)),
			uintptr(unsafe.Pointer(title)),
			mbYesNoCancel|mbIconQuestion|mbTopmost|mbSetForeground,
			0,
			uintptr(ms),
		)
		switch r {
		case idYes:
			return ConsentAlways
		case idNo:
			return ConsentOnce
		default:
			return ConsentDeny
		}
	}
	return ConsentDeny
}
