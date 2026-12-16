//go:build windows

package platform

import (
	"fmt"
	"os"
	"strings"
	"time"
	"unsafe"

	"github.com/ys-ll/uniterm/backend/log"
	"golang.org/x/sys/windows"
)

// buildMstscRdp returns a password-free .rdp profile. NLA auto-logon is done by
// the TERMSRV/<host> credential written to Windows Credential Manager; putting
// a password blob in the profile makes some mstsc builds reject the file.
func buildMstscRdp(opts MstscOptions) string {
	port := opts.Port
	if port <= 0 {
		port = 3389
	}
	user, domain := opts.User, opts.Domain
	if user != "" && domain == "" {
		if i := strings.LastIndex(user, `\`); i >= 0 {
			domain, user = user[:i], user[i+1:]
		}
	}

	lines := []string{
		fmt.Sprintf("full address:s:%s", opts.Host),
		fmt.Sprintf("server port:i:%d", port),
		"enablecredsspsupport:i:1",
		"authentication level:i:2",
	}
	if user != "" {
		lines = append(lines, "username:s:"+user)
	}
	if domain != "" {
		lines = append(lines, "domain:s:"+domain)
	}
	if opts.Admin {
		lines = append(lines, "administrative session:i:1")
	}
	if opts.Fullscreen {
		lines = append(lines, "screen mode id:i:2")
	} else {
		w, h := opts.Width, opts.Height
		if w <= 0 {
			w = 1280
		}
		if h <= 0 {
			h = 800
		}
		lines = append(lines,
			"screen mode id:i:1",
			fmt.Sprintf("desktopwidth:i:%d", w),
			fmt.Sprintf("desktopheight:i:%d", h),
			fmt.Sprintf("winposstr:s:0,1,%d,%d,%d,%d", 64, 64, 64+w, 64+h),
		)
	}
	if opts.SmartSizing {
		lines = append(lines, "smart sizing:i:1")
	}
	if opts.DynamicResolution && !opts.Fullscreen {
		lines = append(lines, "dynamic resolution:i:1")
	}
	return strings.Join(lines, "\r\n")
}

// WorkArea returns the primary monitor work area (screen minus taskbars)
// in pixels. Zero on failure; callers must fall back to a fixed size.
func WorkArea() (int, int) {
	var rect struct {
		left, top, right, bottom int32
	}
	const SPI_GETWORKAREA = 0x0030
	proc := windows.NewLazySystemDLL("user32.dll").NewProc("SystemParametersInfoW")
	ret, _, _ := proc.Call(SPI_GETWORKAREA, 0, uintptr(unsafe.Pointer(&rect)), 0)
	if ret == 0 {
		return 0, 0
	}
	w := int(rect.right - rect.left)
	h := int(rect.bottom - rect.top)
	if w <= 0 || h <= 0 {
		return 0, 0
	}
	return w, h
}

// LaunchMstsc opens the connection in the Windows Remote Desktop client. The
// saved password is synced into Credential Manager first so mstsc can use the
// same auto-logon path as its own "Remember credentials" option.
func LaunchMstsc(opts MstscOptions) error {
	if opts.Host == "" {
		return fmt.Errorf("empty host")
	}
	user, domain := opts.User, opts.Domain
	if user != "" && domain == "" {
		if i := strings.LastIndex(user, `\`); i >= 0 {
			domain, user = user[:i], user[i+1:]
		}
	}
	syncMstscCredential(opts.Host, domain, user, opts.Password)

	f, err := os.CreateTemp("", "uniterm-*.rdp")
	if err != nil {
		return fmt.Errorf("create temp rdp: %w", err)
	}
	path := f.Name()
	if _, err := f.WriteString(buildMstscRdp(opts)); err != nil {
		f.Close()
		os.Remove(path)
		return fmt.Errorf("write temp rdp: %w", err)
	}
	if err := f.Close(); err != nil {
		os.Remove(path)
		return fmt.Errorf("close temp rdp: %w", err)
	}

	procShellExecute := windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteW")
	op, _ := windows.UTF16PtrFromString("open")
	file, _ := windows.UTF16PtrFromString("mstsc.exe")
	params, _ := windows.UTF16PtrFromString(path)
	ret, _, _ := procShellExecute.Call(
		0,
		uintptr(unsafe.Pointer(op)),
		uintptr(unsafe.Pointer(file)),
		uintptr(unsafe.Pointer(params)),
		0,
		1,
	)
	if ret <= 32 {
		os.Remove(path)
		return fmt.Errorf("ShellExecute mstsc failed: %d", int(ret))
	}
	go func() {
		time.Sleep(20 * time.Second)
		os.Remove(path)
	}()
	log.Writef("[RDP] launched mstsc profile %s for %s", path, opts.Host)
	return nil
}
