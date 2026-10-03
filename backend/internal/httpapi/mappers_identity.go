package httpapi

import (
	"github.com/moin84/sealr/backend/api"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/invitation"
	"github.com/moin84/sealr/backend/internal/project"
)

func toUser(u dbq.User) api.User {
	return api.User{Id: u.ID, Name: u.Name, Email: u.Email, IsSuperAdmin: u.IsSuperAdmin, CreatedAt: u.CreatedAt}
}

func toProject(a project.Access) api.Project {
	p := a.Project
	return api.Project{Id: p.ID, Name: p.Name, Slug: p.Slug, Role: api.Role(a.Role), CreatedAt: p.CreatedAt}
}

func toMember(m project.Member) api.Member {
	return api.Member{User: toUser(m.User), Role: api.Role(m.Role), AddedAt: m.AddedAt}
}

func toMemberRow(m dbq.ListMembersRow) api.Member {
	return api.Member{User: toUser(m.User), Role: api.Role(m.Role), AddedAt: m.AddedAt}
}

func toGrant(g invitation.GrantView) api.InvitationGrantView {
	return api.InvitationGrantView{ProjectSlug: g.ProjectSlug, ProjectName: g.ProjectName, Role: api.Role(g.Role)}
}

func toInvitation(v invitation.View) api.Invitation {
	return api.Invitation{
		Id: v.ID, Email: v.Email, Grants: mapSlice(v.Grants, toGrant),
		InvitedBy: api.UserRef{Id: v.InvitedBy, Name: v.InviterName},
		CreatedAt: v.CreatedAt, ExpiresAt: v.ExpiresAt,
	}
}

func toAuditEntry(row dbq.ListAuditRow) api.AuditEntry {
	e := api.AuditEntry{Id: row.ID, Action: row.Action, Target: row.Target, Ip: row.Ip, CreatedAt: row.CreatedAt}
	if row.ActorID != nil && row.ActorName != nil {
		e.Actor = &api.UserRef{Id: *row.ActorID, Name: *row.ActorName}
	}
	return e
}
