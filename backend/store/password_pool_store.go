package store

import (
	"os"
	"path/filepath"
	"sync"
)

const passwordPoolFileName = "passwords.json"

// PasswordAccount is a single saved credential in the password pool. Password
// holds the current secret — plaintext after Load, encrypted (enc:v1:) on disk
// via Save. The other fields are metadata and remain readable while locked.
type PasswordAccount struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Username  string `json:"username,omitempty"`
	Password  string `json:"password,omitempty"`
	Notes     string `json:"notes,omitempty"`
	CreatedAt int64  `json:"createdAt,omitempty"`
}

// PasswordPoolData is the top-level structure of passwords.json.
type PasswordPoolData struct {
	Accounts []PasswordAccount `json:"accounts"`
}

// PasswordPoolStore persists the password pool to passwords.json, encrypting
// only the Password field of each account — the same model as IdentityStore. It
// is fail-closed: without a wired PasswordStore it refuses to save a plaintext
// secret, and decryption fails closed while the credential store is locked.
type PasswordPoolStore struct {
	configDir     string
	passwordStore PasswordStore // nil = refuse to write plaintext passwords
	mu            sync.Mutex    // serializes Save + Load password rewrites
	lastSavedHash string        // F-105 skip state (pre-encryption content hash)
}

func NewPasswordPoolStore(configDir string) (*PasswordPoolStore, error) {
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return nil, err
	}
	return &PasswordPoolStore{configDir: configDir}, nil
}

// SetPasswordStore sets the external password store used to encrypt the
// Password field on save and decrypt it on load.
func (s *PasswordPoolStore) SetPasswordStore(ps PasswordStore) {
	s.passwordStore = ps
}

func (s *PasswordPoolStore) filePath() string {
	return filepath.Join(s.configDir, passwordPoolFileName)
}

func (s *PasswordPoolStore) Save(data PasswordPoolData) error {
	return s.save(data, false)
}

// ForceSave rewrites the file even when the plaintext content hash matches the
// last save. Used by master-password rotation.
func (s *PasswordPoolStore) ForceSave(data PasswordPoolData) error {
	return s.save(data, true)
}

func (s *PasswordPoolStore) save(data PasswordPoolData, force bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	accounts := make([]PasswordAccount, len(data.Accounts))
	copy(accounts, data.Accounts)
	out := PasswordPoolData{Accounts: accounts}
	skip := s.lastSavedHash
	if force {
		skip = forceWrite
	}
	h, err := saveEncryptedFile(passwordPoolFileName, s.filePath(), &out, s.passwordStore, skip)
	s.lastSavedHash = h
	return err
}

func (s *PasswordPoolStore) Load() (PasswordPoolData, error) {
	out, _, hash, existed, err := loadEncryptedFile[PasswordPoolData](passwordPoolFileName, s.filePath(), s.passwordStore)
	if !existed {
		return PasswordPoolData{Accounts: []PasswordAccount{}}, nil
	}
	if err != nil {
		return PasswordPoolData{}, err
	}
	if out.Accounts == nil {
		out.Accounts = []PasswordAccount{}
	}
	s.lastSavedHash = hash
	return out, nil
}

// BlobName, ExportPlain and ImportPlain implement the sync exchange contract
// (SyncableStore, declared in backend/sync/backend.go).
func (s *PasswordPoolStore) BlobName() string { return passwordPoolFileName }

func (s *PasswordPoolStore) ExportPlain() ([]byte, error) {
	return exportPlainStore(passwordPoolFileName, s.filePath(), s.Load)
}

func (s *PasswordPoolStore) ImportPlain(raw []byte) error {
	return importPlainStore(raw, s.Save)
}
