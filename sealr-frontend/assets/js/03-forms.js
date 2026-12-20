document.addEventListener("submit", function (event) {
  var form = event.target;
  if (!(form instanceof HTMLFormElement)) return;
  var button = form.querySelector("button[type='submit']");
  if (!button || button.disabled) return;
  button.disabled = true;
});
