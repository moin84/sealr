import { html, csrf } from "../helpers.mjs";

export function password(data) {
  return html`<a class="back" href="/">Projects</a>
<div class="gate auth">
<section class="panel auth-card">
<header class="page-header">
<span class="eyebrow">Account</span>
<h1>Update password</h1>
<p class="lede">Change the password for ${data.User.Email}. Other sessions are signed out after the update.</p>
</header>
<form class="form" data-password-change>
${csrf(data)}
<label class="field">Current password<input type="password" name="current_password" required maxlength="1024" autocomplete="current-password"></label>
<label class="field">New password<input type="password" name="new_password" required minlength="8" maxlength="1024" autocomplete="new-password"></label>
<p class="hint">Use at least 8 characters. This rotates the secure sign-in credential for this browser.</p>
<p class="hint" data-password-error role="alert" hidden></p>
<p class="hint" data-password-status role="status" hidden></p>
<div class="modal-actions"><button class="btn" type="submit">Update password</button><a class="btn btn-quiet" href="/">Cancel</a></div>
</form>
</section>
</div>`;
}
