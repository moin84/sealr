package workspace

import "database/sql"

type Store struct{ tx *sql.Tx }

func In(tx *sql.Tx) Store { return Store{tx: tx} }

type LockedInvitation struct {
	ID, ProjectID, Email, Role string
}
