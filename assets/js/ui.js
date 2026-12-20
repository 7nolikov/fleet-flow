// Site-wide behaviour: theme, favourites, keyboard shortcuts, random model, lightbox.
import { BASE, loadCatalog, fold, variants, escapeHTML as h } from "./catalog.js";

const store = {
  get(k, d) {
    try {
      const v = localStorage.getItem(k);
      return v === null ? d : JSON.parse(v);
    } catch {
      return d;
    }
  },
  set(k, v) {
    try {
      localStorage.setItem(k, JSON.stringify(v));
    } catch {
      /* private mode: keep working without persistence */
    }
  },
};

// ---- Theme -------------------------------------------------------------------------
export function initTheme() {
  for (const b of document.querySelectorAll("[data-theme-toggle]")) {
    b.addEventListener("click", () => {
      const dark = !document.documentElement.classList.contains("dark");
      document.documentElement.classList.toggle("dark", dark);
      try {
        localStorage.setItem("ff:theme", dark ? "dark" : "light");
      } catch {}
    });
  }
}

// ---- Favourites (localStorage, slugs) ------------------------------------------------
const FAV = "ff:favourites";
const listeners = new Set();
export const favourites = {
  all: () => new Set(store.get(FAV, [])),
  has: (slug) => favourites.all().has(slug),
  toggle(slug) {
    const s = favourites.all();
    s.has(slug) ? s.delete(slug) : s.add(slug);
    store.set(FAV, [...s]);
    listeners.forEach((f) => f(s));
    return s.has(slug);
  },
  onChange: (f) => listeners.add(f),
};

export const FAV_BUTTON =
  "absolute right-2 top-2 rounded-full bg-surface/85 p-1.5 text-ink-2 shadow-sm backdrop-blur transition hover:scale-110 hover:text-rose-500";

const heart = (on) =>
  `<svg aria-hidden="true" class="h-4 w-4"><use href="${BASE}icons.svg#heart${on ? "-on" : ""}"/></svg>`;

export function paintFavButton(b) {
  const on = favourites.has(b.dataset.fav);
  b.setAttribute("aria-pressed", String(on));
  b.title = on ? "Remove from favourites" : "Add to favourites";
  b.setAttribute("aria-label", b.title);
  b.classList.toggle("text-rose-500", on);
  const label = b.querySelector("[data-fav-label]");
  b.innerHTML = heart(on) + (label ? `<span data-fav-label>${on ? "Saved" : "Save"}</span>` : "");
}

function paintCount(s = favourites.all()) {
  for (const el of document.querySelectorAll("[data-fav-count]")) {
    el.textContent = s.size;
    el.classList.toggle("hidden", s.size === 0);
  }
}

export function initFavourites() {
  // Delegated: works for server-rendered and explorer cards alike.
  document.addEventListener("click", (e) => {
    const b = e.target.closest("[data-fav]");
    if (!b) return;
    e.preventDefault();
    favourites.toggle(b.dataset.fav);
  });
  // Server-rendered cards carry only data-card="slug"; the button is added here.
  for (const li of document.querySelectorAll("[data-card]")) {
    li.insertAdjacentHTML("beforeend", `<button type="button" data-fav="${li.dataset.card}" class="${FAV_BUTTON}"></button>`);
  }
  const paintAll = () => document.querySelectorAll("[data-fav]").forEach(paintFavButton);
  favourites.onChange(() => {
    paintAll();
    paintCount();
  });
  // Another tab changed them.
  addEventListener("storage", (e) => e.key === FAV && (paintAll(), paintCount()));
  paintAll();
  paintCount();
}

// ---- Recently viewed (localStorage, slugs, newest first) --------------------------------
// A model page records itself; the home page shows the last few as cards. The catalog
// index is fetched only when there is something to show, and only once the page is idle.
const RECENT = "ff:recent";
const RECENT_MAX = 12;

