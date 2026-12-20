import { html, csrf } from "./html.mjs";
import { pages } from "./pages.mjs";

export function render(data) {
  if (!Object.hasOwn(pages, data.View)) throw new Error("Unknown view");
  const title = {
    setup: "Setup", login: "Sign in", home: "Projects", project: data.ProjectName, manageProject: data.ProjectName,
    invite: "Invitation", password: "Update password", error: data.Title
  }[data.View] || "Sealr";
  const context = { setup: "First-time setup", invite: "Project invitation" }[data.View] || "Self-hosted";
  return layout(data, title, context).text;
}

function layout(data, title, context) {
  return html`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Sealr · ${title}</title>
<link rel="stylesheet" href="/assets/app.css">
<script src="/assets/app.js" defer></script>
</head>
<body>
<a class="skip" href="#main">Skip to content</a>
${header(data, context)}
<main id="main" class="page">
${alerts(data)}
${pages[data.View](data)}
</main>
</body>
</html>`;
}

function header(data, context) {
  return html`<header class="shell-header">
<div class="shell-bar">
<div class="shell-location">
<a class="brand" href="/" aria-label="Sealr home">Sealr</a>
${(data.View === "project" || data.View === "manageProject") ? html`<nav class="breadcrumbs" aria-label="Breadcrumb"><span aria-hidden="true">/</span><a href="/">Projects</a><span aria-hidden="true">/</span><span aria-current="page">${data.ProjectName}</span></nav>` : ""}
</div>
${data.User ? html`
<details class="user-menu" data-menu>
<summary aria-label="Account menu for ${data.User.Name}"><span class="avatar" aria-hidden="true">${Array.from(data.User.Name.trim())[0]?.toUpperCase() || "?"}</span></summary>
<div class="user-panel">
<div><strong>${data.User.Name}</strong><br><span class="identity">${data.User.Email}</span>${data.User.SuperAdmin ? html`<br><span class="badge">Super admin</span>` : ""}</div>
<ul class="menu-list">
<li><a href="/account/password">Update password</a></li>
<li><form method="post" action="/logout">${csrf(data)}<button class="btn btn-block" type="submit">Log out</button></form></li>
</ul>
</div>
</details>
` : html`
<span class="shell-context">${context}</span>
`}
</div>
</header>`;
}

function alerts(data) {
  return html`${data.Error && data.View !== "error" ? html`<div class="alert alert-error" role="alert">${data.Error}</div>` : ""}
${data.Notice ? html`<div class="alert alert-notice" role="status">${data.Notice}</div>` : ""}`;
}
