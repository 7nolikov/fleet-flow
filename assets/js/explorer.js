// Catalog explorer on /models/: instant search, facet filters with live counts, sorting,
// state in the URL (shareable, back/forward), incremental rendering (ADR-021).
// Progressive enhancement: without JavaScript the static paginated list stays.
import { loadCatalog, fold, score, variants, escapeHTML as h } from "./catalog.js";
import { favourites, paintFavButton, FAV_BUTTON } from "./ui.js";

const BATCH = 48;
const SIZES = "(min-width: 1280px) 250px, (min-width: 1024px) 26vw, (min-width: 640px) 33vw, 50vw";

// Facets: URL key, label, how to read a model's values, and the option list.
function facetDefs(cat) {
  const { vocab, V, makers, brands } = cat;
  const countryNames = [...new Set(cat.models.flatMap((m) => m.country))].sort();
  const decades = [...new Set(cat.models.map((m) => m.decade).filter(Boolean))].sort().reverse();
  const dated = cat.models.filter((m) => m.year).length;
  const pct = Math.round((100 * dated) / cat.models.length);
  return [
    { key: "decade", label: "Production started", note: `from Wikipedia and Wikidata; ${pct}% of models have a year`, kind: "chip",
      values: (m) => (m.decade ? [m.decade] : []), options: decades.map((d) => ({ v: d, n: d })) },
    { key: "status", label: "Status", kind: "chip", note: "from Wikipedia",
      values: (m) => (m.ongoing ? ["now"] : []), options: [{ v: "now", n: "In production now" }] },
    { key: "color", label: "Colour", note: "estimated from the photo", kind: "swatch",
      values: (m) => (m.color ? [m.color] : []), options: V.color.map((x) => ({ v: x.k, n: x.n, hex: x.hex })) },
    { key: "body", label: "Body style", note: "estimated from the photo", kind: "chip",
      values: (m) => (m.body ? [m.body] : []), options: V.body.map((x) => ({ v: x.k, n: x.n })) },
    { key: "era", label: "Era (estimated)", note: "estimated from the photo; within one step of the Wikidata year for 96% of models that have one", kind: "chip",
      values: (m) => (m.era ? [m.era] : []), options: V.era.map((x) => ({ v: x.k, n: x.n })) },
    { key: "brand", label: "Brand", kind: "list", note: "from Wikidata; half the models have one",
      values: (m) => m.brands.map((i) => brands[i].slug), options: brands.map((x) => ({ v: x.slug, n: x.n })) },
    { key: "maker", label: "Manufacturer", kind: "list", note: "from Wikidata",
      values: (m) => m.makers.map((i) => makers[i].slug), options: makers.map((x) => ({ v: x.slug, n: x.n })) },
    { key: "country", label: "Country", kind: "list", note: "from Wikidata; few models have one",
      values: (m) => m.country, options: countryNames.map((c) => ({ v: c, n: c })) },
    { key: "license", label: "Photo licence", kind: "chip",
      values: (m) => [m.licence.group],
      options: [{ v: "pd", n: "Public domain / CC0" }, { v: "by", n: "CC BY" }, { v: "by-sa", n: "CC BY-SA" }] },
  ];
}

const SORTS = [
  ["new", "Newest first"],
  ["relevance", "Best match"],
  ["az", "Name A–Z"],
  ["za", "Name Z–A"],
  ["old", "Oldest first"],
  ["maker", "Manufacturer"],
  ["shuffle", "Shuffle"],
];

function readState() {
  const p = new URLSearchParams(location.search);
  const multi = (k) => (p.get(k) ? p.get(k).split(",").filter(Boolean) : []);
  return {
    q: p.get("q") || "",
    sort: p.get("sort") || "",
    seed: Number(p.get("seed")) || 0,
    fav: p.get("fav") === "1",
    f: Object.fromEntries(["decade", "status", "color", "body", "era", "brand", "maker", "country", "license"].map((k) => [k, multi(k)])),
  };
}

