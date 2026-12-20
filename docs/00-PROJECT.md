# 00 — Project

**Owner decision, 2026-12-12:** fleet-flow is a **hobby**, kept for one reason: the owner wants a catalog where car photos appear instantly. It is not a career artefact and not a product (ADR-001, ADR-002).

## Goal

A catalog of car models where **every photo appears instantly**, built from open data, with honest attribution.

## Non-goals

- Revenue, traffic targets, a launch, deadlines (ADR-002).
- Anything commercial: booking, sales, payments, accounts (ADR-001).
- Specifications as the main content. Text answers belong to Wikipedia and LLMs; this project's value is the photo browsing.
- Novelty in image search as such. CLIP + pgvector demos are common (Supabase, Neon). The only new part would be facet filters on similarity search.

## Characteristics

### Scope ceilings

| Item | Ceiling | Source |
| --- | --- | --- |
| Models | 9,592 in the 2026-12-12 snapshot (of 10,386 listed) | `data/ingest-report.json` |
| Photos per model | 1 in phase 1 (the Wikidata `P18` image) | ADR-008 |
| Facets | manufacturer (86% of models); brand index (50%) | ADR-013 |
| Runtime services | none: similar cars are precomputed lists (phase 3); search and filters run in the browser from one JSON index (ADR-021) | ADR-011, ADR-021 |

### Quality targets — *target, not measured*

| Attribute | Target |
| --- | --- |
| Instant photos | No layout shift on image load. Placeholder visible on first paint. Next/previous photo already in the browser cache before the click. |
| Page weight | Catalog page HTML + CSS without images under 50 KB compressed |
| Longevity | A pinned Hugo binary plus the pinned Tailwind binary rebuild the site with no other downloads, except images (ADR-007, ADR-008) |
| Honesty | Every photo shows author, licence and source link. The output check fails the build on known-bad strings and broken internal links. |

### Data facts (dated, with method)

| Fact | Value | Method, date |
| --- | --- | --- |
| Car models in Wikidata (`P31 = Q3231690`) | 13,586 | WDQS `COUNT`, 2026-12-12 |
| …with an image (`P18`) | 10,386 (76%) | same query |
| Commons image width, random sample of 50 | median 2629 px; 30/50 ≥ 2000 px; 8/50 < 1200 px | Commons `imageinfo` API, 2026-12-12 |
| Licences in the same sample | 12 PD, 12 CC BY-SA 3.0, 9 CC BY-SA 4.0, 5 CC BY-SA 2.0, 3 CC BY 2.0, 2 CC BY 4.0, others | `extmetadata.LicenseShortName`, 2026-12-12 |
| Image storage if self-hosted | JPEG ladder ~4.8 GB; AVIF ~2.6 GB (crf 30) / ~1.8 GB (crf 38). Not used: photos are not stored (ADR-020) | 30 random models re-encoded with SVT-AV1, 2026-12-12 |
| WDQS availability | rate-limited to 1 request/min during an outage | HTTP 429 response, 2026-12-12 |
| Snapshot: kept / listed | 9,592 / 10,386. Dropped: 604 with no English label, 190 with a licence outside PD/CC0/CC BY/CC BY-SA | full ingest run, 2026-12-12 |
| Snapshot licences | CC BY-SA 3.0 2,340 (plus 235 `de`), CC BY-SA 4.0 3,024, Public domain 1,546, CC BY 2.0 953, CC BY-SA 2.0 457, CC0 412, others | same run |
| Ingest cost | 496 HTTP requests, 44 min 31 s, one request at a time | same run |
| Build | 12,966 pages plus the catalog index in ~8 s (Hugo 0.170.1, Apple Silicon); `public/` 356 MB, ~36% of the 1 GB Pages limit by our own `du` (231 MB before the explorer UI, 101 MB before similar-car cards); model page ~5.5 KB gzipped; list page of 48 cards ~16–22 KB gzipped; CSS ~6.7 KB gzipped; JS 7.7 KB gzipped; catalog index 3.4 MB, 0.85 MB gzipped (10,983 cards), loaded on first use | `make check`, `du`, `gzip -c`, 2026-12-14 |
| Attributes from photos | colour / body / era shown for 91.7% / 92.7% / 96.3% of models; era exact 72% and within one bucket 96% of the Wikidata year; body matches the Wikidata class 71% | `data/attributes-report.json`, 2026-12-13 (ADR-022) |
| Production years | 5,550 of 9,592 models (57.9%) from English Wikipedia infoboxes; 5,711 (59.5%) with the Wikidata fallback; 1,173 still in production; 937 started in 2017 or later; same year as Wikidata for 72%, within 3 years for 93% | `data/years-report.json`, 2026-12-13 (ADR-023) |
| Popularity | 6,252 of 9,592 models (65%) have English Wikipedia page views (60 days) for their own article; 1,349 requests, 14.6 min for years and views together | `data/years-report.json`, 2026-12-13 (ADR-024) |
| Generations | 849 nameplate articles with 2+ generation sections (2,777 sections) → 737 families: 2,128 new generation cards, 245 generations matched to existing items, 92 listed without a free photo. Listed cards 10,983 (9,592 − 737 + 2,128); `public/` 356 MB | `data/generations-report.json`, 2026-12-13 (ADR-025) |
| Units sold or built | 1,219 of 10,983 listed cards have a known figure (infobox 855, Wikidata 307, prose 110 over all cards) plus 144 nameplate shares; the rest are estimated from page views (log-log r ≈ 0.41 with known figures). 2020s: 32 of 885 cards have a figure or share | `data/sales-report.json`, 2026-12-14 (ADR-026) |
| Photo link rot | 1 of 9,545 thumbnail URLs returned 404 one day after verification: the Commons file was renamed (old name now a redirect). Fixed in the snapshot by hand. Re-run `make images` before trusting old snapshots | `cmd/thumbs`, 2026-12-13 |
| Similar cars | 9,545 models embedded in ~99 s on CPU; top-8 neighbours share the manufacturer 13.7% of the time vs 1.4% for random pairs | `data/similar-report.json`, 2026-12-13 (ADR-011, ADR-012) |

