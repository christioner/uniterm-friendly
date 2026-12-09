package sync

import (
	"os"
	"path/filepath"
	"testing"
)

func newUnattachedService(t *testing.T, configDir string) *SyncService {
	t.Helper()
	if err := os.MkdirAll(configDir, 0700); err != nil {
		t.Fatalf("mkdir config dir: %v", err)
	}
	s := &SyncService{
		configDir:   configDir,
		repoPath:    filepath.Join(configDir, "sync-repo"),
		keychain:    NewKeychain(),
		configStore: NewSyncConfigStore(configDir),
		stateStore:  NewSyncStateStore(configDir),
		ready:       make(chan struct{}),
	}
	close(s.ready)
	return s
}

// TestConfigureRepo_ExistingRemoteRequiresExplicitAttach is the core safety
// regression: a new device with local data must not save a binding or push
// until the user explicitly chooses the remote version.
func TestConfigureRepo_ExistingRemoteRequiresExplicitAttach(t *testing.T) {
	deviceA, _ := initLocalRepoWithBareRemote(t)
	remotePath := filepath.Join(deviceA.configDir, "remote.git")
	deviceA.dataDir = t.TempDir()
	salt := []byte("0123456789abcdef")
	if err := WriteSaltFile(deviceA.repoPath, salt); err != nil {
		t.Fatalf("write salt: %v", err)
	}
	key := DeriveKey("attach-pass", salt)
	if err := deviceA.keychain.StoreEncryptionKey(key); err != nil {
		t.Fatalf("store key: %v", err)
	}
	writeConnections(t, deviceA.dataDir, "cloud")
	if res, err := deviceA.Sync(); err != nil || res.Direction != SyncPush {
		t.Fatalf("device A initial sync = %#v, %v", res, err)
	}

	deviceB := newUnattachedService(t, t.TempDir())
	deviceB.dataDir = t.TempDir()
	writeConnections(t, deviceB.dataDir, "local")

	res, err := deviceB.ConfigureRepo(remotePath, "u", "", "attach-pass")
	if err != nil {
		t.Fatalf("configure repo: %v", err)
	}
	if res.Direction != SyncConflict || res.Conflict == nil || res.Conflict.Kind != "attach" {
		t.Fatalf("attach result = %#v, want attach conflict", res)
	}
	cfg, err := deviceB.configStore.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if cfg.RepoURL != "" {
		t.Fatalf("sync config persisted before explicit choice: %#v", cfg)
	}
	if got := readConnectionsID(t, deviceB.dataDir); got != "local" {
		t.Fatalf("local data changed before explicit choice: %q", got)
	}

	res, err = deviceB.ResolveConflict(false)
	if err != nil {
		t.Fatalf("resolve attach with remote: %v", err)
	}
	if res.Direction != SyncPull {
		t.Fatalf("resolve direction = %d, want pull", res.Direction)
	}
	if got := readConnectionsID(t, deviceB.dataDir); got != "cloud" {
		t.Fatalf("remote restore failed: connections id = %q, want cloud", got)
	}
	cfg, _ = deviceB.configStore.Load()
	if cfg.RepoURL != remotePath {
		t.Fatalf("sync config not persisted after explicit choice: %#v", cfg)
	}
	state, err := deviceB.stateStore.Load()
	if err != nil || state.LastRemoteHead == "" {
		t.Fatalf("sync baseline not saved: %#v, %v", state, err)
	}
	if _, err := os.Stat(filepath.Join(deviceB.configDir, "sync-backups")); err != nil {
		t.Fatalf("backup directory missing: %v", err)
	}
}

// TestResolveAttach_LocalChoiceUsesFastForward ensures the explicit
// local-wins path still publishes a normal child commit and other devices
// can pull it without a conflict.
func TestResolveAttach_LocalChoiceUsesFastForward(t *testing.T) {
	deviceA, _ := initLocalRepoWithBareRemote(t)
	remotePath := filepath.Join(deviceA.configDir, "remote.git")
	deviceA.dataDir = t.TempDir()
	salt := []byte("fedcba9876543210")
	if err := WriteSaltFile(deviceA.repoPath, salt); err != nil {
		t.Fatalf("write salt: %v", err)
	}
	key := DeriveKey("attach-pass", salt)
	if err := deviceA.keychain.StoreEncryptionKey(key); err != nil {
		t.Fatalf("store key: %v", err)
	}
	writeConnections(t, deviceA.dataDir, "cloud")
	if _, err := deviceA.Sync(); err != nil {
		t.Fatalf("device A initial sync: %v", err)
	}

	deviceB := newUnattachedService(t, t.TempDir())
	deviceB.dataDir = t.TempDir()
	writeConnections(t, deviceB.dataDir, "local")
	res, err := deviceB.ConfigureRepo(remotePath, "u", "", "attach-pass")
	if err != nil || res.Direction != SyncConflict {
		t.Fatalf("configure repo = %#v, %v", res, err)
	}
	res, err = deviceB.ResolveConflict(true)
	if err != nil {
		t.Fatalf("resolve attach with local: %v", err)
	}
	if res.Direction != SyncPush {
		t.Fatalf("resolve direction = %d, want push", res.Direction)
	}
	if got := readConnectionsID(t, deviceB.dataDir); got != "local" {
		t.Fatalf("local-wins content = %q, want local", got)
	}

	res, err = deviceA.Sync()
	if err != nil {
		t.Fatalf("device A pull after local attach: %v", err)
	}
	if res.Direction != SyncPull {
		t.Fatalf("device A direction = %d, want pull", res.Direction)
	}
	if got := readConnectionsID(t, deviceA.dataDir); got != "local" {
		t.Fatalf("device A did not pull explicit local-wins commit: %q", got)
	}
}

func TestIsConfigDirEmpty_TreatsNestedDefaultsAsEmpty(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "connections.json"), []byte(`{"groups":[],"connections":[]}`), 0600); err != nil {
		t.Fatalf("write connections: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "quickCommands.json"), []byte(`{"groups":[],"commands":[]}`), 0600); err != nil {
		t.Fatalf("write quick commands: %v", err)
	}
	if !isConfigDirEmpty(dir) {
		t.Fatal("nested default wrappers should be treated as empty")
	}

	writeConnections(t, dir, "real")
	if isConfigDirEmpty(dir) {
		t.Fatal("non-empty connection list must not be treated as empty")
	}
}

// TestSync_MissingStateButMatchingDataReestablishesBaseline covers the
// upgrade path: older builds did not have sync-state.json, but a device
// already matching the remote must not be sent through the attach dialog.
func TestSync_MissingStateButMatchingDataReestablishesBaseline(t *testing.T) {
	s, _ := newFlowService(t)
	writeConnections(t, s.dataDir, "same")
	if _, err := s.Sync(); err != nil {
		t.Fatalf("initial sync: %v", err)
	}
	if err := os.Remove(s.stateStore.filePath()); err != nil {
		t.Fatalf("remove sync state: %v", err)
	}

	res, err := s.Sync()
	if err != nil {
		t.Fatalf("sync without state: %v", err)
	}
	if res.Direction != SyncPull {
		t.Fatalf("direction = %d, want safe baseline adoption", res.Direction)
	}
	state, err := s.stateStore.Load()
	if err != nil || state.LastRemoteHead == "" {
		t.Fatalf("baseline not restored: %#v, %v", state, err)
	}
}
