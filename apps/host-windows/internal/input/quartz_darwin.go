//go:build darwin

package input

/*
#cgo LDFLAGS: -framework CoreGraphics -framework ApplicationServices
#include <CoreGraphics/CoreGraphics.h>
#include <ApplicationServices/ApplicationServices.h>

static void vdGetMainDisplaySize(int *w, int *h) {
    CGRect bounds = CGDisplayBounds(CGMainDisplayID());
    *w = (int)bounds.size.width;
    *h = (int)bounds.size.height;
}

// Elenca i display attivi nello stesso ordine usato da FFmpeg avfoundation ("Capture screen N").
static int vdListDisplays(int max, int *xs, int *ys, int *ws, int *hs, int *mains) {
    CGDirectDisplayID ids[16];
    uint32_t n = 0;
    if (max > 16) max = 16;
    if (CGGetActiveDisplayList((uint32_t)max, ids, &n) != kCGErrorSuccess) return 0;
    for (uint32_t i = 0; i < n; i++) {
        CGRect b = CGDisplayBounds(ids[i]);
        xs[i] = (int)b.origin.x;
        ys[i] = (int)b.origin.y;
        ws[i] = (int)b.size.width;
        hs[i] = (int)b.size.height;
        mains[i] = CGDisplayIsMain(ids[i]) ? 1 : 0;
    }
    return (int)n;
}

static void vdPostMouse(int evType, double x, double y, int button, int clickCount) {
    CGPoint pt = CGPointMake(x, y);
    CGEventRef ev = CGEventCreateMouseEvent(NULL, (CGEventType)evType, pt, (CGMouseButton)button);
    if (ev != NULL) {
        if (clickCount > 0) {
            CGEventSetIntegerValueField(ev, kCGMouseEventClickState, (int64_t)clickCount);
        }
        CGEventPost(kCGHIDEventTap, ev);
        CFRelease(ev);
    }
}

static void vdPostWheel(int dy, int dx) {
    CGEventRef ev = CGEventCreateScrollWheelEvent(NULL, kCGScrollEventUnitPixel, 2, dy, dx);
    if (ev != NULL) {
        CGEventPost(kCGHIDEventTap, ev);
        CFRelease(ev);
    }
}

static void vdPostKey(uint16_t keycode, int down, uint64_t flags) {
    CGEventRef ev = CGEventCreateKeyboardEvent(NULL, (CGKeyCode)keycode, down ? true : false);
    if (ev != NULL) {
        if (flags != 0) {
            CGEventSetFlags(ev, (CGEventFlags)flags);
        }
        CGEventPost(kCGHIDEventTap, ev);
        CFRelease(ev);
    }
}

static int vdCheckAccessibility(int prompt) {
    if (!prompt) {
        return AXIsProcessTrusted() ? 1 : 0;
    }
    const void *keys[] = { kAXTrustedCheckOptionPrompt };
    const void *vals[] = { kCFBooleanTrue };
    CFDictionaryRef opts = CFDictionaryCreate(kCFAllocatorDefault, keys, vals, 1, &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
    Boolean trusted = AXIsProcessTrustedWithOptions(opts);
    if (opts != NULL) CFRelease(opts);
    return trusted ? 1 : 0;
}

static int vdCheckScreenCapture(void) {
    return CGPreflightScreenCaptureAccess() ? 1 : 0;
}

static int vdIsTextInputFocused(void) {
    AXUIElementRef sysWide = AXUIElementCreateSystemWide();
    if (sysWide == NULL) return 0;
    CFTypeRef focused = NULL;
    AXError err = AXUIElementCopyAttributeValue(sysWide, kAXFocusedUIElementAttribute, &focused);
    CFRelease(sysWide);
    if (err != kAXErrorSuccess || focused == NULL) return 0;

    int isText = 0;
    CFTypeRef role = NULL;
    if (AXUIElementCopyAttributeValue((AXUIElementRef)focused, kAXRoleAttribute, &role) == kAXErrorSuccess && role != NULL) {
        if (CFGetTypeID(role) == CFStringGetTypeID()) {
            CFStringRef s = (CFStringRef)role;
            if (CFStringCompare(s, CFSTR("AXTextField"), 0) == kCFCompareEqualTo ||
                CFStringCompare(s, CFSTR("AXTextArea"), 0) == kCFCompareEqualTo ||
                CFStringCompare(s, CFSTR("AXSearchField"), 0) == kCFCompareEqualTo ||
                CFStringCompare(s, CFSTR("AXComboBox"), 0) == kCFCompareEqualTo) {
                isText = 1;
            }
        }
        CFRelease(role);
    }
    if (!isText) {
        Boolean settable = false;
        if (AXUIElementIsAttributeSettable((AXUIElementRef)focused, kAXSelectedTextAttribute, &settable) == kAXErrorSuccess && settable) {
            isText = 1;
        }
    }
    CFRelease(focused);
    return isText;
}
*/
import "C"

