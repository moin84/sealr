package cli

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"
	"time"

	"sealr/internal/modules/identity/internal/application"
	"sealr/internal/modules/identity/internal/domain"
	"sealr/internal/modules/keyring"
	"sealr/internal/platform/command"
)

const maxAttempts = 3

var errPasswordMismatch = errors.New("passwords do not match")

type superAdminOptions struct {
	masterKeyFile string
	email         string
	passwordStdin bool
	yes           bool
}

type superAdminHandler struct {
	svc   SuperAdminService
	keys  MasterKeyFiles
	ui    UI
	actor string
	opts  superAdminOptions
}

// SuperAdminCommand creates the super admin or updates the existing one.
func SuperAdminCommand(svc SuperAdminService, keys MasterKeyFiles, ui UI, defaultMasterKeyFile string) command.Command {
	h := &superAdminHandler{svc: svc, keys: keys, ui: ui}
	return command.Command{
		Name:          "superadmin",
		Summary:       "Create the super admin, or update it if one exists",
		NeedsDatabase: true,
		Usage: `Creates the super admin. If one already exists, asks whether to update its
email and/or password; updating requires the master key. On success the
master key file is overwritten and deleted.`,
		Flags: func(fs *flag.FlagSet) {
			fs.StringVar(&h.opts.masterKeyFile, "master-key-file", defaultMasterKeyFile,
				"master key file, deleted after success (default $SEALR_MASTER_KEY_FILE); if empty the key is prompted for")
			fs.StringVar(&h.opts.email, "email", "", "super admin email (prompted if empty)")
			fs.BoolVar(&h.opts.passwordStdin, "password-stdin", false, "read the password from the first line of stdin")
			fs.BoolVar(&h.opts.yes, "yes", false, "non-interactive: skip confirmations and act only on the flags given")
		},
		Run: h.run,
	}
}

func (h *superAdminHandler) run(ctx context.Context) error {
	if h.opts.passwordStdin && h.ui.Interactive() {
		return fmt.Errorf("%w: --password-stdin needs the password piped in, not typed at a terminal", command.ErrUsage)
	}
	h.actor = command.LocalActor()

	current, err := h.svc.Get(ctx)
	switch {
	case errors.Is(err, domain.ErrSuperAdminNotFound):
		return h.create(ctx)
	case err != nil:
		return err
	}
	return h.update(ctx, current)
}

func (h *superAdminHandler) create(ctx context.Context) error {
	h.ui.Println("No super admin found. Creating one.")

	mk, err := h.masterKey()
	if err != nil {
		return err
	}
	defer mk.Destroy()
	// Fail fast on a wrong key before asking for anything else.
	if err := h.svc.VerifyMasterKey(ctx, mk); err != nil && !errors.Is(err, keyring.ErrNotInitialized) {
		return err
	}

	email, err := h.email()
	if err != nil {
		return err
	}
	pw, err := h.newPassword()
	if err != nil {
		return err
	}
	defer clear(pw)

	if err := h.confirmKeyBackup(); err != nil {
		return err
	}

	res, err := h.svc.Create(ctx, application.CreateSuperAdminCommand{
		Actor: h.actor, Email: email, Password: pw, MasterKey: mk,
	})
	if err != nil {
		return err
	}
	h.ui.Printf("\nSuper admin created: %s (id %s)\n", res.SuperAdmin.Email, res.SuperAdmin.ID)
	h.destroyKeyFile()
	return nil
}

func (h *superAdminHandler) update(ctx context.Context, current application.SuperAdmin) error {
	h.ui.Printf("A super admin already exists: %s (created %s)\n", current.Email, current.CreatedAt.Format(time.RFC3339))

	if !h.opts.yes {
		if !h.ui.Interactive() {
			return fmt.Errorf("%w: a super admin already exists; run interactively, or pass --yes with --email and/or --password-stdin", command.ErrUsage)
		}
		ok, err := h.ui.Confirm("Do you want to update the super admin?")
		if err != nil {
			return err
		}
		if !ok {
			h.ui.Println("No changes made.")
			h.warnKeyFileLeft()
			return nil
		}
	}

	mk, err := h.masterKey()
	if err != nil {
		return err
	}
	defer mk.Destroy()
	if err := h.svc.VerifyMasterKey(ctx, mk); err != nil {
		return err
	}
	h.ui.Println("Master key verified.")

	cmd := application.UpdateSuperAdminCommand{Actor: h.actor, MasterKey: mk}
	if want, err := h.wants("Update email?", h.opts.email != ""); err != nil {
		return err
	} else if want {
		email, err := h.email()
		if err != nil {
			return err
		}
		cmd.Email = &email
	}
	if want, err := h.wants("Update password?", h.opts.passwordStdin); err != nil {
		return err
	} else if want {
		if cmd.Password, err = h.newPassword(); err != nil {
			return err
		}
		defer clear(cmd.Password)
	}

	res, err := h.svc.Update(ctx, cmd)
	if err != nil {
		return err
	}
	if len(res.Changed) == 0 {
		h.ui.Println("Nothing to update.")
	} else {
		h.ui.Printf("Super admin updated (%s).\n", strings.Join(res.Changed, ", "))
	}
	h.destroyKeyFile()
	return nil
}

