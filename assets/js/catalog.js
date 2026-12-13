// Catalog index: loading, decoding, search and photo URLs (ADR-021).
// The index is built by Hugo (layouts/partials/search-index.html); see its format there.

const THUMB = "https://thumb.wikimedia.org/wikipedia/commons/thumb/";
const body = document.body;
export const BASE = body.dataset.base || "/";
const INDEX_URL = body.dataset.index;

let loading;

/** Loads and decodes the index once per page. */
export function loadCatalog() {
  loading ??= fetch(INDEX_URL, { credentials: "same-origin" })
    .then((r) => {
      if (!r.ok) throw new Error(`catalog index: HTTP ${r.status}`);
      return r.json();
    })
    .then(decode);
  return loading;
}

/** Lower-case, accents folded (Škoda → skoda), punctuation to spaces. */
export function fold(s) {
  return s
    .normalize("NFKD")
    .replace(/[̀-ͯ]/g, "")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, " ")
    .trim();
}

function licenceGroup(name) {
  const n = name.toLowerCase();
  if (n.startsWith("public domain") || n.startsWith("pd") || n.startsWith("cc0")) return "pd";
  if (/by-sa|by sa/.test(n)) return "by-sa";
  return "by";
}

// Decoded, so it matches URLSearchParams values ("dongfeng-eπ", not "dongfeng-e%CF%80").
function termSlug(path) {
  return decodeURIComponent(path.replace(/\/$/, "").split("/").pop());
}

function decode(ix) {
  const V = ix.V;
  const label = (list) => Object.fromEntries(list.map((x) => [x.k, x]));
  const vocab = { color: label(V.color), body: label(V.body), era: label(V.era) };
  const eraOrder = Object.fromEntries(V.era.map((x, i) => [x.k, i]));
  const makers = ix.M.map((x) => ({ ...x, slug: termSlug(x.u) }));
  const brands = ix.B.map((x) => ({ ...x, slug: termSlug(x.u) }));
  const licences = ix.L.map((x) => ({ ...x, group: licenceGroup(x.n) }));
  const models = ix.m.map((r, id) => {
    const z = r.z || ["", "", ""];
    const m = {
      id,
      title: r.t,
      slug: r.s,
      url: `${BASE}models/${r.s}/`,
      makers: r.m || [],
      brands: r.b || [],
      classes: (r.k || []).map((k) => ix.K[k]),
      year: r.y || 0, // first production year (Wikipedia), else Wikidata year
      yearTo: r.e || 0,
      ongoing: !!r.o,
      country: r.c || [],
      thumb: r.i,
      widths: r.w,
      width: r.x,
      height: r.h,
      artist: r.a,
      licence: licences[r.l],
      page: r.p || `https://commons.wikimedia.org/wiki/File:${fileOf(r.i).replace(/ /g, "_")}`,
      color: z[0],
      body: z[1],
      era: z[2],
    };
    // Sort key: the real first year; else the estimated era's middle, just below real
    // years of the same value so dated models lead.
    m.when = m.year ? m.year + 0.5 : m.era ? vocab.era[m.era].mid : 0;
    m.decade = m.year ? `${Math.floor(m.year / 10) * 10}s` : "";
    m.span = !m.year ? "" : m.ongoing ? `${m.year}–present` : m.yearTo > m.year ? `${m.year}–${m.yearTo}` : `${m.year}`;
    const fields = [
      [fold(m.title), 3],
      [fold(m.brands.map((b) => brands[b].n).join(" ")), 1.5],
      [fold(m.makers.map((b) => makers[b].n).join(" ")), 1.2],
      [fold([m.classes.join(" "), m.country.join(" "), m.year || ""].join(" ")), 1],
      [fold([m.color && vocab.color[m.color].n, m.body && vocab.body[m.body].n, m.era].join(" ")), 0.8],
    ];
    m.search = fields;
    return m;
  });
  return { models, makers, brands, licences, vocab, V, eraOrder };
}

// The file name, decoded, from a thumbnail path ("a/ab/Name.jpg/330px-Name.jpg").
function fileOf(thumb) {
  if (thumb.startsWith("http")) return decodeURIComponent(thumb.split("/").pop());
  const parts = thumb.split("/");
  return decodeURIComponent(parts[2]);
}

/** srcset entries for a model: [{w, url}] ascending, standard Commons widths only. */
export function variants(m) {
  if (m.thumb.startsWith("http")) return [{ w: m.widths[0], url: m.thumb }]; // original-only (tiny)
  const full = THUMB + m.thumb;
  const cut = full.lastIndexOf("/") + 1;
  const head = full.slice(0, cut);
  const last = full.slice(cut);
  return m.widths.map((w) => ({ w, url: head + last.replace(/^(lossy-page1-)?\d+px-/, (_, p) => `${p || ""}${w}px-`) }));
}

/**
 * Relevance of a model for folded query tokens; 0 = no match. Every token must match
 * the start of a word somewhere, or appear inside the title.
 */
export function score(m, tokens, phrase) {
  if (!tokens.length) return 1;
  let total = 0;
  for (const t of tokens) {
    let best = 0;
    for (const [text, weight] of m.search) {
      if (!text) continue;
      const i = text.indexOf(t);
      if (i < 0) continue;
      const wordStart = i === 0 || text[i - 1] === " ";
      if (wordStart) best = Math.max(best, weight * (i === 0 ? 1.5 : 1.2));
      else if (weight === 3) best = Math.max(best, 1);
    }
    if (!best) return 0;
    total += best;
  }
  const title = m.search[0][0];
  if (title === phrase) total += 20;
  else if (title.startsWith(phrase)) total += 8;
  return total;
}

export function escapeHTML(s) {
  return String(s).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]);
}
