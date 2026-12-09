package sync

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSyncSafetyStateRoundTrip(t *testing.T) {
	dir := t.TempDir()
	store := NewSyncStateStore(dir)
	want := SyncState{
		RepoURL:            "https://gitee.com/example/uniterm.git",
		Branch:             "main",
		LastRemoteHead:     "0123456789abcdef0123456789abcdef01234567",
		LastSuccessfulSync: time.Now().UTC(),
	}
	if err := store.Save(want); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.RepoURL != want.RepoURL || got.Branch != want.Branch || got.LastRemoteHead != want.LastRemoteHead {
		t.Fatalf("state round-trip mismatch: %#v", got)
	}
	raw, err := os.ReadFile(filepath.Join(dir, syncStateFileName))
	if err != nil {
		t.Fatalf("read state file: %v", err)
	}
	var onDisk SyncState
	if err := json.Unmarshal(raw, &onDisk); err != nil {
		t.Fatalf("state file is not JSON: %v", err)
	}
}

func TestSyncSafetyStateMissingIsEmpty(t *testing.T) {
	got, err := NewSyncStateStore(t.TempDir()).Load()
	if err != nil {
		t.Fatalf("Load missing state: %v", err)
	}
	if got.LastRemoteHead != "" {
		t.Fatalf("missing state should have empty head, got %q", got.LastRemoteHead)
	}
}

func TestSyncSafetyBackupCreatesSnapshotAndManifest(t *testing.T) {
	configDir := t.TempDir()
	dataDir := t.TempDir()
	files := []string{"connections.json", "passwords.json"}
	for i, name := range files {
		if err := os.WriteFile(filepath.Join(dataDir, name), []byte(`{"n":`+string(rune('0'+i))+`}`), 0600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	backupDir, err := backupSyncedFiles(configDir, dataDir, files, "unit test")
	if err != nil {
		t.Fatalf("backupSyncedFiles: %v", err)
	}
	for _, name := range files {
		if _, err := os.Stat(filepath.Join(backupDir, name)); err != nil {
			t.Fatalf("backup missing %s: %v", name, err)
		}
	}
	manifestPath := filepath.Join(backupDir, "manifest.json")
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	var manifest syncBackupManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatalf("manifest JSON: %v", err)
	}
	if manifest.Reason != "unit test" || len(manifest.Files) != len(files) {
		t.Fatalf("unexpected manifest: %#v", manifest)
	}
}

func TestSyncSafetyBackupPrunesOldSnapshots(t *testing.T) {
	configDir := t.TempDir()
	dataDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dataDir, "connections.json"), []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < syncBackupRetention+3; i++ {
		if _, err := backupSyncedFiles(configDir, dataDir, []string{"connections.json"}, "unit test"); err != nil {
			t.Fatalf("backup %d: %v", i, err)
		}
	}
	entries, err := os.ReadDir(filepath.Join(configDir, "sync-backups"))
	if err != nil {
		t.Fatalf("read backups: %v", err)
	}
	if len(entries) != syncBackupRetention {
		t.Fatalf("backup count = %d, want %d", len(entries), syncBackupRetention)
	}
}
