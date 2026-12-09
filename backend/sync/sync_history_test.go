package sync

import (
	"strings"
	"testing"
)

func TestSyncVersion_ListAndRestoreCreatesFastForwardCommit(t *testing.T) {
	s, _ := newFlowService(t)
	if err := WriteSaltFile(s.repoPath, []byte("0123456789abcdef")); err != nil {
		t.Fatalf("write salt: %v", err)
	}

	writeConnections(t, s.dataDir, "c1")
	if _, err := s.Sync(); err != nil {
		t.Fatalf("first sync: %v", err)
	}
	writeConnections(t, s.dataDir, "c2")
	if _, err := s.Sync(); err != nil {
		t.Fatalf("second sync: %v", err)
	}

	page, err := s.ListVersions(10, "")
	if err != nil {
		t.Fatalf("list versions: %v", err)
	}
	if len(page.Versions) < 2 {
		t.Fatalf("versions = %d, want at least 2", len(page.Versions))
	}
	if !page.Versions[0].IsCurrent {
		t.Fatal("newest version should be marked current")
	}
	oldVersion := page.Versions[1]
	if got := readConnectionsID(t, s.dataDir); got != "c2" {
		t.Fatalf("pre-restore id = %q, want c2", got)
	}

	res, err := s.RestoreVersion(oldVersion.Hash, "")
	if err != nil {
		t.Fatalf("restore version: %v", err)
	}
	if res.Direction != SyncPush || !res.AppliedRemote {
		t.Fatalf("restore result = %#v", res)
	}
	if got := readConnectionsID(t, s.dataDir); got != "c1" {
		t.Fatalf("post-restore id = %q, want c1", got)
	}

	page, err = s.ListVersions(10, "")
	if err != nil {
		t.Fatalf("list versions after restore: %v", err)
	}
	if page.Versions[0].Hash == oldVersion.Hash {
		t.Fatal("restore must create a new head, not reset to the old commit")
	}
	if !page.Versions[0].IsCurrent {
		t.Fatal("restored head should be current")
	}
}

func TestSyncVersion_OldPasswordRequiredAcrossPasswordChange(t *testing.T) {
	s, _ := newFlowService(t)
	if err := WriteSaltFile(s.repoPath, []byte("0123456789abcdef")); err != nil {
		t.Fatalf("write salt: %v", err)
	}
	writeConnections(t, s.dataDir, "c1")
	if _, err := s.Sync(); err != nil {
		t.Fatalf("initial sync: %v", err)
	}
	page, err := s.ListVersions(10, "")
	if err != nil || len(page.Versions) == 0 {
		t.Fatalf("list initial versions: %#v, %v", page, err)
	}
	oldVersion := page.Versions[0]

	if err := s.ChangePassword("flow-pass", "new-pass"); err != nil {
		t.Fatalf("change password: %v", err)
	}
	if _, err := s.Sync(); err != nil {
		t.Fatalf("sync after password change: %v", err)
	}
	writeConnections(t, s.dataDir, "c2")
	if _, err := s.Sync(); err != nil {
		t.Fatalf("sync new content: %v", err)
	}

	page, err = s.ListVersions(10, "")
	if err != nil {
		t.Fatalf("list versions: %v", err)
	}
	var old *SyncVersion
	var current *SyncVersion
	for i := range page.Versions {
		if page.Versions[i].Hash == oldVersion.Hash {
			old = &page.Versions[i]
		}
		if page.Versions[i].IsCurrent {
			current = &page.Versions[i]
		}
	}
	if old == nil || !old.RequiresOldPassword {
		t.Fatalf("old version should require the old password: %#v", old)
	}
	if current == nil || current.RequiresOldPassword {
		t.Fatalf("current-password-era version metadata invalid: %#v", current)
	}

	if _, err := s.RestoreVersion(oldVersion.Hash, ""); err == nil || !strings.Contains(err.Error(), "sync_version_password_required") {
		t.Fatalf("restore without old password error = %v", err)
	}
	if _, err := s.RestoreVersion(oldVersion.Hash, "wrong-pass"); err == nil || !strings.Contains(err.Error(), "sync_version_password_mismatch") {
		t.Fatalf("restore with wrong old password error = %v", err)
	}
	if _, err := s.RestoreVersion(oldVersion.Hash, "flow-pass"); err != nil {
		t.Fatalf("restore with old password: %v", err)
	}
	if got := readConnectionsID(t, s.dataDir); got != "c1" {
		t.Fatalf("restored old-password version id = %q, want c1", got)
	}
}
