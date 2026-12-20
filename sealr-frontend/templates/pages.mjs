import { html, csrf } from "./html.mjs";

function setup(data) {
  return html`<div class="gate">
<header class="page-header">
<span class="eyebrow">First-time setup</span>
<h1>Create the super admin</h1>
<p class="lede">Enter the master key from the deployment environment, then create the first account. This page closes after that account exists.</p>
</header>
<section class="panel" aria-labelledby="setup-title">
<h2 id="setup-title" class="sr-only">Super admin account</h2>
<form class="form" method="post" action="/setup" data-opaque-auth data-flow="setup">
${csrf(data)}
<label class="field">Master key<input type="password" name="master_key" required autocomplete="off"></label>
<label class="field">Name<input type="text" name="name" required maxlength="100" autocomplete="name"></label>
<label class="field">Email<input type="email" name="email" required maxlength="254" autocomplete="email"></label>
<label class="field">Password<input type="password" data-opaque-password required minlength="8" maxlength="1024" autocomplete="new-password"></label>
<p class="hint" data-opaque-error role="alert" hidden></p>
<p class="hint" data-opaque-status role="status" hidden></p>
<button class="btn" type="submit">Create super admin</button>
</form>
</section>
<p class="footnote">The master key only authorizes this first account. Project secrets stay encrypted on the client.</p>
</div>`;
}

function login(data) {
  return html`<div class="gate">
<header class="page-header">
<span class="eyebrow">Welcome back</span>
<h1>Sign in</h1>
<p class="lede">Use the email and password for your Sealr account. New members join through an invitation link from a project admin.</p>
</header>
<section class="panel" aria-labelledby="login-title">
<h2 id="login-title" class="sr-only">Sign in</h2>
<form class="form" method="post" action="/login" data-opaque-auth data-flow="login">
${csrf(data)}
<label class="field">Email<input type="email" name="email" required maxlength="254" autocomplete="email"></label>
<label class="field">Password<input type="password" data-opaque-password required minlength="8" maxlength="1024" autocomplete="current-password"></label>
<p class="hint" data-opaque-error role="alert" hidden></p>
<p class="hint" data-opaque-status role="status" hidden></p>
<button class="btn" type="submit">Sign in</button>
</form>
</section>
<p class="footnote">Project secrets and keys stay encrypted on the client.</p>
</div>`;
}

function home(data) {
  return html`<header class="page-header">
<span class="eyebrow">Workspace</span>
<h1>Projects</h1>
</header>
<section class="section" aria-labelledby="project-list">
<div class="section-title"><h2 id="project-list">${data.User?.SuperAdmin ? "All projects" : "Your projects"} <span class="badge">${data.Projects?.length ?? 0}</span></h2>${data.CanCreateProject ? html`<button class="btn" id="createProjectBtn" type="button">Create Project</button>` : ""}</div>
${data.Projects?.length ? html`
<table class="projects-table">
<thead><tr><th>Project name</th><th>Number of members</th><th>Status</th></tr></thead>
<tbody>
${(data.Projects ?? []).map((item, index) => html`
<tr class="project-row" data-href="/projects/${item.Slug}" tabindex="0" aria-label="Open project ${item.Name}">
<td><a href="/projects/${item.Slug}">${item.Name}</a></td>
<td>${item.MemberCount}</td>
<td><span class="badge">${item.Status}</span></td>
</tr>
`)}
</tbody>
</table>
` : html`
<div class="panel"><p class="empty">No projects yet.</p></div>
`}
</section>

${data.CanCreateProject ? html`
<div id="projectModal" class="modal" hidden>
<div class="modal-backdrop"></div>
<div class="modal-content">
<h2>Create Project</h2>
<form method="post" action="/projects">
${csrf(data)}
<label class="field">Project name<input type="text" name="name" required maxlength="80" autocomplete="off"></label>
<label class="field">Project admin email<input type="email" name="admin_email" required maxlength="254" autocomplete="off"></label>
<div class="modal-actions">
<button class="btn" type="submit">Create</button>
<button class="btn btn-quiet" type="button" id="cancelProjectBtn">Cancel</button>
</div>
</form>
</div>
</div>

` : ""}

`;
}

