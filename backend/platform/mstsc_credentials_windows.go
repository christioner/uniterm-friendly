//go:build windows

package platform

import (
	"strings"
	"syscall"
	"unsafe"

	"github.com/ys-ll/uniterm/backend/log"
	"golang.org/x/sys/windows"
)

// RDP auto-logon under NLA/CredSSP uses the same Credential Manager target
// namespace as mstsc's own "Remember credentials" feature: TERMSRV/<host>.
type windowsCredential struct {
	Flags              uint32
	Type               uint32
	TargetName         *uint16
	Comment            *uint16
	LastWritten        syscall.Filetime
	CredentialBlobSize uint32
	CredentialBlob     *byte
	Persist            uint32
	AttributeCount     uint32
	Attributes         uintptr
	TargetAlias        *uint16
	UserName           *uint16
}

const (
	credTypeGeneric         = 1
	credPersistLocalMachine = 3
)

var (
	advapi32       = windows.NewLazySystemDLL("advapi32.dll")
	procCredWrite  = advapi32.NewProc("CredWriteW")
	procCredDelete = advapi32.NewProc("CredDeleteW")
)

func mstscCredentialTarget(host string) *uint16 {
	p, _ := windows.UTF16PtrFromString("TERMSRV/" + host)
	return p
}

func mstscCredentialUser(domain, user string) string {
	if domain != "" {
		return domain + `\` + user
	}
	if strings.Contains(user, `\`) || strings.Contains(user, "@") {
		return user
	}
	return user
}

func saveMstscCredential(host, domain, user, password string) error {
	blob := syscall.StringToUTF16(password)
	var blobPtr *byte
	if len(blob) > 0 {
		blobPtr = (*byte)(unsafe.Pointer(&blob[0]))
	}
	userName, _ := windows.UTF16PtrFromString(mstscCredentialUser(domain, user))
	c := &windowsCredential{
		Type:               credTypeGeneric,
		TargetName:         mstscCredentialTarget(host),
		Comment:            windows.StringToUTF16Ptr("uniTerm RDP credential"),
		CredentialBlobSize: uint32(len(blob) * 2),
		CredentialBlob:     blobPtr,
		Persist:            credPersistLocalMachine,
		UserName:           userName,
	}
	ret, _, _ := procCredWrite.Call(uintptr(unsafe.Pointer(c)), 0)
	if ret == 0 {
		return windows.GetLastError()
	}
	return nil
}

func deleteMstscCredential(host string) {
	procCredDelete.Call(
		uintptr(unsafe.Pointer(mstscCredentialTarget(host))),
		uintptr(credTypeGeneric),
		0,
	)
}

func syncMstscCredential(host, domain, user, password string) {
	if password == "" {
		// Keep any existing TERMSRV vault entry (e.g. created by mstsc's
		// own "Remember credentials"): deleting it here silently kills
		// NLA auto-logon for connections without a stored password.
		return
	}
	if err := saveMstscCredential(host, domain, user, password); err != nil {
		log.Writef("[RDP] save credential for TERMSRV/%s failed: %v", host, err)
	}
}
