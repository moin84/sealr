package application

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"sealr/internal/modules/keyring/internal/domain"
)

type memRootKeys struct{ kr *domain.Keyring }

func (r *memRootKeys) Get(context.Context) (domain.Keyring, error) {
	if r.kr == nil {
		return domain.Keyring{}, domain.ErrNotInitialized
	}
	return *r.kr, nil
}

func (r *memRootKeys) Create(_ context.Context, k domain.Keyring) error {
	if r.kr != nil {
		return domain.ErrAlreadyInitialized
	}
	r.kr = &k
	return nil
}

type memFiles struct{ files map[string]domain.MasterKey }

func (m *memFiles) Write(path string, mk domain.MasterKey) error {
	m.files[path] = bytes.Clone(mk)
	return nil
}
func (m *memFiles) Read(path string) (domain.MasterKey, []string, error) {
	return m.files[path], nil, nil
}
func (m *memFiles) Destroy(path string) error {
	delete(m.files, path)
	return nil
}

func TestEnsureInitializedThenVerify(t *testing.T) {
	ctx := context.Background()
	svc := NewKeyringService(&memRootKeys{}, &memFiles{files: map[string]domain.MasterKey{}})
	mk, _ := domain.GenerateMasterKey()

	if err := svc.Verify(ctx, mk); !errors.Is(err, domain.ErrNotInitialized) {
		t.Fatalf("Verify before init = %v", err)
	}
	if created, err := svc.EnsureInitialized(ctx, mk); err != nil || !created {
		t.Fatalf("first EnsureInitialized = %v, %v", created, err)
	}
	if created, err := svc.EnsureInitialized(ctx, mk); err != nil || created {
		t.Fatalf("second EnsureInitialized = %v, %v", created, err)
	}
	if err := svc.Verify(ctx, mk); err != nil {
		t.Fatalf("Verify = %v", err)
	}
	other, _ := domain.GenerateMasterKey()
	if _, err := svc.EnsureInitialized(ctx, other); !errors.Is(err, domain.ErrWrongMasterKey) {
		t.Fatalf("EnsureInitialized with another key = %v", err)
	}
}

func TestGeneratedKeyFileInitializesKeyring(t *testing.T) {
	ctx := context.Background()
	files := &memFiles{files: map[string]domain.MasterKey{}}
	svc := NewKeyringService(&memRootKeys{}, files)

	if err := svc.GenerateMasterKeyFile("mk"); err != nil {
		t.Fatal(err)
	}
	mk, _, err := svc.ReadMasterKeyFile("mk")
	if err != nil || len(mk) != domain.MasterKeySize {
		t.Fatalf("read back %d bytes, %v", len(mk), err)
	}
	if _, err := svc.EnsureInitialized(ctx, mk); err != nil {
		t.Fatal(err)
	}
	if err := svc.DestroyMasterKeyFile("mk"); err != nil || len(files.files) != 0 {
		t.Fatalf("destroy: %v, %d files left", err, len(files.files))
	}
}
