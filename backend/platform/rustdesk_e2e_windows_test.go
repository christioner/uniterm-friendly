//go:build windows

package platform

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestImportToLaunchArgsEndToEnd drives the exact production flow against
// the REAL machine state:
//
//  1. ReadLocalRustDeskConfig()  — same call the Wails App service makes
//     when the user clicks "Import local RustDesk settings".
//  2. The frontend copies the imported fields into a saved connection
//     (UseLocalConfig=false), then App.LaunchRustDesk rebuilds
//     RustDeskOptions from that connection.
//  3. buildRustDeskArgs() produces the final rustdesk.exe command line.
//
// Every asserted value is cross-checked against the raw TOML on disk so a
// parser regression or field-wiring mistake fails the test.
func TestImportToLaunchArgsEndToEnd(t *testing.T) {
	exe := `C:\Program Files\RustDesk\rustdesk.exe`
	if _, err := os.Stat(exe); err != nil {
		t.Skip("RustDesk not installed; skipping end-to-end test")
	}
	configPath := filepath.Join(os.Getenv("APPDATA"), "RustDesk", "config", "RustDesk2.toml")
	raw, err := os.ReadFile(configPath)
	if err != nil {
		t.Skipf("real config unreadable: %v", err)
	}
	truth := parseRustDesk2TOML(raw)

	// Step 1: real import, exactly as exposed through app.go.
	imported, err := ReadLocalRustDeskConfig()
	if err != nil {
		t.Fatalf("ReadLocalRustDeskConfig failed: %v", err)
	}
	if !imported.Installed {
		t.Fatal("imported.Installed = false on a machine with rustdesk.exe present")
	}
	if imported.RendezvousServer != truth["custom-rendezvous-server"] {
		t.Fatalf("rendezvous wiring broken: got %q, TOML %q",
			imported.RendezvousServer, truth["custom-rendezvous-server"])
	}
	if imported.RelayServer != truth["relay-server"] {
		t.Fatalf("relay wiring broken: got %q, TOML %q",
			imported.RelayServer, truth["relay-server"])
	}
	if imported.Key != truth["key"] {
		t.Fatalf("key wiring broken: got %q, TOML %q", imported.Key, truth["key"])
	}

	// Step 2+3: emulate the saved-connection launch path with the imported
	// values (external mode, per-connection options).
	const remoteID = "000000000" // synthetic ID; no process is spawned.
	opts := RustDeskOptions{
		RemoteID:         remoteID,
		RendezvousServer: imported.RendezvousServer,
		RelayServer:      imported.RelayServer,
		APIServer:        imported.APIServer,
		Key:              imported.Key,
	}
	args := buildRustDeskArgs(opts)
	joined := strings.Join(args, " ")

	wantedPairs := map[string]string{
		"custom-rendezvous-server": truth["custom-rendezvous-server"],
		"relay-server":             truth["relay-server"],
		"key":                      truth["key"],
	}
	for key, want := range wantedPairs {
		pair := "--option " + key + "=" + want
		if !strings.Contains(joined, pair) {
			t.Errorf("command line missing %q\nfull args: %v", pair, args)
		}
	}
	if !strings.HasSuffix(joined, "--connect "+remoteID) {
		t.Errorf("command line must end with --connect <id>, got %v", args)
	}
	// The real machine has no api-server; it must be omitted rather than
	// passed as an empty --option.
	if strings.Contains(joined, "api-server=") {
		t.Errorf("empty api-server must be skipped, got %v", args)
	}

	// And the "use local config" branch must produce no --option flags at
	// all, deferring entirely to rustdesk.exe's own TOML.
	localArgs := buildRustDeskArgs(RustDeskOptions{RemoteID: remoteID, UseLocalConfig: true})
	if strings.Contains(strings.Join(localArgs, " "), "--option") {
		t.Errorf("UseLocalConfig must suppress all --option flags, got %v", localArgs)
	}

	t.Logf("E2E command line: rustdesk.exe %s", joined)
}