function restrictedSecrets(data) {
  return html`<tr><td class="secret-restricted" colspan="4">
<div class="secret-restricted-content"><strong><span aria-hidden="true">🔒</span> Restricted</strong><span>Ask a project admin for a key grant.</span>
${data.AccessRequestPending ? html`<span class="badge">Request pending</span>` : html`
<form method="post" action="/projects/${data.ProjectSlug}/secret-access-request">${csrf(data)}<button class="btn btn-quiet" type="submit">Request</button></form>`}
</div>
</td></tr>`;
}

function manageProject(data) {
  return html`<div class="gate stack">
<header class="page-header"><h1>${data.ProjectName}</h1><code>${data.ProjectSlug}</code></header>
${data.InitialInvitation ? html`
<section class="panel stack" aria-labelledby="initial-invitation">
<h2 id="initial-invitation">Project admin invitation</h2>
<p>Share this link with ${data.InitialInvitation.Email} so they can join as project admin.</p>
<div class="copy-row"><input id="initial-admin-link" value="${data.InitialInvitation.Link}" readonly aria-label="Project admin invitation link">
<button class="btn btn-quiet" type="button" data-copy="initial-admin-link">Copy link</button></div>
</section>` : ""}
<section class="panel" aria-labelledby="project-settings">
<form class="form" method="post" action="/projects/${data.ProjectSlug}/update">
<h2 id="project-settings">Update project</h2>
${csrf(data)}
<label class="field">Project name<input type="text" name="name" value="${data.ProjectName}" required maxlength="80" autocomplete="off"></label>
<div><button class="btn" type="submit">Save changes</button></div>
</form>
</section>
</div>`;
}

