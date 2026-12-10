//go:build windows

package platform

import (
	"os"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// TestShellExecuteRustDeskRealLaunch exercises the exact Win32 call used
// by LaunchRustDesk against the real rustdesk.exe. It is opt-in via
// UNITERM_RUSTDESK_LAUNCH_TEST=1 so routine test runs never spawn windows.
// The benign --get-id command makes rustdesk.exe print its local ID and
// exit immediately instead of opening a persistent GUI.
func TestShellExecuteRustDeskRealLaunch(t *testing.T) {
	if os.Getenv("UNITERM_RUSTDESK_LAUNCH_TEST") != "1" {
		t.Skip("set UNITERM_RUSTDESK_LAUNCH_TEST=1 to enable the real ShellExecuteW launch check")
	}
	if _, err := os.Stat(rustdeskExe); err != nil {
		t.Skipf("rustdesk.exe not found at %s", rustdeskExe)
	}

	procShellExecute := windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteW")
	op, _ := windows.UTF16PtrFromString("open")
	file, _ := windows.UTF16PtrFromString(rustdeskExe)
	// SW_HIDE = 0: --get-id is a console-style query on a GUI-subsystem
	// binary; hiding avoids stealing focus while still proving the launch.
	params, _ := windows.UTF16PtrFromString("--get-id")
	ret, _, _ := procShellExecute.Call(
		0,
		uintptr(unsafe.Pointer(op)),
		uintptr(unsafe.Pointer(file)),
		uintptr(unsafe.Pointer(params)),
		0,
		0,
	)
	if ret <= 32 {
		t.Fatalf("ShellExecuteW failed with code %d (production LaunchRustDesk uses the same call)", int(ret))
	}
	t.Logf("ShellExecuteW returned %d; rustdesk.exe accepted the CLI invocation", int(ret))
	if strings.Contains(rustdeskExe, "rustdesk.exe") == false {
		t.Fatal("unexpected executable path")
	}
}
