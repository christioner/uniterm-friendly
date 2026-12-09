package sync

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

const syncStateFileName = "sync-state.json"

// SyncState is device-local bookkeeping for the last successfully observed
// remote head. Its absence is intentional: a device without a baseline must
// never be allowed to silently push over an existing repository.
type SyncState struct {
	RepoURL            string    `json:"repoUrl"`
	Branch             string    `json:"branch"`
	LastRemoteHead     string    `json:"lastRemoteHead"`
	LastSuccessfulSync time.Time `json:"lastSuccessfulSyncAt"`
}

type SyncStateStore struct {
	configDir string
}

func NewSyncStateStore(configDir string) *SyncStateStore {
	return &SyncStateStore{configDir: configDir}
}

func (s *SyncStateStore) filePath() string {
	return filepath.Join(s.configDir, syncStateFileName)
}

func (s *SyncStateStore) Save(state SyncState) error {
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.filePath(), data, 0600)
}

func (s *SyncStateStore) Load() (SyncState, error) {
	data, err := os.ReadFile(s.filePath())
	if err != nil {
		if os.IsNotExist(err) {
			return SyncState{}, nil
		}
		return SyncState{}, err
	}
	var state SyncState
	if err := json.Unmarshal(data, &state); err != nil {
		return SyncState{}, err
	}
	return state, nil
}
