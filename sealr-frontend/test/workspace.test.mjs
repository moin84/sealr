import { test } from "node:test";
import assert from "node:assert/strict";
import http from "node:http";
import { once } from "node:events";
import { readFileSync } from "node:fs";
import { render } from "../templates/layout.mjs";
import { createServer, requestRoute } from "../server.mjs";
import { filterSecretEntries } from "../src/features/projects/secrets/secret-list.js";

test("secret key search filters case-insensitively and sorts keys", () => {
  assert.deepEqual(filterSecretEntries({ zToken: "z", API_TOKEN: "a", db_password: "p" }, " token "), [
    ["API_TOKEN", "a"], ["zToken", "z"],
  ]);
  assert.deepEqual(filterSecretEntries({ B: "2", a: "1" }, ""), [["a", "1"], ["B", "2"]]);
});

test("TestWebPagesEscapeData", () => {
  const page = render({
    View: "project", ProjectName: "<script>alert(1)</script>", ProjectSlug: "payments",
    User: { Name: "<b>Alice</b>" }, Members: [{ Name: "<img src=x>" }],
    CanInvite: true, Invitations: [{ Email: '" onfocus="x', Link: "https://example.test/invite/a&b" }]
  });
  assert.doesNotMatch(page, /<script>|<img|<b>|" onfocus="/);
  assert.match(page, /&lt;script&gt;/);
  assert.match(page, /data-copy="invite-link-0"/);
  assert.match(page, /a&amp;b/);
});

test("TestInvitePageShowsLockedFields", () => {
  const page = render({ View: "invite", Invite: { Code: "CODE", Email: "bob@example.com" } });
  assert.match(page, /value="CODE" readonly/);
  assert.match(page, /value="bob@example.com" readonly/);
  assert.match(page, /Create account and join/);
});

test("TestWorkspaceUsesExternalAssets", () => {
  const page = render({ View: "home", CanCreateProject: true, Projects: [{ Name: "Payments", Slug: "payments", Role: "admin" }] });
  assert.match(page, /src="\/assets\/app.js"/);
  assert.match(page, /href="\/assets\/app.css"/);
  assert.doesNotMatch(page, /<script>|<style|style=|https?:\/\//);
  assert.doesNotMatch(render({ View: "home" }), /action="\/projects"/);
  assert.match(page, /class="project-row" data-href="\/projects\/payments" tabindex="0"/);
  assert.doesNotMatch(page, />Open</);
});

test("frontend request logs use templates instead of invite codes", () => {
  assert.equal(requestRoute("POST", "/api/projects/private-slug/secrets?token=hidden"), "/api/projects/{slug}/secrets");
  assert.equal(requestRoute("GET", "/invite/private-invite-code"), "/invite/{code}");
  assert.equal(requestRoute("POST", "/projects/private-slug/secret-access-request?token=hidden"), "/projects/{slug}/secret-access-request");
  assert.equal(requestRoute("POST", "/api/opaque/registration/start"), "/api/opaque/registration/start");
});

test("TestProjectAdminCanRemoveOtherMembers", () => {
  const page = render({ View: "project", ProjectSlug: "alpha", CanRemoveMembers: true,
    Members: [{ UserID: "self", IdentityID: "self-key", Name: "Admin", Email: "admin@example.test", Role: "admin", Self: true },
      { UserID: "member-1", IdentityID: "member-key", Name: "Member", Email: "member@example.test", Role: "editor" }] });
  assert.match(page, /data-secret-role data-target="member-key"/);
  assert.match(page, /data-secret-remove data-target="member-key" data-name="Member"/);
  assert.match(page, /<button class="action-menu-trigger" type="button" aria-label="Actions for Member" aria-expanded="false" aria-controls="member-actions-1">/);
  assert.match(page, /<div class="action-menu-panel" id="member-actions-1" hidden>/);
  assert.match(page, /Save role/);
  assert.match(page, /Remove member/);
  assert.match(page, /name="csrf_token"/);
  assert.doesNotMatch(page, /data-secret-remove data-target="self-key"/);
});

test("super admin project page contains settings, members, invitations, and archive", () => {
  const page = render({ View: "manageProject", User: { Name: "Alex", SuperAdmin: true },
    ProjectName: "Alpha", ProjectSlug: "alpha", CSRF: "synthetic-csrf", CanInvite: true,
    Members: [{ UserID: "u1", Name: "Owner", Email: "owner@example.test", Role: "admin" }],
    Invitations: [{ Email: "new@example.test", Role: "admin", Link: "https://example.test/invite/synthetic" }],
  });
  assert.match(page, /action="\/projects\/alpha\/archive"/);
  assert.match(page, /class="btn btn-danger"/);
  assert.doesNotMatch(page, /action="\/projects\/alpha\/update"|>Update project</);
  assert.match(page, />Active</);
  assert.match(page, />Invited</);
  assert.match(page, /owner@example\.test/);
  assert.match(page, /new@example\.test/);
  assert.match(page, /data-copy="invite-manage-0"/);
  assert.match(page, /id="manageInviteBtn"/);
  assert.match(page, />Add member</);
  assert.match(page, /id="manageInviteModal"/);
  assert.match(page, /action="\/projects\/alpha\/invite"/);
  assert.ok(page.indexOf("manageInviteBtn") < page.indexOf("members-table"));
  assert.doesNotMatch(page, /role="tab"|data-secrets|initial-admin-link|Invite people/);
  assert.doesNotMatch(page, /data-secret-role|data-secret-remove|Update role|Remove member|Add project admin|Update project/);

  const home = render({ View: "home", User: { Name: "Alex", SuperAdmin: true }, CanCreateProject: true,
    Projects: [{ Name: "Alpha", Slug: "alpha", Role: "", Status: "Active", MemberCount: 1 }] });
  assert.match(home, /All projects/);
  assert.match(home, /<th>Actions<\/th>/);
  assert.match(home, /aria-controls="project-actions-0"/);
  assert.match(home, /Archive project/);
  assert.doesNotMatch(home, /name="admin_email"/);

  const memberHome = render({ View: "home", User: { Name: "Alex", SuperAdmin: false }, CanCreateProject: false,
    Projects: [{ Name: "Alpha", Slug: "alpha", Role: "editor", Status: "Active", MemberCount: 1 }] });
  assert.doesNotMatch(memberHome, /<th>Actions<\/th>/);
  assert.doesNotMatch(memberHome, /Archive project/);
});

test("super admin members header places Add member at the right and keeps the list read-only", () => {
  const page = render({ View: "manageProject", User: { Name: "Alex", SuperAdmin: true },
    ProjectName: "Alpha", ProjectSlug: "alpha", CSRF: "synthetic-csrf", CanInvite: true,
    Members: [{ UserID: "u1", Name: "Owner", Email: "owner@example.test", Role: "admin" }],
    Invitations: [{ Email: "new@example.test", Role: "admin", Link: "https://example.test/invite/synthetic" }],
  });
  assert.match(page, /<div class="section-title members-header">/);
  assert.match(page, /id="manageInviteBtn"/);
  assert.ok(page.indexOf("manageInviteBtn") < page.indexOf('<table class="projects-table members-table">'));
  assert.doesNotMatch(page, /data-secret-role|data-secret-remove|Update role|Remove member|Add project admin|Update project/);
  assert.match(page, /<div id="manageInviteModal" class="modal" hidden>/);

  const layout = readFileSync(new URL("../src/styles/03-layout.css", import.meta.url), "utf8");
  assert.match(layout, /\.section-title\s*\{[^}]*display:\s*flex[^}]*justify-content:\s*space-between/s);
  const components = readFileSync(new URL("../src/styles/04-components.css", import.meta.url), "utf8");
  assert.match(components, /\.members-header\s*\{[^}]*align-items:\s*center/s);
  assert.match(components, /\.members-header\s*>\s*\.btn\s*\{[^}]*flex-shrink:\s*0/s);
});

