package app

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/bytemare/opaque"
	"sealr/backend/internal/modules/accounts/api"
	"sealr/backend/internal/modules/audit/api"
	"sealr/backend/internal/modules/authentication/api"
	identityregistry "sealr/backend/internal/modules/identity/api"
	"sealr/backend/internal/platform/database"
	keys "sealr/backend/internal/testkit"
	protocolidentity "sealr/backend/protocol/identity"
	"sealr/backend/protocol/projects"
	"sealr/backend/protocol/web"
)

func TestPostgres(t *testing.T) {
	path := os.Getenv("SEALR_TEST_DSN_FILE")
	if path == "" {
		t.Skip("requires isolated test database")
	}
	dsn, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("postgres", strings.TrimSpace(string(dsn)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	store := application{db: db}
	ctx := context.Background()
	// The isolated test database has no deployment role bootstrap. Create the
	// same runtime role before migrations so their grants are exercised.
	if _, err = db.ExecContext(ctx, `DO $$ BEGIN
 IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname='sealr') THEN
  CREATE ROLE sealr NOLOGIN;
 END IF;
END $$`); err != nil {
		t.Fatal(err)
	}
	generate := func() *keys.Keys {
		k, err := keys.Generate()
		if err != nil {
			t.Fatal(err)
		}
		if err = identityregistry.SetEnabled(ctx, db, k.ID(), true); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := identityregistry.SetEnabled(ctx, db, k.ID(), false); err != nil {
				t.Error(err)
			}
		})
		return k
	}

	if err = store.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	// Account enrollment runs as the restricted API role. Verify the new
	// principal write grants work for both the first insert and an upsert.
	enrollmentKey, err := keys.Generate()
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.ExecContext(ctx, `SET LOCAL ROLE sealr`); err != nil {
		t.Fatal(err)
	}
	if err = identityregistry.In(tx).Enable(ctx, enrollmentKey.ID()); err != nil {
		t.Fatal(err)
	}
	if err = identityregistry.In(tx).Enable(ctx, enrollmentKey.ID()); err != nil {
		t.Fatal(err)
	}
	if err = tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	verifyOpaqueResetMigration(t, ctx, db)
	// Changing an applied step must abort all steps in this migration transaction.
	err = database.Migrate(ctx, db, database.Migration{Name: "test/rollback", SQL: "SELECT 1"}, database.Migration{Name: "identity/001_init", SQL: "SELECT 2"})
	if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("unexpected migration outcome: %v", err)
	}
	var count int
	if err = db.QueryRowContext(ctx, "SELECT count(*) FROM sealr_migrations WHERE name='test/rollback'").Scan(&count); err != nil || count != 0 {
		t.Fatalf("migration not atomic: %d %v", count, err)
	}
	owner, other := generate(), generate()
	name := "test-" + owner.ID()[:20]
	genesis := projects.Event{Project: name, Target: owner.ID(), Role: projects.Owner}
	genesis.Sign(owner)
	req := projects.Signed(owner, name, &genesis)
	if _, err = store.Execute(ctx, req); err != nil {
		t.Fatal(err)
	}
	if err = store.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err = store.Execute(ctx, req); !errors.Is(err, projects.ErrDenied) {
		t.Fatal("nonce reused")
	}
	denied := projects.Signed(other, name, nil)
	if _, err = store.Execute(ctx, denied); !errors.Is(err, projects.ErrDenied) {
		t.Fatal("nonmember read")
	}
	grant := projects.Event{Project: name, Parent: genesis.ID(), Target: other.ID(), Role: projects.Reader}
	grant.Sign(owner)
	if _, err = store.Execute(ctx, projects.Signed(owner, name, &grant)); err != nil {
		t.Fatal(err)
	}
	if _, err = store.Execute(ctx, denied); !errors.Is(err, projects.ErrDenied) {
		t.Fatal("previously denied request replayed after grant")
	}

	makeWrite := func(k *keys.Keys) projects.Request {
		data, err := keys.Encrypt([]byte("A=test"), owner, other)
		if err != nil {
			t.Fatal(err)
		}
		e := projects.Event{Project: name, Parent: grant.ID(), Files: map[string][]byte{"development": data}}
		e.Sign(k)
		return projects.Signed(k, name, &e)
	}
	if _, err = store.Execute(ctx, makeWrite(other)); !errors.Is(err, projects.ErrDenied) {
		t.Fatal("reader wrote through API")
	}
	results := make(chan error, 2)
	start := make(chan struct{})
	for range 2 {
		r := makeWrite(owner)
		go func() { <-start; _, err := store.Execute(ctx, r); results <- err }()
	}
	close(start)
	a, b := <-results, <-results
	if !(a == nil && errors.Is(b, projects.ErrConflict) || b == nil && errors.Is(a, projects.ErrConflict)) {
		t.Fatalf("want one conflict, got %v %v", a, b)
	}
	log, err := store.Execute(ctx, projects.Signed(other, name, nil))
	if err != nil || len(log) != 3 {
		t.Fatalf("history length %d, error %v", len(log), err)
	}

	recorder := audit.NewRecorder(db, io.Discard)
	recorder.Access(owner.ID(), name, true, 200)
	var auditCount int
	if err = db.QueryRowContext(ctx, "SELECT count(*) FROM audit_log WHERE actor=$1 AND project=$2", owner.ID(), name).Scan(&auditCount); err != nil || auditCount != 1 {
		t.Fatalf("audit rows %d, error %v", auditCount, err)
	}
	if _, err = db.ExecContext(ctx, "UPDATE audit_log SET status=0 WHERE actor=$1", owner.ID()); err == nil {
		t.Fatal("audit log update allowed")
	}
	if err = store.Ready(ctx); err != nil {
		t.Fatal(err)
	}
	testOpaqueWorkspaceSignupLogin(t, ctx, db)
	testProjectAdminAndArchive(t, ctx, db, store)
}

