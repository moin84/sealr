package app

import (
	"context"
	"database/sql"
	"sealr/backend/internal/modules/accounts/api"
	"sealr/backend/internal/modules/authentication/api"
	identitymodule "sealr/backend/internal/modules/identity/api"
	projectsmodule "sealr/backend/internal/modules/projects/api"
	"sealr/backend/internal/modules/revisions/api"
	"sealr/backend/internal/modules/workspace/api"
	"sealr/backend/internal/platform/database"
	domain "sealr/backend/protocol/projects"
	"sealr/backend/protocol/web"
	"time"
)

// ExecuteWeb binds browser-signed events to the account session and its current
// workspace membership before delegating to the shared signed-event protocol.
func (a application) ExecuteWeb(ctx context.Context, token, slug string, request domain.Request) ([]domain.Event, error) {
	proof, err := authentication.Verify(request, time.Now().Unix())
	if err != nil {
		return nil, err
	}
	auth, err := a.Session(ctx, token)
	if err != nil {
		return nil, err
	}
	project, err := a.authorizeBrowserProject(ctx, auth, slug, request)
	if err != nil {
		return nil, err
	}
	history, err := a.loadProjectHistory(ctx, slug)
	if err != nil {
		return nil, err
	}
	if len(history) > 0 || request.Append != nil {
		if err := authorizeProjectHistory(project, request, history); err != nil {
			return nil, err
		}
	}
	if err := a.consumeProof(ctx, proof); err != nil {
		return nil, err
	}
	if len(history) == 0 && request.Append == nil {
		return []domain.Event{}, nil
	}
	return a.commitBrowserProject(ctx, project, request)
}

func (a application) authorizeBrowserProject(ctx context.Context, auth web.Auth, slug string, request domain.Request) (web.Project, error) {
	if auth.User.ID == "" || request.Project != slug || request.Actor == "" {
		return web.Project{}, web.ErrForbidden
	}
	account, err := accounts.FindByID(ctx, a.db, auth.User.ID)
	if err != nil || account.IdentityID == "" || account.IdentityID != request.Actor || account.Role == web.RoleSuperAdmin {
		return web.Project{}, web.ErrForbidden
	}
	project, err := a.Project(ctx, auth.User.ID, slug)
	if err != nil {
		return web.Project{}, err
	}
	if event := request.Append; event != nil && event.Kind == domain.GrantKind {
		member := projectMember(project, event.Target)
		if member.Role == "" || member.Role != event.Role {
			return web.Project{}, web.ErrForbidden
		}
	}
	return project, nil
}

func (a application) loadProjectHistory(ctx context.Context, slug string) ([]domain.Event, error) {
	var history []domain.Event
	err := database.Within(ctx, a.db, func(tx *sql.Tx) error {
		var err error
		history, err = revisions.In(tx).Load(ctx, slug)
		return err
	})
	return history, err
}

func authorizeProjectHistory(project web.Project, request domain.Request, history []domain.Event) error {
	state, err := domain.Replay(request.Project, history, "")
	if err != nil {
		return err
	}
	if len(history) == 0 {
		if request.Append == nil || request.Append.Kind != domain.CreateKind || project.Role != domain.Admin {
			return domain.ErrDenied
		}
		return nil
	}
	if state.Members[request.Actor] != project.Role {
		return domain.ErrDenied
	}
	return nil
}

func (a application) commitBrowserProject(ctx context.Context, project web.Project, request domain.Request) ([]domain.Event, error) {
	var events []domain.Event
	err := database.Within(ctx, a.db, func(tx *sql.Tx) error {
		var err error
		events, err = projectsmodule.Execute(ctx, request, identitymodule.In(tx), revisions.In(tx))
		if err != nil {
			return err
		}
		return applyWorkspaceTransition(ctx, workspace.In(tx), project, request)
	})
	return events, err
}

func applyWorkspaceTransition(ctx context.Context, store workspace.Store, project web.Project, request domain.Request) error {
	event := request.Append
	if event == nil || (event.Kind != domain.RoleKind && event.Kind != domain.RemoveKind && event.Kind != domain.GrantKind) {
		return nil
	}
	member := projectMember(project, event.Target)
	if member.UserID == "" {
		return web.ErrNotFound
	}
	switch event.Kind {
	case domain.GrantKind:
		return store.ResolveSecretAccessRequest(ctx, request.Project, member.UserID)
	case domain.RoleKind:
		return store.UpdateMemberRole(ctx, request.Project, member.UserID, event.Role)
	default:
		return store.RemoveMember(ctx, request.Project, member.UserID)
	}
}

func projectMember(project web.Project, identityID string) web.Member {
	for _, member := range project.Members {
		if member.IdentityID == identityID {
			return member
		}
	}
	return web.Member{}
}
