export function initProjectList() {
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

  document.addEventListener("click", event => {
    const row = event.target.closest("tr.project-row[data-href]");
    if (row && !event.target.closest("button, a, input, select, textarea, .action-menu")) {
      window.location.assign(row.dataset.href);
    }
  });

  document.addEventListener("keydown", event => {
    const row = event.target.closest("tr.project-row[data-href]");
    if (row && !event.target.closest("button, a, input, select, textarea, .action-menu") && (event.key === "Enter" || event.key === " ")) {
      event.preventDefault();
      window.location.assign(row.dataset.href);
    }
  });
}
