export function initProjectManage() {
  const manageInviteModal = document.getElementById("manageInviteModal");
  if (!manageInviteModal) return;
  const open = document.getElementById("manageInviteBtn");
  const close = () => {
    manageInviteModal.hidden = true;
    open.focus();
  };
  open.addEventListener("click", () => {
    manageInviteModal.hidden = false;
    manageInviteModal.querySelector('input[name="email"]').focus();
  });
  document.getElementById("manageCancelInviteBtn").addEventListener("click", close);
  manageInviteModal.querySelector("[data-close-manage-invite]").addEventListener("click", close);
  document.addEventListener("keydown", event => {
    if (event.key === "Escape" && !manageInviteModal.hidden) close();
  });
}