import (
	"context"
	"fmt"
	"math"
	"os/exec"
	"strings"
	"sync"
	"time"
)

const (
	cgEventLeftMouseDown     = 1
	cgEventLeftMouseUp       = 2
	cgEventRightMouseDown    = 3
	cgEventRightMouseUp      = 4
	cgEventMouseMoved        = 5
	cgEventLeftMouseDragged  = 6
	cgEventRightMouseDragged = 7
	cgEventOtherMouseDown    = 25
	cgEventOtherMouseUp      = 26
	cgEventOtherMouseDragged = 27

	cgFlagShift   uint64 = 0x00020000
	cgFlagControl uint64 = 0x00040000
	cgFlagOption  uint64 = 0x00080000
	cgFlagCommand uint64 = 0x00100000
)

var (
	macMu        sync.Mutex
	leftHeld     bool
	rightHeld    bool
	middleHeld   bool
	activeModMap = map[string]bool{}
	lastClickAt  time.Time
	lastClickX   float64
	lastClickY   float64
	lastClickBtn int = -1
	clickCount   int = 1
)

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// GetScreenSize restituisce la dimensione logica (punti) del display principale macOS.
func GetScreenSize() (int, int) {
	var w, h C.int
	C.vdGetMainDisplaySize(&w, &h)
	return int(w), int(h)
}

// CheckAccessibilityPermission verifica il permesso Accessibilita macOS (necessario per mouse, tastiera e rilevamento campi di testo).
func CheckAccessibilityPermission(prompt bool) bool {
	p := C.int(0)
	if prompt {
		p = 1
	}
	return C.vdCheckAccessibility(p) != 0
}

// CheckScreenCapturePermission verifica il permesso Registrazione schermo macOS (CGPreflightScreenCaptureAccess).
func CheckScreenCapturePermission() bool {
	return C.vdCheckScreenCapture() != 0
}

// IsTextInputFocused restituisce true se su macOS il controllo focalizzato e' un campo di testo modificabile.
func BloccoInput() string {
	if !CheckAccessibilityPermission(false) {
		return "accessibilita-macos"
	}
	return ""
}

func IsTextInputFocused() bool {
	return C.vdIsTextInputFocused() != 0
}

func normToMacPoint(x, y float64) (float64, float64) {
	if m := ActiveMonitor(); m != nil {
		return mapToRect(x, y, m.X, m.Y, m.Width, m.Height)
	}
	w, h := GetScreenSize()
	return clamp01(x) * float64(w), clamp01(y) * float64(h)
}

// ListMonitors elenca i display macOS attivi (indice = "Capture screen N" di avfoundation).
func ListMonitors() []Monitor {
	var xs, ys, ws, hs, mains [16]C.int
	n := int(C.vdListDisplays(16, &xs[0], &ys[0], &ws[0], &hs[0], &mains[0]))
	out := make([]Monitor, 0, n)
	for i := 0; i < n; i++ {
		name := fmt.Sprintf("Schermo %d", i+1)
		if mains[i] != 0 {
			name += " (principale)"
		}
		out = append(out, Monitor{
			Index: i, Name: name,
			X: int(xs[i]), Y: int(ys[i]), Width: int(ws[i]), Height: int(hs[i]),
			Primary: mains[i] != 0, Output: i,
		})
	}
	return out
}

// MoveMouse sposta il cursore su macOS (gestendo correttamente il drag se un tasto è premuto).
func MoveMouse(x, y float64) {
	px, py := normToMacPoint(x, y)
	macMu.Lock()
	evType := cgEventMouseMoved
	btn := 0
	if leftHeld {
		evType = cgEventLeftMouseDragged
		btn = 0
	} else if rightHeld {
		evType = cgEventRightMouseDragged
		btn = 1
	} else if middleHeld {
		evType = cgEventOtherMouseDragged
		btn = 2
	}
	macMu.Unlock()
	C.vdPostMouse(C.int(evType), C.double(px), C.double(py), C.int(btn), 0)
}

