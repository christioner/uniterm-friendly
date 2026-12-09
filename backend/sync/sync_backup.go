package sync

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

const syncBackupRetention = 20

type syncBackupManifest struct {
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"createdAt"`
	Files     []string  `json:"files"`
}

// backupSyncedFiles snapshots the local synced files before a destructive
// local apply (pull, conflict resolution, or explicit remote overwrite).
// The files are copied as-is; secret fields remain encrypted on disk.
func backupSyncedFiles(configDir, dataDir, reason string) (string, error) {
	stamp := time.Now().UTC().Format("20060102T150405.000000000Z")
	backupDir := filepath.Join(configDir, "sync-backups", stamp)
	if err := os.MkdirAll(backupDir, 0700); err != nil {
		return "", fmt.Errorf("create backup dir: %w", err)
	}

	manifest := syncBackupManifest{
		Reason:    reason,
		CreatedAt: time.Now().UTC(),
		Files:     []string{},
	}
	for _, name := range syncedFiles {
		data, err := os.ReadFile(filepath.Join(dataDir, name))
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return "", fmt.Errorf("read %s for backup: %w", name, err)
		}
		if err := os.WriteFile(filepath.Join(backupDir, name), data, 0600); err != nil {
			return "", fmt.Errorf("write backup %s: %w", name, err)
		}
		manifest.Files = append(manifest.Files, name)
	}

	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal backup manifest: %w", err)
	}
	if err := os.WriteFile(filepath.Join(backupDir, "manifest.json"), data, 0600); err != nil {
		return "", fmt.Errorf("write backup manifest: %w", err)
	}
	pruneSyncBackups(configDir)
	return backupDir, nil
}

func pruneSyncBackups(configDir string) {
	root := filepath.Join(configDir, "sync-backups")
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	for len(names) > syncBackupRetention {
		_ = os.RemoveAll(filepath.Join(root, names[0]))
		names = names[1:]
	}
}
