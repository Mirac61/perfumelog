// A checkbox with data-reveals shows or hides the password field it names.
document.addEventListener("change", (event) => {
  const toggle = event.target.closest("[data-reveals]");
  if (!toggle) return;
  const field = document.getElementById(toggle.dataset.reveals);
  field.type = toggle.checked ? "text" : "password";
});
