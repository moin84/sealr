package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/moin84/sealr/backend/internal/config"
	"github.com/moin84/sealr/backend/internal/crypto"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/store"
)

func genKeyCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "gen-key",
		Short: "Print a new random base64 master key",
		RunE: func(*cobra.Command, []string) error {
			k, err := crypto.GenerateMasterKey()
			if err != nil {
				return err
			}
			fmt.Println(base64.StdEncoding.EncodeToString(k))
			return nil
		},
	}
}

func rotateCmd() *cobra.Command {
	var newKeyFile string
	cmd := &cobra.Command{
		Use:   "rotate-master-key",
		Short: "Re-wrap all project keys with a new master key",
		Long: `Re-wraps every project's data key with a new master key in one
transaction. Secret values are not re-encrypted and never leave locked memory.
The current key comes from SEALR_MASTER_KEY(_FILE), the new one from
--new-key-file. Stop the server first, then restart it with the new key.`,
		RunE: func(cmd *cobra.Command, _ []string) error { return rotate(cmd.Context(), newKeyFile) },
	}
	cmd.Flags().StringVar(&newKeyFile, "new-key-file", "", "file containing the new base64 master key (required)")
	_ = cmd.MarkFlagRequired("new-key-file")
	return cmd
}

func rotate(ctx context.Context, newKeyFile string) error {
	cfg, err := config.LoadDB()
	if err != nil {
		return err
	}
	oldKeys, err := keyringFrom(cfg.MasterKey, cfg.MasterKeyFile)
	if err != nil {
		return err
	}
	newKeys, err := keyringFrom("", newKeyFile)
	if err != nil {
		return fmt.Errorf("--new-key-file: %w", err)
	}
	if oldKeys.ID() == newKeys.ID() {
		return errors.New("the new key is the same as the current key")
	}
	pool, err := store.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	var n int
	err = store.New(pool).InTx(ctx, func(q *dbq.Queries) error {
		rows, err := q.ListProjectKeys(ctx)
		if err != nil {
			return err
		}
		for _, row := range rows {
			rewrapped, err := oldKeys.Rewrap(row.DekWrapped, row.ID, newKeys)
			if err != nil {
				return fmt.Errorf("project %s: %w", row.ID, err)
			}
			if err := q.UpdateProjectDEK(ctx, dbq.UpdateProjectDEKParams{ID: row.ID, DekWrapped: rewrapped}); err != nil {
				return err
			}
		}
		n = len(rows)
		return nil
	})
	if err != nil {
		return err
	}
	fmt.Printf("re-wrapped %d project keys; new master key id %s\nnow restart the server with the new SEALR_MASTER_KEY\n", n, newKeys.ID())
	return nil
}

func keyringFrom(value, file string) (*crypto.Keyring, error) {
	raw, err := config.LoadMasterKey(value, file)
	if err != nil {
		return nil, err
	}
	return crypto.NewKeyring(raw)
}
