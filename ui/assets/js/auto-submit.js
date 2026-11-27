// auto-submit.js: Submit forms marked with data-auto-submit when select inputs change.
document.addEventListener("change", (event) => {
  const target = event.target;
  if (!target || target.tagName !== "SELECT") return;
  const form = target.closest("form[data-auto-submit]");
  if (form) form.submit();
});
