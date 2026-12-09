package sync

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

func TestCloneOrOpen_DetectsMasterDefaultBranch(t *testing.T) {
	root := t.TempDir()
	remotePath := filepath.Join(root, "remote.git")
	seedPath := filepath.Join(root, "seed")
	if err := os.MkdirAll(remotePath, 0755); err != nil {
		t.Fatalf("mkdir remote: %v", err)
	}
	if err := os.MkdirAll(seedPath, 0755); err != nil {
		t.Fatalf("mkdir seed: %v", err)
	}
	bare, err := git.PlainInit(remotePath, true)
	if err != nil {
		t.Fatalf("init bare: %v", err)
	}
	if err := bare.Storer.SetReference(plumbing.NewSymbolicReference(plumbing.HEAD, plumbing.NewBranchReferenceName("master"))); err != nil {
		t.Fatalf("set bare head: %v", err)
	}
	seed, err := git.PlainInit(seedPath, false)
	if err != nil {
		t.Fatalf("init seed: %v", err)
	}
	if err := seed.Storer.SetReference(plumbing.NewSymbolicReference(plumbing.HEAD, plumbing.NewBranchReferenceName("master"))); err != nil {
		t.Fatalf("set seed head: %v", err)
	}
	if _, err := seed.CreateRemote(&config.RemoteConfig{Name: "origin", URLs: []string{remotePath}}); err != nil {
		t.Fatalf("create remote: %v", err)
	}
	if err := os.WriteFile(filepath.Join(seedPath, "README.md"), []byte("test"), 0600); err != nil {
		t.Fatalf("write seed file: %v", err)
	}
	wt, err := seed.Worktree()
	if err != nil {
		t.Fatalf("seed worktree: %v", err)
	}
	if _, err := wt.Add("README.md"); err != nil {
		t.Fatalf("add seed file: %v", err)
	}
	if _, err := wt.Commit("seed", &git.CommitOptions{Author: &object.Signature{Name: "test", Email: "test@example.com"}}); err != nil {
		t.Fatalf("seed commit: %v", err)
	}
	if err := seed.Push(&git.PushOptions{RefSpecs: []config.RefSpec{"refs/heads/master:refs/heads/master"}}); err != nil {
		t.Fatalf("seed push: %v", err)
	}

	clonePath := filepath.Join(root, "clone")
	repo, err := CloneOrOpen(clonePath, remotePath, "main", "", "")
	if err != nil {
		t.Fatalf("clone master fallback: %v", err)
	}
	if repo.Branch() != "master" {
		t.Fatalf("branch = %q, want master", repo.Branch())
	}
}
