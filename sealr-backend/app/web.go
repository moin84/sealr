package app

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"sealr/backend/internal/modules/accounts/api"
	"sealr/backend/internal/modules/revisions/api"
	"sealr/backend/internal/modules/workspace/api"
	"sealr/backend/internal/platform/database"
	projectprotocol "sealr/backend/protocol/projects"
	"sealr/backend/protocol/web"
)

func webUser(a accounts.Account) web.User {
	return web.User{ID: a.ID, Name: a.Name, Email: a.Email, Role: a.Role}
}

func newBrowserSession() (raw string, csrf string, hash []byte, err error) {
	raw, hash, err = accounts.NewSessionToken()
	if err != nil {
		return "", "", nil, err
	}
	csrf, err = accounts.NewCSRF()
	if err != nil {
		return "", "", nil, err
	}
	return raw, csrf, hash, nil
}

func (a application) SetupStatus(ctx context.Context) (bool, error) {
	exists, err := accounts.HasUsers(ctx, a.db)
	return !exists, err
}

func (a application) Session(ctx context.Context, token string) (web.Auth, error) {
	if token == "" {
		return web.Auth{}, web.ErrUnauthorized
	}
	record, err := accounts.FindSession(ctx, a.db, accounts.HashToken(token), time.Now())
	if err != nil {
		return web.Auth{}, err
	}
	return web.Auth{Token: token, CSRF: record.CSRF, User: webUser(record.Account)}, nil
}

func (a application) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return database.Within(ctx, a.db, func(tx *sql.Tx) error {
		return accounts.In(tx).DeleteSession(ctx, accounts.HashToken(token))
	})
}

func (a application) Projects(ctx context.Context, userID string) ([]web.ProjectSummary, error) {
	var projects []web.ProjectSummary
	err := database.Within(ctx, a.db, func(tx *sql.Tx) error {
		actor, err := accounts.In(tx).FindByID(ctx, userID)
		if err != nil {
			return err
		}
		projects, err = workspace.ListProjects(ctx, tx, userID, actor.Role == web.RoleSuperAdmin)
		if err != nil {
			return err
		}
		memberIDs := make([]string, 0)
		for _, project := range projects {
			memberIDs = append(memberIDs, project.MemberIDs...)
		}
		people, err := accounts.In(tx).ListByIDs(ctx, memberIDs)
		if err != nil {
			return err
		}
		for i := range projects {
			for _, memberID := range projects[i].MemberIDs {
				person, exists := people[memberID]
				if exists && person.Role != web.RoleSuperAdmin {
					projects[i].MemberCount++
				}
			}
			projects[i].MemberIDs = nil
		}
		return nil
	})
	return projects, err
}

func (a application) CreateProject(ctx context.Context, userID, name string) (web.ProjectSummary, error) {
	var summary web.ProjectSummary
	err := database.Within(ctx, a.db, func(tx *sql.Tx) error {
		actor, err := accounts.In(tx).FindByID(ctx, userID)
		if err != nil {
			return err
		}
		if actor.Role != web.RoleSuperAdmin {
			return web.ErrForbidden
		}
		summary, err = workspace.In(tx).CreateProject(ctx, name, userID)
		return err
	})
	return summary, err
}

func (a application) AdminProject(ctx context.Context, userID, slug string) (web.Project, error) {
	var project web.Project
	err := database.Within(ctx, a.db, func(tx *sql.Tx) error {
		actor, err := accounts.In(tx).FindByID(ctx, userID)
		if err != nil {
			return err
		}
		if actor.Role != web.RoleSuperAdmin {
			return web.ErrForbidden
		}
		project, err = workspace.In(tx).GetProjectForAdmin(ctx, slug)
		if err != nil {
			return err
		}
		ids := make([]string, 0, len(project.Members)+len(project.SecretAccessRequests))
		for _, member := range project.Members {
			ids = append(ids, member.UserID)
		}
		for _, request := range project.SecretAccessRequests {
			ids = append(ids, request.UserID)
		}
		people, err := accounts.In(tx).ListByIDs(ctx, ids)
		if err != nil {
			return err
		}
		for i := range project.Members {
			person, ok := people[project.Members[i].UserID]
			if !ok {
				continue
			}
			project.Members[i].Name = person.Name
			project.Members[i].Email = person.Email
			project.Members[i].IdentityID = person.IdentityID
		}
		for i := range project.SecretAccessRequests {
			person, ok := people[project.SecretAccessRequests[i].UserID]
			if !ok {
				continue
			}
			project.SecretAccessRequests[i].Name = person.Name
			project.SecretAccessRequests[i].Email = person.Email
			project.SecretAccessRequests[i].IdentityID = person.IdentityID
		}
		return nil
	})
	return project, err
}

func (a application) ArchiveProject(ctx context.Context, userID, slug string) error {
	return database.Within(ctx, a.db, func(tx *sql.Tx) error {
		actor, err := accounts.In(tx).FindByID(ctx, userID)
		if err != nil {
			return err
		}
		if actor.Role != web.RoleSuperAdmin {
			return web.ErrForbidden
		}
		return workspace.In(tx).ArchiveProject(ctx, slug)
	})
}

