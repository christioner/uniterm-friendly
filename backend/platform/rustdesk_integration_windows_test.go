//go:build windows

package platform

import (
	"os"
	"path/filepath"
	"testing"
)

// TestReadLocalRustDeskConfigIntegration reads the REAL installed RustDesk
// configuration from %APPDATA% and asserts every relay field is parsed
// correctly. This is an end-to-end check against actual user data, not a
// synthetic TOML fixture.
func TestReadLocalRustDeskConfigIntegration(t *testing.T) {
	// Skip if RustDesk is not installed so CI without RustDesk stays green.
	exe := `C:\Program Files\RustDesk\rustdesk.exe`
	if _, err := os.Stat(exe); err != nil {
		t.Skip("RustDesk not installed; skipping integration test")
	}
	expectedConfig := filepath.Join(os.Getenv("APPDATA"), "RustDesk", "config", "RustDesk2.toml")
	if _, err := os.Stat(expectedConfig); err != nil {
		t.Skipf("RustDesk2.toml not found at %s; skipping", expectedConfig)
	}

	cfg, err := ReadLocalRustDeskConfig()
	if err != nil {
		t.Fatalf("ReadLocalRustDeskConfig failed: %v", err)
	}
	if !cfg.Installed {
		t.Fatal("Installed should be true when rustdesk.exe exists")
	}
	if cfg.ConfigPath != expectedConfig {
		t.Errorf("ConfigPath = %q, want %q", cfg.ConfigPath, expectedConfig)
	}

	// Read the raw file independently to get ground-truth expectations.
	raw, err := os.ReadFile(expectedConfig)
	if err != nil {
		t.Fatalf("read raw config: %v", err)
	}
	truth := parseRustDesk2TOML(raw)

	checks := []struct {
		name string
		got  string
		want string
	}{
		{"rendezvous (custom-rendezvous-server)", cfg.RendezvousServer, truth["custom-rendezvous-server"]},
		{"relay (relay-server)", cfg.RelayServer, truth["relay-server"]},
		{"api (api-server)", cfg.APIServer, truth["api-server"]},
		{"key", cfg.Key, truth["key"]},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %q, want %q", c.name, c.got, c.want)
		}
	}

	// The known machine has a non-empty rendezvous and relay; assert they
	// are populated so a regression that silently returns empty strings
	// fails loudly.
	if cfg.RendezvousServer == "" {
		t.Error("RendezvousServer is empty but real config has custom-rendezvous-server")
	}
	if cfg.RelayServer == "" {
		t.Error("RelayServer is empty but real config has relay-server")
	}
	if cfg.Key == "" {
		t.Error("Key is empty but real config has a key")
	}
	t.Logf("integration OK: rendezvous=%s relay=%s key-len=%d api=%q",
		cfg.RendezvousServer, cfg.RelayServer, len(cfg.Key), cfg.APIServer)
}