function project(data) {
  const restricted = data.HasSecretHistory && !data.HasSecretKeyGrant;
  const canWriteSecrets = data.CanWriteSecrets && !data.User?.SuperAdmin;
  return html`<header class="page-header project-header">
<div class="project-title-group"><h1>${data.ProjectName}</h1><input class="sr-only" id="project-slug-value" value="${data.ProjectSlug}" readonly><button class="slug-copy" type="button" data-copy="project-slug-value" data-label="Copy slug" aria-label="Copy project slug"><code>${data.ProjectSlug}</code><span aria-hidden="true">▢</span><span class="sr-only" data-copy-status aria-live="polite">Copy slug</span></button><span class="badge project-role">${data.ProjectRole}</span></div>
</header>
<nav class="project-tabs" role="tablist" aria-label="Project sections">
<button type="button" role="tab" id="secrets-tab" aria-selected="true" aria-controls="secrets" tabindex="0">Secrets</button>
<button type="button" role="tab" id="members-tab" aria-selected="false" aria-controls="members" tabindex="-1">Members</button>
</nav>
<section class="section secrets-section" id="secrets" role="tabpanel" aria-labelledby="secrets-tab" tabindex="0"
 data-secrets data-project="${data.ProjectSlug}" data-write="${canWriteSecrets ? "true" : "false"}" data-can-initialize="${data.CanGrantSecrets ? "true" : "false"}" data-has-history="${data.HasSecretHistory ? "true" : "false"}" data-has-key="${data.HasSecretKeyGrant ? "true" : "false"}" data-csrf="${data.CSRF}">
<h2 id="secrets-title" class="sr-only">Secrets</h2><span class="sr-only" data-secrets-state>Loading</span><code class="sr-only" data-secrets-head>—</code>
<div class="secrets-toolbar">
<label class="field environment-filter"><span class="sr-only">Environment</span><select data-environment disabled><option value="">Environment</option></select></label>
<label class="field key-filter"><span class="sr-only">Search by key</span><input type="search" data-secret-search placeholder="Find a key…" autocomplete="off" disabled></label>
<div class="secret-actions">
<button class="btn btn-quiet" type="button" data-open-history aria-expanded="false" aria-controls="secret-history">History</button>
${canWriteSecrets ? html`<button class="btn btn-quiet" type="button" data-open-environment aria-label="Add environment" disabled>+ Env</button><button class="btn" type="button" data-open-secret aria-label="Add secret" disabled>+ Add</button>` : ""}
</div>
</div>
<p class="hint secret-error" data-secret-error role="alert" hidden></p>
<div class="secret-table-wrap"><table class="projects-table secret-table"><thead><tr><th scope="col">Key</th><th scope="col">Value</th><th scope="col">Last updated</th><th scope="col">Actions</th></tr></thead><tbody data-secret-list>${restricted ? restrictedSecrets(data) : html`<tr><td class="secret-empty" colspan="4">Loading secrets…</td></tr>`}</tbody></table></div>
<template data-restricted-row>${restrictedSecrets(data)}</template>
<details class="history-panel" id="secret-history"><summary class="sr-only">Secret history</summary><ol data-secret-history></ol></details>
${canWriteSecrets ? html`
<div class="modal" data-environment-modal hidden>
<div class="modal-backdrop" data-close-secret-modal></div>
<section class="modal-content" role="dialog" aria-modal="true" aria-labelledby="add-environment-title">
<span class="eyebrow">Project secrets</span><h2 id="add-environment-title">Add environment</h2>
<form class="form" data-environment-form>
<label class="field">Environment name<input type="text" name="environment" required maxlength="32" pattern="[a-z][a-z0-9-]{0,31}" placeholder="staging" autocomplete="off"></label>
<p class="hint">Use lowercase letters, numbers, and hyphens. Start with a letter.</p>
<p class="hint secret-modal-error" data-environment-error role="alert" hidden></p>
<div class="modal-actions"><button class="btn" type="submit">Create environment</button><button class="btn btn-quiet" type="button" data-close-secret-modal>Cancel</button></div>
</form>
</section>
</div>
<div class="modal" data-secret-modal hidden>
<div class="modal-backdrop" data-close-secret-modal></div>
<section class="modal-content" role="dialog" aria-modal="true" aria-labelledby="add-secret-title">
<span class="eyebrow">Encrypted in this browser</span><h2 id="add-secret-title">Add or update secret</h2>
<form class="form" data-secret-form>
<label class="field">Key<input type="text" name="key" required maxlength="256" autocomplete="off" placeholder="API_TOKEN"></label>
<label class="field">Value<textarea name="value" data-secret-value rows="4" spellcheck="false" autocomplete="off" placeholder="Enter secret value"></textarea></label>
<p class="hint">To update a secret, enter its existing key and save the new value.</p>
<p class="hint secret-modal-error" data-secret-form-error role="alert" hidden></p>
<div class="modal-actions"><button class="btn" type="submit">Save secret</button><button class="btn btn-quiet" type="button" data-close-secret-modal>Cancel</button></div>
</form>
</section>
</div>
` : ""}
</section>
<section class="section" id="members" role="tabpanel" aria-labelledby="members-tab" tabindex="0" hidden>
${(data.KeyMembers ?? []).map(member => html`<span hidden data-secret-member data-identity="${member.IdentityID}" data-name="${member.Name}"></span>`)}
<div class="section-title"><h2 id="members-title">Members <span class="badge">${(data.Members?.length ?? 0) + (data.Invitations?.length ?? 0)}</span></h2>${data.CanInvite ? html`<button class="btn" id="invitePeopleBtn" type="button">Invite people</button>` : ""}</div>
<table class="projects-table members-table">
<thead><tr><th>Name</th><th>Email</th><th>Role</th><th>Status</th>${data.CanRemoveMembers ? html`<th>Actions</th>` : ""}</tr></thead>
<tbody>
${(data.Members ?? []).map((item, index) => html`
<tr class="member"><td>${item.Name}${item.Self ? html` <span class="badge">You</span>` : ""}</td><td>${item.Email}</td><td><span class="badge">${item.Role}</span></td><td><span class="badge">Active</span></td>${data.CanRemoveMembers ? html`
<td class="member-actions"><div class="action-menu">
<button class="action-menu-trigger" type="button" aria-label="Actions for ${item.Name}" aria-expanded="false" aria-controls="member-actions-${index}"><span aria-hidden="true">⋮</span></button>
<div class="action-menu-panel" id="member-actions-${index}" hidden>
${data.CanGrantSecrets ? html`<button class="action-menu-item" type="button" data-grant-key data-member="${item.IdentityID}" data-role="${item.Role}" aria-label="Grant secret access to ${item.Name}">Grant secret access</button>` : ""}
<form class="role-update-form" method="post" action="/api/projects/${data.ProjectSlug}/secrets" data-secret-role data-target="${item.IdentityID}">${csrf(data)}<label>Update role<select name="role" aria-label="Role for ${item.Name}"><option value="admin" ${item.Role === "admin" ? html`selected` : ""}>Admin</option><option value="editor" ${item.Role === "editor" ? html`selected` : ""}>Editor</option><option value="viewer" ${item.Role === "viewer" ? html`selected` : ""}>Viewer</option></select></label><button class="action-menu-item" type="submit">Save role</button></form>
${!item.Self ? html`<form method="post" action="/api/projects/${data.ProjectSlug}/secrets" data-secret-remove data-target="${item.IdentityID}" data-name="${item.Name}">${csrf(data)}<button class="action-menu-item action-menu-danger" type="submit">Remove member</button></form>` : ""}
</div></div></td>` : ""}</tr>
`)}
${data.CanInvite ? (data.Invitations ?? []).map((item, index) => html`
<tr class="member invited-member"><td></td><td>${item.Email}</td><td><span class="badge">${item.Role}</span></td><td><span class="badge">Invited</span> <input class="sr-only" id="invite-link-${index}" value="${item.Link}" readonly aria-label="Invitation link for ${item.Email}"><button class="btn btn-quiet" type="button" data-copy="invite-link-${index}" data-label="Copy link">Copy link</button></td>${data.CanRemoveMembers ? html`<td></td>` : ""}</tr>
`) : ""}
</tbody>
</table>
${data.CanGrantSecrets ? html`
<section class="access-requests" aria-labelledby="secret-requests-title">
<div class="section-title"><h3 id="secret-requests-title">Secret access requests <span class="badge">${data.SecretAccessRequests?.length ?? 0}</span></h3></div>
${data.SecretAccessRequests?.length ? html`
<div class="secret-table-wrap"><table class="projects-table request-table"><thead><tr><th>Name</th><th>Email</th><th>Role</th><th>Requested</th><th>Status</th><th>Action</th></tr></thead><tbody>
${data.SecretAccessRequests.map(request => html`<tr data-access-request><td>${request.Name}</td><td>${request.Email}</td><td><span class="badge">${request.Role}</span></td><td>${request.RequestedAt}</td><td><span class="badge" data-request-status>Pending</span></td><td><button class="btn btn-quiet" type="button" data-grant-key data-member="${request.IdentityID}" data-role="${request.Role}" aria-label="Grant secret access to ${request.Name}">Grant key</button></td></tr>`)}
</tbody></table></div>
` : html`<p class="empty-request-state">No pending requests.</p>`}
</section>
` : ""}
</section>
${data.CanInvite ? html`
<div id="inviteModal" class="modal" hidden>
<div class="modal-backdrop" data-close-invite></div>
<section class="modal-content" role="dialog" aria-modal="true" aria-labelledby="invite-people">
<h2 id="invite-people">Invite people</h2>
<form class="form" method="post" action="/projects/${data.ProjectSlug}/invite">
${csrf(data)}
<label class="field">Email<input type="email" name="email" required maxlength="254" autocomplete="off"></label>
<label class="field">Role<select name="role" required><option value="admin">Admin</option><option value="editor">Editor</option><option value="viewer">Viewer</option></select></label>
<button class="btn" type="submit">Create invitation link</button>
<button class="btn btn-quiet" id="cancelInviteBtn" type="button">Cancel</button>
</form>
</section>
</div>

` : html`
<p class="footnote">Only a project admin can invite people to this project.</p>
`}`;
}

