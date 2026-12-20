import { html, csrf } from "../helpers.mjs";

export function setup(data) {
  return html`<div class="gate auth">
<section class="panel auth-card">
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
<p class="footnote">The master key only authorizes this first account. Project secrets stay encrypted on the client.</p>
</section>
</div>`;
}
export function login(data) {
  return html`<div class="gate auth">
<section class="panel auth-card">
<header class="page-header">
<span class="eyebrow">Welcome back</span>
<h1>Sign in</h1>
<p class="lede">Use the email and password for your Sealr account. New members join through an invitation link from a project admin.</p>
</header>
<form class="form" method="post" action="/login" data-opaque-auth data-flow="login">
${csrf(data)}
<label class="field">Email<input type="email" name="email" required maxlength="254" autocomplete="email"></label>
<label class="field">Password<input type="password" data-opaque-password required minlength="8" maxlength="1024" autocomplete="current-password"></label>
<p class="hint" data-opaque-error role="alert" hidden></p>
<p class="hint" data-opaque-status role="status" hidden></p>
<button class="btn" type="submit">Sign in</button>
</form>
<p class="footnote">Project secrets and keys stay encrypted on the client.</p>
</section>
</div>`;
}
export function invite(data) {
  return html`<div class="gate auth">
<section class="panel auth-card">
<header class="page-header">
<span class="eyebrow">Project invitation</span>
<h1>Join ${data.Invite.ProjectName}</h1>
<p class="lede">You were invited as <span class="badge">${data.Invite.Role}</span>. The email and code are fixed by the invitation.</p>
</header>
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
<p class="footnote">Project secrets remain in the client-encrypted CLI workflow.</p>
</section>
</div>`;
}
