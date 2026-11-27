const themeRoot = document.documentElement;
const systemTheme = window.matchMedia("(prefers-color-scheme: dark)");

function applyTheme() {
  const preference = themeRoot.dataset.theme;
  const dark = preference === "dark" || (preference === "system" && systemTheme.matches);
  themeRoot.classList.toggle("dark", dark);
}

applyTheme();
systemTheme.addEventListener("change", applyTheme);
