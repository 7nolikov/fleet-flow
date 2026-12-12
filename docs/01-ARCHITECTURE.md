# 01 — Architecture

"Today" is built. In "Target", phase 1 is built (marked); phases 2 and 3 are not.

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
- `internal/catalog` — data types, licence filter, width ladder, slugs, years; unit-tested.
- `cmd/ingest` — wires them together, writes the snapshot and the report.

## Target

Photos are never stored on our side (ADR-020): every image is a Commons URL. The only
moving parts are two offline commands and a static build.

```
offline, run by hand                         build                       serve
make ingest ─▶ data/models.json ─┐                                   GitHub Pages: HTML, CSS
make images ─▶ verified URLs,    ├─▶ Hugo content adapter ─▶ public/ ─▶ (+ vectors, phase 3)
               placeholders      │                                   Commons CDN: every photo
(phase 3) embeddings ─▶ vectors ─┘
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
`scripts/check-images-browser.py` loads pages in headless Chrome and checks every `<img>`.

### Phase 3 — similar cars with facets (open)

- CLIP image embeddings. Where they are computed is undecided (ADR-012).
- Two candidate designs (ADR-011):
  - **(A) Build-time precompute.** Top-k similar models per page, per facet value, rendered as static HTML and JSON. No server. Valid only while the facet query space stays enumerable: for k independent facets with nᵢ values it costs ∏(nᵢ+1) result sets.
  - **(B) Runtime endpoint.** A Go service with Postgres + pgvector on a VPS, called by htmx. It allows arbitrary filter combinations, and adds a server to run.
- Known risk for (B): HNSW with a selective `WHERE` filter loses recall. pgvector has iterative index scans for this. **Version and behaviour to verify before relying on them.**
- Chapter: `halfvec` / binary quantization vs `vector`, recall@10 against memory, on the same embeddings (ADR-014).

## External limits that shape the design

| Limit | Effect |
| --- | --- |
| WDQS throttling (1 req/min during the 2026-12-12 outage) | Snapshot, never query at build time (ADR-008) |
| Wikimedia 2026 rate limits: non-standard thumbnail sizes restricted, unauthenticated clients share one key ([rate limits](https://www.mediawiki.org/wiki/Wikimedia_APIs/Rate_limits), [T402792](https://phabricator.wikimedia.org/T402792), [T413570](https://phabricator.wikimedia.org/T413570)) | Standard widths, single-threaded, one-time download, self-host (ADR-009, ADR-010) |
| GitHub Pages: 1 GB published site (older and Enterprise Server docs), 100 GB/month soft bandwidth ([docs](https://docs.github.com/en/pages/getting-started-with-github-pages/github-pages-limits)) | Pages serves HTML/CSS/JSON only; images elsewhere (ADR-009) |
| Unsplash licence forbids compiling photos into a similar or competing service ([Unsplash](https://help.unsplash.com/articles/2612331-why-can-t-i-compile-photos-from-unsplash-to-replicate-a-similar-or-competing-service)) | No Unsplash (ADR-003) |
| CC BY / CC BY-SA require attribution; BY-SA derivatives stay BY-SA | Per-photo credit; resized derivatives keep the source licence (ADR-004) |
