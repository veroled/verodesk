//go:build windows

package screenshot

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/draw"
	"image/png"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	u32 = windows.NewLazySystemDLL("user32.dll")
	g32 = windows.NewLazySystemDLL("gdi32.dll")
	k32 = windows.NewLazySystemDLL("kernel32.dll")
	s32 = windows.NewLazySystemDLL("shell32.dll")

	pRegisterClassExW     = u32.NewProc("RegisterClassExW")
	pCreateWindowExW      = u32.NewProc("CreateWindowExW")
	pDestroyWindow        = u32.NewProc("DestroyWindow")
	pShowWindow           = u32.NewProc("ShowWindow")
	pSetForegroundWindow  = u32.NewProc("SetForegroundWindow")
	pSetFocus             = u32.NewProc("SetFocus")
	pDefWindowProcW       = u32.NewProc("DefWindowProcW")
	pGetMessageW          = u32.NewProc("GetMessageW")
	pTranslateMessage     = u32.NewProc("TranslateMessage")
	pDispatchMessageW     = u32.NewProc("DispatchMessageW")
	pPostMessageW         = u32.NewProc("PostMessageW")
	pPostQuitMessage      = u32.NewProc("PostQuitMessage")
	pRegisterHotKey       = u32.NewProc("RegisterHotKey")
	pUnregisterHotKey     = u32.NewProc("UnregisterHotKey")
	pGetSystemMetrics     = u32.NewProc("GetSystemMetrics")
	pGetCursorPos         = u32.NewProc("GetCursorPos")
	pMonitorFromPoint     = u32.NewProc("MonitorFromPoint")
	pGetMonitorInfoW      = u32.NewProc("GetMonitorInfoW")
	pLoadCursorW          = u32.NewProc("LoadCursorW")
	pLoadIconW            = u32.NewProc("LoadIconW")
	pLoadImageW           = u32.NewProc("LoadImageW")
	pCreatePopupMenu      = u32.NewProc("CreatePopupMenu")
	pAppendMenuW          = u32.NewProc("AppendMenuW")
	pTrackPopupMenu       = u32.NewProc("TrackPopupMenu")
	pDestroyMenu          = u32.NewProc("DestroyMenu")
	pSetCapture           = u32.NewProc("SetCapture")
	pReleaseCapture       = u32.NewProc("ReleaseCapture")
	pInvalidateRect       = u32.NewProc("InvalidateRect")
	pBeginPaint           = u32.NewProc("BeginPaint")
	pEndPaint             = u32.NewProc("EndPaint")
	pFrameRect            = u32.NewProc("FrameRect")
	pGetDC                = u32.NewProc("GetDC")
	pReleaseDC            = u32.NewProc("ReleaseDC")
	pOpenClipboard        = u32.NewProc("OpenClipboard")
	pCloseClipboard       = u32.NewProc("CloseClipboard")
	pEmptyClipboard       = u32.NewProc("EmptyClipboard")
	pSetClipboardData     = u32.NewProc("SetClipboardData")
	pRegisterClipFormatW  = u32.NewProc("RegisterClipboardFormatW")
	pGetClipSequence      = u32.NewProc("GetClipboardSequenceNumber")
	pRegisterWindowMsgW   = u32.NewProc("RegisterWindowMessageW")
	pSetThreadDpiContext  = u32.NewProc("SetThreadDpiAwarenessContext")
	pCreateCompatibleDC   = g32.NewProc("CreateCompatibleDC")
	pDeleteDC             = g32.NewProc("DeleteDC")
	pCreateDIBSection     = g32.NewProc("CreateDIBSection")
	pSelectObject         = g32.NewProc("SelectObject")
	pDeleteObject         = g32.NewProc("DeleteObject")
	pBitBlt               = g32.NewProc("BitBlt")
	pGdiFlush             = g32.NewProc("GdiFlush")
	pCreateSolidBrush     = g32.NewProc("CreateSolidBrush")
	pGetModuleHandleW     = k32.NewProc("GetModuleHandleW")
	pGlobalAlloc          = k32.NewProc("GlobalAlloc")
	pGlobalFree           = k32.NewProc("GlobalFree")
	pGlobalLock           = k32.NewProc("GlobalLock")
	pGlobalUnlock         = k32.NewProc("GlobalUnlock")
	pRtlMoveMemory        = k32.NewProc("RtlMoveMemory")
	pGetUserDefaultUILang = k32.NewProc("GetUserDefaultUILanguage")
	pShellNotifyIconW     = s32.NewProc("Shell_NotifyIconW")
)

