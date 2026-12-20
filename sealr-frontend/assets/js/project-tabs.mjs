export function setupProjectTabs(doc, hash = "") {
  const tabs = [...doc.querySelectorAll('[role="tablist"] [role="tab"]')];
  if (!tabs.length) return;

  const activate = (tab, focus = false) => {
    for (const candidate of tabs) {
      const selected = candidate === tab;
      candidate.setAttribute("aria-selected", String(selected));
      candidate.tabIndex = selected ? 0 : -1;
      doc.getElementById(candidate.getAttribute("aria-controls")).hidden = !selected;
    }
    if (focus) tab.focus();
  };

  const requested = tabs.find(tab => `#${tab.getAttribute("aria-controls")}` === hash);
  activate(requested || tabs[0]);
  for (const tab of tabs) {
    tab.addEventListener("click", () => activate(tab));
    tab.addEventListener("keydown", event => {
      const index = tabs.indexOf(tab);
      let next;
      if (event.key === "ArrowRight") next = tabs[(index + 1) % tabs.length];
      else if (event.key === "ArrowLeft") next = tabs[(index - 1 + tabs.length) % tabs.length];
      else if (event.key === "Home") next = tabs[0];
      else if (event.key === "End") next = tabs.at(-1);
      if (next) {
        event.preventDefault();
        activate(next, true);
      }
    });
  }
}