export function initRecent() {
  const here = document.querySelector("[data-model]")?.dataset.model;
  if (here) store.set(RECENT, [here, ...store.get(RECENT, []).filter((s) => s !== here)].slice(0, RECENT_MAX));
  const box = document.querySelector("[data-recent]");
  if (!box || !store.get(RECENT, []).length) return;
  const idle = window.requestIdleCallback ? (f) => requestIdleCallback(f, { timeout: 1500 }) : (f) => setTimeout(f, 200);
  idle(async () => {
    const { models } = await loadCatalog();
    const bySlug = new Map(models.map((m) => [m.slug, m]));
    const list = store.get(RECENT, []).map((s) => bySlug.get(s)).filter(Boolean).slice(0, 8);
    if (!list.length) return;
    box.querySelector("ul").innerHTML = list
      .map((m) => {
        const vs = variants(m);
        const src = vs.filter((v) => v.w <= 500).pop() || vs[0];
        return `<li class="group relative"><a href="${m.url}" class="block"><div class="c-media"><img src="${h(src.url)}" srcset="${h(vs.map((v) => `${v.url} ${v.w}w`).join(", "))}" sizes="(min-width: 1280px) 150px, (min-width: 640px) 16vw, 33vw" width="${src.w}" height="${Math.round((m.height * src.w) / m.width)}" alt="${h(m.title)}" loading="lazy" decoding="async" class="c-img"></div><div class="c-title">${h(m.title)}</div>${m.span ? `<div class="c-sub">${h(m.span)}</div>` : ""}</a><button type="button" data-fav="${h(m.slug)}" class="${FAV_BUTTON}"></button></li>`;
      })
      .join("");
    box.querySelectorAll("[data-fav]").forEach(paintFavButton);
    box.hidden = false;
    box.querySelector("[data-recent-clear]").addEventListener("click", () => {
      store.set(RECENT, []);
      box.hidden = true;
    });
  });
}

// ---- Random model --------------------------------------------------------------------
async function goRandom() {
  const { models } = await loadCatalog();
  location.href = models[Math.floor(Math.random() * models.length)].url;
}

export function initRandom() {
  for (const b of document.querySelectorAll("[data-random]")) b.addEventListener("click", goRandom);
}

// ---- Keyboard ------------------------------------------------------------------------
// One table drives both the handler and the "?" help dialog, so they cannot disagree.
// Two-key "g" sequences go to the main pages, as on GitHub or Gmail.
function typing(e) {
  const t = e.target;
  return t.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName);
}

const visible = (el) => el && el.offsetParent !== null;
const cards = () => [...document.querySelectorAll("main li.group > a:first-child")].filter(visible);

