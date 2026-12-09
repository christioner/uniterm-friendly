package sync

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/go-git/go-git/v5/plumbing"
	ggittransport "github.com/go-git/go-git/v5/plumbing/transport"
	"github.com/ys-ll/uniterm/backend/utils"
)

type SyncVersion struct {
	Hash                string    `json:"hash"`
	ShortHash           string    `json:"shortHash"`
	CommitTime          time.Time `json:"commitTime"`
	Message             string    `json:"message"`
	FilesChanged        []string  `json:"filesChanged,omitempty"`
	RequiresOldPassword bool      `json:"requiresOldPassword"`
	IsCurrent           bool      `json:"isCurrent"`
}

type SyncVersionPage struct {
	Versions       []SyncVersion `json:"versions"`
	NextBeforeHash string        `json:"nextBeforeHash,omitempty"`
}

// ListVersions returns metadata for the first-parent history of the sync
// branch. It never returns file contents or secrets.
func (s *SyncService) ListVersions(limit int, beforeHash string) (*SyncVersionPage, error) {
	config, err := s.configStore.Load()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	if config.RepoURL == "" {
		return nil, utils.UserErr("repo_not_configured")
	}
	username := config.Username
	token := s.getToken()
	repo, err := CloneOrOpen(s.repoPath, config.RepoURL, config.Branch, username, token)
	if err != nil {
		return nil, fmt.Errorf("open repo: %w", err)
	}
	if err := repo.Fetch(username, token); err != nil && !errors.Is(err, ggittransport.ErrEmptyRemoteRepository) {
		return nil, fmt.Errorf("fetch: %w", err)
	}
	heads, err := repo.ResolveBranchHeads(config.Branch)
	if err != nil {
		return nil, fmt.Errorf("resolve heads: %w", err)
	}
	if heads.Remote == nil {
		return &SyncVersionPage{Versions: []SyncVersion{}}, nil
	}
	currentSalt, err := commitSalt(repo, *heads.Remote)
	if err != nil {
		return nil, fmt.Errorf("read current remote salt: %w", err)
	}
	snapshots, nextBefore, err := repo.ListCommitSnapshots(config.Branch, limit, beforeHash)
	if err != nil {
		return nil, err
	}
	versions := make([]SyncVersion, 0, len(snapshots))
	for _, snapshot := range snapshots {
		changed := snapshot.FilesChanged
		if changed == nil {
			changed = []string{}
		}
		versions = append(versions, SyncVersion{
			Hash:                snapshot.Hash.String(),
			ShortHash:           shortHash(snapshot.Hash.String()),
			CommitTime:          snapshot.CommittedAt,
			Message:             snapshot.Message,
			FilesChanged:        changed,
			RequiresOldPassword: !bytes.Equal(snapshot.Salt, currentSalt),
			IsCurrent:           snapshot.Hash == *heads.Remote,
		})
	}
	return &SyncVersionPage{Versions: versions, NextBeforeHash: nextBefore}, nil
}

// RestoreVersion restores a historical snapshot by publishing a new commit on
// top of the current remote head. It never resets or force-pushes the remote.
func (s *SyncService) RestoreVersion(versionHash, oldPassword string) (*SyncResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.requireUnlocked(); err != nil {
		return nil, err
	}
	config, err := s.configStore.Load()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	if config.RepoURL == "" {
		return nil, utils.UserErr("repo_not_configured")
	}
	hash := plumbing.NewHash(versionHash)
	if hash == plumbing.ZeroHash {
		return nil, utils.UserErr("sync_version_invalid")
	}

	username := config.Username
	token := s.getToken()
	repo, err := CloneOrOpen(s.repoPath, config.RepoURL, config.Branch, username, token)
	if err != nil {
		return nil, fmt.Errorf("open repo: %w", err)
	}
	if err := repo.Fetch(username, token); err != nil {
		return nil, fmt.Errorf("fetch: %w", err)
	}
	heads, err := repo.ResolveBranchHeads(config.Branch)
	if err != nil {
		return nil, fmt.Errorf("resolve heads: %w", err)
	}
	if heads.Remote == nil {
		return nil, utils.UserErr("sync_version_not_found")
	}
	inHistory, err := repo.IsAncestor(hash, *heads.Remote)
	if err != nil {
		return nil, err
	}
	if !inHistory {
		return nil, utils.UserErr("sync_version_not_in_history")
	}

	currentKey, err := s.keychain.GetEncryptionKey()
	if err != nil {
		return nil, fmt.Errorf("encryption key: %w", err)
	}
	if _, cleanup, verifyErr := s.decryptCommitToDir(repo, currentKey, heads.Remote); verifyErr != nil {
		return nil, utils.UserErr("sync_version_current_password_mismatch")
	} else {
		cleanup()
	}
	decodedSalt, err := commitSalt(repo, hash)
	if err != nil {
		return nil, utils.UserErr("sync_version_unsupported")
	}
	currentSalt, err := commitSalt(repo, *heads.Remote)
	if err != nil {
		return nil, fmt.Errorf("read current remote salt: %w", err)
	}
	versionKey := currentKey
	if !bytes.Equal(decodedSalt, currentSalt) {
		if oldPassword == "" {
			return nil, utils.UserErr("sync_version_password_required")
		}
		versionKey = DeriveKey(oldPassword, decodedSalt)
	}

	targetDir, cleanup, err := s.decryptCommitToDir(repo, versionKey, &hash)
	if err != nil {
		if !bytes.Equal(decodedSalt, currentSalt) {
			return nil, utils.UserErr("sync_version_password_mismatch")
		}
		return nil, err
	}
	defer cleanup()

	if hash == *heads.Remote {
		return s.applyRemoteConfig(repo, currentKey, config, username, token)
	}
	return s.applyVersionSnapshot(repo, targetDir, currentKey, config, username, token, shortHash(versionHash))
}

func (s *SyncService) applyVersionSnapshot(repo *GitRepo, snapshotDir string, currentKey []byte, config SyncConfig, username, token, shortVersion string) (*SyncResult, error) {
	if _, err := backupSyncedFiles(s.configDir, s.dataDir, "restore version "+shortVersion); err != nil {
		return nil, err
	}
	if err := repo.ResetToRemote(config.Branch); err != nil {
		return nil, fmt.Errorf("reset: %w", err)
	}
	if err := EncryptConfigFiles(snapshotDir, s.repoPath, currentKey, s.keychain, s.passwordStore); err != nil {
		return nil, fmt.Errorf("encrypt restored snapshot: %w", err)
	}
	if _, err := repo.StageAndCommit(commitMsg("uniTerm config sync (restore " + shortVersion + ")")); err != nil {
		return nil, fmt.Errorf("commit restore: %w", err)
	}
	if err := repo.Push(username, token); err != nil {
		return nil, fmt.Errorf("push restore: %w", err)
	}
	if err := s.recordSyncState(repo); err != nil {
		return nil, err
	}
	if err := DecryptConfigFiles(s.repoPath, s.dataDir, currentKey, s.passwordStore); err != nil {
		return nil, fmt.Errorf("apply restored snapshot: %w", err)
	}
	s.updateLastSyncResult("success", "")
	return &SyncResult{Direction: SyncPush, AppliedRemote: true, Message: "已恢复到所选版本"}, nil
}

func commitSalt(repo *GitRepo, hash plumbing.Hash) ([]byte, error) {
	raw, err := repo.ReadCommitFile(hash, ".sync-salt")
	if err != nil {
		return nil, err
	}
	return hex.DecodeString(string(raw))
}

func shortHash(hash string) string {
	if len(hash) <= 8 {
		return hash
	}
	return hash[:8]
}