function invite(data) {
  return html`<div class="gate">
<header class="page-header">
<span class="eyebrow">Project invitation</span>
<h1>Join ${data.Invite.ProjectName}</h1>
<p class="lede">You were invited as <span class="badge">${data.Invite.Role}</span>. The email and code are fixed by the invitation.</p>
</header>
<section class="panel" aria-labelledby="join-title">
<h2 id="join-title" class="sr-only">Invitation</h2>
${data.Invite.ExistingUser ? html`
${data.Join ? html`
<p>You are signed in as ${data.User.Email}. Accept this invitation to join the project.</p>
<form class="form" method="post" action="/invite/${data.Invite.Code}">
${csrf(data)}
<label class="field">Email<input type="email" value="${data.Invite.Email}" readonly></label>
<label class="field">Code<input type="text" value="${data.Invite.Code}" readonly></label>
<button class="btn" type="submit">Join project</button>
</form>
` : html`
<p>This email already has a Sealr account. Sign in, then reopen this invitation link.</p>
<a class="btn" href="/">Sign in</a>
`}
` : html`
<form class="form" method="post" action="/invite/${data.Invite.Code}" data-opaque-auth data-flow="invite">
${csrf(data)}
<label class="field">Email<input type="email" name="email" value="${data.Invite.Email}" readonly></label>
<input type="hidden" name="invite_code" value="${data.Invite.Code}">
<label class="field">Invitation code<input type="text" value="${data.Invite.Code}" readonly></label>
<label class="field">Name<input type="text" name="name" required maxlength="100" autocomplete="name"></label>
<label class="field">Password<input type="password" data-opaque-password required minlength="8" maxlength="1024" autocomplete="new-password"></label>
<p class="hint" data-opaque-error role="alert" hidden></p>
<p class="hint" data-opaque-status role="status" hidden></p>
<button class="btn" type="submit">Create account and join</button>
</form>
`}
</section>
<p class="footnote">Project secrets remain in the client-encrypted CLI workflow.</p>
</div>`;
}

function password(data) {
  return html`<a class="back" href="/">Projects</a>
<div class="gate">
<header class="page-header">
<span class="eyebrow">Account</span>
<h1>Update password</h1>
<p class="lede">Change the password for ${data.User.Email}. Other signed-in sessions are logged out.</p>
</header>
<section class="panel" aria-labelledby="password-title">
<h2 id="password-title" class="sr-only">Password</h2>
<form class="form" method="post" action="/account/password">
${csrf(data)}
<label class="field">Current password<input type="password" name="current_password" required maxlength="1024" autocomplete="current-password"></label>
<label class="field">New password<input type="password" name="new_password" required minlength="8" maxlength="1024" autocomplete="new-password"></label>
<button class="btn" type="submit">Update password</button>
</form>
</section>
</div>`;
}

function error(data) {
  return html`<header class="page-header">
<span class="eyebrow">Sealr</span>
<h1>${data.Title ? html`${data.Title}` : html`Request failed`}</h1>
<p class="lede">${data.Error}</p>
</header>
<p><a class="btn" href="/">Return to Sealr</a></p>`;
}

export const pages = { setup, login, home, project, manageProject, invite, password, error };