test("TestProjectShowsSecretTableFiltersAndDialogActions", () => {
  const page = render({ View: "project", ProjectSlug: "payments", ProjectName: "Payments", CSRF: "x".repeat(43),
    ProjectRole: "admin", CanWriteSecrets: true, CanGrantSecrets: true, CanRemoveMembers: true,
    KeyMembers: [{ IdentityID: "member-public-id", Name: "Test member" }],
    Members: [{ IdentityID: "member-public-id", Name: "Test member", Email: "member@example.test", Role: "editor" }],
    SecretAccessRequests: [{ IdentityID: "request-identity", Name: "Requester", Email: "requester@example.test", Role: "editor", RequestedAt: "Jan 1, 2026 10:00 AM" }] });
  assert.match(page, /aria-label="Breadcrumb"/);
  assert.match(page, /aria-current="page">Payments/);
  assert.match(page, /data-copy="project-slug-value"/);
  assert.match(page, /<span class="badge project-role">admin<\/span>/);
  assert.match(page, /<nav class="project-tabs" role="tablist" aria-label="Project sections">/);
  assert.match(page, /role="tab" id="secrets-tab" aria-selected="true" aria-controls="secrets"/);
  assert.match(page, /role="tab" id="members-tab" aria-selected="false" aria-controls="members"/);
  assert.match(page, /id="members" role="tabpanel" aria-labelledby="members-tab" tabindex="0" hidden/);
  assert.match(page, /data-secrets data-project="payments"/);
  assert.match(page, /Search by key<\/span><input type="search" data-secret-search/);
  assert.match(page, /Environment<\/span><select data-environment/);
  assert.match(page, /data-open-environment aria-label="Add environment" disabled>\+ Env/);
  assert.match(page, /data-open-secret aria-label="Add secret" disabled>\+ Add/);
  assert.match(page, /data-open-history aria-expanded="false"/);
  assert.ok(page.indexOf(">History</button>") < page.indexOf(">+ Env</button>"));
  assert.ok(page.indexOf(">+ Env</button>") < page.indexOf(">+ Add</button>"));
  assert.match(page, /<th scope="col">Key<\/th><th scope="col">Value<\/th><th scope="col">Last updated<\/th><th scope="col">Actions<\/th>/);
  assert.match(page, /data-environment-modal/);
  assert.match(page, /data-secret-modal/);
  assert.doesNotMatch(page, /data-secret-values|Save encrypted snapshot/);
  assert.match(page, /data-secret-member/);
  assert.match(page, /<details class="history-panel" id="secret-history">/);
  assert.match(page, /Grant secret access to Test member/);
  assert.match(page, /Secret access requests/);
  assert.match(page, /data-access-request/);
  assert.match(page, /data-request-status>Pending/);
  assert.match(page, /data-grant-key data-member="request-identity"/);
  assert.match(page, /Update role/);
  assert.match(page, /Remove member/);
  const secretPanel = page.split('id="secrets" role="tabpanel"')[1].split('id="members" role="tabpanel"')[0];
  assert.doesNotMatch(secretPanel, /Test member|member@example\.test/);
});

