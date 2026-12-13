// Site-wide behaviour: theme, favourites, keyboard shortcuts, random model, lightbox.
import { BASE, loadCatalog, fold } from "./catalog.js";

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

// ---- Random model --------------------------------------------------------------------
async function goRandom() {
  const { models } = await loadCatalog();
  location.href = models[Math.floor(Math.random() * models.length)].url;
}

export function initRandom() {
  for (const b of document.querySelectorAll("[data-random]")) b.addEventListener("click", goRandom);
}

// ---- Keyboard ------------------------------------------------------------------------
function typing(e) {
  const t = e.target;
  return t.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName);
}

export function initKeys() {
  addEventListener("keydown", (e) => {
    if (e.metaKey || e.ctrlKey || e.altKey || typing(e)) return;
    if (document.querySelector("dialog[open]")) return;
    if (e.key === "/") {
      const input = document.querySelector("[data-explorer-search]") || document.querySelector("[data-site-search]");
      if (input) {
        e.preventDefault();
        input.focus();
        input.select();
      }
    } else if (e.key === "r" || e.key === "R") {
      goRandom();
    } else if (e.key === "ArrowLeft" || e.key === "ArrowRight") {
      // Only visible links: the explorer hides the static pager but keeps it in the DOM.
      const a = [...document.querySelectorAll(e.key === "ArrowLeft" ? "a[rel=prev]" : "a[rel=next]")].find(
        (x) => x.offsetParent !== null,
      );
      if (a) location.href = a.href;
    }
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
