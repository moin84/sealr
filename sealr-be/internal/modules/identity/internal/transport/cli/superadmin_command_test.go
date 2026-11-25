package cli

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"
	"testing"
	"time"

	"sealr/internal/modules/identity/internal/application"
	"sealr/internal/modules/identity/internal/domain"
	"sealr/internal/modules/keyring"
	"sealr/internal/platform/command"
)

// --- fakes -----------------------------------------------------------------

// scriptedUI answers prompts from a queue and records everything shown.
type scriptedUI struct {
	interactive bool
	answers     []string
	stdin       []string
	out         strings.Builder
}

func (u *scriptedUI) Interactive() bool                 { return u.interactive }
func (u *scriptedUI) Printf(format string, args ...any) { fmt.Fprintf(&u.out, format, args...) }
func (u *scriptedUI) Println(args ...any)               { fmt.Fprintln(&u.out, args...) }

func (u *scriptedUI) next(label string) (string, error) {
	u.out.WriteString(label)
	if len(u.answers) == 0 {
		return "", fmt.Errorf("unexpected prompt %q", label)
	}
	a := u.answers[0]
	u.answers = u.answers[1:]
	return a, nil
}
func (u *scriptedUI) Prompt(label string) (string, error) { return u.next(label) }
func (u *scriptedUI) PromptSecret(label string) ([]byte, error) {
	s, err := u.next(label)
	return []byte(s), err
}
func (u *scriptedUI) Confirm(label string) (bool, error) {
	s, err := u.next(label)
	return s == "y", err
}
func (u *scriptedUI) ReadLine() ([]byte, error) {
	if len(u.stdin) == 0 {
		return nil, errors.New("unexpected end of input")
	}
	line := u.stdin[0]
	u.stdin = u.stdin[1:]
	return []byte(line), nil
}

type fakeService struct {
	existing *application.SuperAdmin
	key      keyring.MasterKey // nil = keyring not initialised
	created  *application.CreateSuperAdminCommand
	updated  *application.UpdateSuperAdminCommand
}

func (f *fakeService) Get(context.Context) (application.SuperAdmin, error) {
	if f.existing == nil {
		return application.SuperAdmin{}, domain.ErrSuperAdminNotFound
	}
	return *f.existing, nil
}
func (f *fakeService) VerifyMasterKey(_ context.Context, mk keyring.MasterKey) error {
	if f.key == nil {
		return keyring.ErrNotInitialized
	}
	if !bytes.Equal(f.key, mk) {
		return keyring.ErrWrongMasterKey
	}
	return nil
}
func (f *fakeService) Create(_ context.Context, cmd application.CreateSuperAdminCommand) (application.CreateSuperAdminResult, error) {
	f.created = &cmd
	return application.CreateSuperAdminResult{SuperAdmin: application.SuperAdmin{ID: "u-1", Email: cmd.Email}}, nil
}
func (f *fakeService) Update(_ context.Context, cmd application.UpdateSuperAdminCommand) (application.UpdateSuperAdminResult, error) {
	f.updated = &cmd
	var changed []string
	if cmd.Email != nil {
		changed = append(changed, application.FieldEmail)
	}
	if cmd.Password != nil {
		changed = append(changed, application.FieldPassword)
	}
	return application.UpdateSuperAdminResult{Changed: changed}, nil
}

type fakeKeyFiles struct {
	files     map[string]keyring.MasterKey
	destroyed []string
}

func (f *fakeKeyFiles) ReadMasterKeyFile(path string) (keyring.MasterKey, []string, error) {
	mk, ok := f.files[path]
	if !ok {
		return nil, nil, errors.New("no such file")
	}
	return bytes.Clone(mk), nil, nil
}
func (f *fakeKeyFiles) DestroyMasterKeyFile(path string) error {
	f.destroyed = append(f.destroyed, path)
	delete(f.files, path)
	return nil
}

// --- helpers ---------------------------------------------------------------

var testKey = keyring.MasterKey(bytes.Repeat([]byte{7}, 32))

func run(t *testing.T, svc *fakeService, files *fakeKeyFiles, ui *scriptedUI, args ...string) error {
	t.Helper()
	cmd := SuperAdminCommand(svc, files, ui, "")
	fs := flag.NewFlagSet(cmd.Name, flag.ContinueOnError)
	cmd.Flags(fs)
	if err := fs.Parse(args); err != nil {
		t.Fatal(err)
	}
	return cmd.Run(context.Background())
}

func keyFiles() *fakeKeyFiles {
	return &fakeKeyFiles{files: map[string]keyring.MasterKey{"mk": bytes.Clone(testKey)}}
}

