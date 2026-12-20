# 01 — Architecture

"Today" is phase 1 as first built. "Target" describes the full design; all four phases in it are built (dates on each heading), and every ADR they rest on is Accepted (2026-12-14).

## Today (built)

```
make ingest (by hand, offline from the build)
  cmd/ingest ─▶ WDQS (model list) ─▶ wbgetentities (labels, facets) ─▶ Commons imageinfo (licence, author, size)
             ─▶ licence filter ─▶ data/models.json + data/ingest-report.json   (committed)

styles/main.css ──tailwindcss (standalone CLI)──▶ assets/css/main.css
                                                      │
data/models.json ─▶ content/models/_content.gotmpl    │
content/ + layouts/ ──hugo──▶ public/ ◀───────────────┘  (minify + fingerprint + SRI)
                                │
                scripts/check-output.sh (banned strings, broken links)
                                │
                     GitHub Pages (7nolikov.dev/fleet-flow/)
                                │
          browser ─▶ thumbnails straight from Commons (standard widths, srcset)
```

**Pages generated:** home, `/models/` (paginated, 48 per page), one page per model, `/brands/` and `/manufacturers/` with a page per term.

**Packages:**
- `internal/wikimedia` — HTTP client (sequential, `Retry-After`, backoff), WDQS, `wbgetentities`, Commons `imageinfo`.
- `internal/catalog` — data types, licence filter, width ladder, slugs, years, generations, unit counts (ADR-026); unit-tested.
- `cmd/ingest` — wires them together, writes the snapshot and the report.

## Target

Photos are never stored on our side (ADR-020): every image is a Commons URL. The only
moving parts are two offline commands and a static build.

```
offline, run by hand                         build                       serve
make ingest ─▶ data/models.json ─┐                                   GitHub Pages: HTML, CSS
make images ─▶ verified URLs,    ├─▶ Hugo content adapter ─▶ public/
               placeholders      │                                   Commons CDN: every photo
make similar ─▶ data/similar.json┘   (thumbnails and vectors stay in .cache/, never published)
               data/attributes.json   (+ catalog-index.json for the in-browser explorer)
```

### Phase 1 — catalog from a snapshot (built 2026-12-12)

- **Ingest** is a Go CLI run by hand (ADR-008). It writes `data/models.json`, which is committed. A build never calls Wikidata.
- WDQS is used only for the model list. Bulk fields come from the Action API (`wbgetentities`, 50 IDs per request), because WDQS throttles hard: 1 request/min during the 2026-12-12 outage.
- **Hugo** generates pages from the snapshot with a content adapter (`_content.gotmpl`), so the repo holds no thousands of Markdown files.
- Images in phase 1: Commons thumbnails at **standard widths only**, linked directly with attribution. Non-standard sizes are rate-limited (ADR-009).

### Phase 2 — instant images without storing images (built 2026-12-12, ADR-020)

"Instant" comes from technique, not from hosting:

1. Fixed aspect-ratio boxes (`width`/`height` from the verified ratio), so nothing shifts.
2. A 10 px PNG placeholder inlined as the `<img>` background, visible on first paint.
3. `srcset` over standard Commons widths, with `sizes` computed from the grid and gutters.
4. `preconnect` to `thumb.wikimedia.org`.
5. Prefetch: the target page on hover (ADR-019); on a model page, the neighbours' photos once idle.

Not done, by decision: AVIF/WebP and immutable caching, both of which need self-hosting.
Measured cost of that choice: photos ~40% heavier than AVIF (ADR-020).

**Verification.** `cmd/images` downloads the 330 px variant of every photo, HEAD-checks the rest for derived URLs plus a sample, fixes swapped
dimensions, removes dead variants and drops models with no working photo.
`scripts/check-images-browser.py` loads pages in headless Chrome and checks every `<img>`. Since 2026-12-14 it is offline by default: it makes no Wikimedia requests (see ADR-010, update 2026-12-14).

### Phase 3 — similar cars (built 2026-12-13, ADR-011 option A, ADR-012 option a)