const (
	wmDestroy     = 0x0002
	wmPaint       = 0x000F
	wmClose       = 0x0010
	wmEraseBkgnd  = 0x0014
	wmKeyDown     = 0x0100
	wmMouseMove   = 0x0200
	wmLButtonDown = 0x0201
	wmLButtonUp   = 0x0202
	wmRButtonUp   = 0x0205
	wmHotKey      = 0x0312
	wmTray        = 0x8001 // WM_APP+1
	wmEsegui      = 0x8002 // WM_APP+2: lavori da fare sul thread dell'interfaccia

	modShift, modCtrl, modNoRepeat = 0x4, 0x2, 0x4000
	vkSnapshot, vkEscape           = 0x2C, 0x1B
	srcCopy, captureBlt            = 0x00CC0020, 0x40000000
	cfDIB, cfUnicodeText           = 8, 13
)

type wndClassEx struct {
	Size, Style                        uint32
	WndProc                            uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	MenuName, ClassName                *uint16
	IconSm                             uintptr
}
type punto struct{ X, Y int32 }
type rettangolo struct{ Left, Top, Right, Bottom int32 }
type messaggio struct {
	HWND           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             punto
}
type disegno struct {
	HDC       uintptr
	Erase     int32
	Rc        rettangolo
	Restore   int32
	IncUpdate int32
	Riservato [32]byte
}
type infoMonitor struct {
	Size          uint32
	Monitor, Work rettangolo
	Flags         uint32
}
type intestazioneBMP struct {
	Size                   uint32
	Width, Height          int32
	Planes, BitCount       uint16
	Compression, SizeImage uint32
	XPels, YPels           int32
	ClrUsed, ClrImportant  uint32
}
type datiIcona struct {
	Size             uint32
	HWND             uintptr
	ID               uint32
	Flags            uint32
	CallbackMessage  uint32
	Icon             uintptr
	Tip              [128]uint16
	State, StateMask uint32
	Info             [256]uint16
	Version          uint32
	InfoTitle        [64]uint16
	InfoFlags        uint32
	GUID             windows.GUID
	BalloonIcon      uintptr
}

type winUI struct {
	hwnd      uintptr
	icona     uintptr
	evento    func(string)
	lavori    chan func()
	fine      chan struct{}
	voci      []voceMenu // solo thread dell'interfaccia
	sel       *selezione // solo thread dell'interfaccia
	ricreaMsg uint32
}

var ui *winUI // una sola istanza per processo: serve alla callback Win32

func nuovaPiattaforma() (piattaforma, error) {
	return &winUI{lavori: make(chan func(), 64), fine: make(chan struct{})}, nil
}

func u16(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }

func copiaU16(dst []uint16, s string) {
	v := windows.StringToUTF16(s)
	if len(v) > len(dst) {
		v = append(v[:len(dst)-1:len(dst)-1], 0)
		// Non spezzare a metà un carattere fuori dal piano base.
		if c := v[len(v)-2]; c >= 0xD800 && c < 0xDC00 {
			v[len(v)-2] = 0
		}
	}
	copy(dst, v)
}

func (w *winUI) Fine() <-chan struct{} { return w.fine }

