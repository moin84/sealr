package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	domain "sealr/backend/protocol/projects"
	"sealr/backend/protocol/web"
)

const (
	sessionCookie = "sealr_session"
	csrfCookie    = "sealr_csrf"
	sessionMaxAge = 7 * 24 * 60 * 60
	formLimit     = 64 << 10
)

// WebApplication is the browser-facing part of the application service. It is
// kept separate so the signed project API can be tested without a database.
type WebApplication interface {
	SetupStatus(context.Context) (bool, error)
	Session(context.Context, string) (web.Auth, error)
	Logout(context.Context, string) error
	Projects(context.Context, string) ([]web.ProjectSummary, error)
	CreateProject(context.Context, string, string, string) (web.ProjectSummary, web.Invitation, error)
	Project(context.Context, string, string) (web.Project, error)
	InitialAdminInvitation(context.Context, string, string) (*web.Invitation, error)
	RequestSecretAccess(context.Context, string, string) error
	Invite(context.Context, string, string, string, string) (web.Invitation, error)
	UpdateProject(context.Context, string, string, string) error
	Invitation(context.Context, string) (web.InviteInfo, error)
	AcceptInvite(context.Context, string, string) error
}

type OpaqueWebApplication interface {
	OpaqueRegistrationStart(context.Context, web.OpaqueRegistrationStart) (web.OpaqueRegistrationChallenge, error)
	OpaqueRegistrationFinish(context.Context, web.OpaqueRegistrationFinish) (web.OpaqueRegistrationResult, web.Auth, error)
	OpaqueLoginStart(context.Context, web.OpaqueLoginStart) (web.OpaqueLoginChallenge, error)
	OpaqueLoginFinish(context.Context, web.OpaqueLoginFinish) (web.OpaqueLoginResult, web.Auth, error)
}

type BrowserSecretsApplication interface {
	ExecuteWeb(context.Context, string, string, domain.Request) ([]domain.Event, error)
}

type webHandler struct {
	app    WebApplication
	opaque OpaqueWebApplication
}

func registerWeb(mux *http.ServeMux, s Application) {
	app, _ := s.(WebApplication)
	opaque, _ := s.(OpaqueWebApplication)
	h := &webHandler{app: app, opaque: opaque}
	mux.HandleFunc("GET /{$}", h.root)
	mux.HandleFunc("GET /login", h.loginPage)
	mux.HandleFunc("POST /api/opaque/registration/start", h.opaqueRegistrationStart)
	mux.HandleFunc("POST /api/opaque/registration/finish", h.opaqueRegistrationFinish)
	mux.HandleFunc("POST /api/opaque/login/start", h.opaqueLoginStart)
	mux.HandleFunc("POST /api/opaque/login/finish", h.opaqueLoginFinish)
	mux.HandleFunc("POST /api/projects/{slug}/secrets", h.projectSecrets)
	mux.HandleFunc("GET /setup", h.setupPage)
	mux.HandleFunc("POST /logout", h.logout)
	mux.HandleFunc("POST /projects", h.createProject)
	mux.HandleFunc("GET /projects/{slug}", h.projectPage)
	mux.HandleFunc("POST /projects/{slug}/secret-access-request", h.requestSecretAccess)
	mux.HandleFunc("POST /projects/{slug}/invite", h.invite)
	mux.HandleFunc("POST /projects/{slug}/update", h.updateProject)
	mux.HandleFunc("GET /invite/{code}", h.invitePage)
	mux.HandleFunc("POST /invite/{code}", h.acceptInvite)
}

func (h *webHandler) ready(w http.ResponseWriter) bool {
	if h.app == nil {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		return false
	}
	return true
}

func writePage(w http.ResponseWriter, status int, data pageData) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func (h *webHandler) errorPage(w http.ResponseWriter, status int, title, message string) {
	writePage(w, status, pageData{View: "error", Title: title, Error: message})
}
