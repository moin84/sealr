export function initProjectMembers() {
  const inviteModal = document.getElementById("inviteModal");
  if (!inviteModal) return;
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
