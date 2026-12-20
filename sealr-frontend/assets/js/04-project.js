import { setupProjectTabs } from "./project-tabs.mjs";

function closeActionMenus(restoreFocus = false) {
  document.querySelectorAll(".action-menu-trigger[aria-expanded='true']").forEach(trigger => {
    trigger.setAttribute("aria-expanded", "false");
    const panel = document.getElementById(trigger.getAttribute("aria-controls"));
    if (panel) panel.hidden = true;
    if (restoreFocus) trigger.focus();
  });
}

setupProjectTabs(document, location.hash);

document.addEventListener("click", event => {
  const trigger = event.target.closest(".action-menu-trigger");
  if (trigger) {
    const panel = document.getElementById(trigger.getAttribute("aria-controls"));
    const shouldOpen = trigger.getAttribute("aria-expanded") !== "true";
    closeActionMenus();
    if (shouldOpen && panel) {
      trigger.setAttribute("aria-expanded", "true");
      panel.hidden = false;
    }
    return;
  }
  if (!event.target.closest(".action-menu")) closeActionMenus();
});

document.addEventListener("keydown", event => {
  if (event.key === "Escape" && document.querySelector(".action-menu-trigger[aria-expanded='true']")) {
    closeActionMenus(true);
  }
});

const modal = document.getElementById("projectModal");
if (modal) {
  const open = document.getElementById("createProjectBtn");
  const close = () => {
    modal.hidden = true;
    open.focus();
  };
  open.addEventListener("click", () => {
    modal.hidden = false;
    modal.querySelector('input[name="name"]').focus();
  });
  document.getElementById("cancelProjectBtn").addEventListener("click", close);
  modal.querySelector(".modal-backdrop").addEventListener("click", close);
  document.addEventListener("keydown", event => {
    if (event.key === "Escape" && !modal.hidden) close();
  });
}

const inviteModal = document.getElementById("inviteModal");
if (inviteModal) {
  const trigger = document.getElementById("invitePeopleBtn");
  const close = () => {
    inviteModal.hidden = true;
    trigger.focus();
  };
  trigger.addEventListener("click", () => {
    inviteModal.hidden = false;
    inviteModal.querySelector('input[name="email"]').focus();
  });
  document.getElementById("cancelInviteBtn").addEventListener("click", close);
  inviteModal.querySelector("[data-close-invite]").addEventListener("click", close);
  document.addEventListener("keydown", event => {
    if (event.key === "Escape" && !inviteModal.hidden) close();
  });
}

document.addEventListener("submit", event => {
  const message = event.target.dataset.confirm;
  if (message && !window.confirm(message)) event.preventDefault();
});

document.addEventListener("click", event => {
  const row = event.target.closest("tr.project-row[data-href]");
  if (row && !event.target.closest("button, input, select, textarea")) {
    window.location.assign(row.dataset.href);
  }
});

document.addEventListener("keydown", event => {
  const row = event.target.closest("tr.project-row[data-href]");
  if (row && (event.key === "Enter" || event.key === " ")) {
    event.preventDefault();
    window.location.assign(row.dataset.href);
  }
});