func verifyOpaqueResetMigration(t *testing.T, ctx context.Context, db *sql.DB) {
	t.Helper()
	if _, err := db.ExecContext(ctx, `INSERT INTO web_users(id,name,email,password_hash,role) VALUES('legacy-user','Legacy','legacy@example.test','old-hash','user');
INSERT INTO web_sessions(token_hash,user_id,csrf_token,expires_at) VALUES(decode('01','hex'),'legacy-user','legacy-csrf',now()+interval '1 hour');
INSERT INTO web_projects(id,name,slug,created_by) VALUES('legacy-project','Legacy project','legacy-project','legacy-user');
INSERT INTO web_members(project_id,user_id,role) VALUES('legacy-project','legacy-user','admin');
INSERT INTO web_invitations(id,project_id,email,role,code,invited_by) VALUES('legacy-invite','legacy-project','invite@example.test','viewer','legacy-code','legacy-user');
INSERT INTO events(project,seq,body) VALUES('legacy-project',1,'legacy secret history');
INSERT INTO principals(id,enabled) VALUES('legacy-principal',TRUE);
INSERT INTO requests(nonce,expires) VALUES('legacy-nonce',1);
INSERT INTO audit_log(actor,project,write,status) VALUES('legacy-user','legacy-project',TRUE,200);`); err != nil {
		t.Fatal(err)
	}
	reset := database.TransitionMigration()
	reset.Name = "test/opaque_identity_reset_once"
	if err := database.Migrate(ctx, db, reset); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"web_users", "web_sessions", "web_projects", "web_members", "web_invitations", "events", "principals", "requests", "audit_log"} {
		var count int
		if err := db.QueryRowContext(ctx, "SELECT count(*) FROM "+table).Scan(&count); err != nil || count != 0 {
			t.Fatalf("transition did not clear %s: count=%d err=%v", table, count, err)
		}
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO web_users(id,name,email,password_hash,role) VALUES('new-user','New','new@example.test','opaque','user')`); err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(ctx, db, reset); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM web_users WHERE id='new-user'").Scan(&count); err != nil || count != 1 {
		t.Fatalf("one-time transition ran again: count=%d err=%v", count, err)
	}
	if _, err := db.ExecContext(ctx, "DELETE FROM web_users WHERE id='new-user'"); err != nil {
		t.Fatal(err)
	}
}

func testProjectAdminAndArchive(t *testing.T, ctx context.Context, db *sql.DB, store application) {
	t.Helper()
	superID, err := accounts.NewID()
	if err != nil {
		t.Fatal(err)
	}
	normalID, err := accounts.NewID()
	if err != nil {
		t.Fatal(err)
	}
	hash, err := accounts.HashPassword("synthetic-admin-password")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO web_users(id,name,email,password_hash,role) VALUES($1,$2,$3,$4,$5)`,
		superID, "Archive Admin", "archive-admin@example.test", hash, web.RoleSuperAdmin); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO web_users(id,name,email,password_hash,role) VALUES($1,$2,$3,$4,$5)`,
		normalID, "Archive Normal", "archive-normal@example.test", hash, web.RoleUser); err != nil {
		t.Fatal(err)
	}
	project, err := store.CreateProject(ctx, superID, "Archive me")
	if err != nil {
		t.Fatal(err)
	}
	invitation, err := store.Invite(ctx, superID, project.Slug, "archive-admin@example.test", web.ProjectAdmin)
	if err != nil {
		t.Fatalf("super admin invite: %v", err)
	}
	if invitation.Role != web.ProjectAdmin {
		t.Fatalf("invite role = %q, want admin", invitation.Role)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO web_members(project_id,user_id,role) VALUES($1,$2,$3)`,
		project.ID, normalID, web.ProjectAdmin); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), "DELETE FROM web_key_requests WHERE project_id=$1", project.ID)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM web_invitations WHERE project_id=$1", project.ID)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM web_members WHERE project_id=$1", project.ID)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM web_projects WHERE id=$1", project.ID)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM web_sessions WHERE user_id IN ($1,$2)", superID, normalID)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM web_users WHERE id IN ($1,$2)", superID, normalID)
	})

	admin, err := store.AdminProject(ctx, superID, project.Slug)
	if err != nil {
		t.Fatal(err)
	}
	if len(admin.Members) != 0 || len(admin.Invitations) != 1 || admin.Invitations[0].Email != "archive-admin@example.test" {
		t.Fatalf("admin view members=%d invitations=%d, want one pending invitation", len(admin.Members), len(admin.Invitations))
	}
	if err := store.ArchiveProject(ctx, normalID, project.Slug); !errors.Is(err, web.ErrForbidden) {
		t.Fatalf("normal user archive error = %v, want forbidden", err)
	}
	if err := store.ArchiveProject(ctx, superID, project.Slug); err != nil {
		t.Fatalf("super admin archive: %v", err)
	}
	if _, err := store.AdminProject(ctx, superID, project.Slug); !errors.Is(err, web.ErrNotFound) {
		t.Fatalf("archived project admin view error = %v, want not found", err)
	}
	summaries, err := store.Projects(ctx, superID)
	if err != nil {
		t.Fatal(err)
	}
	for _, summary := range summaries {
		if summary.Slug == project.Slug {
			t.Fatalf("archived project still listed: %s", project.Slug)
		}
	}
	if _, err := store.Project(ctx, superID, project.Slug); !errors.Is(err, web.ErrForbidden) {
		t.Fatalf("super admin regular project view after archive = %v, want forbidden", err)
	}
}