`make similar` runs three offline steps:
1. `cmd/thumbs` downloads the 330 px thumbnail of every model once into the gitignored `.cache/thumbs/` (sequential, resumable). The 47 models with only a tiny original are skipped (ADR-020).
2. `scripts/embed.py` embeds them with OpenCLIP `ViT-B-32` (`laion2b_s34b_b79k`), photos letterboxed to a square, in a pinned local venv. ~99 s on CPU.
3. `scripts/similar.py` computes exact cosine neighbours over all pairs and writes `data/similar.json`: per model, 8 nearest overall and 4 nearest of the same manufacturer not already listed. Models sharing a Commons file are excluded from each other's lists. It also writes the quality and quantization numbers to `data/similar-report.json`.

The content adapter passes each model's lists as page params; the model page renders them as plain links with lazy 330/500 px photos and full attribution. No server, no JavaScript, no vectors in the browser.

Why not a runtime endpoint or browser-side vectors: with one facet the query space is two lists per model, so precomputing is exact and costs nothing at runtime. Binary vectors small enough for the browser (~0.6 MB) return only 53% of the true top-10 ([05-QUANTIZATION.md](05-QUANTIZATION.md)). Revisit if facets multiply.

`scripts/contact-sheet.py` renders random models with their lists from the local cache, for eyeballing.

### Phase 4 — explorer UI (built 2026-12-13, ADR-021, ADR-022)

- `scripts/attributes.py` (part of `make similar`) estimates colour, body style and era from each CLIP embedding, zero-shot → `data/attributes.json`. Labels and swatches: `data/vocab.json`.
- Hugo renders `catalog-index.json` once, as a second output of the home page. It holds what cards, search and filters need for all models; no placeholders.
- `assets/js/` (vanilla ES modules, bundled by Hugo's esbuild; no Node):
  - `catalog.js` — loads and decodes the index; accent-folded search and ranking; srcset URLs rebuilt from one thumbnail;
  - `explorer.js` — `/models/`: search, facet filters with disjunctive counts, sorting, URL state, incremental rendering;
  - `ui.js` — every page: theme, favourites and recently viewed (`localStorage`), keyboard shortcuts with a `?` help dialog, random model, full-screen photo, share, index filters.
- Static HTML stays the source of truth: without JavaScript the paginated list, term pages and model pages work as before.
- Checks: `scripts/check-index.py` (CI) proves the index reproduces `data/models.json`; `check-images-browser.py --explorer` drives the explorer in headless Chrome.

### Order within a year (built 2026-12-14, ADR-026)

`make years` → `make generations` → `make sales`. `cmd/sales` reads the cached Wikipedia text plus one cached WDQS query (P1092) and writes `data/sales.json`: per card (QID, or a generation's slug) known units with their source, or a share of the nameplate's total, or an estimate from page views, and a rank. The content adapter puts the rank into the page weight; the explorer index carries it as `r`. `check-index.py` asserts that both agree.

## External limits that shape the design

| Limit | Effect |
| --- | --- |
| WDQS throttling (1 req/min during the 2026-12-12 outage) | Snapshot, never query at build time (ADR-008) |
| Wikimedia 2026 rate limits: non-standard thumbnail sizes restricted, unauthenticated clients share one key ([rate limits](https://www.mediawiki.org/wiki/Wikimedia_APIs/Rate_limits), [T402792](https://phabricator.wikimedia.org/T402792), [T413570](https://phabricator.wikimedia.org/T413570)) | Standard widths only, single-threaded, thumbnails downloaded once for embeddings; photos are never self-hosted (ADR-009, ADR-010, ADR-020) |
| GitHub Pages: published site ≤ 1 GB, source repo 1 GB recommended, deploy ≤ 10 min, 100 GB/month soft bandwidth; no usage meter, sizes are measured locally (`du public`) ([docs](https://docs.github.com/en/pages/getting-started-with-github-pages/github-pages-limits)) | Pages serves HTML/CSS/JS/JSON only; every photo comes from Commons (ADR-020) |
| Unsplash licence forbids compiling photos into a similar or competing service ([Unsplash](https://help.unsplash.com/articles/2612331-why-can-t-i-compile-photos-from-unsplash-to-replicate-a-similar-or-competing-service)) | No Unsplash (ADR-003) |
| CC BY / CC BY-SA require attribution; BY-SA derivatives stay BY-SA | Per-photo credit; resized derivatives keep the source licence (ADR-004) |