func (w *winUI) Avvia(ctx context.Context, evento func(string)) (string, []string, error) {
	w.evento = evento
	ui = w
	type avvio struct {
		occupate []string
		err      error
	}
	pronto := make(chan avvio, 1)
	go func() {
		runtime.LockOSThread()
		defer close(w.fine)
		occupate, err := w.prepara()
		pronto <- avvio{occupate, err}
		if err != nil {
			return
		}
		var m messaggio
		for {
			r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				return
			}
			pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}
	}()
	a := <-pronto
	if a.err != nil {
		return "", nil, a.err
	}
	go func() {
		<-ctx.Done()
		pPostMessageW.Call(w.hwnd, wmClose, 0, 0)
	}()
	return linguaWindows(), a.occupate, nil
}

func linguaWindows() string {
	id, _, _ := pGetUserDefaultUILang.Call()
	switch id & 0x3FF {
	case 0x10:
		return "it"
	case 0x04:
		return "zh"
	case 0x01:
		return "ar"
	}
	return "en"
}

func (w *winUI) prepara() ([]string, error) {
	if pSetThreadDpiContext.Find() == nil {
		pSetThreadDpiContext.Call(^uintptr(3)) // per monitor v2 (-4): pixel veri anche con lo schermo ingrandito
	}
	inst, _, _ := pGetModuleHandleW.Call(0)
	croce, _, _ := pLoadCursorW.Call(0, 32515)
	proc := syscall.NewCallback(proceduraFinestra)
	for _, nome := range []string{"VeroDeskScreenshot", "VeroDeskSelezione"} {
		c := wndClassEx{WndProc: proc, Instance: inst, Cursor: croce, ClassName: u16(nome)}
		c.Size = uint32(unsafe.Sizeof(c))
		if r, _, err := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&c))); r == 0 {
			return nil, err
		}
	}
	hwnd, _, err := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("VeroDeskScreenshot"))), uintptr(unsafe.Pointer(u16("VeroDesk"))), 0, 0, 0, 0, 0, 0, 0, inst, 0)
	if hwnd == 0 {
		return nil, err
	}
	w.hwnd = hwnd
	lato, _, _ := pGetSystemMetrics.Call(49) // SM_CXSMICON
	w.icona, _, _ = pLoadImageW.Call(inst, uintptr(unsafe.Pointer(u16("APP"))), 1, lato, lato, 0)
	if w.icona == 0 {
		w.icona, _, _ = pLoadIconW.Call(0, 32512)
	}
	r, _, _ := pRegisterWindowMsgW.Call(uintptr(unsafe.Pointer(u16("TaskbarCreated"))))
	w.ricreaMsg = uint32(r)
	w.mettiIcona()

	var occupate []string
	for i, s := range []struct {
		mod  uintptr
		nome string
	}{{modCtrl, "Ctrl+Stamp"}, {modCtrl | modShift, "Ctrl+Shift+Stamp"}} {
		if r, _, _ := pRegisterHotKey.Call(hwnd, uintptr(i+1), s.mod|modNoRepeat, vkSnapshot); r == 0 {
			occupate = append(occupate, s.nome)
		}
	}
	return occupate, nil
}

func (w *winUI) notifica(azione uintptr, d *datiIcona) {
	d.Size, d.HWND, d.ID = uint32(unsafe.Sizeof(*d)), w.hwnd, 1
	pShellNotifyIconW.Call(azione, uintptr(unsafe.Pointer(d)))
}

func (w *winUI) mettiIcona() {
	d := datiIcona{Flags: 0x1 | 0x2 | 0x4, CallbackMessage: wmTray, Icon: w.icona}
	copiaU16(d.Tip[:], "VeroDesk Screenshot")
	w.notifica(0, &d)
}

// sulThread esegue f sul thread che possiede finestre, menu e appunti.
func (w *winUI) sulThread(f func()) bool {
	select {
	case <-w.fine:
		return false
	case w.lavori <- f:
		pPostMessageW.Call(w.hwnd, wmEsegui, 0, 0)
		return true
	}
}

func (w *winUI) Menu(voci []voceMenu) { w.sulThread(func() { w.voci = voci }) }