// MouseButton invia click o rilascio su macOS (0=sx, 1=centro, 2=dx) con clickState corretto per single/double/triple click.
func MouseButton(x, y float64, button int, down bool) {
	px, py := normToMacPoint(x, y)
	macMu.Lock()
	var evType, cgBtn int
	switch button {
	case 0:
		leftHeld = down
		cgBtn = 0
		if down {
			evType = cgEventLeftMouseDown
		} else {
			evType = cgEventLeftMouseUp
		}
	case 1:
		middleHeld = down
		cgBtn = 2
		if down {
			evType = cgEventOtherMouseDown
		} else {
			evType = cgEventOtherMouseUp
		}
	case 2:
		rightHeld = down
		cgBtn = 1
		if down {
			evType = cgEventRightMouseDown
		} else {
			evType = cgEventRightMouseUp
		}
	default:
		macMu.Unlock()
		return
	}
	now := time.Now()
	if down {
		if button == lastClickBtn && now.Sub(lastClickAt) <= 420*time.Millisecond &&
			math.Hypot(px-lastClickX, py-lastClickY) <= 10.0 {
			if clickCount < 3 {
				clickCount++
			}
		} else {
			clickCount = 1
		}
		lastClickAt = now
		lastClickX = px
		lastClickY = py
		lastClickBtn = button
	}
	cc := clickCount
	macMu.Unlock()
	if down {
		C.vdPostMouse(C.int(cgEventMouseMoved), C.double(px), C.double(py), 0, 0)
	}
	C.vdPostMouse(C.int(evType), C.double(px), C.double(py), C.int(cgBtn), C.int(cc))
}

// MouseWheel invia lo scorrimento fluido su macOS.
func MouseWheel(deltaX, deltaY float64) {
	dy := int(-math.Round(deltaY / 2.0))
	dx := int(-math.Round(deltaX / 2.0))
	if dy == 0 && deltaY != 0 {
		if deltaY > 0 {
			dy = -10
		} else {
			dy = 10
		}
	}
	C.vdPostWheel(C.int(dy), C.int(dx))
}

func currentMacFlags() uint64 {
	var f uint64
	if activeModMap["ShiftLeft"] || activeModMap["ShiftRight"] {
		f |= cgFlagShift
	}
	if activeModMap["ControlLeft"] || activeModMap["ControlRight"] {
		f |= cgFlagControl
	}
	if activeModMap["AltLeft"] || activeModMap["AltRight"] {
		f |= cgFlagOption
	}
	if activeModMap["MetaLeft"] || activeModMap["MetaRight"] {
		f |= cgFlagCommand
	}
	return f
}

// SendKey invia pressione/rilascio tasto macOS con flag modificatori coerenti.
func SendKey(w3cCode string, down bool) {
	kc, ok := LookupDarwinKey(w3cCode)
	if !ok {
		return
	}
	macMu.Lock()
	switch w3cCode {
	case "ShiftLeft", "ShiftRight", "ControlLeft", "ControlRight", "AltLeft", "AltRight", "MetaLeft", "MetaRight":
		activeModMap[w3cCode] = down
	}
	flags := currentMacFlags()
	macMu.Unlock()

	d := 0
	if down {
		d = 1
	}
	C.vdPostKey(C.uint16_t(kc), C.int(d), C.uint64_t(flags))
}

// SetClipboardText copia testo UTF-8 negli appunti macOS tramite pbcopy.
func SetClipboardText(text string) error {
	if text == "" {
		return nil
	}
	cmd := exec.Command("pbcopy")
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}

// GetClipboardText legge testo UTF-8 dagli appunti macOS tramite pbpaste (max 256 KB).
func GetClipboardText() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	out, err := exec.CommandContext(ctx, "pbpaste").Output()
	if err != nil {
		return "", err
	}
	const maxBytes = 256 * 1024
	if len(out) > maxBytes {
		out = out[:maxBytes]
	}
	return string(out), nil
}

// WakeDisplay dichiara attivita' utente in background per svegliare subito lo schermo macOS senza bloccare l'avvio video.
func WakeDisplay() {
	cmd := exec.Command("caffeinate", "-u", "-t", "1")
	if err := cmd.Start(); err == nil {
		go func() {
			_ = cmd.Wait()
		}()
	}
}

// ReleaseAllInput rilascia eventuali tasti modificatori tracciati alla chiusura della sessione.
func ReleaseAllInput() {
	macMu.Lock()
	var stuck []string
	for code, down := range activeModMap {
		if down {
			stuck = append(stuck, code)
			activeModMap[code] = false
		}
	}
	macMu.Unlock()
	for _, code := range stuck {
		if kc, ok := LookupDarwinKey(code); ok {
			C.vdPostKey(C.uint16_t(kc), 0, 0)
		}
	}
}
