# Frontend

The browser workspace runs in its own Node 24 process. Its pinned npm dependencies bundle browser crypto and UI code at image build time. The API supplies authorized presentation metadata over HTTP. The CLI owns offline reports.

For standalone development, run the following inside `sealr-frontend/` with Node 24. Point the origin at a trusted API. The server listens on port 8080. Use the HTTP scheme only on an isolated development machine.

```sh
node --test
SEALR_API_ORIGIN=http://127.0.0.1:8081 SEALR_PUBLIC_SCHEME=http node server.mjs
```

`GET /healthz` checks the frontend alone. `GET /ready` checks API readiness. The service starts without an API connection. Forms and workspace pages require the API.

## Service boundary

Run the [Compose stack](deployment.md#service-split) and open the same public origin used by the CLI. [The frontend handler](../sealr-frontend/server.mjs) serves embedded assets locally and forwards browser forms, cookies and the public Host to the configured API. It preserves redirects, status codes and Set-Cookie headers. The API checks permissions before returning a [page model](../sealr-backend/internal/transport/httpapi/page.go). The frontend derives initials and invitation input IDs, escapes the model into HTML and sets page security headers. Use additive changes to keep the HTTP contract compatible across independent rollouts.

The frontend needs no database access. Treat it as trusted for form credentials, CSRF tokens, sessions, user metadata and invitation links in transit. Keep request bodies and cookies out of logs. Invalid service configuration stops startup. An unreachable API or malformed or oversized page model (over 8 MiB) returns 502. CSS and JavaScript remain available during an API outage.

Frontend stdout logs incoming method, safe route template, response status, and duration. It does not log query strings, request bodies, cookies, or invitation codes. Follow frontend and API logs with `docker compose -f deployment/compose.prod.yaml logs -f frontend api`.

## Browser workspace

The workspace implements the account, project, and invitation flow from [CONCEPTS.md](../CONCEPTS.md). Pages are server-rendered HTML. Each project uses an accessible Secrets/Members tab set; Secrets opens by default, Members is a separate panel, and arrow keys switch tabs. Presentation is split from the render API:

| Path | Responsibility |
| --- | --- |
| `sealr-frontend/templates/html.mjs` | Escapes dynamic text and quoted attributes and renders the hidden CSRF input. |
| `sealr-frontend/templates/layout.mjs` | Document shell, primary navigation, account menu, and alerts. |
| `sealr-frontend/templates/pages.mjs` | One template per view: setup, login, home, project, invitation, and error. |
| `sealr-frontend/src/styles/` | Design tokens, base rules, layout, and components. Files are bundled in name order. |
| `sealr-frontend/src/main.js` | Feature orchestrator: imports and initializes shared, auth, account, and project behaviors. |
| `sealr-frontend/src/shared/` | Clipboard, action menus, form confirmations, and browser cryptography shared by features. |
| `sealr-frontend/src/features/` | Feature modules: `auth` (OPAQUE signup/login), `account` (password rotation), and `projects` (list, manage, members, tabs, and secrets with secret list/history). |
| `sealr-frontend/templates/features/` | Feature templates for auth, account, and projects; `templates/pages.mjs` composes the views. |
| `sealr-frontend/server.mjs` | Bundles those files for `GET /assets/app.css` and `GET /assets/app.js`. |

The Content-Security-Policy allows same-origin fetches and scripts, plus the `wasm-unsafe-eval` source required by the OPAQUE WebAssembly implementation; it does not allow JavaScript `unsafe-eval`. Styles remain same-origin. Pages contain no inline styles or scripts, and no remote assets are loaded. The offline report remains a separate self-contained document because it is opened as a file.

| Route | Purpose |
| --- | --- |
| `GET /` | Shows the one-time setup page while no account exists, the login page when signed out, or the project home when signed in. |
| `POST /api/opaque/registration/start`, `/finish` | Creates the first super-admin account or an invited account through OPAQUE. The master key authorizes first signup only. |
| `GET /login`, `POST /api/opaque/login/start`, `/finish` | Email and password authentication through OPAQUE; raw passwords are not sent to the API. |
| `POST /api/projects/{slug}/secrets` | Reads or appends signed v2 events after matching the signing identity to the authenticated account and current workspace membership. |
| `POST /logout` | Deletes the current session and clears the cookie. |
| `GET /` home / `POST /projects` | Lists all active projects for super admins and assigned projects for members. Creation requires a name; the super admin adds project admins from the project page. |
| `GET /projects/{slug}` | For super admins, shows archive controls, a members list with an Add member button at the top right (accepted members Active, pending invitations Invited), invitation links, and archive (no per-member role changes or removals on this page). Project members see the Secrets and Members tabs. |
| `POST /projects/{slug}/secret-access-request` | A signed-in project member without a current signed key grant creates an idempotent request. Project admins see pending requests in Members; a signed key grant resolves the request. |
| `POST /api/projects/{slug}/secrets` | Carries signed role-change and member-removal events. The API commits the event and workspace membership change atomically; removal includes key rotation and snapshot re-encryption. |
| `POST /projects/{slug}/invite` | Project admins and super admins create a pending invite for an email and role. The page displays a copyable join link. |
| `GET /account/password` | Shows the signed-in account's password rotation form. Completing it rotates the OPAQUE credential, re-encrypts the browser identity bundle, and signs out other sessions. |
| `GET /invite/{code}` | Shows the locked invited email and code. Invitee signup uses OPAQUE; signed-in invitees matching the email accept the invitation. |
| `POST /invite/{code}` | Accepts the invitation for the matching signed-in account. |
| `GET /assets/app.css` | Serves the bundled workspace stylesheet. |
| `GET /assets/app.js` | Serves the bundled workspace script. |

The top-right user menu shows the account name and email and logout. The project header shows breadcrumbs, project name, a copyable slug and project role. The Secrets toolbar groups the environment picker, key search, History, + Env, and + Add above the Key, Value, Last updated, and Actions columns. Environment selection switches the encrypted snapshot; key search filters the visible list without contacting the API. Project admins and editors can add environments and add, edit, or restore secrets. Super admins can list, create, and archive projects, and rotate their account password from the user menu. Both APIs deny access to signed secret history and operations for super admin identities, including legacy project memberships. Saving encrypts the complete selected-environment snapshot in the browser and appends a signed event. The History button opens signed history with client-side previews and restore actions. For a project with secret history, the page shows the restricted row as soon as it loads when the member lacks a key grant. The member can submit one access request and see its pending status. Project admins see pending requests in the Members tab and can grant a key there; the request resolves atomically with the signed grant event. Request records contain only project/account metadata. Member identity details and member actions, including role changes, removal, invitation status, and granting an encrypted project-key envelope, stay in the Members tab. The frontend receives public identities and encrypted ciphertext from the API. Plaintext values exist in the signed-in browser while displayed or edited; they are never sent to the API without client-side encryption.

### Project administration

Creating a project stores only its name and slug in one transaction; the creator gets no membership and no initial invitation. The super admin opens the project, sees the members list with an Add member button at the top right and pending invitations, and invites a member (default Admin) by email. The invitee opens the link or signs in and accepts. The project can be archived, which hides it from lists and direct access. Previously archived projects remain archived.

Apply migration `workspace/004_initial_admin_invitation` before starting the updated API. The legacy initial-admin invitation column remains for existing rows; new projects do not create one. Before upgrading an existing instance, verify an ordinary project admin already holds a working project key for each project with encrypted history. If the super admin is the only keyholder, use the previous release to invite a separate project admin, grant that account a key, and verify that account can open the existing secrets before upgrading. The server cannot recover client keys. API access revocation cannot erase secrets or keys previously exported by a client.

Forms use an `HttpOnly` CSRF cookie paired with a hidden token field. The session cookie is `HttpOnly`, `SameSite=Lax`, and marked `Secure` when the request arrives over HTTPS (the frontend sets the forwarded scheme from deployment configuration).

## Offline reports

The Go template in `sealr-cli/internal/report/dashboard.html` also renders the private project report generated by `sealr dashboard PROJECT NEW_FILE.html`. The CLI verifies the signed log and current membership before rendering. Reports are available to owners, editors, and readers.

The report follows the dashboard concepts of the [previous prototype](concepts.md#browser-experience): a summary of members and revisions, environment cards with latest snapshot prefixes and revision counts, a role-badged member list, and signed history labelled as creation, grants, removals, or environment updates. Expand an entry to inspect the complete member ID, author, environments, or event hash. Use the full checkpoint for trust decisions after independent confirmation.

Reports contain no dotenv values, ciphertext, keys for decryption, remote assets, or scripts. Protect project names and public member IDs. Reports are static and can be edited after export. Regenerate from the CLI to recheck the history. Removing a user cannot erase an exported report.

## Verification

Run `make test-frontend` for escaping, OPAQUE form rendering, `TestProjectShowsSecretTableFiltersAndDialogActions`, `super admin project page contains settings and the initial invitation only`, `restricted secrets render an access request or a pending status in the table`, same-origin assets, and action visibility. `secret key search filters case-insensitively and sorts keys` covers the key-filter behavior. `TestPostgres` / `testOpaqueWorkspaceSignupLogin` covers member requests, admin visibility, rejection when a grant already exists, and request resolution during a signed key grant. Run `tests/opaque-postgres.sh` for isolated live database coverage. `tests/browser-secrets.sh` drives live browser signup/login and encrypted secret read/write in the Compose integration scripts.
