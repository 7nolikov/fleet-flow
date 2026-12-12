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

```
            offline, run by hand                         build                     serve
┌──────────────────────────────────────┐   ┌───────────────────────────┐   ┌──────────────────────┐
│ ingest (Go CLI)                      │   │ Hugo                      │   │ GitHub Pages: HTML   │
│  1. WDQS: models with P18 ─────────┐ │   │  content adapter reads    │   │ + CSS + JSON         │
│  2. wbgetentities: labels, facets  │ │   │  data/models.json →       │   │                      │
│  3. Commons imageinfo: licence,    ├─┼──▶│  one page per model       │   │ Image host (VPS or   │
│     author, size                   │ │   │  facet index pages        │──▶│ R2 + CDN): AVIF/WebP │
│  4. licence filter (ADR-004)       │ │   │  JSON output per model    │   │ fixed widths,        │
│  → data/models.json (committed)    │ │   └───────────────────────────┘   │ immutable caching    │
│                                    │ │                                    └──────────────────────┘
│ images (phase 2)                   │ │
│  5. download standard widths once ─┘ │
│  6. encode AVIF/WebP, content hash   │
│  7. upload to image host             │
└──────────────────────────────────────┘
```

### Phase 1 — catalog from a snapshot (built 2026-12-12)

- **Ingest** is a Go CLI run by hand (ADR-008). It writes `data/models.json`, which is committed. A build never calls Wikidata.
- WDQS is used only for the model list. Bulk fields come from the Action API (`wbgetentities`, 50 IDs per request), because WDQS throttles hard: 1 request/min during the 2026-12-12 outage.
- **Hugo** generates pages from the snapshot with a content adapter (`_content.gotmpl`), so the repo holds no thousands of Markdown files.
- Images in phase 1: Commons thumbnails at **standard widths only**, linked directly with attribution. Non-standard sizes are rate-limited (ADR-009).

### Phase 2 — instant images

"Instant" comes from technique, not from a framework:

1. Fixed aspect-ratio boxes, so nothing shifts when an image arrives.
2. A tiny blurred placeholder inlined in HTML, shown on first paint.
3. `srcset` / `sizes` across a fixed width ladder; AVIF with a WebP fallback.
4. Content-hashed file names with `Cache-Control: public, max-age=31536000, immutable`.
5. Prefetch: neighbouring photos with `<link rel="prefetch">`, and the target page on hover.

Images move to a self-hosted origin, because:
- GitHub Pages caps a published site at 1 GB (per older and Enterprise Server docs), against an **estimated** ~3 GB of images;
- the Wikimedia 2026 limits make heavy direct linking fragile.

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