func testOpaqueWorkspaceSignupLogin(t *testing.T, ctx context.Context, db *sql.DB) {
	t.Helper()
	store := application{db: db}
	t.Setenv("SEALR_MASTER_KEY", "synthetic-opaque-master-key")
	usersExist, err := accounts.HasUsers(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	var super accounts.Account
	if usersExist {
		err = db.QueryRowContext(ctx, "SELECT id,name,email,role,password_hash FROM web_users WHERE role=$1 LIMIT 1", web.RoleSuperAdmin).
			Scan(&super.ID, &super.Name, &super.Email, &super.Role, &super.PasswordHash)
		if err != nil {
			t.Fatal(err)
		}
	} else {
		id, err := accounts.NewID()
		if err != nil {
			t.Fatal(err)
		}
		hash, err := accounts.HashPassword("synthetic-legacy-fixture-password")
		if err != nil {
			t.Fatal(err)
		}
		super = accounts.Account{ID: id, Name: "Synthetic Admin", Email: "opaque-admin@example.test", Role: web.RoleSuperAdmin, PasswordHash: hash}
		if _, err := db.ExecContext(ctx, `INSERT INTO web_users(id,name,email,password_hash,role) VALUES($1,$2,$3,$4,$5)`, super.ID, super.Name, super.Email, super.PasswordHash, super.Role); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_, _ = db.ExecContext(context.Background(), "DELETE FROM web_sessions WHERE user_id=$1", super.ID)
			_, _ = db.ExecContext(context.Background(), "DELETE FROM web_users WHERE id=$1", super.ID)
		})
	}
	newEmail := "opaque-member@example.test"
	removedEmail := "opaque-removed@example.test"
	project, err := store.CreateProject(ctx, super.ID, "Opaque test project")
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	invitation, err := store.Invite(ctx, super.ID, project.Slug, newEmail, web.ProjectAdmin)
	if err != nil {
		t.Fatalf("super admin invite: %v", err)
	}
	if invitation.Role != web.ProjectAdmin {
		t.Fatalf("super admin invite role = %q, want admin", invitation.Role)
	}
	admin, err := store.AdminProject(ctx, super.ID, project.Slug)
	if err != nil {
		t.Fatal(err)
	}
	if len(admin.Members) != 0 || len(admin.Invitations) != 1 || admin.Invitations[0].Email != newEmail {
		t.Fatalf("admin view missing pending invitation: members=%d invitations=%d", len(admin.Members), len(admin.Invitations))
	}
	summaries, err := store.Projects(ctx, super.ID)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, summary := range summaries {
		if summary.Slug == project.Slug {
			found = true
			if summary.Role != "" {
				t.Fatal("project creation gave the super admin a membership")
			}
			break
		}
	}
	if !found {
		t.Fatal("super admin cannot list the project without a membership")
	}
	if _, err := store.Project(ctx, super.ID, project.Slug); !errors.Is(err, web.ErrForbidden) {
		t.Fatalf("super admin can see project workspace: %v", err)
	}
	if _, err := store.Invite(ctx, super.ID, project.Slug, "other@example.test", web.ProjectAdmin); !errors.Is(err, web.ErrForbidden) {
		t.Fatalf("super admin can invite members: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), "DELETE FROM web_sessions WHERE user_id IN (SELECT id FROM web_users WHERE email=$1)", newEmail)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM web_users WHERE email=$1", removedEmail)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM web_invitations WHERE id=$1", invitation.ID)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM web_members WHERE project_id=$1", project.ID)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM web_projects WHERE id=$1", project.ID)
		_, _ = db.ExecContext(context.Background(), "DELETE FROM web_users WHERE email=$1", newEmail)
	})

	exchange, err := authentication.NewOpaqueExchange(func() string {
		setup, e := authentication.GenerateOpaqueSetup()
		if e != nil {
			t.Fatal(e)
		}
		return setup
	}())
	if err != nil {
		t.Fatal(err)
	}
	store.opaque = exchange
	configuration := opaque.DefaultConfiguration()
	client, err := configuration.Client()
	if err != nil {
		t.Fatal(err)
	}
	const password = "synthetic-new-member-password"
	registration, err := client.RegistrationInit([]byte(password))
	if err != nil {
		t.Fatal(err)
	}
	challenge, err := store.OpaqueRegistrationStart(ctx, web.OpaqueRegistrationStart{
		Email: newEmail, Name: "Synthetic Editor", InviteCode: invitation.Code, Request: registration.Serialize(),
	})
	if err != nil {
		t.Fatalf("start OPAQUE registration: %v", err)
	}
	deserializer, err := configuration.Deserializer()
	if err != nil {
		t.Fatal(err)
	}
	registrationResponse, err := deserializer.RegistrationResponse(challenge.Response)
	if err != nil {
		t.Fatal(err)
	}
	registrationRecord, exportKey, err := client.RegistrationFinalize(registrationResponse, []byte(newEmail), []byte("sealr"))
	if err != nil {
		t.Fatal(err)
	}
	publicIdentity, err := keys.Generate()
	if err != nil {
		t.Fatal(err)
	}
	identityBundle, err := protocolidentity.EncryptBundle(exportKey, challenge.AccountID, []byte("synthetic-browser-identity"))
	if err != nil {
		t.Fatal(err)
	}
	created, memberAuth, err := store.OpaqueRegistrationFinish(ctx, web.OpaqueRegistrationFinish{
		AccountID: challenge.AccountID, Email: newEmail, Name: "Synthetic Editor", InviteCode: invitation.Code,
		IdentityID: publicIdentity.ID(), Record: registrationRecord.Serialize(), EncryptedIdentity: identityBundle,
	})
	if err != nil || created.User.Role != web.RoleUser || memberAuth.Token == "" {
		t.Fatalf("finish OPAQUE invitation signup: %+v %v", created, err)
	}

	admin, err = store.AdminProject(ctx, super.ID, project.Slug)
	if err != nil {
		t.Fatal(err)
	}
	memberFound := false
	for _, member := range admin.Members {
		if member.UserID == created.User.ID {
			memberFound = true
		}
	}
	if !memberFound {
		t.Fatal("accepted invitation did not add the project member")
	}

	loginClient, err := configuration.Client()
	if err != nil {
		t.Fatal(err)
	}
	ke1, err := loginClient.GenerateKE1([]byte(password))
	if err != nil {
		t.Fatal(err)
	}
	loginChallenge, err := store.OpaqueLoginStart(ctx, web.OpaqueLoginStart{Email: newEmail, Request: ke1.Serialize()})
	if err != nil {
		t.Fatal(err)
	}
	ke2, err := deserializer.KE2(loginChallenge.Response)
	if err != nil {
		t.Fatal(err)
	}
	ke3, _, loginExportKey, err := loginClient.GenerateKE3(ke2, []byte(newEmail), []byte("sealr"))
	if err != nil {
		t.Fatal(err)
	}
	loggedIn, _, err := store.OpaqueLoginFinish(ctx, web.OpaqueLoginFinish{Token: loginChallenge.Token, Request: ke3.Serialize()})
	if err != nil || loggedIn.User.ID != created.User.ID || loggedIn.IdentityID != publicIdentity.ID() {
		t.Fatalf("opaque login failed: %+v %v", loggedIn, err)
	}
	if !bytes.Equal(exportKey, loginExportKey) {
		t.Fatal("OPAQUE export key changed between registration and login")
	}
	opened, err := protocolidentity.DecryptBundle(loginExportKey, loggedIn.User.ID, loggedIn.EncryptedIdentity)
	if err != nil || string(opened) != "synthetic-browser-identity" {
		t.Fatal("client identity bundle did not decrypt")
	}
	projectKey := bytes.Repeat([]byte{0x57}, projects.ProjectKeySize)
	envelope, err := projects.WrapProjectKey(project.Slug, publicIdentity.ID(), projectKey)
	if err != nil {
		t.Fatal(err)
	}
	create := projects.Event{Project: project.Slug, Version: 2, Time: time.Now().Unix(), Kind: projects.CreateKind,
		Target: publicIdentity.ID(), Role: projects.Admin, Files: map[string][]byte{},
		KeyGrants: []projects.KeyGrant{{Member: publicIdentity.ID(), Envelope: envelope}}}
	create.Sign(publicIdentity)
	createdEvents, err := store.ExecuteWeb(ctx, memberAuth.Token, project.Slug, projects.SignedV2(publicIdentity, project.Slug, &create))
	if err != nil || len(createdEvents) != 1 {
		t.Fatalf("browser account could not create project key grant: %v", err)
	}
	marker := []byte("SYNTHETIC_BROWSER_SECRET_MARKER")
	ciphertext, err := projects.EncryptSnapshot(projectKey, project.Slug, "development", marker)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := projects.Event{Project: project.Slug, Parent: create.ID(), Author: publicIdentity.ID(), Version: 2,
		Time: time.Now().Unix(), Kind: projects.SnapshotKind, Environment: "development", Files: map[string][]byte{"development": ciphertext}}
	snapshot.Sign(publicIdentity)
	stored, err := store.ExecuteWeb(ctx, memberAuth.Token, project.Slug, projects.SignedV2(publicIdentity, project.Slug, &snapshot))
	if err != nil || len(stored) != 2 {
		t.Fatalf("browser account could not save a secret snapshot: %v", err)
	}
	openedSecret, err := projects.DecryptSnapshot(projectKey, project.Slug, "development", stored[1].Files["development"])
	if err != nil || !bytes.Equal(openedSecret, marker) {
		t.Fatalf("stored secret snapshot did not decrypt: %v", err)
	}
	var eventBody []byte
	if err := db.QueryRowContext(ctx, "SELECT body FROM events WHERE project=$1 AND seq=2", project.Slug).Scan(&eventBody); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(eventBody, marker) {
		t.Fatal("plaintext synthetic secret was stored in the event log")
	}

	t.Run("password rotation", func(t *testing.T) {
		newPassword := "synthetic-rotated-password"
		currentClient, err := configuration.Client()
		if err != nil {
			t.Fatal(err)
		}
		ke1, err := currentClient.GenerateKE1([]byte("synthetic-new-member-password"))
		if err != nil {
			t.Fatal(err)
		}
		newClient, err := configuration.Client()
		if err != nil {
			t.Fatal(err)
		}
		registrationInit, err := newClient.RegistrationInit([]byte(newPassword))
		if err != nil {
			t.Fatal(err)
		}
		challenge, err := store.PasswordChangeStart(ctx, created.User.ID, web.PasswordChangeStart{
			CurrentLoginRequest:    ke1.Serialize(),
			NewRegistrationRequest: registrationInit.Serialize(),
		})
		if err != nil {
			t.Fatalf("start password change: %v", err)
		}
		deserializer, err := configuration.Deserializer()
		if err != nil {
			t.Fatal(err)
		}
		ke2, err := deserializer.KE2(challenge.LoginResponse)
		if err != nil {
			t.Fatal(err)
		}
		ke3, _, _, err := currentClient.GenerateKE3(ke2, []byte("opaque-member@example.test"), []byte("sealr"))
		if err != nil {
			t.Fatal(err)
		}
		registrationResponse, err := deserializer.RegistrationResponse(challenge.RegistrationResponse)
		if err != nil {
			t.Fatal(err)
		}
		registrationRecord, newExportKey, err := newClient.RegistrationFinalize(registrationResponse,
			[]byte("opaque-member@example.test"), []byte("sealr"))
		if err != nil {
			t.Fatal(err)
		}
		rotatedBundle, err := protocolidentity.EncryptBundle(newExportKey, created.User.ID, []byte("rotated-identity"))
		if err != nil {
			t.Fatal(err)
		}
		if err := store.PasswordChangeFinish(ctx, created.User.ID, memberAuth.Token, web.PasswordChangeFinish{
			LoginToken:         challenge.LoginToken,
			LoginFinishRequest: ke3.Serialize(),
			RegistrationRecord: registrationRecord.Serialize(),
			EncryptedIdentity:  rotatedBundle,
		}); err != nil {
			t.Fatalf("finish password change: %v", err)
		}

		loginClient, err := configuration.Client()
		if err != nil {
			t.Fatal(err)
		}
		ke1New, err := loginClient.GenerateKE1([]byte(newPassword))
		if err != nil {
			t.Fatal(err)
		}
		loginChallenge, err := store.OpaqueLoginStart(ctx, web.OpaqueLoginStart{
			Email: "opaque-member@example.test", Request: ke1New.Serialize(),
		})
		if err != nil {
			t.Fatal(err)
		}
		ke2New, err := deserializer.KE2(loginChallenge.Response)
		if err != nil {
			t.Fatal(err)
		}
		ke3New, _, newLoginExportKey, err := loginClient.GenerateKE3(ke2New, []byte("opaque-member@example.test"), []byte("sealr"))
		if err != nil {
			t.Fatal(err)
		}
		loggedIn, _, err := store.OpaqueLoginFinish(ctx, web.OpaqueLoginFinish{
			Token: loginChallenge.Token, Request: ke3New.Serialize(),
		})
		if err != nil || loggedIn.User.ID != created.User.ID {
			t.Fatalf("login with rotated password failed: %+v %v", loggedIn, err)
		}
		opened, err := protocolidentity.DecryptBundle(newLoginExportKey, loggedIn.User.ID, loggedIn.EncryptedIdentity)
		if err != nil || string(opened) != "rotated-identity" {
			t.Fatalf("rotated identity did not decrypt: %v %q", err, opened)
		}

		oldClient, err := configuration.Client()
		if err != nil {
			t.Fatal(err)
		}
		ke1Old, err := oldClient.GenerateKE1([]byte("synthetic-new-member-password"))
		if err != nil {
			t.Fatal(err)
		}
		oldChallenge, err := store.OpaqueLoginStart(ctx, web.OpaqueLoginStart{
			Email: "opaque-member@example.test", Request: ke1Old.Serialize(),
		})
		if err != nil {
			t.Fatal(err)
		}
		ke2Old, err := deserializer.KE2(oldChallenge.Response)
		if err != nil {
			t.Fatal(err)
		}
		ke3Old, _, _, err := oldClient.GenerateKE3(ke2Old, []byte("opaque-member@example.test"), []byte("sealr"))
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := store.OpaqueLoginFinish(ctx, web.OpaqueLoginFinish{
			Token: oldChallenge.Token, Request: ke3Old.Serialize(),
		}); err == nil {
			t.Fatal("old password still works after rotation")
		}
	})

	t.Run("super admin cannot access secret history or write snapshots", func(t *testing.T) {
		if _, err := db.ExecContext(ctx, "UPDATE web_users SET role=$1 WHERE id=$2", web.RoleSuperAdmin, created.User.ID); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if _, err := db.ExecContext(ctx, "UPDATE web_users SET role=$1 WHERE id=$2", web.RoleUser, created.User.ID); err != nil {
				t.Error(err)
			}
		})
		if _, err := store.ExecuteWeb(ctx, memberAuth.Token, project.Slug, projects.SignedV2(publicIdentity, project.Slug, nil)); !errors.Is(err, web.ErrForbidden) {
			t.Fatalf("super admin browser read was not denied: %v", err)
		}
		if _, err := store.Execute(ctx, projects.SignedV2(publicIdentity, project.Slug, nil)); !errors.Is(err, projects.ErrDenied) {
			t.Fatalf("super admin CLI read was not denied: %v", err)
		}

		for environment, value := range map[string]string{"development": `{"TEST":"updated"}`, "staging": "{}"} {
			ciphertext, err := projects.EncryptSnapshot(projectKey, project.Slug, environment, []byte(value))
			if err != nil {
				t.Fatal(err)
			}
			event := projects.Event{Project: project.Slug, Parent: snapshot.ID(), Version: 2,
				Time: time.Now().Unix(), Kind: projects.SnapshotKind, Environment: environment,
				Files: map[string][]byte{environment: ciphertext}}
			event.Sign(publicIdentity)
			if _, err := store.ExecuteWeb(ctx, memberAuth.Token, project.Slug, projects.SignedV2(publicIdentity, project.Slug, &event)); !errors.Is(err, web.ErrForbidden) {
				t.Fatalf("browser write to %s: expected access denial, got %v", environment, err)
			}
			if _, err := store.Execute(ctx, projects.SignedV2(publicIdentity, project.Slug, &event)); !errors.Is(err, projects.ErrDenied) {
				t.Fatalf("CLI write to %s: expected access denial, got %v", environment, err)
			}
		}
	})

	removedUserID, err := accounts.NewID()
	if err != nil {
		t.Fatal(err)
	}
	removedIdentity, err := keys.Generate()
	if err != nil {
		t.Fatal(err)
	}
	removedPassword, err := accounts.HashPassword("synthetic-removed-member-password")
	if err != nil {
		t.Fatal(err)
	}
	if err := database.Within(ctx, db, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO web_users(id,name,email,password_hash,role,identity_id)
VALUES($1,$2,$3,$4,$5,$6)`, removedUserID, "Synthetic Removed", removedEmail, removedPassword, web.RoleUser, removedIdentity.ID()); err != nil {
			return err
		}
		if err := identityregistry.In(tx).Enable(ctx, removedIdentity.ID()); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO web_members(project_id,user_id,role) VALUES($1,$2,$3)`, project.ID, removedUserID, web.ProjectAdmin)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.RequestSecretAccess(ctx, removedUserID, project.Slug); err != nil {
		t.Fatalf("member without a key grant could not request access: %v", err)
	}
	if err := store.RequestSecretAccess(ctx, created.User.ID, project.Slug); !errors.Is(err, web.ErrConflict) {
		t.Fatalf("member who already has a key grant was allowed to request access: %v", err)
	}
	projectView, err := store.Project(ctx, created.User.ID, project.Slug)
	if err != nil || len(projectView.SecretAccessRequests) != 1 || projectView.SecretAccessRequests[0].UserID != removedUserID {
		t.Fatalf("project admin could not see pending key request: %+v %v", projectView.SecretAccessRequests, err)
	}
	requesterView, err := store.Project(ctx, removedUserID, project.Slug)
	if err != nil || !requesterView.HasSecretHistory || requesterView.HasSecretKeyGrant || !requesterView.AccessRequestPending {
		t.Fatalf("restricted member page model is incorrect: %+v %v", requesterView, err)
	}
	grantEnvelope, err := projects.WrapProjectKey(project.Slug, removedIdentity.ID(), projectKey)
	if err != nil {
		t.Fatal(err)
	}
	grant := projects.Event{Project: project.Slug, Parent: stored[1].ID(), Author: publicIdentity.ID(), Version: 2,
		Time: time.Now().Unix(), Kind: projects.GrantKind, Target: removedIdentity.ID(), Role: projects.Admin,
		Files: map[string][]byte{}, KeyGrants: []projects.KeyGrant{{Member: removedIdentity.ID(), Envelope: grantEnvelope}}}
	grant.Sign(publicIdentity)
	if _, err := store.ExecuteWeb(ctx, memberAuth.Token, project.Slug, projects.SignedV2(publicIdentity, project.Slug, &grant)); err != nil {
		t.Fatalf("grant project access to test member: %v", err)
	}
	projectView, err = store.Project(ctx, created.User.ID, project.Slug)
	if err != nil || len(projectView.SecretAccessRequests) != 0 {
		t.Fatalf("key grant did not resolve the pending request: %+v %v", projectView.SecretAccessRequests, err)
	}
	requesterView, err = store.Project(ctx, removedUserID, project.Slug)
	if err != nil || !requesterView.HasSecretKeyGrant || requesterView.AccessRequestPending {
		t.Fatalf("member page model did not reflect key grant: %+v %v", requesterView, err)
	}
	roleChange := projects.Event{Project: project.Slug, Parent: grant.ID(), Author: publicIdentity.ID(), Version: 2,
		Time: time.Now().Unix(), Kind: projects.RoleKind, Target: removedIdentity.ID(), Role: projects.Editor}
	roleChange.Sign(publicIdentity)
	if _, err := store.ExecuteWeb(ctx, memberAuth.Token, project.Slug, projects.SignedV2(publicIdentity, project.Slug, &roleChange)); err != nil {
		t.Fatalf("append signed role change and workspace update: %v", err)
	}
	var syncedRole string
	if err := db.QueryRowContext(ctx, `SELECT role FROM web_members WHERE project_id=$1 AND user_id=$2`, project.ID, removedUserID).Scan(&syncedRole); err != nil || syncedRole != web.ProjectEditor {
		t.Fatalf("role change did not update workspace membership atomically: role=%q err=%v", syncedRole, err)
	}
	newProjectKey := bytes.Repeat([]byte{0x58}, projects.ProjectKeySize)
	rotatedSnapshot, err := projects.EncryptSnapshot(newProjectKey, project.Slug, "development", marker)
	if err != nil {
		t.Fatal(err)
	}
	ownerEnvelope, err := projects.WrapProjectKey(project.Slug, publicIdentity.ID(), newProjectKey)
	if err != nil {
		t.Fatal(err)
	}
	removal := projects.Event{Project: project.Slug, Parent: roleChange.ID(), Author: publicIdentity.ID(), Version: 2,
		Time: time.Now().Unix(), Kind: projects.RemoveKind, Target: removedIdentity.ID(), Role: projects.Remove,
		Files:     map[string][]byte{"development": rotatedSnapshot},
		KeyGrants: []projects.KeyGrant{{Member: publicIdentity.ID(), Envelope: ownerEnvelope}}}
	removal.Sign(publicIdentity)
	finalEvents, err := store.ExecuteWeb(ctx, memberAuth.Token, project.Slug, projects.SignedV2(publicIdentity, project.Slug, &removal))
	if err != nil {
		t.Fatalf("append signed removal, rotate the key, and revoke workspace membership: %v", err)
	}
	var memberCount int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM web_members WHERE project_id=$1 AND user_id=$2`, project.ID, removedUserID).Scan(&memberCount); err != nil || memberCount != 0 {
		t.Fatalf("removed account still has project membership: count=%d err=%v", memberCount, err)
	}
	finalState, err := projects.Replay(project.Slug, finalEvents, "")
	if err != nil || finalState.Members[removedIdentity.ID()] != "" {
		t.Fatalf("removed account remains in signed project history: %v", err)
	}
}
