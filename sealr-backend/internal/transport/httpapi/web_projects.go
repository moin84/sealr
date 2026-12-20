package httpapi

import (
	"errors"
	"net/http"
	"net/url"
	"sealr/backend/protocol/web"
)

func (h *webHandler) renderHome(w http.ResponseWriter, r *http.Request, status int, auth web.Auth, errMsg, notice string) {
	projects, err := h.app.Projects(r.Context(), auth.User.ID)
	if err != nil {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	csrf, err := csrfFor(w, r)
	if err != nil {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	cards := make([]pageProject, len(projects))
	for i, p := range projects {
		cards[i] = pageProject{Name: p.Name, Slug: p.Slug, Role: p.Role, Status: p.Status, MemberCount: p.MemberCount}
	}
	canCreateProject := auth.User.Role == web.RoleSuperAdmin
	writePage(w, status, pageData{View: "home", CSRF: csrf, User: pageAccount(auth.User), Projects: cards, CanCreateProject: canCreateProject, Error: errMsg, Notice: notice})
}

func (h *webHandler) createProject(w http.ResponseWriter, r *http.Request) {
	if !h.ready(w) {
		return
	}
	form, ok := h.postForm(w, r)
	if !ok {
		return
	}
	auth, err := h.auth(r)
	if errors.Is(err, web.ErrUnauthorized) {
		sessionExpired(w, r)
		return
	}
	if err != nil {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	// Only super admins can create projects
	if auth.User.Role != web.RoleSuperAdmin {
		h.renderHome(w, r, http.StatusForbidden, auth, "Only super admins can create projects.", "")
		return
	}
	project, _, err := h.app.CreateProject(r.Context(), auth.User.ID, form.Get("name"), form.Get("admin_email"))
	if err == nil {
		http.Redirect(w, r, "/projects/"+url.PathEscape(project.Slug), http.StatusSeeOther)
		return
	}
	status, message := http.StatusServiceUnavailable, "Try again shortly."
	switch {
	case errors.Is(err, web.ErrInvalid):
		status, message = http.StatusBadRequest, "Enter a project name between 1 and 80 characters and a different email for the project admin."
	case errors.Is(err, web.ErrConflict):
		status, message = http.StatusConflict, "Could not allocate a project slug. Try another name."
	}
	h.renderHome(w, r, status, auth, message, "")
}

func (h *webHandler) renderManagedProject(w http.ResponseWriter, r *http.Request, status int, auth web.Auth, project web.ProjectSummary, errMsg string) {
	csrf, err := csrfFor(w, r)
	if err != nil {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	pending, err := h.app.InitialAdminInvitation(r.Context(), auth.User.ID, project.Slug)
	if err != nil {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	var invitation *pageInvitation
	if pending != nil {
		invitation = &pageInvitation{Email: pending.Email, Link: publicBase(r) + "/invite/" + url.PathEscape(pending.Code)}
	}

	writePage(w, status, pageData{View: "manageProject", CSRF: csrf, User: pageAccount(auth.User),
		ProjectName: project.Name, ProjectSlug: project.Slug, InitialInvitation: invitation, Error: errMsg})
}

func (h *webHandler) renderProject(w http.ResponseWriter, r *http.Request, status int, auth web.Auth, slug, errMsg string) {
	if auth.User.Role == web.RoleSuperAdmin {
		projects, err := h.app.Projects(r.Context(), auth.User.ID)
		if err != nil {
			h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
			return
		}
		for _, project := range projects {
			if project.Slug == slug {
				h.renderManagedProject(w, r, status, auth, project, errMsg)
				return
			}
		}
		h.errorPage(w, http.StatusNotFound, "Project not found", "This project is unavailable.")
		return
	}
	project, err := h.app.Project(r.Context(), auth.User.ID, slug)
	if errors.Is(err, web.ErrNotFound) || errors.Is(err, web.ErrForbidden) {
		h.errorPage(w, http.StatusNotFound, "Project not found", "You do not have access to this project.")
		return
	}
	if err != nil {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	csrf, err := csrfFor(w, r)
	if err != nil {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	members := make([]pageMember, 0, len(project.Members))
	keyMembers := make([]pageKeyMember, 0, len(project.KeyMembers))
	for _, m := range project.Members {
		member := pageMember{
			UserID: m.UserID, Name: m.Name, Email: m.Email, Role: m.Role,
			IdentityID: m.IdentityID, Self: m.UserID == auth.User.ID,
		}
		if member.Name == "" {
			member.Name = m.UserID
		}
		members = append(members, member)
	}
	if project.Role == web.ProjectAdmin {
		for _, m := range project.KeyMembers {
			if m.IdentityID != "" {
				keyMembers = append(keyMembers, pageKeyMember{IdentityID: m.IdentityID, Name: m.Name, Email: m.Email, Role: m.Role})
			}
		}
	}
	var invitations []pageInvitation
	var secretRequests []pageSecretAccessRequest
	if project.Role == web.ProjectAdmin {
		invitations = make([]pageInvitation, len(project.Invitations))
		base := publicBase(r)
		for i, inv := range project.Invitations {
			invitations[i] = pageInvitation{
				Email: inv.Email, Role: inv.Role,
				Link: base + "/invite/" + url.PathEscape(inv.Code),
			}
		}
		secretRequests = make([]pageSecretAccessRequest, len(project.SecretAccessRequests))
		for i, request := range project.SecretAccessRequests {
			secretRequests[i] = pageSecretAccessRequest{
				IdentityID: request.IdentityID, Name: request.Name, Email: request.Email,
				Role: request.Role, RequestedAt: request.RequestedAt.Local().Format("Jan 2, 2006 3:04 PM"),
			}
		}
	}
	writePage(w, status, pageData{View: "project", CSRF: csrf, User: pageAccount(auth.User),
		ProjectName: project.Name, ProjectSlug: project.Slug, ProjectRole: project.Role,
		HasSecretHistory: project.HasSecretHistory, HasSecretKeyGrant: project.HasSecretKeyGrant,
		Members: members, Invitations: invitations, CanInvite: project.Role == web.ProjectAdmin,
		KeyMembers: keyMembers, CanGrantSecrets: project.Role == web.ProjectAdmin,
		SecretAccessRequests: secretRequests, AccessRequestPending: project.AccessRequestPending,
		CanRemoveMembers: project.Role == web.ProjectAdmin,
		CanWriteSecrets:  project.Role == web.ProjectAdmin || project.Role == web.ProjectEditor,
		Error:            errMsg})
}

func (h *webHandler) updateProject(w http.ResponseWriter, r *http.Request) {
	if !h.ready(w) {
		return
	}
	form, ok := h.postForm(w, r)
	if !ok {
		return
	}
	auth, err := h.auth(r)
	if errors.Is(err, web.ErrUnauthorized) {
		sessionExpired(w, r)
		return
	}
	if err != nil {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	slug := r.PathValue("slug")
	err = h.app.UpdateProject(r.Context(), auth.User.ID, slug, form.Get("name"))
	switch {
	case err == nil:
		http.Redirect(w, r, "/projects/"+url.PathEscape(slug), http.StatusSeeOther)
	case errors.Is(err, web.ErrInvalid):
		h.renderProject(w, r, http.StatusBadRequest, auth, slug, "Enter a project name between 1 and 80 characters.")
	case errors.Is(err, web.ErrForbidden):
		h.errorPage(w, http.StatusForbidden, "Not allowed", "Only the super admin can update projects.")
	case errors.Is(err, web.ErrNotFound):
		h.errorPage(w, http.StatusNotFound, "Project not found", "This project is unavailable.")
	default:
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
	}
}

func (h *webHandler) projectPage(w http.ResponseWriter, r *http.Request) {
	if !h.ready(w) {
		return
	}
	auth, err := h.auth(r)
	if errors.Is(err, web.ErrUnauthorized) {
		sessionExpired(w, r)
		return
	}
	if err != nil {
		h.errorPage(w, http.StatusServiceUnavailable, "Service unavailable", "Try again shortly.")
		return
	}
	h.renderProject(w, r, http.StatusOK, auth, r.PathValue("slug"), "")
}
