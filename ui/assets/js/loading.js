// A search is a full page load, so on a slow line the tap would seem to do nothing.
const searchDelay = 100;
let searchTimer = null;

// Every other page change gets the same grace period before the bar appears.
const progressDelay = 100;
const skeletonDelay = 300;
let progressTimer = null;
let skeletonTimer = null;
let busyElement = null;

function skeletonKindFor(url) {
  if (!url) return "generic";

  const path = url.pathname;
  if (path === "/") return "home";
  if (path === "/collection") return "collection";
  if (path === "/layering" || path.startsWith("/layering/")) return "layering";
  if (path === "/perfumes" || path === "/perfumes/new" || /^\/perfumes\/\d+\/edit$/.test(path)) return "form";
  if (path === "/perfumes/search" || path === "/perfumes/lookup") return "search";
  if (/^\/perfumes\/\d+/.test(path) || path.startsWith("/photos/")) return "detail";
  if (path === "/login" || path === "/register" || path === "/logout") return "auth";
  return "generic";
}

function showPageSkeleton(kind) {
  const skeleton = document.querySelector("[data-page-skeleton]");
  if (!skeleton) return;

  let shown = false;
  for (const variant of skeleton.querySelectorAll("[data-skeleton-kind]")) {
    const matches = variant.dataset.skeletonKind === kind;
    variant.hidden = !matches;
    shown = shown || matches;
  }
  if (!shown) {
    const fallback = skeleton.querySelector('[data-skeleton-kind="generic"]');
    if (fallback) fallback.hidden = false;
  }
  skeleton.hidden = false;
}

function hidePageSkeleton() {
  const skeleton = document.querySelector("[data-page-skeleton]");
  if (!skeleton) return;

  for (const variant of skeleton.querySelectorAll("[data-skeleton-kind]")) {
    variant.hidden = true;
  }
  skeleton.hidden = true;
}

function startPageProgress(element, destination) {
  if (progressTimer) return;
  progressTimer = setTimeout(() => {
    const bar = document.querySelector("[data-page-progress]");
    if (bar) bar.classList.add("is-loading");

    if (element && typeof element.setAttribute === "function") {
      element.setAttribute("aria-busy", "true");
      busyElement = element;
    }

    const status = document.querySelector("[data-page-status]");
    if (status) status.textContent = "Seite wird geladen …";
  }, progressDelay);

  // Only slow answers get the skeleton, so a fast page does not flash.
  skeletonTimer = setTimeout(() => showPageSkeleton(skeletonKindFor(destination)), skeletonDelay);
}

function resetPageProgress() {
  clearTimeout(progressTimer);
  clearTimeout(skeletonTimer);
  progressTimer = null;
  skeletonTimer = null;

  if (busyElement) {
    busyElement.removeAttribute("aria-busy");
    busyElement = null;
  }

  const bar = document.querySelector("[data-page-progress]");
  if (bar) bar.classList.remove("is-loading");

  hidePageSkeleton();

  const status = document.querySelector("[data-page-status]");
  if (status) status.textContent = "";
}

document.addEventListener("submit", (event) => {
  if (!event.target.matches("[data-lookup-form]")) return;
  // A second tap would send a second search, and Fragella only allows a few.
  if (searchTimer) {
    event.preventDefault();
    return;
  }
  searchTimer = setTimeout(() => {
    for (const old of document.querySelectorAll("[data-old-answer]")) old.hidden = true;
    document.querySelector("[data-searching]").hidden = false;
    document.querySelector("[data-searching-status]").textContent = "Suche läuft …";
  }, searchDelay);
});

document.addEventListener("click", (event) => {
  const target = event.target instanceof Element ? event.target : null;
  const hit = target ? target.closest("[data-hit]") : null;
  if (!hit) return;
  const opensElsewhere = event.metaKey || event.ctrlKey || event.shiftKey;
  if (opensElsewhere) return;
  clearTimeout(searchTimer);
  searchTimer = setTimeout(() => {
    hit.querySelector("[data-hit-loading]").hidden = false;
  }, searchDelay);
});

// Start the page bar only for links that really leave this page.
document.addEventListener("click", (event) => {
  if (event.defaultPrevented) return;
  if (event.button !== 0) return;
  const opensElsewhere = event.metaKey || event.ctrlKey || event.shiftKey || event.altKey;
  if (opensElsewhere) return;

  const target = event.target instanceof Element ? event.target : null;
  const link = target ? target.closest("a[href]") : null;
  if (!link) return;
  if (link.target && link.target !== "_self") return;
  if (link.hasAttribute("download")) return;

  const url = new URL(link.href, window.location.href);
  if (url.origin !== window.location.origin) return;

  const sameDocument = url.pathname === window.location.pathname && url.search === window.location.search;
  const onlyHash = sameDocument && (url.hash !== "" || link.getAttribute("href") === "#");
  if (onlyHash) return;

  startPageProgress(link, url);
});

document.addEventListener("submit", (event) => {
  if (event.defaultPrevented) return;
  if (!(event.target instanceof HTMLFormElement)) return;
  if (event.target.target && event.target.target !== "_self") return;
  if (!event.target.checkValidity()) return;

  const submitter = event.submitter instanceof HTMLElement ? event.submitter : event.target;
  startPageProgress(submitter, new URL(event.target.action || window.location.href, window.location.href));
});

// iOS Safari only applies :active when the page listens for touchstart.
document.addEventListener("touchstart", () => {}, { passive: true, capture: true });

window.addEventListener("pageshow", (event) => {
  if (event.persisted) {
    clearTimeout(searchTimer);
    searchTimer = null;
    for (const old of document.querySelectorAll("[data-old-answer]")) old.hidden = false;
    for (const loading of document.querySelectorAll("[data-searching], [data-hit-loading]")) loading.hidden = true;
    const status = document.querySelector("[data-searching-status]");
    if (status) status.textContent = "";
  }
  resetPageProgress();
});
