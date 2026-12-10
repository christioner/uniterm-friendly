//go:build windows

package platform

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const rustdeskExe = `C:\Program Files\RustDesk\rustdesk.exe`

var rustdeskValueRE = regexp.MustCompile(`^[A-Za-z0-9_-]+\s*=\s*['"]([^'"]*)['"]`)

func parseRustDesk2TOML(data []byte) map[string]string {
	values := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		match := rustdeskValueRE.FindStringSubmatch(strings.TrimSpace(line))
		if len(match) == 2 {
			parts := strings.SplitN(strings.TrimSpace(strings.SplitN(line, "=", 2)[0]), " ", 2)
			if len(parts) > 0 {
				values[parts[0]] = match[1]
			}
		}
	}
	return values
}

// ReadLocalRustDeskConfig reads the installed RustDesk client's relay-related
// settings without exposing unrelated identity material.
func ReadLocalRustDeskConfig() (RustDeskLocalConfig, error) {
	cfg := RustDeskLocalConfig{ConfigPath: rustdeskConfigPath()}
	if _, err := os.Stat(rustdeskExe); err != nil {
		return cfg, nil
	}
	cfg.Installed = true
	data, err := os.ReadFile(cfg.ConfigPath)
	if err != nil {
		return cfg, err
	}
	values := parseRustDesk2TOML(data)
	cfg.RendezvousServer = values["custom-rendezvous-server"]
	if cfg.RendezvousServer == "" {
		cfg.RendezvousServer = values["rendezvous_server"]
	}
	cfg.RelayServer = values["relay-server"]
	cfg.APIServer = values["api-server"]
	cfg.Key = values["key"]
	return cfg, nil
}

// buildRustDeskArgs constructs the rustdesk.exe command-line arguments.
// Extracted so tests can verify argument construction without spawning
// the GUI process.
func buildRustDeskArgs(opts RustDeskOptions) []string {
	args := make([]string, 0, 10)
	if !opts.UseLocalConfig {
		appendOption := func(key, value string) {
			if strings.TrimSpace(value) == "" {
				return
			}
			args = append(args, "--option", key+"="+value)
		}
		appendOption("custom-rendezvous-server", opts.RendezvousServer)
		appendOption("relay-server", opts.RelayServer)
		appendOption("api-server", opts.APIServer)
		appendOption("key", opts.Key)
	}
	args = append(args, "--connect", opts.RemoteID)
	return args
}

// LaunchRustDesk applies connection-specific relay options and opens the
// installed RustDesk client at the requested remote ID.
func LaunchRustDesk(opts RustDeskOptions) error {
	if opts.RemoteID == "" {
		return fmt.Errorf("RustDesk remote ID is empty")
	}
	if _, err := os.Stat(rustdeskExe); err != nil {
		return fmt.Errorf("RustDesk is not installed at %s", rustdeskExe)
	}
	args := buildRustDeskArgs(opts)

	procShellExecute := windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteW")
	op, _ := windows.UTF16PtrFromString("open")
	file, _ := windows.UTF16PtrFromString(rustdeskExe)
	params, _ := windows.UTF16PtrFromString(strings.Join(args, " "))
	ret, _, _ := procShellExecute.Call(
		0,
		uintptr(unsafe.Pointer(op)),
		uintptr(unsafe.Pointer(file)),
		uintptr(unsafe.Pointer(params)),
		0,
		1,
	)
	if ret <= 32 {
		return fmt.Errorf("ShellExecute RustDesk failed: %d", int(ret))
	}
	return nil
}

func rustdeskConfigPath() string {
	return filepath.Join(os.Getenv("APPDATA"), "RustDesk", "config", "RustDesk2.toml")
}