// --- input -----------------------------------------------------------------

// wants asks question interactively; with --yes it returns fromFlags instead.
func (h *superAdminHandler) wants(question string, fromFlags bool) (bool, error) {
	if h.opts.yes {
		return fromFlags, nil
	}
	return h.ui.Confirm(question)
}

func (h *superAdminHandler) masterKey() (keyring.MasterKey, error) {
	if path := h.opts.masterKeyFile; path != "" {
		mk, warnings, err := h.keys.ReadMasterKeyFile(path)
		for _, w := range warnings {
			h.ui.Println("warning:", w)
		}
		return mk, err
	}
	if !h.ui.Interactive() {
		return nil, fmt.Errorf("%w: no master key; pass --master-key-file or set SEALR_MASTER_KEY_FILE", command.ErrUsage)
	}
	text, err := h.ui.PromptSecret("Master key: ")
	if err != nil {
		return nil, err
	}
	defer clear(text)
	return keyring.ParseMasterKey(text)
}

func (h *superAdminHandler) email() (string, error) {
	if h.opts.email != "" {
		e, err := domain.ParseEmail(h.opts.email)
		return e.String(), err
	}
	if !h.ui.Interactive() {
		return "", fmt.Errorf("%w: no email; pass --email", command.ErrUsage)
	}
	return retry(h.ui, func() (string, error) {
		s, err := h.ui.Prompt("Email: ")
		if err != nil {
			return "", err
		}
		e, err := domain.ParseEmail(s)
		return e.String(), err
	})
}

// newPassword reads a password that satisfies the policy. The caller must
// clear the returned slice.
func (h *superAdminHandler) newPassword() ([]byte, error) {
	if h.opts.passwordStdin {
		pw, err := h.ui.ReadLine()
		if err != nil {
			return nil, fmt.Errorf("read password from stdin: %w", err)
		}
		if err := domain.ValidatePassword(pw); err != nil {
			clear(pw)
			return nil, err
		}
		return pw, nil
	}
	if !h.ui.Interactive() {
		return nil, fmt.Errorf("%w: no password; run interactively or pass --password-stdin", command.ErrUsage)
	}
	return retry(h.ui, func() ([]byte, error) {
		pw, err := h.ui.PromptSecret(fmt.Sprintf("Password (min %d characters): ", domain.MinPasswordLength))
		if err != nil {
			return nil, err
		}
		if err := domain.ValidatePassword(pw); err != nil {
			clear(pw)
			return nil, err
		}
		again, err := h.ui.PromptSecret("Confirm password: ")
		defer clear(again)
		if err != nil {
			clear(pw)
			return nil, err
		}
		if !bytes.Equal(pw, again) {
			clear(pw)
			return nil, errPasswordMismatch
		}
		return pw, nil
	})
}

func (h *superAdminHandler) confirmKeyBackup() error {
	if h.opts.masterKeyFile == "" || h.opts.yes {
		return nil
	}
	h.ui.Printf("\nThe master key file %s will be deleted after setup.\n", h.opts.masterKeyFile)
	h.ui.Println("Without a copy of the master key you cannot update the super admin or recover stored secrets.")
	ok, err := h.ui.Confirm("Have you stored a copy of the master key somewhere safe?")
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("aborted: back up the master key first, then run this command again")
	}
	return nil
}

// --- key file lifecycle ----------------------------------------------------

func (h *superAdminHandler) destroyKeyFile() {
	path := h.opts.masterKeyFile
	if path == "" {
		return
	}
	if err := h.keys.DestroyMasterKeyFile(path); err != nil {
		h.ui.Printf("warning: could not delete master key file %s: %v\nDelete it yourself now.\n", path, err)
		return
	}
	h.ui.Printf("Deleted master key file %s. Keep your offline copy of the master key safe.\n", path)
}

func (h *superAdminHandler) warnKeyFileLeft() {
	if path := h.opts.masterKeyFile; path != "" {
		h.ui.Printf("warning: master key file %s was not used and is still on disk; delete it if it is not needed.\n", path)
	}
}

// retry runs read until it succeeds, showing each validation error, and gives
// up after maxAttempts. I/O errors (e.g. EOF) are returned immediately.
func retry[T any](ui UI, read func() (T, error)) (T, error) {
	var zero T
	for attempt := 1; ; attempt++ {
		v, err := read()
		if err == nil {
			return v, nil
		}
		if !isInputError(err) || attempt == maxAttempts {
			return zero, err
		}
		ui.Println(err)
	}
}

func isInputError(err error) bool {
	return errors.Is(err, domain.ErrInvalidEmail) ||
		errors.Is(err, domain.ErrWeakPassword) ||
		errors.Is(err, errPasswordMismatch)
}
