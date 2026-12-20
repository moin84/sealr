export function initClipboard() {
document.addEventListener("click", async function (event) {
  var button = event.target.closest("[data-copy]");
  if (!button) return;
  var field = document.getElementById(button.getAttribute("data-copy"));
  if (!field) return;
  var label = button.getAttribute("data-label") || "Copy link";
  var feedback = button.querySelector("[data-copy-status]");
  try {
    await navigator.clipboard.writeText(field.value);
    if (feedback) feedback.textContent = "Copied";
    else button.textContent = "Copied";
    window.setTimeout(function () {
      if (feedback) feedback.textContent = label;
      else button.textContent = label;
    }, 1500);
  } catch (_) {
    field.focus();
    field.select();
  }
});

}