func (w *winUI) Avviso(esito, titolo, testo string) {
	w.sulThread(func() {
		d := datiIcona{Flags: 0x10, InfoFlags: 0x1}
		if esito == avvisoErrore {
			d.InfoFlags = 0x2
		}
		if testo == "" { // senza testo Windows non mostra nulla
			titolo, testo = "VeroDesk", titolo
		}
		copiaU16(d.InfoTitle[:], titolo)
		copiaU16(d.Info[:], testo)
		w.notifica(1, &d)
	})
}

func (w *winUI) apriMenu() {
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	voci := w.voci
	for i, v := range voci {
		if v.ID == "" {
			pAppendMenuW.Call(menu, 0x800, 0, 0)
			continue
		}
		t, flag := v.Testo, uintptr(0)
		switch v.ID {
		case "schermo":
			t += "\tCtrl+Stamp"
		case "zona":
			t += "\tCtrl+Shift+Stamp"
		}
		if !v.Attiva {
			flag = 0x1
		}
		pAppendMenuW.Call(menu, flag, uintptr(i+1), uintptr(unsafe.Pointer(u16(t))))
	}
	var p punto
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	pSetForegroundWindow.Call(w.hwnd) // senza, il menu non si chiude cliccando fuori
	scelta, _, _ := pTrackPopupMenu.Call(menu, 0x0100|0x0002, uintptr(p.X), uintptr(p.Y), 0, w.hwnd, 0)
	if scelta > 0 && int(scelta) <= len(voci) {
		w.evento(voci[scelta-1].ID)
	}
}

// bitmap è un'immagine a 32 bit dall'alto in basso, con memoria leggibile direttamente.
type bitmap struct {
	dc, h, vecchio uintptr
	x, y, w, hh    int32
	pix            []byte // BGRX
}

func nuovaBitmap(x, y, w, h int32) (*bitmap, error) {
	if w <= 0 || h <= 0 {
		return nil, errors.New("schermo non disponibile")
	}
	dc, _, _ := pCreateCompatibleDC.Call(0)
	if dc == 0 {
		return nil, errors.New("CreateCompatibleDC")
	}
	bi := intestazioneBMP{Size: 40, Width: w, Height: -h, Planes: 1, BitCount: 32}
	var mem unsafe.Pointer
	hb, _, _ := pCreateDIBSection.Call(dc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&mem)), 0, 0)
	if hb == 0 {
		pDeleteDC.Call(dc)
		return nil, errors.New("CreateDIBSection")
	}
	vecchio, _, _ := pSelectObject.Call(dc, hb)
	return &bitmap{dc, hb, vecchio, x, y, w, h, unsafe.Slice((*byte)(mem), int(w)*int(h)*4)}, nil
}

func (b *bitmap) chiudi() {
	pSelectObject.Call(b.dc, b.vecchio)
	pDeleteObject.Call(b.h)
	pDeleteDC.Call(b.dc)
}

func fotografa(r rettangolo) (*bitmap, error) {
	b, err := nuovaBitmap(r.Left, r.Top, r.Right-r.Left, r.Bottom-r.Top)
	if err != nil {
		return nil, err
	}
	schermo, _, _ := pGetDC.Call(0)
	ok, _, _ := pBitBlt.Call(b.dc, 0, 0, uintptr(b.w), uintptr(b.hh), schermo, uintptr(b.x), uintptr(b.y), srcCopy|captureBlt)
	pReleaseDC.Call(0, schermo)
	pGdiFlush.Call()
	if ok == 0 {
		b.chiudi()
		return nil, errors.New("BitBlt")
	}
	return b, nil
}

// ritaglia copia una parte della bitmap in un'immagine Go.
func (b *bitmap) ritaglia(r rettangolo) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, int(r.Right-r.Left), int(r.Bottom-r.Top)))
	for y := 0; y < img.Rect.Dy(); y++ {
		da := b.pix[(int(r.Top)+y)*int(b.w)*4+int(r.Left)*4:]
		a := img.Pix[y*img.Stride : y*img.Stride+img.Rect.Dx()*4]
		for i := 0; i < len(a); i += 4 {
			a[i], a[i+1], a[i+2], a[i+3] = da[i+2], da[i+1], da[i], 255
		}
	}
	return img
}

