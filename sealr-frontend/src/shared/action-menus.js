export function initActionMenus() {
  function closeActionMenus(restoreFocus = false) {
    document.querySelectorAll(".action-menu-trigger[aria-expanded='true']").forEach(trigger => {
      trigger.setAttribute("aria-expanded", "false");
      const panel = document.getElementById(trigger.getAttribute("aria-controls"));
      if (panel) panel.hidden = true;
      if (restoreFocus) trigger.focus();
    });
  }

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
}
