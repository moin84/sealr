import { html } from "./helpers.mjs";
import { setup, login, invite } from "./features/auth.mjs";
import { home, manageProject, project } from "./features/projects.mjs";
import { password } from "./features/account.mjs";

function error(data) {
  return html`<header class="page-header">
<span class="eyebrow">Sealr</span>
<h1>${data.Title ? html`${data.Title}` : html`Request failed`}</h1>
<p class="lede">${data.Error}</p>
</header>
<p><a class="btn" href="/">Return to Sealr</a></p>`;
}


export const pages = { setup, login, home, project, manageProject, invite, password, error };
