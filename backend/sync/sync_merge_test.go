package sync

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

func writeQuickCommands(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "quickCommands.json"),
		[]byte(`{"commands":[{"id":"qc1","name":"`+name+`"}]}`), 0600); err != nil {
		t.Fatalf("write quickCommands: %v", err)
	}
}

func readQuickCommandName(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "quickCommands.json"))
	if err != nil {
		t.Fatalf("read quickCommands: %v", err)
	}
	var wrapper struct {
		Commands []struct {
			Name string `json:"name"`
		} `json:"commands"`
	}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		t.Fatalf("parse quickCommands: %v", err)
	}
	if len(wrapper.Commands) == 0 {
		return ""
	}
	return wrapper.Commands[0].Name
}

// pushRemoteFiles simulates ANOTHER machine committing the given synced
// files (name → plaintext content) and pushing. Files not named keep the
// cloned remote content. Returns the pushed head hash.
func pushRemoteFiles(t *testing.T, s *SyncService, key []byte, files map[string]string) plumbing.Hash {
	t.Helper()
	remotePath := filepath.Join(s.configDir, "remote.git")
	dirB := t.TempDir()
	repoB, err := git.PlainClone(dirB, false, &git.CloneOptions{URL: remotePath})
	if err != nil {
		t.Fatalf("device-B clone: %v", err)
	}
	for name, content := range files {
		encoded, err := encryptBytes([]byte(content), key)
		if err != nil {
			t.Fatalf("device-B encrypt %s: %v", name, err)
		}
		if err := os.WriteFile(filepath.Join(dirB, name), []byte(encoded), 0600); err != nil {
			t.Fatalf("device-B write %s: %v", name, err)
		}
	}
	gb := &GitRepo{repo: repoB, repoPath: dirB}
	if _, err := gb.StageAndCommit("device B"); err != nil {
		t.Fatalf("device-B commit: %v", err)
	}
	if err := repoB.Push(&git.PushOptions{}); err != nil {
		t.Fatalf("device-B push: %v", err)
	}
	head, err := repoB.Head()
	if err != nil {
		t.Fatalf("device-B head: %v", err)
	}
	return head.Hash()
}

// TestSync_AutoMergesDisjointFileChanges: machine B edits quick commands
// while this machine edits connections — Sync must merge the two edits
// silently (no conflict dialog) and adopt the remote file locally.
func TestSync_AutoMergesDisjointFileChanges(t *testing.T) {
	s, key := newFlowService(t)

	writeConnections(t, s.dataDir, "c1")
	if _, err := s.Sync(); err != nil {
		t.Fatalf("initial sync: %v", err)
	}

	pushRemoteFiles(t, s, key, map[string]string{
		"quickCommands.json": `{"commands":[{"id":"qc1","name":"fromB"}]}`,
	})
	writeConnections(t, s.dataDir, "c3") // local edits a DIFFERENT file

	res, err := s.Sync()
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if res.Direction != SyncPush {
		t.Fatalf("direction = %d, want SyncPush (silent auto-merge, no conflict dialog)", res.Direction)
	}
	if !res.AppliedRemote {
		t.Fatalf("appliedRemote = false, want true (remote quick commands adopted)")
	}
	if got := readConnectionsID(t, s.dataDir); got != "c3" {
		t.Fatalf("local connection lost by merge: id = %q, want c3", got)
	}
	if got := readQuickCommandName(t, s.dataDir); got != "fromB" {
		t.Fatalf("remote quick command not adopted: name = %q, want fromB", got)
	}

	// Fully converged — the next sync must be a quiet no-op.
	res, err = s.Sync()
	if err != nil {
		t.Fatalf("sync after merge: %v", err)
	}
	if res.Direction != SyncNone {
		t.Fatalf("direction after merge = %d, want SyncNone", res.Direction)
	}
}

// TestSync_ConflictReportsFiles: only files edited on BOTH sides with
// different content are conflicts, and the result must name them so the
// dialog can show the actual conflict points.
func TestSync_ConflictReportsFiles(t *testing.T) {
	s, key := newFlowService(t)

	writeConnections(t, s.dataDir, "c1")
	if _, err := s.Sync(); err != nil {
		t.Fatalf("initial sync: %v", err)
	}

	pushRemoteFiles(t, s, key, map[string]string{"connections.json": `{"groups":[],"connections":[{"id":"c2","name":"n"}]}`})
	writeConnections(t, s.dataDir, "c3")

	res, err := s.Sync()
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if res.Direction != SyncConflict {
		t.Fatalf("direction = %d, want SyncConflict", res.Direction)
	}
	if res.Conflict == nil || len(res.Conflict.Files) != 1 || res.Conflict.Files[0] != "connections.json" {
		t.Fatalf("conflict files = %v, want [connections.json]", res.Conflict)
	}
}

// TestResolveConflict_MergesNonConflictingFiles: while connections.json is
// genuinely conflicting, machine B's unrelated quick-commands edit must
// survive EITHER resolution direction.
func TestResolveConflict_MergesNonConflictingFiles(t *testing.T) {
	s, key := newFlowService(t)

	writeConnections(t, s.dataDir, "c1")
	if _, err := s.Sync(); err != nil {
		t.Fatalf("initial sync: %v", err)
	}

	pushRemoteFiles(t, s, key, map[string]string{
		"connections.json":   `{"groups":[],"connections":[{"id":"c2","name":"n"}]}`,
		"quickCommands.json": `{"commands":[{"id":"qc1","name":"fromB"}]}`,
	})
	writeConnections(t, s.dataDir, "c3")

	res, err := s.Sync()
	if err != nil {
		t.Fatalf("sync (expect conflict): %v", err)
	}
	if res.Direction != SyncConflict {
		t.Fatalf("direction = %d, want SyncConflict", res.Direction)
	}

	if _, err := s.ResolveConflict(true); err != nil {
		t.Fatalf("resolve conflict (use local): %v", err)
	}
	if got := readConnectionsID(t, s.dataDir); got != "c3" {
		t.Fatalf("conflicting file should keep local version: id = %q, want c3", got)
	}
	if got := readQuickCommandName(t, s.dataDir); got != "fromB" {
		t.Fatalf("non-conflicting remote edit lost on resolve: name = %q, want fromB", got)
	}

	// Converged — next sync is a no-op.
	res, err = s.Sync()
	if err != nil {
		t.Fatalf("sync after resolve: %v", err)
	}
	if res.Direction != SyncNone {
		t.Fatalf("direction after resolve = %d, want SyncNone", res.Direction)
	}

	// Reset the scenario and resolve with the remote side: the conflicting
	// file takes the remote version, the local quick commands (untouched by
	// B this round) stay put.
	writeConnections(t, s.dataDir, "c4")
	pushRemoteFiles(t, s, key, map[string]string{"connections.json": `{"groups":[],"connections":[{"id":"c5","name":"n"}]}`})
	if _, err := s.Sync(); err != nil {
		t.Fatalf("sync (expect conflict): %v", err)
	}
	if _, err := s.ResolveConflict(false); err != nil {
		t.Fatalf("resolve conflict (use remote): %v", err)
	}
	if got := readConnectionsID(t, s.dataDir); got != "c5" {
		t.Fatalf("conflicting file should take remote version: id = %q, want c5", got)
	}
	if got := readQuickCommandName(t, s.dataDir); got != "fromB" {
		t.Fatalf("non-conflicting remote edit lost on remote resolve: name = %q, want fromB", got)
	}
}