## Built vs target

| Component | State |
| --- | --- |
| Compiled CSS, CI with output checks | **built** |
| Ingest CLI (Wikidata + Commons snapshot) | **built**, phase 1 |
| Catalog pages from the snapshot (Hugo content adapter), brand and manufacturer index pages | **built**, phase 1 |
| Prerender on hover (Speculation Rules) | **built** (ADR-019) |
| Instant images without storage: placeholders, preconnect, neighbour prefetch, exact `sizes`, every URL verified | **built**, phase 2 (ADR-020) |
| Self-hosted AVIF/WebP | dropped (ADR-020) |
| Similar cars: 8 nearest overall + 4 nearest of the same manufacturer, precomputed from CLIP embeddings | **built**, phase 3 (ADR-011 A, ADR-012 a) |
| Explorer: instant search, filters with counts, sorting, URL state; favourites, recently viewed, dark theme, keyboard shortcuts with a help dialog, full-screen photo, random model | **built**, phase 4 (ADR-021) |
| Colour, body style and era estimated from photos | **built**, phase 4 (ADR-022) |
| Production years, newest first by default, last-decade filters | **built** (ADR-023) |
| Order: year, then popularity (Wikipedia page views); colour not a filter | **built** (ADR-024); the second key replaced by ADR-026 |
| Order within a year by units sold or built (infobox, Wikidata, prose; nameplate shares; else estimated from views) | **built** (ADR-026) |
| Generations as separate cards | **built** (ADR-025) |
| EU registrations (EEA) as a lower bound on units, 2010+ | target, plan (ADR-027); EEA services down since at least 2026-12-14 |
| Similar cars with arbitrary facet combinations | not built, by design: ADR-011 (A) is Accepted. Revisit only with more facets: ADR-011 (B) or browser-side vectors (ADR-014 has the recall numbers) |
| Vector quantization chapter (`halfvec` / binary) | **built**: [05-QUANTIZATION.md](05-QUANTIZATION.md) (ADR-014) |

## Governance

- **Decision status (2026-12-14):** every ADR is Accepted; none is Proposed or Open. With that, the planned scope (phases 1–4, years, popularity order, generations) is complete. ADR-026 (sales order) was added and accepted the same day. New work starts with a new ADR. **2026-12-20:** ADR-027 (EEA registrations as a lower bound) is Proposed, as a plan.
- **Hobby rule:** the project continues while working on it is enjoyable. If it starts to feel like unpaid work, stop or reclassify it. There is no other metric.
- Decisions live in `docs/03-DECISIONS.md`. Changing an Accepted decision needs a new entry, not an edit.
- Documentation describes code that exists, or says "target" (ADR-016).