func schermoPuntatore() rettangolo {
	var p punto
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	mon, _, _ := pMonitorFromPoint.Call(uintptr(uint32(p.X))|uintptr(uint32(p.Y))<<32, 1)
	mi := infoMonitor{}
	mi.Size = uint32(unsafe.Sizeof(mi))
	pGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
	return mi.Monitor
}

func metrica(i uintptr) int32 { v, _, _ := pGetSystemMetrics.Call(i); return int32(v) }

type esitoCattura struct {
	img *image.RGBA
	err error
}

func (w *winUI) Cattura(zona bool, percorso string) error {
	ch := make(chan esitoCattura, 1)
	if !w.sulThread(func() {
		if zona {
			w.iniziaSelezione(ch)
			return
		}
		b, err := fotografa(schermoPuntatore())
		if err != nil {
			ch <- esitoCattura{err: err}
			return
		}
		defer b.chiudi()
		ch <- esitoCattura{img: b.ritaglia(rettangolo{0, 0, b.w, b.hh})}
	}) {
		return errors.New("interfaccia chiusa")
	}
	var e esitoCattura
	select {
	case e = <-ch:
	case <-w.fine:
		return errAnnullata
	}
	if e.err != nil {
		return e.err
	}
	var buf bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&buf, e.img); err != nil {
		return err
	}
	return os.WriteFile(percorso, buf.Bytes(), 0o600)
}

// selezione: lo schermo viene fermato in un'immagine, scurito, e si trascina il rettangolo.
type selezione struct {
	hwnd              uintptr
	foto, scura, tela *bitmap
	trascina          bool
	da, a             punto
	esito             chan esitoCattura
}

func (w *winUI) iniziaSelezione(ch chan esitoCattura) {
	x, y, l, h := metrica(76), metrica(77), metrica(78), metrica(79) // desktop virtuale: tutti gli schermi
	foto, err := fotografa(rettangolo{x, y, x + l, y + h})
	if err != nil {
		ch <- esitoCattura{err: err}
		return
	}
	scura, err := nuovaBitmap(x, y, l, h)
	if err != nil {
		foto.chiudi()
		ch <- esitoCattura{err: err}
		return
	}
	tela, err := nuovaBitmap(x, y, l, h)
	if err != nil {
		foto.chiudi()
		scura.chiudi()
		ch <- esitoCattura{err: err}
		return
	}
	for i, v := range foto.pix {
		scura.pix[i] = v / 2
	}
	w.sel = &selezione{foto: foto, scura: scura, tela: tela, esito: ch}
	inst, _, _ := pGetModuleHandleW.Call(0)
	hwnd, _, _ := pCreateWindowExW.Call(0x8|0x80, uintptr(unsafe.Pointer(u16("VeroDeskSelezione"))), uintptr(unsafe.Pointer(u16("VeroDesk"))),
		0x80000000, uintptr(x), uintptr(y), uintptr(l), uintptr(h), 0, 0, inst, 0)
	if hwnd == 0 {
		w.chiudiSelezione(esitoCattura{err: errors.New("CreateWindowEx")})
		return
	}
	w.sel.hwnd = hwnd
	pShowWindow.Call(hwnd, 5)
	pSetForegroundWindow.Call(hwnd)
	pSetFocus.Call(hwnd)
}

func (w *winUI) chiudiSelezione(e esitoCattura) {
	s := w.sel
	if s == nil {
		return
	}
	w.sel = nil
	if s.hwnd != 0 {
		pDestroyWindow.Call(s.hwnd)
	}
	s.foto.chiudi()
	s.scura.chiudi()
	s.tela.chiudi()
	s.esito <- e
}