func existingAdmin() *application.SuperAdmin {
	return &application.SuperAdmin{ID: "u-1", Email: "admin@example.com", CreatedAt: time.Now()}
}

// --- tests -----------------------------------------------------------------

func TestCreateNonInteractive(t *testing.T) {
	svc, files := &fakeService{}, keyFiles()
	ui := &scriptedUI{stdin: []string{"first-password-1"}}

	err := run(t, svc, files, ui, "--master-key-file", "mk", "--email", "admin@example.com", "--password-stdin", "--yes")
	if err != nil {
		t.Fatal(err)
	}
	if svc.created == nil || svc.created.Email != "admin@example.com" || string(svc.created.Password) == "" {
		t.Fatalf("Create called with %+v", svc.created)
	}
	if len(files.destroyed) != 1 {
		t.Fatal("key file not destroyed after create")
	}
}

func TestCreateInteractiveRetriesInvalidInput(t *testing.T) {
	svc, files := &fakeService{}, keyFiles()
	ui := &scriptedUI{interactive: true, answers: []string{
		"bad", "admin@example.com", // email: one retry
		"short", "long-enough-pw-1", "long-enough-pw-1", // password: one retry, then confirm
		"y", // key backed up
	}}
	if err := run(t, svc, files, ui, "--master-key-file", "mk"); err != nil {
		t.Fatalf("%v\n%s", err, ui.out.String())
	}
	if svc.created == nil || svc.created.Email != "admin@example.com" {
		t.Fatalf("Create called with %+v", svc.created)
	}
}

func TestCreateAbortsWithoutBackupConfirmation(t *testing.T) {
	svc, files := &fakeService{}, keyFiles()
	ui := &scriptedUI{interactive: true, answers: []string{"admin@example.com", "long-enough-pw-1", "long-enough-pw-1", "n"}}
	if err := run(t, svc, files, ui, "--master-key-file", "mk"); err == nil {
		t.Fatal("expected abort")
	}
	if svc.created != nil || len(files.destroyed) != 0 {
		t.Fatal("created or destroyed despite abort")
	}
}

func TestUpdateDeclined(t *testing.T) {
	svc, files := &fakeService{existing: existingAdmin(), key: testKey}, keyFiles()
	ui := &scriptedUI{interactive: true, answers: []string{"n"}}
	if err := run(t, svc, files, ui, "--master-key-file", "mk"); err != nil {
		t.Fatal(err)
	}
	if svc.updated != nil || len(files.destroyed) != 0 {
		t.Fatal("updated or destroyed after decline")
	}
	if !strings.Contains(ui.out.String(), "still on disk") {
		t.Fatalf("no leftover-file warning:\n%s", ui.out.String())
	}
}

func TestUpdateInteractiveEmailOnly(t *testing.T) {
	svc, files := &fakeService{existing: existingAdmin(), key: testKey}, keyFiles()
	ui := &scriptedUI{interactive: true, answers: []string{"y", "y", "root@example.org", "n"}}
	if err := run(t, svc, files, ui, "--master-key-file", "mk"); err != nil {
		t.Fatalf("%v\n%s", err, ui.out.String())
	}
	if svc.updated == nil || *svc.updated.Email != "root@example.org" || svc.updated.Password != nil {
		t.Fatalf("Update called with %+v", svc.updated)
	}
	if len(files.destroyed) != 1 {
		t.Fatal("key file not destroyed after update")
	}
}

func TestUpdateWrongMasterKeyKeepsFile(t *testing.T) {
	svc := &fakeService{existing: existingAdmin(), key: bytes.Repeat([]byte{1}, 32)}
	files := keyFiles()
	ui := &scriptedUI{}
	err := run(t, svc, files, ui, "--master-key-file", "mk", "--email", "x@y.co", "--yes")
	if !errors.Is(err, keyring.ErrWrongMasterKey) {
		t.Fatalf("got %v", err)
	}
	if svc.updated != nil || len(files.destroyed) != 0 {
		t.Fatal("updated or destroyed with wrong key")
	}
}

func TestUpdateNonInteractiveWithoutYesIsUsageError(t *testing.T) {
	svc := &fakeService{existing: existingAdmin(), key: testKey}
	err := run(t, svc, keyFiles(), &scriptedUI{}, "--master-key-file", "mk")
	if !errors.Is(err, command.ErrUsage) {
		t.Fatalf("got %v", err)
	}
}

func TestPasswordStdinRejectedOnTerminal(t *testing.T) {
	err := run(t, &fakeService{}, keyFiles(), &scriptedUI{interactive: true}, "--password-stdin")
	if !errors.Is(err, command.ErrUsage) {
		t.Fatalf("got %v", err)
	}
}
