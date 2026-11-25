package keyfile

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"sealr/internal/modules/keyring/internal/domain"
)

func TestStoreWriteReadDestroy(t *testing.T) {
	store := NewStore()
	path := filepath.Join(t.TempDir(), "master.key")
	mk, _ := domain.GenerateMasterKey()

	if err := store.Write(path, mk); err != nil {
		t.Fatal(err)
	}
	if err := store.Write(path, mk); err == nil {
		t.Fatal("Write overwrote an existing file")
	}
	fi, _ := os.Stat(path)
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %o, want 600", fi.Mode().Perm())
	}

	got, warnings, err := store.Read(path)
	if err != nil || len(warnings) != 0 || !bytes.Equal(got, mk) {
		t.Fatalf("Read = %v, %v", warnings, err)
	}

	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, warnings, _ := store.Read(path); len(warnings) == 0 {
		t.Fatal("expected a permission warning")
	}

	if err := store.Destroy(path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("file still exists after Destroy")
	}
}

func TestStoreReadRejectsNonKeyFiles(t *testing.T) {
	store := NewStore()
	dir := t.TempDir()
	if _, _, err := store.Read(dir); err == nil {
		t.Error("Read accepted a directory")
	}
	big := filepath.Join(dir, "big")
	os.WriteFile(big, make([]byte, maxSize+1), 0o600)
	if _, _, err := store.Read(big); err == nil {
		t.Error("Read accepted an oversized file")
	}
}
