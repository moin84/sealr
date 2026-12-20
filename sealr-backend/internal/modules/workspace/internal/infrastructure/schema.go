// Package workspace owns browser projects, memberships and invitations.
package workspace

import (
	"context"
	"database/sql"
	_ "embed"

	"sealr/backend/internal/platform/database"
)

//go:embed 001_init.sql
var initial string

//go:embed 002_archive.sql
var archive string

//go:embed 003_secret_access_requests.sql
var secretAccessRequests string

//go:embed 004_initial_admin_invitation.sql
var initialAdminInvitation string

func Migrations() []database.Migration {
	return []database.Migration{
		{Name: "workspace/001_init", SQL: initial},
		{Name: "workspace/002_archive", SQL: archive},
		{Name: "workspace/003_secret_access_requests", SQL: secretAccessRequests},
		{Name: "workspace/004_initial_admin_invitation", SQL: initialAdminInvitation},
	}
}

func Ready(ctx context.Context, db *sql.DB) error {
	for _, table := range []string{"web_projects", "web_members", "web_invitations", "web_key_requests"} {
		if _, err := db.ExecContext(ctx, "SELECT 1 FROM "+table+" LIMIT 0"); err != nil {
			return err
		}
	}
	return nil
}