function writeState(s, push) {
  const p = new URLSearchParams();
  if (s.q) p.set("q", s.q);
  for (const [k, v] of Object.entries(s.f)) if (v.length) p.set(k, v.join(","));
  if (s.fav) p.set("fav", "1");
  if (s.sort) p.set("sort", s.sort);
  if (s.sort === "shuffle") p.set("seed", s.seed);
  const url = `${location.pathname}${p.toString() ? "?" + p.toString().replace(/%2C/g, ",") : ""}`;
  if (url !== location.pathname + location.search) history[push ? "pushState" : "replaceState"](null, "", url);
}

function rng(seed) {
  return () => ((seed = (seed * 1664525 + 1013904223) >>> 0) / 2 ** 32);
}

export async function initExplorer(root) {
  const $ = (sel) => root.querySelector(sel);
  const status = $("[data-status]");
  const grid = $("[data-grid]");
  const more = $("[data-more]");
  const panel = $("[data-filters]");
  const chips = $("[data-chips]");
  const input = $("[data-explorer-search]");
  const sortSel = $("[data-sort]");
  const staticList = document.querySelector("[data-static-list]");

  let cat;
  try {
    cat = await loadCatalog();
  } catch (e) {
    console.error(e);
    status.textContent = "Search is unavailable right now; the list below still works.";
    return;
  }
  const facets = facetDefs(cat);
  const optName = Object.fromEntries(facets.map((f) => [f.key, Object.fromEntries(f.options.map((o) => [o.v, o.n]))]));
  // Per model, per facet: Set of values (precomputed once).
  const vals = cat.models.map((m) => Object.fromEntries(facets.map((f) => [f.key, f.values(m)])));
  const expanded = new Set(); // list facets showing all options
  const facetFilter = {}; // text filter inside long facet lists

  let state = readState();
  let results = [];
  let shown = 0;

  sortSel.innerHTML = SORTS.map(([v, n]) => `<option value="${v}">${n}</option>`).join("");
  staticList?.classList.add("hidden");
  root.classList.remove("hidden");

  function matches(i, skip) {
    for (const f of facets) {
      if (f.key === skip) continue;
      const want = state.f[f.key];
      if (want.length && !vals[i][f.key].some((v) => want.includes(v))) return false;
    }
    return true;
  }

  function compute() {
    const tokens = fold(state.q).split(" ").filter(Boolean);
    const phrase = tokens.join(" ");
    const favs = state.fav ? favourites.all() : null;
    // Text + favourites first; facets are applied per facet for disjunctive counts.
    const base = [];
    const scores = new Float64Array(cat.models.length);
    for (const m of cat.models) {
      if (favs && !favs.has(m.slug)) continue;
      const s = score(m, tokens, phrase);
      if (s > 0) {
        scores[m.id] = s;
        base.push(m.id);
      }
    }
    const counts = {};
    for (const f of facets) {
      const c = new Map();
      for (const i of base) {
        if (!matches(i, f.key)) continue;
        for (const v of vals[i][f.key]) c.set(v, (c.get(v) || 0) + 1);
      }
      counts[f.key] = c;
    }
    results = base.filter((i) => matches(i, null));
    // Default: best match while searching, otherwise newest models first.
    const sort = state.sort || (tokens.length ? "relevance" : "new");
    const M = cat.models;
    const byTitle = (a, b) => M[a].title.localeCompare(M[b].title);
    const cmp = {
      relevance: (a, b) => scores[b] - scores[a] || byTitle(a, b),
      az: byTitle,
      za: (a, b) => byTitle(b, a),
      // Dated models first (newest start, then still in production, then latest end), as on
      // the static pages; undated ones after them by estimated era (ADR-023).
      new: (a, b) => (M[b].year ? 1 : 0) - (M[a].year ? 1 : 0) || (M[b].when || -1) - (M[a].when || -1) ||
        (M[b].ongoing ? 1e4 : M[b].yearTo || 0) - (M[a].ongoing ? 1e4 : M[a].yearTo || 0) || byTitle(a, b),
      old: (a, b) => (M[a].when || 1e9) - (M[b].when || 1e9) || byTitle(a, b),
      maker: (a, b) => (makerName(a) || "￿").localeCompare(makerName(b) || "￿") || byTitle(a, b),
    }[sort];
    if (sort === "shuffle") {
      const r = rng(state.seed || 1);
      for (let i = results.length - 1; i > 0; i--) {
        const j = Math.floor(r() * (i + 1));
        [results[i], results[j]] = [results[j], results[i]];
      }
    } else results.sort(cmp);
    return { counts, sort, tokens };
  }

  const makerName = (i) => (cat.models[i].makers.length ? cat.makers[cat.models[i].makers[0]].n : "");

  function card(i, eager) {
    const m = cat.models[i];
    const vs = variants(m);
    const src = vs.filter((v) => v.w <= 500).pop() || vs[0];
    const hgt = Math.round((m.height * src.w) / m.width);
    const sub = [m.makers.length ? cat.makers[m.makers[0]].n : "", m.span || (m.era ? `≈ ${cat.vocab.era[m.era].n}` : "")]
      .filter(Boolean).join(" · ");
    const lic = m.licence.u ? `<a class="underline" href="${h(m.licence.u)}" rel="license">${h(m.licence.n)}</a>` : h(m.licence.n);
    return `<li class="group relative">
<a href="${m.url}" class="block">
<div class="c-media">
<img src="${h(src.url)}" srcset="${h(vs.map((v) => `${v.url} ${v.w}w`).join(", "))}" sizes="${SIZES}" width="${src.w}" height="${hgt}" alt="${h(m.title)}" ${eager ? 'fetchpriority="high"' : 'loading="lazy"'} decoding="async" class="c-img">
</div>
<div class="c-title">${h(m.title)}</div>
${sub ? `<div class="c-sub">${h(sub)}</div>` : ""}
</a>
<button type="button" data-fav="${h(m.slug)}" class="${FAV_BUTTON}"></button>
<div class="c-credit"><span>Photo: ${h(m.artist)}</span> · ${lic} · <a class="underline" href="${h(m.page)}">Wikimedia Commons</a></div>
</li>`;
  }

  function renderMore(n) {
    const end = Math.min(results.length, shown + n);
    if (end > shown) {
      grid.insertAdjacentHTML("beforeend", results.slice(shown, end).map((i, k) => card(i, shown + k < 4)).join(""));
      grid.querySelectorAll("[data-fav]:empty").forEach(paintFavButton);
      shown = end;
    }
    more.classList.toggle("hidden", shown >= results.length);
    more.textContent = `Show more (${(results.length - shown).toLocaleString("en-US")} left)`;
  }

  function renderFacets(counts) {
    panel.innerHTML = facets
      .map((f) => {
        const c = counts[f.key];
        const sel = state.f[f.key];
        let opts = f.options.filter((o) => c.get(o.v) || sel.includes(o.v));
        let extra = "";
        if (f.kind === "list") {
          opts.sort((a, b) => (c.get(b.v) || 0) - (c.get(a.v) || 0) || a.n.localeCompare(b.n));
          const q = fold(facetFilter[f.key] || "");
          if (q) opts = opts.filter((o) => fold(o.n).includes(q) || sel.includes(o.v));
          const limit = expanded.has(f.key) ? 400 : 8;
          if (opts.length > limit) extra = `<button type="button" data-expand="${f.key}" class="mt-1 text-xs font-medium text-accent hover:underline">Show all ${opts.length.toLocaleString("en-US")}</button>`;
          else if (expanded.has(f.key) && opts.length > 8) extra = `<button type="button" data-expand="${f.key}" class="mt-1 text-xs font-medium text-accent hover:underline">Show fewer</button>`;
          const pinned = opts.filter((o) => sel.includes(o.v));
          opts = [...pinned, ...opts.filter((o) => !sel.includes(o.v)).slice(0, limit - pinned.length)];
        }
        if (!opts.length && !sel.length) return "";
        const item = (o) => {
          const on = sel.includes(o.v);
          const n = c.get(o.v) || 0;
          const attrs = `type="button" data-facet="${f.key}" data-value="${h(o.v)}" aria-pressed="${on}"`;
          if (f.kind === "swatch")
            return `<button ${attrs} title="${h(o.n)} (${n})" aria-label="${h(o.n)}, ${n} models" class="relative h-8 w-8 rounded-full border border-ink-3/50 shadow-inner transition hover:scale-110 ${on ? "ring-2 ring-accent ring-offset-2 ring-offset-surface" : ""}" style="background:${o.hex}"></button>`;
          if (f.kind === "chip")
            return `<button ${attrs} class="rounded-full border px-3 py-1 text-xs transition ${on ? "border-accent bg-accent text-accent-ink" : "border-line text-ink-2 hover:border-ink-3"}">${h(o.n)} <span class="${on ? "" : "text-ink-3"}">${n.toLocaleString("en-US")}</span></button>`;
          return `<li><button ${attrs} class="flex w-full items-center gap-2 rounded px-1.5 py-1 text-left text-sm hover:bg-surface-2">
<span class="grid h-4 w-4 shrink-0 place-items-center rounded border ${on ? "border-accent bg-accent text-accent-ink" : "border-ink-3"}">${on ? "✓" : ""}</span>
<span class="min-w-0 flex-1 truncate">${h(o.n)}</span><span class="text-xs text-ink-3">${n.toLocaleString("en-US")}</span></button></li>`;
        };
        const body =
          f.kind === "list"
            ? `${f.options.length > 12 ? `<input type="search" data-facet-filter="${f.key}" value="${h(facetFilter[f.key] || "")}" placeholder="Filter ${f.label.toLowerCase()}…" aria-label="Filter ${f.label} options" class="mb-1 w-full rounded-md border border-line bg-surface px-2 py-1 text-sm placeholder:text-ink-3 focus:border-accent focus:outline-none">` : ""}<ul class="space-y-0.5">${opts.map(item).join("")}</ul>${extra}`
            : `<div class="flex flex-wrap gap-2">${opts.map(item).join("")}</div>`;
        return `<section class="space-y-2 border-b border-line pb-4" aria-label="${f.label}">
<h3 class="flex items-baseline justify-between text-sm font-semibold">${f.label}${sel.length ? `<button type="button" data-clear-facet="${f.key}" class="text-xs font-normal text-accent hover:underline">Clear</button>` : ""}</h3>
${f.note ? `<p class="-mt-1 text-[11px] text-ink-3">${f.note}</p>` : ""}
${body}</section>`;
      })
      .join("");
  }

  function renderChips() {
    const list = [];
    if (state.q) list.push(["q", "", `“${state.q}”`]);
    if (state.fav) list.push(["fav", "", "♥ Favourites"]);
    for (const f of facets) for (const v of state.f[f.key]) list.push([f.key, v, `${optName[f.key][v] || v}`]);
    chips.innerHTML = list.length
      ? list.map(([k, v, n]) => `<button type="button" data-remove="${k}" data-value="${h(v)}" class="inline-flex items-center gap-1 rounded-full bg-accent-soft px-3 py-1 text-xs font-medium text-accent hover:opacity-80">${h(n)} <span aria-hidden="true">×</span><span class="sr-only">remove filter</span></button>`).join("") +
        `<button type="button" data-clear-all class="text-xs font-medium text-ink-3 underline hover:text-ink">Clear all</button>`
      : "";
  }

  function render({ keep = 0 } = {}) {
    const { counts, sort } = compute();
    sortSel.value = sort;
    renderFacets(counts);
    renderChips();
    grid.innerHTML = "";
    shown = 0;
    const n = results.length;
    status.textContent = `${n.toLocaleString("en-US")} ${n === 1 ? "model" : "models"}${state.fav ? " in your favourites" : ""}`;
    const empty = $("[data-empty]");
    empty.classList.toggle("hidden", n > 0);
    if (!n) empty.querySelector("[data-empty-text]").textContent = state.fav && !favourites.all().size
      ? "No favourites yet. Tap the heart on any car to save it here."
      : "No models match. Try fewer filters or another spelling.";
    renderMore(Math.max(BATCH, keep));
    const countBadge = document.querySelector("[data-filter-count]");
    if (countBadge) {
      const k = Object.values(state.f).reduce((a, v) => a + v.length, 0) + (state.fav ? 1 : 0);
      countBadge.textContent = k ? String(k) : "";
      countBadge.classList.toggle("hidden", !k);
    }
  }

  function update(mutate, { push = true, typingQuery = false } = {}) {
    mutate(state);
    writeState(state, push && !typingQuery);
    render();
    if (!typingQuery) document.querySelector("[data-results-top]")?.scrollIntoView({ block: "nearest" });
  }

  // ---- Events ----
  input.value = state.q;
  let t;
  input.addEventListener("input", () => {
    clearTimeout(t);
    t = setTimeout(() => update((s) => (s.q = input.value.trim()), { typingQuery: true }), 120);
  });
  input.addEventListener("keydown", (e) => {
    if (e.key === "Enter") {
      e.preventDefault();
      grid.querySelector("a")?.focus();
    } else if (e.key === "Escape" && input.value) {
      input.value = "";
      update((s) => (s.q = ""));
    }
  });
  // The header search box drives the explorer while it is on screen.
  const siteForm = document.querySelector("[data-site-search]")?.form;
  siteForm?.addEventListener("submit", (e) => {
    e.preventDefault();
    const v = siteForm.q.value.trim();
    input.value = v;
    siteForm.q.value = "";
    update((s) => (s.q = v));
    input.focus();
  });
  sortSel.addEventListener("change", () =>
    update((s) => {
      s.sort = sortSel.value;
      if (s.sort === "shuffle") s.seed = Math.floor(Math.random() * 1e6) + 1;
    }),
  );
  root.addEventListener("click", (e) => {
    const b = e.target.closest("button");
    if (!b || !root.contains(b)) return;
    const d = b.dataset;
    if (d.facet) {
      update((s) => {
        const l = s.f[d.facet];
        const i = l.indexOf(d.value);
        i < 0 ? l.push(d.value) : l.splice(i, 1);
      });
      // The panel was re-rendered: keep keyboard focus on the same option.
      [...root.querySelectorAll("[data-facet]")].find((x) => x.dataset.facet === d.facet && x.dataset.value === d.value)?.focus();
    } else if (d.clearFacet) update((s) => (s.f[d.clearFacet] = []));
    else if (d.expand) {
      expanded.has(d.expand) ? expanded.delete(d.expand) : expanded.add(d.expand);
      render({ keep: shown });
    } else if (d.remove) {
      update((s) => {
        if (d.remove === "q") (s.q = ""), (input.value = "");
        else if (d.remove === "fav") s.fav = false;
        else s.f[d.remove] = s.f[d.remove].filter((v) => v !== d.value);
      });
    } else if ("clearAll" in d) {
      input.value = "";
      update((s) => {
        s.q = "";
        s.fav = false;
        for (const k in s.f) s.f[k] = [];
      });
    } else if ("more" in d) renderMore(BATCH);
    else if ("toggleFilters" in d) {
      const open = panel.parentElement.classList.toggle("max-lg:hidden");
      b.setAttribute("aria-expanded", String(!open));
    } else if ("favOnly" in d) update((s) => (s.fav = !s.fav));
  });
  root.addEventListener("input", (e) => {
    const k = e.target.dataset.facetFilter;
    if (!k) return;
    facetFilter[k] = e.target.value;
    const pos = e.target.selectionStart;
    render({ keep: shown });
    const again = root.querySelector(`[data-facet-filter="${k}"]`);
    again.focus();
    again.setSelectionRange(pos, pos);
  });
  addEventListener("popstate", () => {
    state = readState();
    input.value = state.q;
    render();
  });
  // Infinite scroll, with the button as fallback.
  new IntersectionObserver((es) => es.some((x) => x.isIntersecting) && shown < results.length && renderMore(BATCH), {
    rootMargin: "800px",
  }).observe($("[data-sentinel]"));
  // Leaving to a model page and coming back restores how far the list was scrolled.
  const key = () => "ff:explorer:" + location.search;
  addEventListener("pagehide", () => {
    try {
      sessionStorage.setItem(key(), JSON.stringify({ shown, y: scrollY }));
    } catch {}
  });
  favourites.onChange(() => state.fav && render({ keep: shown }));

  // Restore only when coming back (Back button), not on a fresh visit to the same URL.
  let saved = null;
  const nav = performance.getEntriesByType?.("navigation")[0];
  try {
    if (nav?.type === "back_forward") saved = JSON.parse(sessionStorage.getItem(key()) || "null");
  } catch {}
  render({ keep: saved?.shown || 0 });
  if (saved) requestAnimationFrame(() => scrollTo(0, saved.y));
  root.dataset.ready = "1";
}