func (a application) Project(ctx context.Context, userID, slug string) (web.Project, error) {
	var project web.Project
	err := database.Within(ctx, a.db, func(tx *sql.Tx) error {
		actor, err := accounts.In(tx).FindByID(ctx, userID)
		if err != nil {
			return err
		}
		if actor.Role == web.RoleSuperAdmin {
			return web.ErrForbidden
		}
		project, err = workspace.In(tx).GetProject(ctx, userID, slug)
		if err != nil {
			return err
		}
		ids := make([]string, len(project.Members))
		for i, member := range project.Members {
			ids[i] = member.UserID
		}
		people, err := accounts.In(tx).ListByIDs(ctx, ids)
		if err != nil {
			return err
		}
		allMembers := make([]web.Member, 0, len(project.Members))
		visibleMembers := make([]web.Member, 0, len(project.Members))
		for _, member := range project.Members {
			person, ok := people[member.UserID]
			if !ok {
				continue
			}
			member.Name = person.Name
			member.Email = person.Email
			member.IdentityID = person.IdentityID
			allMembers = append(allMembers, member)
			if person.Role != web.RoleSuperAdmin {
				visibleMembers = append(visibleMembers, member)
			}
		}
		project.KeyMembers = allMembers
		project.Members = visibleMembers
		for i := range project.SecretAccessRequests {
			request := &project.SecretAccessRequests[i]
			person, ok := people[request.UserID]
			if !ok {
				continue
			}
			request.Name = person.Name
			request.Email = person.Email
			request.IdentityID = person.IdentityID
		}
		history, err := revisions.In(tx).Load(ctx, slug)
		if err != nil {
			return err
		}
		if len(history) > 0 {
			project.HasSecretHistory = true
			state, err := projectprotocol.Replay(slug, history, "")
			if err != nil {
				return err
			}
			if person, ok := people[userID]; ok {
				project.HasSecretKeyGrant = len(state.KeyGrants[person.IdentityID]) > 0
			}
			known := make(map[string]bool, len(project.KeyMembers))
			for _, member := range project.KeyMembers {
				known[member.IdentityID] = true
			}
			for identityID, role := range state.Members {
				if !known[identityID] {
					project.KeyMembers = append(project.KeyMembers, web.Member{IdentityID: identityID, Role: role})
				}
			}
		}
		return nil
	})
	return project, err
}

// RequestSecretAccess accepts a request only from an active workspace member
// whose current signed project state has no key envelope for their identity.
func (a application) RequestSecretAccess(ctx context.Context, userID, slug string) error {
	account, err := accounts.FindByID(ctx, a.db, userID)
	if err != nil || account.IdentityID == "" || account.Role == web.RoleSuperAdmin {
		return web.ErrForbidden
	}
	return database.Within(ctx, a.db, func(tx *sql.Tx) error {
		ws := workspace.In(tx)
		if _, err := ws.RoleBySlug(ctx, slug, userID); err != nil {
			return err
		}
		history, err := revisions.In(tx).Load(ctx, slug)
		if err != nil {
			return err
		}
		if len(history) > 0 {
			state, err := projectprotocol.Replay(slug, history, "")
			if err != nil {
				return err
			}
			if len(state.KeyGrants[account.IdentityID]) > 0 {
				return web.ErrConflict
			}
		}
		return ws.RequestSecretAccess(ctx, slug, userID)
	})
}

func (a application) Invite(ctx context.Context, userID, slug, email, role string) (web.Invitation, error) {
	email, err := accounts.NormalizeEmail(email)
	if err != nil {
		return web.Invitation{}, err
	}
	var invitation web.Invitation
	err = database.Within(ctx, a.db, func(tx *sql.Tx) error {
		actor, err := accounts.In(tx).FindByID(ctx, userID)
		if err != nil {
			return err
		}
		ws := workspace.In(tx)
		if actor.Role != web.RoleSuperAdmin {
			callerRole, err := ws.RoleBySlug(ctx, slug, userID)
			if errors.Is(err, web.ErrNotFound) {
				return web.ErrNotFound
			}
			if err != nil {
				return err
			}
			if callerRole != web.ProjectAdmin {
				return web.ErrForbidden
			}
		}
		if existing, err := accounts.In(tx).FindByEmail(ctx, email); err == nil {
			if _, memberErr := ws.RoleBySlug(ctx, slug, existing.ID); memberErr == nil {
				return web.ErrConflict
			} else if !errors.Is(memberErr, web.ErrForbidden) {
				return memberErr
			}
		} else if !errors.Is(err, web.ErrNotFound) {
			return err
		}
		if actor.Role == web.RoleSuperAdmin {
			invitation, err = ws.CreateInvitationForSuperAdmin(ctx, slug, userID, email, role)
		} else {
			invitation, err = ws.CreateInvitation(ctx, slug, userID, email, role)
		}
		return err
	})
	return invitation, err
}

func (a application) Invitation(ctx context.Context, code string) (web.InviteInfo, error) {
	info, err := workspace.FindInvitation(ctx, a.db, code)
	if err != nil {
		return web.InviteInfo{}, err
	}
	_, err = accounts.FindByEmail(ctx, a.db, info.Email)
	switch {
	case err == nil:
		info.ExistingUser = true
	case errors.Is(err, web.ErrNotFound):
	default:
		return web.InviteInfo{}, err
	}
	return info, nil
}

func (a application) AcceptInvite(ctx context.Context, code, userID string) error {
	return database.Within(ctx, a.db, func(tx *sql.Tx) error {
		ws := workspace.In(tx)
		inv, err := ws.LockInvitation(ctx, code)
		if err != nil {
			return err
		}
		account, err := accounts.In(tx).FindByID(ctx, userID)
		if err != nil {
			return err
		}
		if account.Role == web.RoleSuperAdmin || account.Email != inv.Email {
			return web.ErrForbidden
		}
		return ws.AcceptInvitation(ctx, inv, userID)
	})
}