// Move keyboard focus between photo cards (j / k), scrolling the card into view.
function moveCard(step) {
  const list = cards();
  if (!list.length) return;
  const i = list.indexOf(document.activeElement);
  const next = list[i < 0 ? (step > 0 ? 0 : list.length - 1) : Math.min(list.length - 1, Math.max(0, i + step))];
  next.focus({ preventScroll: true });
  next.scrollIntoView({ block: "nearest", behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth" });
}

// The focused card's favourite button, else the page's own (model page).
function toggleFavourite() {
  const li = document.activeElement?.closest?.("li.group");
  const b = li?.querySelector("[data-fav]") || document.querySelector("aside [data-fav], main > [data-fav]");
  b?.click();
}

function go(path) {
  const base = document.body.dataset.base || "/";
  location.href = base + path;
}

function click(sel) {
  const el = [...document.querySelectorAll(sel)].find(visible);
  if (el) el.click();
  return !!el;
}

function copyLink() {
  if (click("[data-share]")) return;
  navigator.clipboard?.writeText(location.href).then(() => toast("Link copied"), () => {});
}

function toast(text) {
  const t = document.createElement("div");
  t.setAttribute("role", "status");
  t.className = "fixed bottom-4 left-1/2 z-50 -translate-x-1/2 rounded-full bg-ink px-4 py-2 text-sm text-surface shadow-lg";
  t.textContent = text;
  document.body.append(t);
  setTimeout(() => t.remove(), 1500);
}

function toggleTheme() {
  document.querySelector("[data-theme-toggle]")?.click();
}

function step(dir) {
  // Only visible links: the explorer hides the static pager but keeps it in the DOM.
  const a = [...document.querySelectorAll(dir < 0 ? "a[rel=prev]" : "a[rel=next]")].find(visible);
  if (a) location.href = a.href;
}

function focusSearch() {
  const input = [document.querySelector("[data-explorer-search]"), document.querySelector("[data-term-filter]"), document.querySelector("[data-site-search]")].find(visible);
  if (input) {
    input.focus();
    input.select();
  }
}

export const KEYS = [
  { keys: ["/"], what: "Search", run: focusSearch },
  { keys: ["j"], what: "Next photo card", run: () => moveCard(1) },
  { keys: ["k"], what: "Previous photo card", run: () => moveCard(-1) },
  { keys: ["Enter"], what: "Open the focused card", native: true },
  { keys: ["←", "→"], what: "Previous / next model or page", match: ["ArrowLeft", "ArrowRight"],
    run: (e) => step(e.key === "ArrowLeft" ? -1 : 1) },
  { keys: ["f"], what: "Save to favourites (focused card or this model)", run: toggleFavourite },
  { keys: ["v"], what: "Full-screen photo", run: () => click("[data-lightbox-open]") },
  { keys: ["c"], what: "Copy link to this page", run: copyLink },
  { keys: ["r"], what: "Random model", run: () => goRandom() },
  { keys: ["t"], what: "Light / dark theme", run: toggleTheme },
  { keys: ["g", "h"], what: "Go to home", seq: "h", run: () => go("") },
  { keys: ["g", "m"], what: "Go to all models", seq: "m", run: () => go("models/") },
  { keys: ["g", "b"], what: "Go to brands", seq: "b", run: () => go("brands/") },
  { keys: ["g", "n"], what: "Go to manufacturers", seq: "n", run: () => go("manufacturers/") },
  { keys: ["g", "f"], what: "Go to your favourites", seq: "f", run: () => go("models/?fav=1") },
  { keys: ["g", "a"], what: "Go to about", seq: "a", run: () => go("about/") },
  { keys: ["?"], what: "Show these shortcuts", run: () => showHelp() },
  { keys: ["Esc"], what: "Close a dialog, or leave the search box", native: true },
];

let help;
export function showHelp() {
  if (!help) {
    help = document.createElement("dialog");
    help.className = "m-auto w-[min(32rem,calc(100vw-2rem))] rounded-2xl border border-line bg-surface p-0 text-ink shadow-xl backdrop:bg-black/50";
    help.setAttribute("aria-label", "Keyboard shortcuts");
    const kbd = (k) => `<kbd class="rounded border border-line bg-surface-2 px-1.5 py-0.5 font-mono text-xs">${k}</kbd>`;
    help.innerHTML = `<div class="flex items-center justify-between border-b border-line px-5 py-3">
<h2 class="font-semibold">Keyboard shortcuts</h2>
<button type="button" data-help-close class="rounded-md p-1 text-ink-3 hover:bg-surface-2 hover:text-ink" aria-label="Close">✕</button></div>
<table class="w-full text-sm"><tbody>${KEYS.map(
      (k) => `<tr class="border-b border-line last:border-0"><td class="whitespace-nowrap px-5 py-1.5">${k.seq ? `${kbd(k.keys[0])} then ${kbd(k.keys[1])}` : k.keys.map(kbd).join(" ")}</td><td class="px-5 py-1.5 text-ink-2">${k.what}</td></tr>`,
    ).join("")}</tbody></table>`;
    help.addEventListener("click", (e) => {
      if (e.target === help || e.target.closest("[data-help-close]")) help.close();
    });
    document.body.append(help);
  }
  help.open ? help.close() : help.showModal();
}

// Shortcuts work on any keyboard layout. A key that types a Latin letter or a shortcut
// symbol is taken as typed (so Dvorak or AZERTY users get the letter they see); any
// other character (Cyrillic, Greek, ...) falls back to the physical key, read as on a
// US layout: on a Russian layout "о" is J, "а" is F, "." is "/".
const SHORTCUT_CHARS = /^[a-z/?]$/;
function keyOf(e) {
  if (e.key.length !== 1) return e.key;
  const k = e.key.toLowerCase();
  if (SHORTCUT_CHARS.test(k)) return k;
  const letter = /^Key([A-Z])$/.exec(e.code || "");
  if (letter) return letter[1].toLowerCase();
  if (e.code === "Slash") return e.shiftKey ? "?" : "/";
  return k;
}

export function initKeys() {
  let pendingG = 0;
  for (const b of document.querySelectorAll("[data-help]")) b.addEventListener("click", showHelp);
  addEventListener("keydown", (e) => {
    if (e.metaKey || e.ctrlKey || e.altKey) return;
    if (typing(e)) {
      // Esc leaves a search box that has nothing to clear (the explorer clears its own).
      if (e.key === "Escape" && !e.target.value) e.target.blur();
      return;
    }
    const key = keyOf(e);
    if (document.querySelector("dialog[open]") && key !== "?") return;
    if (pendingG && Date.now() - pendingG < 1500) {
      pendingG = 0;
      const k = KEYS.find((x) => x.seq === key);
      if (k) {
        e.preventDefault();
        k.run(e);
      }
      return;
    }
    if (key === "g") {
      pendingG = Date.now();
      return;
    }
    const k = KEYS.find((x) => !x.native && !x.seq && (x.match || x.keys).includes(key));
    if (!k) return;
    e.preventDefault();
    k.run(e);
  });
}

// ---- Lightbox (model page): largest standard thumbnail, never the original ------------
// Built on first open from the page's photo: same srcset (standard thumbnails up to
// 1280px, never the original, ADR-020) with sizes=100vw, and the same credit line.
export function initLightbox() {
  const openers = document.querySelectorAll("[data-lightbox-open]");
  const photo = document.querySelector("button[data-lightbox-open] img");
  if (!openers.length || !photo) return;
  let dlg;
  const build = () => {
    dlg = document.createElement("dialog");
    dlg.className = "m-auto max-h-none max-w-none bg-transparent p-0 backdrop:bg-black/90";
    dlg.setAttribute("aria-label", `${photo.alt}, full screen`);
    const credit = document.querySelector("figure figcaption")?.innerHTML || "";
    dlg.innerHTML = `<div class="flex h-dvh w-screen flex-col items-center justify-center gap-3 p-4">
<img alt="" sizes="100vw" class="max-h-[85dvh] max-w-full rounded-lg object-contain">
<p class="max-w-3xl text-center text-xs text-white/75 [&_a]:text-white">${credit}</p>
<button type="button" data-lightbox-close class="absolute right-4 top-4 rounded-full bg-white/15 p-2 text-white hover:bg-white/25" aria-label="Close">
<svg aria-hidden="true" class="h-6 w-6"><use href="${BASE}icons.svg#close"/></svg></button></div>`;
    const img = dlg.querySelector("img");
    img.alt = photo.alt;
    img.srcset = photo.getAttribute("srcset");
    // Click anywhere except the photo or a link closes it; Esc is native.
    dlg.addEventListener("click", (e) => {
      if (e.target.closest("[data-lightbox-close]") || !e.target.closest("img, a")) dlg.close();
    });
    document.body.append(dlg);
  };
  for (const b of openers) {
    b.addEventListener("click", () => {
      if (!dlg) build();
      dlg.showModal();
    });
  }
}

// ---- Brand / manufacturer index: instant filter ---------------------------------------
export function initTermFilter() {
  const input = document.querySelector("[data-term-filter]");
  const list = document.querySelector("[data-term-list]");
  if (!input || !list) return;
  const items = [...list.children].map((li) => [li, fold(li.textContent)]);
  input.addEventListener("input", () => {
    const q = fold(input.value);
    let n = 0;
    for (const [li, text] of items) {
      const on = !q || text.split(" ").some((w) => w.startsWith(q)) || text.includes(q);
      li.hidden = !on;
      n += on;
    }
    document.querySelector("[data-term-empty]").classList.toggle("hidden", n > 0);
  });
}

// ---- Share ---------------------------------------------------------------------------
export function initShare() {
  for (const b of document.querySelectorAll("[data-share]")) {
    b.addEventListener("click", async () => {
      const data = { title: document.title, url: location.href };
      try {
        if (navigator.share) await navigator.share(data);
        else {
          await navigator.clipboard.writeText(location.href);
          const old = b.lastElementChild.textContent;
          b.lastElementChild.textContent = "Link copied";
          setTimeout(() => (b.lastElementChild.textContent = old), 1500);
        }
      } catch {
        /* dismissed */
      }
    });
  }
}

export { store, BASE };
