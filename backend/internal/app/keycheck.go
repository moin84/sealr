package app

import (
	"context"
	"errors"

	"github.com/moin84/sealr/backend/internal/crypto"
	"github.com/moin84/sealr/backend/internal/db/dbq"
)

// CheckMasterKey fails fast if the configured master key cannot unwrap the
// project keys already stored, e.g. after a misconfigured deployment.
func CheckMasterKey(ctx context.Context, q *dbq.Queries, keys *crypto.Keyring) error {
	rows, err := q.ListProjectKeys(ctx)
	if err != nil || len(rows) == 0 {
		return err
	}
	dek, err := keys.UnwrapDEK(rows[0].DekWrapped, rows[0].ID)
	if err != nil {
		return errors.New("SEALR_MASTER_KEY does not match the key this database was encrypted with")
	}
	dek.Destroy()
	return nil
}