func ordina(a, b punto, l, h int32) rettangolo {
	r := rettangolo{min(a.X, b.X), min(a.Y, b.Y), max(a.X, b.X), max(a.Y, b.Y)}
	return rettangolo{max(r.Left, 0), max(r.Top, 0), min(r.Right, l), min(r.Bottom, h)}
}

func (s *selezione) dipingi(hwnd uintptr) {
	var d disegno
	dc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&d)))
	l, h := uintptr(s.foto.w), uintptr(s.foto.hh)
	pBitBlt.Call(s.tela.dc, 0, 0, l, h, s.scura.dc, 0, 0, srcCopy)
	if s.trascina {
		r := ordina(s.da, s.a, s.foto.w, s.foto.hh)
		pBitBlt.Call(s.tela.dc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), s.foto.dc, uintptr(r.Left), uintptr(r.Top), srcCopy)
		bordo := rettangolo{r.Left - 1, r.Top - 1, r.Right + 1, r.Bottom + 1}
		pennello, _, _ := pCreateSolidBrush.Call(0x00FFFFFF)
		pFrameRect.Call(s.tela.dc, uintptr(unsafe.Pointer(&bordo)), pennello)
		pDeleteObject.Call(pennello)
	}
	pBitBlt.Call(dc, 0, 0, l, h, s.tela.dc, 0, 0, srcCopy)
	pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&d)))
}

func (w *winUI) messaggioSelezione(hwnd uintptr, msg uint32, wp, lp uintptr) bool {
	s := w.sel
	if s == nil || hwnd != s.hwnd {
		return false
	}
	pos := punto{int32(int16(lp)), int32(int16(lp >> 16))}
	switch msg {
	case wmEraseBkgnd:
	case wmPaint:
		s.dipingi(hwnd)
	case wmLButtonDown:
		s.trascina, s.da, s.a = true, pos, pos
		pSetCapture.Call(hwnd)
	case wmMouseMove:
		if s.trascina {
			s.a = pos
			pInvalidateRect.Call(hwnd, 0, 0)
		}
	case wmLButtonUp:
		if !s.trascina {
			return true
		}
		pReleaseCapture.Call()
		r := ordina(s.da, pos, s.foto.w, s.foto.hh)
		if r.Right-r.Left < 3 || r.Bottom-r.Top < 3 { // un clic senza trascinare
			s.trascina = false
			pInvalidateRect.Call(hwnd, 0, 0)
			return true
		}
		w.chiudiSelezione(esitoCattura{img: s.foto.ritaglia(r)})
	case wmRButtonUp, wmClose:
		w.chiudiSelezione(esitoCattura{err: errAnnullata})
	case wmKeyDown:
		if wp == vkEscape {
			w.chiudiSelezione(esitoCattura{err: errAnnullata})
		}
	default:
		return false
	}
	return true
}

func proceduraFinestra(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	w := ui
	if w.messaggioSelezione(hwnd, msg, wp, lp) {
		return 0
	}
	if hwnd == w.hwnd && w.hwnd != 0 {
		switch msg {
		case wmHotKey:
			if wp == 1 {
				w.evento("schermo")
			} else {
				w.evento("zona")
			}
			return 0
		case wmTray:
			if lp == wmLButtonUp || lp == wmRButtonUp {
				w.apriMenu()
			}
			return 0
		case wmEsegui:
			for {
				select {
				case f := <-w.lavori:
					f()
					continue
				default:
				}
				return 0
			}
		case wmClose:
			w.chiudiSelezione(esitoCattura{err: errAnnullata})
			w.notifica(2, &datiIcona{})
			pUnregisterHotKey.Call(hwnd, 1)
			pUnregisterHotKey.Call(hwnd, 2)
			pDestroyWindow.Call(hwnd)
			return 0
		case wmDestroy:
			pPostQuitMessage.Call(0)
			return 0
		case w.ricreaMsg: // Esplora risorse riavviato: l'icona va rimessa
			w.mettiIcona()
			return 0
		}
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wp, lp)
	return r
}

