package sync

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-git/go-git/v5"
)

func TestGitRepoListCommitSnapshotsAndReadSalt(t *testing.T) {
	_, repoPath := initLocalRepoWithBareRemote(t)
	work, err := git.PlainOpen(repoPath)
	if err != nil {
		t.Fatalf("open work repo: %v", err)
	}
	repo := &GitRepo{repo: work, repoPath: repoPath}

	if err := os.WriteFile(filepath.Join(repoPath, ".sync-salt"), []byte(hex.EncodeToString([]byte("salt-v1"))), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "connections.json"), []byte(`{"connections":[]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.StageAndCommitFiles("first snapshot", defaultSyncedFiles); err != nil {
		t.Fatalf("first commit: %v", err)
	}
	if err := repo.Push("", ""); err != nil {
		t.Fatalf("first push: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "connections.json"), []byte(`{"connections":[{"id":"c1"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.StageAndCommitFiles("second snapshot", defaultSyncedFiles); err != nil {
		t.Fatalf("second commit: %v", err)
	}
	if err := repo.Push("", ""); err != nil {
		t.Fatalf("second push: %v", err)
	}

	page, next, err := repo.ListCommitSnapshots("main", 1, "")
	if err != nil {
		t.Fatalf("ListCommitSnapshots first page: %v", err)
	}
	if len(page) != 1 {
		t.Fatalf("first page len = %d, want 1", len(page))
	}
	if page[0].Message != "second snapshot" {
		t.Fatalf("unexpected first snapshot: %#v", page[0])
	}
	if next == "" {
		t.Fatal("expected pagination cursor")
	}
	older, _, err := repo.ListCommitSnapshots("main", 10, next)
	if err != nil {
		t.Fatalf("ListCommitSnapshots second page: %v", err)
	}
	if len(older) != 1 || older[0].Message != "first snapshot" {
		t.Fatalf("older snapshots = %#v", older)
	}
	salt, err := commitSalt(repo, page[0].Hash)
	if err != nil {
		t.Fatalf("commitSalt: %v", err)
	}
	if string(salt) != "salt-v1" {
		t.Fatalf("salt = %q, want salt-v1", string(salt))
	}
}
