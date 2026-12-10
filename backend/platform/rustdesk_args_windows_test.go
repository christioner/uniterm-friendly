//go:build windows

package platform

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestBuildRustDeskArgsCustomRelay(t *testing.T) {
	opts := RustDeskOptions{
		RemoteID:         "1353278376",
		RendezvousServer: "112.74.171.18:22116",
		RelayServer:      "112.74.171.18:22117",
		APIServer:        "https://api.example.com",
		Key:              "GBdHxFbtJtBGUNCPbDXmST7vgZ6oNet8Up94yvSK5vs=",
	}
	got := buildRustDeskArgs(opts)
	want := []string{
		"--option", "custom-rendezvous-server=112.74.171.18:22116",
		"--option", "relay-server=112.74.171.18:22117",
		"--option", "api-server=https://api.example.com",
		"--option", "key=GBdHxFbtJtBGUNCPbDXmST7vgZ6oNet8Up94yvSK5vs=",
		"--connect", "1353278376",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("args mismatch:\n got=%v\nwant=%v", got, want)
	}
}

func TestBuildRustDeskArgsUseLocalConfig(t *testing.T) {
	opts := RustDeskOptions{
		RemoteID:       "999000111",
		UseLocalConfig: true,
		// These must be ignored when UseLocalConfig is true.
		RendezvousServer: "should-not-appear",
		Key:              "should-not-appear",
	}
	got := buildRustDeskArgs(opts)
	want := []string{"--connect", "999000111"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("local-config args mismatch:\n got=%v\nwant=%v", got, want)
	}
}

func TestBuildRustDeskArgsSkipsEmptyOptions(t *testing.T) {
	opts := RustDeskOptions{
		RemoteID:         "123",
		RendezvousServer: "host:22116",
		// Relay, API, Key left empty.
	}
	got := buildRustDeskArgs(opts)
	joined := strings.Join(got, " ")
	if strings.Contains(joined, "relay-server=") {
		t.Errorf("empty relay-server should be skipped, got %v", got)
	}
	if strings.Contains(joined, "api-server=") {
		t.Errorf("empty api-server should be skipped, got %v", got)
	}
	if strings.Contains(joined, "key=") {
		t.Errorf("empty key should be skipped, got %v", got)
	}
	want := []string{
		"--option", "custom-rendezvous-server=host:22116",
		"--connect", "123",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("skip-empty args mismatch:\n got=%v\nwant=%v", got, want)
	}
}

func TestRustDeskExeExistsAtHardcodedPath(t *testing.T) {
	if _, err := os.Stat(rustdeskExe); err != nil {
		t.Skipf("rustdesk.exe not found at %s", rustdeskExe)
	}
	info, err := os.Stat(rustdeskExe)
	if err != nil {
		t.Fatal(err)
	}
	if info.IsDir() {
		t.Fatalf("%s is a directory", rustdeskExe)
	}
	if info.Size() == 0 {
		t.Fatalf("%s is empty", rustdeskExe)
	}
	t.Logf("rustdesk.exe confirmed: %s (%d bytes)", rustdeskExe, info.Size())
}
