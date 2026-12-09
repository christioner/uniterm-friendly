package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPasswordPoolStoreRoundTripEncryptsSecret(t *testing.T) {
	dir := t.TempDir()
	s, err := NewPasswordPoolStore(dir)
	if err != nil {
		t.Fatalf("NewPasswordPoolStore: %v", err)
	}
	s.SetPasswordStore(fakeCipherStore{})

	in := PasswordPoolData{Accounts: []PasswordAccount{{
		ID: "a1", Name: "root@prod", Username: "root", Password: "s3cret", Notes: "prod",
	}}}
	if err := s.Save(in); err != nil {
		t.Fatalf("Save: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, passwordPoolFileName))
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if strings.Contains(string(raw), "s3cret") {
		t.Fatalf("plaintext password leaked to disk: %s", raw)
	}

	reopened, err := NewPasswordPoolStore(dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	reopened.SetPasswordStore(fakeCipherStore{})
	out, err := reopened.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(out.Accounts) != 1 || out.Accounts[0].Password != "s3cret" {
		t.Fatalf("round-trip accounts = %#v", out.Accounts)
	}
}

func TestPasswordPoolStoreFailsClosedWithoutCipher(t *testing.T) {
	s, err := NewPasswordPoolStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewPasswordPoolStore: %v", err)
	}
	err = s.Save(PasswordPoolData{Accounts: []PasswordAccount{{
		ID: "a1", Name: "root", Password: "secret",
	}}})
	if err == nil {
		t.Fatal("Save without PasswordStore must fail closed")
	}
}

func TestPasswordPoolStoreSyncRoundTrip(t *testing.T) {
	dirA := t.TempDir()
	dirB := t.TempDir()
	a, _ := NewPasswordPoolStore(dirA)
	b, _ := NewPasswordPoolStore(dirB)
	a.SetPasswordStore(fakeCipherStore{})
	b.SetPasswordStore(fakeCipherStore{})
	if err := a.Save(PasswordPoolData{Accounts: []PasswordAccount{{ID: "a1", Name: "root", Password: "secret"}}}); err != nil {
		t.Fatalf("save source: %v", err)
	}
	plain, err := a.ExportPlain()
	if err != nil {
		t.Fatalf("ExportPlain: %v", err)
	}
	if err := b.ImportPlain(plain); err != nil {
		t.Fatalf("ImportPlain: %v", err)
	}
	out, err := b.Load()
	if err != nil {
		t.Fatalf("load target: %v", err)
	}
	if len(out.Accounts) != 1 || out.Accounts[0].Password != "secret" {
		t.Fatalf("synced accounts = %#v", out.Accounts)
	}
}