// appunti apre gli appunti sul thread giusto; scrivi restituisce false se qualcosa non va.
func (w *winUI) appunti(versione int64, scrivi func() bool) (int64, bool) {
	type esito struct {
		v  int64
		ok bool
	}
	ch := make(chan esito, 1)
	if !w.sulThread(func() {
		aperti := false
		for i := 0; i < 10 && !aperti; i++ { // un altro programma può tenerli occupati un istante
			r, _, _ := pOpenClipboard.Call(w.hwnd)
			if aperti = r != 0; !aperti {
				time.Sleep(20 * time.Millisecond)
			}
		}
		if !aperti {
			ch <- esito{-1, false}
			return
		}
		ora, _, _ := pGetClipSequence.Call()
		ok := false
		if versione < 0 || versione == int64(uint32(ora)) {
			pEmptyClipboard.Call()
			ok = scrivi()
		}
		pCloseClipboard.Call()
		dopo, _, _ := pGetClipSequence.Call()
		ch <- esito{int64(uint32(dopo)), ok}
	}) {
		return -1, false
	}
	select {
	case e := <-ch:
		return e.v, e.ok
	case <-w.fine:
		return -1, false
	}
}

func mettiDati(formato uintptr, b []byte) bool {
	if len(b) == 0 || formato == 0 {
		return false
	}
	h, _, _ := pGlobalAlloc.Call(0x2, uintptr(len(b)))
	if h == 0 {
		return false
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		pGlobalFree.Call(h)
		return false
	}
	pRtlMoveMemory.Call(p, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	pGlobalUnlock.Call(h)
	if r, _, _ := pSetClipboardData.Call(formato, h); r == 0 {
		pGlobalFree.Call(h)
		return false
	}
	return true
}

func (w *winUI) CopiaImmagine(percorso string) (int64, error) {
	b, err := os.ReadFile(percorso)
	if err != nil {
		return -1, err
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return -1, err
	}
	dib := immagineDIB(img)
	v, ok := w.appunti(-1, func() bool {
		f, _, _ := pRegisterClipFormatW.Call(uintptr(unsafe.Pointer(u16("PNG"))))
		mettiDati(f, b)
		return mettiDati(cfDIB, dib)
	})
	if !ok {
		return -1, errors.New("appunti occupati")
	}
	return v, nil
}

func (w *winUI) CopiaTesto(testo string, versione int64) (bool, error) {
	t := windows.StringToUTF16(testo)
	b := unsafe.Slice((*byte)(unsafe.Pointer(&t[0])), len(t)*2)
	_, ok := w.appunti(versione, func() bool { return mettiDati(cfUnicodeText, b) })
	return ok, nil
}

// immagineDIB prepara CF_DIB a 32 bit, dal basso in alto come si aspettano i programmi più vecchi.
func immagineDIB(img image.Image) []byte {
	l, h := img.Bounds().Dx(), img.Bounds().Dy()
	rgba := image.NewRGBA(image.Rect(0, 0, l, h))
	draw.Draw(rgba, rgba.Rect, img, img.Bounds().Min, draw.Src)
	out := make([]byte, 40+l*h*4)
	*(*intestazioneBMP)(unsafe.Pointer(&out[0])) = intestazioneBMP{Size: 40, Width: int32(l), Height: int32(h), Planes: 1, BitCount: 32, SizeImage: uint32(l * h * 4)}
	for y := 0; y < h; y++ {
		da := rgba.Pix[(h-1-y)*rgba.Stride:]
		a := out[40+y*l*4 : 40+(y+1)*l*4]
		for i := 0; i < len(a); i += 4 {
			a[i], a[i+1], a[i+2], a[i+3] = da[i+2], da[i+1], da[i], 255
		}
	}
	return out
}

func (w *winUI) ApriLink(link string) error {
	return windows.ShellExecute(0, u16("open"), u16(link), nil, nil, 1)
}
func (w *winUI) ApriCartella(percorso string) error { return w.ApriLink(percorso) }