test("restricted secrets render an access request or a pending status in the table", () => {
  const project = { View: "project", ProjectSlug: "mintly", HasSecretHistory: true, CSRF: "synthetic-token" };
  const tableBody = data => render(data).match(/<tbody data-secret-list>(.*?)<\/tbody>/s)[1];
  const restricted = tableBody(project);
  assert.match(restricted, /colspan="4"/);
  assert.match(restricted, /Ask a project admin for a key grant/);
  assert.match(restricted, /action="\/projects\/mintly\/secret-access-request"/);
  assert.match(restricted, /name="csrf_token" value="synthetic-token"/);
  const pending = tableBody({ ...project, AccessRequestPending: true });
  assert.match(pending, /Request pending/);
  assert.doesNotMatch(pending, /<form/);
  assert.match(tableBody({ ...project, HasSecretKeyGrant: true }), /Loading secrets/);
});

test("hidden panels stay hidden when component CSS sets display", () => {
  const css = readFileSync(new URL("../src/styles/02-base.css", import.meta.url), "utf8");
  assert.match(css, /\[hidden\]\s*\{\s*display:\s*none\s*!important;/);
});

test("TestBrandNameIsVisibleAndNamed", () => {
  const page = render({ View: "home" });
  assert.match(page, /<a class="brand" href="\/" aria-label="Sealr home">Sealr<\/a>/);
});

async function listen(server, t) {
  server.listen(0, "127.0.0.1");
  await once(server, "listening");
  t.after(() => server.close());
  return "http://127.0.0.1:" + server.address().port;
}

test("TestFrontendService", async t => {
  assert.throws(() => createServer("file:///tmp", "https"));
  const api = http.createServer(async (req, res) => {
    assert.equal(req.headers["x-forwarded-proto"], "https");
    if (req.url === "/login") {
      assert.equal(req.headers.cookie, "csrf=test");
      let form = "";
      for await (const chunk of req) form += chunk;
      assert.equal(form, "csrf_token=test");
      return res.writeHead(303, { Location: "/", "Set-Cookie": "session=test; Secure; HttpOnly" }).end();
    }
    res.setHeader("Content-Type", "application/json");
    if (req.url === "/v1/project") return res.end("[]");
    if (req.url === "/bad") return res.end("broken");
    res.writeHead(403).end(JSON.stringify({ View: "error", Error: "<script>unsafe</script>" }));
  });
  const base = await listen(createServer(await listen(api, t), "https", () => {}), t);
  const page = await fetch(base, { headers: { "x-forwarded-proto": "http" } });
  assert.equal(page.status, 403);
  assert.match(await page.text(), /&lt;script&gt;/);
  assert.match(page.headers.get("content-security-policy"), /script-src 'self' 'wasm-unsafe-eval'/);
  assert.match(page.headers.get("content-security-policy"), /connect-src 'self'/);
  assert.doesNotMatch(page.headers.get("content-security-policy"), /(?:^|\s)'unsafe-eval'(?:;|$)/);
  assert.equal(page.headers.get("cache-control"), "no-store");
  const login = await fetch(base + "/login", {
    method: "POST", headers: { Cookie: "csrf=test" }, body: "csrf_token=test", redirect: "manual"
  });
  assert.equal(login.status, 303);
  assert.equal(login.headers.get("location"), "/");
  assert.match(login.headers.get("set-cookie"), /Secure; HttpOnly/);
  assert.equal((await fetch(base + "/login", { method: "POST", body: "x".repeat(65537) })).status, 413);
  assert.equal(await (await fetch(base + "/v1/project", { method: "POST" })).text(), "[]");
  assert.equal((await fetch(base + "/bad")).status, 502);
  api.close();
  assert.equal((await fetch(base)).status, 502);
  assert.equal((await fetch(base + "/healthz")).status, 200);
  for (const path of ["/assets/app.js", "/assets/app.css"]) {
    const response = await fetch(base + path);
    assert.equal(response.status, 200);
    const asset = await response.text();
    assert.doesNotMatch(asset, /https?:\/\/|url\(/);
    assert.match(asset, path.endsWith("js") ? /createProjectBtn/ : /--ink:/);
  }
});
