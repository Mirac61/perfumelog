// A search is a full page load, so on a slow line the tap would seem to do nothing.
const delay = 100; // quicker answers should not flash anything
let timer = null;

document.addEventListener("submit", (event) => {
  if (!event.target.matches("[data-lookup-form]")) return;
  // A second tap would send a second search, and Fragella only allows a few.
  if (timer) {
    event.preventDefault();
    return;
  }
  timer = setTimeout(() => {
    for (const old of document.querySelectorAll("[data-old-answer]")) old.hidden = true;
    document.querySelector("[data-searching]").hidden = false;
    document.querySelector("[data-searching-status]").textContent = "Suche läuft …";
  }, delay);
});

document.addEventListener("click", (event) => {
  const hit = event.target.closest("[data-hit]");
  if (!hit) return;
  const opensElsewhere = event.metaKey || event.ctrlKey || event.shiftKey;
  if (opensElsewhere) return;
  clearTimeout(timer);
  timer = setTimeout(() => {
    hit.querySelector("[data-hit-loading]").hidden = false;
  }, delay);
});

// Going back can restore the page as it was left, still loading.
window.addEventListener("pageshow", (event) => {
  if (!event.persisted) return;
  clearTimeout(timer);
  timer = null;
  for (const old of document.querySelectorAll("[data-old-answer]")) old.hidden = false;
  for (const loading of document.querySelectorAll("[data-searching], [data-hit-loading]")) loading.hidden = true;
  const status = document.querySelector("[data-searching-status]");
  if (status) status.textContent = "";
});
