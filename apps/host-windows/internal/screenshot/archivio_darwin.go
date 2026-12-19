//go:build darwin

package screenshot

/*
#cgo LDFLAGS: -framework CoreFoundation -framework Security
#include <CoreFoundation/CoreFoundation.h>
#include <Security/Security.h>
#include <stdlib.h>

static CFMutableDictionaryRef vdsVoce(const char *servizio) {
	CFMutableDictionaryRef d = CFDictionaryCreateMutable(NULL, 0, &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
	CFStringRef s = CFStringCreateWithCString(NULL, servizio, kCFStringEncodingUTF8);
	CFDictionarySetValue(d, kSecClass, kSecClassGenericPassword);
	CFDictionarySetValue(d, kSecAttrService, s);
	CFDictionarySetValue(d, kSecAttrAccount, CFSTR("google-drive"));
	CFRelease(s);
	return d;
}

static OSStatus vdsLeggi(const char *servizio, void **dati, int *n) {
	CFMutableDictionaryRef d = vdsVoce(servizio);
	CFDictionarySetValue(d, kSecReturnData, kCFBooleanTrue);
	CFTypeRef r = NULL;
	OSStatus st = SecItemCopyMatching(d, &r);
	CFRelease(d);
	if (st != errSecSuccess) return st;
	*n = (int)CFDataGetLength((CFDataRef)r);
	*dati = malloc(*n > 0 ? *n : 1);
	CFDataGetBytes((CFDataRef)r, CFRangeMake(0, *n), *dati);
	CFRelease(r);
	return st;
}

static OSStatus vdsCancella(const char *servizio) {
	CFMutableDictionaryRef d = vdsVoce(servizio);
	OSStatus st = SecItemDelete(d);
	CFRelease(d);
	return st == errSecItemNotFound ? errSecSuccess : st;
}

static OSStatus vdsScrivi(const char *servizio, const void *dati, int n) {
	OSStatus st = vdsCancella(servizio);
	if (st != errSecSuccess) return st;
	CFMutableDictionaryRef d = vdsVoce(servizio);
	CFDataRef v = CFDataCreate(NULL, dati, n);
	CFDictionarySetValue(d, kSecValueData, v);
	CFDictionarySetValue(d, kSecAttrLabel, CFSTR("VeroDesk - Google Drive"));
	st = SecItemAdd(d, NULL);
	CFRelease(v);
	CFRelease(d);
	return st;
}
*/
import "C"

import (
	"fmt"
	"os"
	"path/filepath"
	"unsafe"
)

type portachiavi struct{ servizio string }

func nuovoArchivio(string) archivio { return portachiavi{nomeArchivio} }

func (p portachiavi) Leggi() (string, error) {
	s := C.CString(p.servizio)
	defer C.free(unsafe.Pointer(s))
	var dati unsafe.Pointer
	var n C.int
	switch st := C.vdsLeggi(s, &dati, &n); st {
	case C.errSecSuccess:
		defer C.free(dati)
		return string(C.GoBytes(dati, n)), nil
	case C.errSecItemNotFound:
		return "", nil
	default:
		return "", fmt.Errorf("portachiavi: %d", int(st))
	}
}

func (p portachiavi) Scrivi(token string) error {
	s, t := C.CString(p.servizio), C.CString(token)
	defer C.free(unsafe.Pointer(s))
	defer C.free(unsafe.Pointer(t))
	if st := C.vdsScrivi(s, unsafe.Pointer(t), C.int(len(token))); st != C.errSecSuccess {
		return fmt.Errorf("portachiavi: %d", int(st))
	}
	return nil
}

func (p portachiavi) Cancella() error {
	s := C.CString(p.servizio)
	defer C.free(unsafe.Pointer(s))
	if st := C.vdsCancella(s); st != C.errSecSuccess {
		return fmt.Errorf("portachiavi: %d", int(st))
	}
	return nil
}

func cartellaImmaginiSistema() string {
	casa, err := os.UserHomeDir()
	if err != nil {
		return os.TempDir()
	}
	return filepath.Join(casa, "Pictures")
}
