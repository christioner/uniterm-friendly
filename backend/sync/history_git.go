package sync

import (
	"encoding/hex"
	"fmt"
	"time"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

type CommitSnapshot struct {
	Hash         plumbing.Hash
	CommittedAt  time.Time
	Message      string
	FilesChanged []string
	Salt         []byte
}

func (g *GitRepo) ListCommitSnapshots(branch string, limit int, beforeHash string) ([]CommitSnapshot, string, error) {
	if limit <= 0 {
		limit = 30
	}
	if limit > 100 {
		limit = 100
	}
	remoteRef, err := g.repo.Reference(plumbing.NewRemoteReferenceName("origin", branch), true)
	if err != nil {
		if err == plumbing.ErrReferenceNotFound {
			return []CommitSnapshot{}, "", nil
		}
		return nil, "", fmt.Errorf("remote ref: %w", err)
	}
	commit, err := g.repo.CommitObject(remoteRef.Hash())
	if err != nil {
		return nil, "", fmt.Errorf("commit %s: %w", remoteRef.Hash(), err)
	}
	skipping := beforeHash != ""
	foundBefore := !skipping
	snapshots := make([]CommitSnapshot, 0, limit+1)
	for commit != nil {
		if skipping {
			if commit.Hash.String() == beforeHash {
				foundBefore = true
				skipping = false
			}
			commit, err = parentCommit(commit)
			if err != nil {
				return nil, "", err
			}
			continue
		}
		snapshot, err := snapshotForCommit(commit)
		if err != nil {
			return nil, "", err
		}
		snapshots = append(snapshots, snapshot)
		if len(snapshots) > limit {
			break
		}
		commit, err = parentCommit(commit)
		if err != nil {
			return nil, "", err
		}
	}
	if !foundBefore {
		return nil, "", fmt.Errorf("version cursor not found in branch history")
	}
	hasMore := len(snapshots) > limit
	if hasMore {
		snapshots = snapshots[:limit]
	}
	nextBefore := ""
	if hasMore {
		nextBefore = snapshots[len(snapshots)-1].Hash.String()
	}
	return snapshots, nextBefore, nil
}

func parentCommit(commit *object.Commit) (*object.Commit, error) {
	if commit.NumParents() == 0 {
		return nil, nil
	}
	parent, err := commit.Parent(0)
	if err != nil {
		return nil, fmt.Errorf("parent of %s: %w", commit.Hash, err)
	}
	return parent, nil
}

func snapshotForCommit(commit *object.Commit) (CommitSnapshot, error) {
	snapshot := CommitSnapshot{Hash: commit.Hash, CommittedAt: commit.Committer.When, Message: commit.Message}
	tree, err := commit.Tree()
	if err != nil {
		return snapshot, fmt.Errorf("tree for %s: %w", commit.Hash, err)
	}
	if saltFile, err := tree.File(".sync-salt"); err == nil {
		content, readErr := saltFile.Contents()
		if readErr != nil {
			return snapshot, fmt.Errorf("read salt for %s: %w", commit.Hash, readErr)
		}
		salt, decodeErr := hex.DecodeString(content)
		if decodeErr != nil {
			return snapshot, fmt.Errorf("decode salt for %s: %w", commit.Hash, decodeErr)
		}
		snapshot.Salt = salt
	}
	stats, err := commit.Stats()
	if err != nil {
		return snapshot, fmt.Errorf("stats for %s: %w", commit.Hash, err)
	}
	for _, stat := range stats {
		if isSyncableFileName(stat.Name) {
			snapshot.FilesChanged = append(snapshot.FilesChanged, stat.Name)
		}
	}
	return snapshot, nil
}

func isSyncableFileName(name string) bool {
	for _, synced := range syncableFiles {
		if name == synced {
			return true
		}
	}
	return false
}

func (g *GitRepo) ReadCommitFile(hash plumbing.Hash, filePath string) ([]byte, error) {
	commit, err := g.repo.CommitObject(hash)
	if err != nil {
		return nil, fmt.Errorf("commit %s: %w", hash, err)
	}
	tree, err := commit.Tree()
	if err != nil {
		return nil, fmt.Errorf("tree for %s: %w", hash, err)
	}
	file, err := tree.File(filePath)
	if err != nil {
		return nil, err
	}
	content, err := file.Contents()
	if err != nil {
		return nil, fmt.Errorf("read %s from %s: %w", filePath, hash, err)
	}
	return []byte(content), nil
}

func (g *GitRepo) IsAncestor(ancestor, head plumbing.Hash) (bool, error) {
	base, err := g.MergeBase(ancestor, head)
	if err != nil {
		return false, err
	}
	return base != nil && *base == ancestor, nil
}
