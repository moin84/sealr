package authentication

import (
	"context"
	"database/sql"

	"sealr/backend/protocol/projects"
)

type ledger struct{ tx *sql.Tx }

func In(tx *sql.Tx) ledger { return ledger{tx: tx} }

func (l ledger) Claim(ctx context.Context, nonce string, expires, now int64) error {
	result, err := l.tx.ExecContext(ctx, "INSERT INTO requests(nonce,expires) VALUES($1,$2) ON CONFLICT DO NOTHING", nonce, expires)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return projects.ErrDenied
	}
	_, err = l.tx.ExecContext(ctx, "DELETE FROM requests WHERE expires < $1", now)
	return err
}
