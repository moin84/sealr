// Package workspace exposes the workspace module contract.
package workspace

import (
	"context"
	"database/sql"
	infrastructure "sealr/backend/internal/modules/workspace/internal/infrastructure"
	"sealr/backend/internal/platform/database"
	"sealr/backend/protocol/web"
)

type LockedInvitation = infrastructure.LockedInvitation

type Store interface {
	CreateProject(context.Context, string, string) (web.ProjectSummary, error)
	ArchiveProject(context.Context, string) error
	GetProjectForAdmin(context.Context, string) (web.Project, error)
	CreateInvitationForSuperAdmin(context.Context, string, string, string, string) (web.Invitation, error)
	GetProject(context.Context, string, string) (web.Project, error)
	RoleBySlug(context.Context, string, string) (string, error)
	RequestSecretAccess(context.Context, string, string) error
	ResolveSecretAccessRequest(context.Context, string, string) error
	CreateInvitation(context.Context, string, string, string, string) (web.Invitation, error)
	LockInvitation(context.Context, string) (LockedInvitation, error)
	AcceptInvitation(context.Context, LockedInvitation, string) error
	UpdateMemberRole(context.Context, string, string, string) error
	RemoveMember(context.Context, string, string) error
}

func In(tx *sql.Tx) Store { return infrastructure.In(tx) }

func ListProjects(ctx context.Context, tx *sql.Tx, userID string, all bool) ([]web.ProjectSummary, error) {
	return infrastructure.ListProjects(ctx, tx, userID, all)
}

func FindInvitation(ctx context.Context, db *sql.DB, code string) (web.InviteInfo, error) {
	return infrastructure.FindInvitation(ctx, db, code)
}

func Migrations() []database.Migration { return infrastructure.Migrations() }

func Ready(ctx context.Context, db *sql.DB) error { return infrastructure.Ready(ctx, db) }
