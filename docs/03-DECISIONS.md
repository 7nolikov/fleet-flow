# 03 — Decisions (ADR list)

Format: context → decision → consequences.

**Status values:**
- **Accepted** — decided by the owner.
- **Proposed** — written by the assistant, needs the owner's yes. Implemented changes that rest on a Proposed ADR are marked.
- **Open** — needs a decision; options listed.

An Accepted ADR is never edited into a different decision. A new ADR supersedes it.

**2026-12-20:** at the owner's request, the context of ADR-001, 003, 007 and 015–018 was rewritten to state each decision on its own merits, without reference to content this repository held before the catalog. The decisions themselves are unchanged.

**2026-12-14:** the owner accepted every ADR that was still Proposed (003, 004, 006–008, 011–013, 015–019, 021–025), as written and implemented. No ADR is Proposed or Open now. Where a later ADR changed an earlier one, the later one wins: ADR-020 over ADR-009 phase 2, ADR-021 over "no JavaScript" in ADR-011/013, ADR-024 over colour as a filter in ADR-022 and the tie order in ADR-023.

**Later the same day:** ADR-026 (owner's choice: order by sales) supersedes ADR-024's second key, page views.

| ADR | Title | Status |
| --- | --- | --- |
| 001 | Scope: a hobby car photo catalog; nothing commercial | Accepted |
| 002 | Hobby governance: no deadline, metrics, launch or revenue | Accepted |
| 003 | Open sources only: Wikidata + Wikimedia Commons; no Unsplash, no press photos | Accepted (2026-12-14) |
| 004 | Licence filter and per-photo attribution; MIT covers code only | Accepted (2026-12-14) |
| 005 | Static site with Hugo, htmx, Tailwind | Accepted |
| 006 | No Kafka, no Mantine | Accepted (2026-12-14) |
| 007 | Tailwind compiled by the standalone CLI before Hugo; no Play CDN, no Node | Accepted (2026-12-14; implemented) |
| 008 | Snapshot data with an offline Go ingest; builds never query Wikidata | Accepted (2026-12-14; implemented) |
| 009 | Images: standard Commons widths in phase 1; self-hosted derivatives in phase 2 | Phase 1 implemented; phase 2 superseded by ADR-020 |
| 010 | Wikimedia client etiquette and the User-Agent contact: the public repository URL | Accepted (implemented) |
| 011 | Similar cars with facets: build-time precompute vs runtime pgvector endpoint | Accepted (2026-12-14; implemented: option A) |
| 012 | Where CLIP embeddings are computed | Accepted (2026-12-14; implemented: option a) |
| 013 | Facet set: manufacturer; brand index kept as an exception at 50% coverage | Accepted (2026-12-14; implemented) |
| 014 | Vector quantization as a separate chapter | Accepted |
| 015 | System fonts; no third-party font CDN | Accepted (2026-12-14; implemented) |
| 016 | Documentation describes only what exists, or labels it "target" | Accepted (2026-12-14; in force for these docs) |
| 017 | CI fails on banned strings and broken internal links | Accepted (2026-12-14; implemented) |
| 018 | No theme, no Hugo Modules; one Go module for the data tools, standard library only | Accepted (2026-12-14; implemented) |
| 019 | Prerender same-site links with Speculation Rules (moderate eagerness) | Accepted (2026-12-14; implemented) |
| 020 | Photos are never stored on our side; speed comes from placeholders, preconnect, neighbour prefetch and exact `sizes` | Accepted (implemented) |
| 021 | Client-side catalog explorer: search, filters, sorting from one JSON index; vanilla JS bundled by Hugo | Accepted (2026-12-14; implemented) |
| 022 | Colour, body style and era estimated from each photo with CLIP zero-shot, labelled as estimates | Accepted (2026-12-14; implemented) |
| 023 | Production years from English Wikipedia infoboxes; newest first is the default order everywhere | Accepted (2026-12-14; implemented) |
| 024 | Year, then popularity (Wikipedia page views) as the order; colour is no longer a filter | Accepted (2026-12-14; implemented); the second key superseded by ADR-026 |
| 025 | Generations as separate cards, from the generation sections of Wikipedia articles | Accepted (2026-12-14; implemented) |
| 026 | Within a year, order by units sold or built; page views only to estimate where no figure exists | Accepted (2026-12-14, owner chose the approach and delegated the method; implemented) |
| 027 | EU registrations (EEA) as a lower bound on units for 2010+ cards | Proposed (2026-12-20; plan, waits for EEA services to return) |

---

## ADR-001 — Scope: a hobby car photo catalog · Accepted (2026-12-12)

**Context.** The owner wants a catalog of car models in which every photo appears instantly, on the owner's personal domain.

**Decision.** The repository is a hobby car photo catalog: models, photos and their credits. Nothing commercial: no booking, sales, payments, accounts, contact forms or invented business details.

**Consequences.** Every page is about cars and their sources; anything else needs a new ADR.

## ADR-002 — Hobby governance · Accepted (2026-12-12)

**Context.** The owner chose this project for enjoyment: instant car photos.

**Decision.**
- No deadline, traffic goal, launch or monetisation.
- The project continues while working on it is enjoyable; if it starts to feel like unpaid work, stop or reclassify it.

**Consequences.** Scope grows only when the owner wants it to.

## ADR-003 — Open sources only · Accepted (2026-12-14)

**Context.** The owner requires open data. Stock-photo licences such as Unsplash's forbid compiling their photos into a similar or competing service. Manufacturer press photos are not openly licensed.

**Decision.** Use Wikidata for models and facets, and Wikimedia Commons for photos. Nothing else.

**Consequences.**
- Photos are uneven: different angles, backgrounds and generations.
- Coverage is 76% of Wikidata car models (2026-12-12).

## ADR-004 — Licence filter and attribution · Accepted (2026-12-14)

**Context.** Most sampled Commons photos are CC BY or CC BY-SA, which require author, licence and source. BY-SA derivatives (resized copies) remain BY-SA.

**Decision.**
- The ingest keeps only photos whose `LicenseShortName` is public domain, CC0, CC BY or CC BY-SA, and drops everything else.
- Every displayed photo shows author, licence (linked) and the Commons file page.
- The repository's MIT licence covers code only.

**Consequences.** Some models will lose their photo. The filter's drop rate gets reported by the ingest.

## ADR-005 — Hugo, htmx, Tailwind · Accepted (2026-12-12)

**Decision.** The owner chose Hugo + htmx + Tailwind. htmx is added only when a page needs it.

## ADR-006 — No Kafka, no Mantine · Accepted (2026-12-14)

**Context.** The owner allowed Kafka "if needed" and named Mantine as an option.

**Decision.**
- **No Kafka.** There is no stream: the data is a snapshot taken by hand.
- **No Mantine.** It is a React library, and React conflicts with Hugo + htmx server-rendered pages.

**Consequences.** Revisit Kafka only if a real event stream appears.

## ADR-007 — Tailwind via the standalone CLI before Hugo · Accepted (2026-12-14; implemented 2026-12-12)

**Context.**
- The Tailwind Play CDN is documented by Tailwind as development-only. An npm/PostCSS toolchain would need Node.js.
- Node.js is not installed locally.
- Hugo 0.170.1's `css.TailwindCSS` refuses the standalone binary. Verified 2026-12-12, error: `binary "tailwindcss" is not a Node.js script`.

**Decision.**
- `scripts/install-tailwind.sh` installs Tailwind CSS 4.3.5 standalone, SHA-256 verified.
- `tailwindcss` compiles `styles/main.css` → `assets/css/main.css` before Hugo. Sources are scanned via `@source` on `layouts/` and `content/`.
- Hugo minifies, fingerprints and adds SRI.
- Hugo's security policy stays at defaults: no external binaries are executed by Hugo.

**Consequences.**
- Two build steps, wrapped by `make` and the workflow.
- `make dev` runs the Tailwind watcher next to `hugo server`.
- The generated CSS is gitignored. Compiled CSS: ~6.7 KB gzipped (2026-12-14).

## ADR-008 — Snapshot with an offline Go ingest · Accepted (2026-12-14; implemented 2026-12-12)

**Context.**
- WDQS rate-limited to 1 request/min during an outage on 2026-12-12.
- A build must not depend on a third-party service.

**Decision.**
- A Go CLI produces `data/models.json`, which is committed.
- WDQS only for the model list; the Action API (`wbgetentities`, 50 IDs per request) for fields; Commons `imageinfo` for licence and size.
- Retries honour `Retry-After`.

**Consequences.**
- Data is as fresh as the last manual run.
- Diffs of `data/models.json` show what changed upstream. It is written one model per line, sorted by QID, so diffs stay line-sized.
- Implemented in `cmd/ingest` with no third-party Go dependencies. Run with `make ingest`. A run also writes `data/ingest-report.json`: kept/dropped counts with reasons, licence counts, property coverage, request count and duration.

## ADR-009 — Image delivery in two phases · Phase 1 implemented; phase 2 superseded by ADR-020 (2026-12-12)

**Context.**
- GitHub Pages caps a published site at 1 GB, against an **estimated** ~3 GB for 10k photos × 4 widths × 2 formats.
- Wikimedia restricts non-standard thumbnail sizes (2026).

**Decision.**
- **Phase 1:** link Commons thumbnails at standard widths only, with attribution.
- **Phase 2:** download each photo once at standard widths and encode AVIF/WebP with content-hashed names. Serve them from a VPS or R2 + CDN with immutable caching.

**Consequences.**
- Phase 1 is not "instant"; phase 2 is where the instant-image techniques apply.
- Standard widths confirmed (MediaWiki "Common thumbnail sizes", `$wgThumbnailSteps`): 20, 40, 60, 120, 250, 330, 500, 960, 1280, 1920, 3840. Phase 1 uses 330, 500, 960 and 1280 in `srcset`, and never a width at or above the original's.
- The Commons API returns thumbnail URLs with `utm_*` tracking parameters. The ingest strips every query string before storing a URL.
- Every `<img>` has `width`/`height` from the intrinsic ratio, `decoding=async`; the first row is `loading=eager fetchpriority=high`, the rest lazy.
- **Correction, 2026-12-12.** Two bugs in the first snapshot:
  - When the original was narrower than the 960 px probe (1,191 models), the API returned no thumbnail, and the ladder fell back to the original file.
  - TIFF files (2 models) linked the `.tif` original, which Chrome does not display.
  - Fix: thumbnail URLs are now also derived from the original URL. TIFF uses `lossy-page1-<w>px-<name>.jpg`, SVG uses `<w>px-<name>.png`.
- **Originals are linked only when no standard step fits** (original at most 330 px wide; 47 models). A verification run got HTTP 429 with `Retry-After: 600` on an original from `upload.wikimedia.org` within a minute, while thumbnails answered normally. For originals between two steps, the page therefore uses the step below the original, never the original.

## ADR-010 — Wikimedia client etiquette and User-Agent contact · Accepted (2026-12-13)

**Context.** Wikimedia's User-Agent policy asks clients to identify themselves with contact information. Putting the owner's handle, repository or email in requests discloses identity to a third party. That is the owner's call.

**Options:**
- (a) a generic UA with no contact;
- (b) a UA naming the public repository URL;
- (c) a UA with a dedicated contact address.

**Decision (owner delegated the choice; 2026-12-13): (b).** Every request sends

`fleet-flow/1.0 (https://github.com/7nolikov/fleet-flow; contact: GitHub issues) Go-http-client`

in the policy's format: client/version, contact in brackets, library.
- The repository URL is already public (the site footer links it), so it discloses nothing new. It gives Wikimedia operators a working channel (issues) without publishing an email address.
- (a) breaks the policy, which asks for contact information; anonymous clients are the first to be blocked.
- (c) would need a dedicated mailbox to set up and watch. If one ever exists, add it after the URL.
- Before this decision the default was `fleet-flow-ingest/0.1 (hobby project; one request at a time)`: the project name without a contact. All earlier runs and a few ad-hoc `curl` checks (`fleet-flow-check`) used project-name UAs.
- `-user-agent` on each command overrides it.

**Fixed regardless:**
- single-threaded requests;
- standard sizes only;
- honour `Retry-After`;
- one-time downloads.

**Update 2026-12-14 (within this decision): the browser check no longer loads photos from Commons.** `make check-images` started a fresh headless Chrome per page, with no shared cache and a 6,000 px window, so every run pulled ~12k thumbnails in parallel bursts. That is a browser's User-Agent with no contact, not one request at a time. A run on 2026-12-14 got images refused mid-run (they returned 200 minutes later), which is Commons throttling. The risk is this machine's IP and the shared anonymous quota, so the Go tools could be throttled too. Site visitors are not affected.
- Default (offline): every Commons URL in the served HTML, JSON and JS is rewritten to the local test server. It answers with an SVG stub whose width is the URL's variant width and whose ratio comes from `data/*.json`. Unknown URLs return 404 and fail. Chrome gets `--host-resolver-rules=MAP *.wikimedia.org ~NOTFOUND`, so a URL that escapes the rewrite fails instead of reaching Commons. The JS bundle's SRI hash is checked against the published file, then recomputed for the rewritten bundle.
- What this proves: templates and JS render the data correctly (ratio boxes, srcset, explorer, lightbox). Whether the data matches Commons stays the job of `cmd/images` (sequential, this User-Agent, `Retry-After`).
- Negative tests (2026-12-14): with the rewrite off, all 13 images of a model page fail (so nothing reached Commons); a wrong ratio in the data and an unknown URL both fail. Full run: 329 pages, ~12k images, 0 bad, 14 explorer scenarios pass, 3 min (7 min live).
- `--live` (`make check-images-live`): real Commons, at most 5 pages, 5 s apart. An image that fails is re-checked with one HEAD request under this User-Agent. 404 or a non-image answer fails; anything else stops the run as "inconclusive, throttled".

## ADR-011 — Similar cars with facets: where the query runs · Accepted (2026-12-14; implemented 2026-12-13: option A)

**Context.** Hugo's precompute only works while the query space is enumerable. For k independent facets with nᵢ values it costs ∏(nᵢ+1) result sets.

**Options:**
- **(A) Build-time precompute.** Top-k per model per facet value, as static HTML/JSON. No server. Breaks with many combined facets.
- **(B) Runtime Go endpoint with Postgres + pgvector on a VPS, called by htmx.** Arbitrary filter combinations. Adds a server, a database and their operations. Filtered HNSW recall is a known risk; verify pgvector's iterative index scans before relying on them.

**Decision: (A).** ADR-013 left one facet, manufacturer, so the query space is two lists per model:
- "Similar cars": the 8 nearest models overall;
- "More from the same manufacturer": the 4 nearest models sharing a manufacturer, excluding those already in the first list.

Both are exact (brute-force cosine over all pairs) and computed offline by `scripts/similar.py`. They are committed as `data/similar.json` (slugs only) and rendered as plain links with lazy photos. No server, no JavaScript, no vectors shipped to the browser. Models that use the very same Commons file are never each other's neighbours.

**Consequences.**
- Arbitrary filter combinations are not possible. If more facets appear, revisit (B), or ship binary vectors to the browser (ADR-014 gives the recall numbers for that).
- Cost: each model page gains up to 12 cards (photo + attribution). Measured on 2026-12-13: `public/` 101 MB → 231 MB (23% of the 1 GB Pages limit), model page 2.2 KB → ~3.7 KB gzipped. Cards are kept small on purpose: only the 330/500 px variants, no inlined placeholder (they are lazy and below the fold). With all variants and placeholders it was 299 MB.
- Only identical Commons files are excluded. Near-duplicates remain: different files of the same car, or two Wikidata items for one model (seen: "Porsche 924" / "Porsche 924 Le Mans", two "Fiat Croma" items), can top each other's lists. Known limit, not fixed.
- Results are as good as one photo per model allows; the score reflects the photo (angle, setting, era of the photograph) as much as the car. Measured below.

**Measured (2026-12-13, `data/similar-report.json`).** 
- Embedded: 9,545 of 9,592 models. The other 47 only have a tiny original file, which is not downloaded (ADR-020); they get no lists and appear in nobody's.
- Lists: 9,545 with "Similar cars", 7,767 with a non-empty same-manufacturer list. `data/similar.json` is 3.1 MB (1.0 MB gzipped), slugs only.
- Quality proxy: among models with a manufacturer, **13.7%** of their top-8 neighbours share a manufacturer, against **1.4%** for random pairs (×10). The photo alone, with no metadata, recovers the maker that often.
- Pre-processing: letterboxing the photo to a square ("pad") scored 13.7%, the default centre crop 12.7%. Pad is used: car photos are wide, and a centre crop cuts off the front and back.
- Eyeballed: a contact sheet of 14 random models with their lists on the final data, plus 12 on an early partial run (`scripts/contact-sheet.py`). Neighbours match era, body type and class (pre-war tourers, microcars, Group C prototypes, light trucks). Some matches follow the photo's setting or colour more than the car.
- 188 models share 93 Commons files; they are excluded from each other's lists.

## ADR-012 — Where CLIP embeddings are computed · Accepted (2026-12-14; implemented 2026-12-13: option a)

**Context.** The Go ecosystem has no mainstream CLIP inference. ~10k images is a one-off batch.

**Options:**
- (a) a Python batch script run once, outputting vectors to a file;
- (b) ONNX Runtime from Go;
- (c) a hosted embedding API.

**Decision: (a).** `scripts/embed.py` with OpenCLIP `ViT-B-32`, weights `laion2b_s34b_b79k` (Hugging Face `laion/CLIP-ViT-B-32-laion2B-s34B-b79K`, revision `1a25a446712ba5ee05982a381eed697ef9b435cf`), in a local venv pinned by `scripts/requirements-embed.txt`.
- Input: the 330 px thumbnails, downloaded once by `cmd/thumbs` into the gitignored `.cache/` (sequential, User-Agent per ADR-010). They are a local build input only; nothing is published (ADR-020).
- Vectors stay in `.cache/` too (9,545 × 512 × 4 B ≈ 19.5 MB as float32). Only the neighbour lists are committed.

**"Is CPU fast enough" (was unverified).** Yes: on an Apple M3, CPU only, 9,545 images in ~99 s (~97 images/s). On the GPU (MPS), a 1,131-image run took 7.7 s (~146 images/s). Downloading the thumbnails took 24 min 50 s (9,999 requests, sequential; 454 HTTP 429 answers with `Retry-After: 1`). The thumbnail download is the slow step, not the model.

## ADR-013 — Facet set · Accepted (2026-12-14; implemented 2026-12-12)

**Context.** Coverage over the 9,592 kept models in the 2026-12-12 snapshot (`data/ingest-report.json`):

| Candidate | Property | Models | Share |
| --- | --- | --- | --- |
| Manufacturer | P176 | 8,233 | 86% |
| Brand | P1716 | 4,812 | 50% |
| Brand or manufacturer | P1716 ∪ P176 | 8,612 | 90% |
| Class (body style, segment) | P279 | 4,352 | 45% |
| Year / decade | P571, else P729 | 590 | 6% |
| Country of origin | P495 | 370 | 4% |

Rule: a facet under ~60% coverage is not a facet.

**Decision.**
- **Manufacturer** facet: P176.
- **Brand** index: P1716 only. An exception to the 60% rule: the names ("Chevrolet", "Lexus") are what people look for, and they are exact where present.
- Filling brand from the manufacturer was tried and rejected. It raised coverage to 90%, but produced duplicates such as "Ford" (brand) next to "Ford Motor Company" (manufacturer used as a brand), and labelled manufacturers as brands on model pages.
- Class, year and country are shown on the model page when present, and are not facets.

**Consequences.**
- Half the models are absent from the brand index; all of them are in `/models/`, and 86% are in the manufacturer index.
- Facets are plain links to Hugo term pages. No JavaScript, so htmx is not needed in phase 1.
- Cardinality for ADR-011: 317 brand term pages ("Audi" and "AUDI" merge into one), 921 manufacturer term pages.

## ADR-014 — Vector quantization as a separate chapter · Accepted (2026-12-12)

**Decision.** When phase 3 exists, add a chapter comparing `halfvec` and binary quantization against `vector`: recall@10 versus memory, on the same CLIP embeddings.

**Done 2026-12-13:** [05-QUANTIZATION.md](05-QUANTIZATION.md). Measured without pgvector (ADR-011 chose no database), with the same arithmetic in NumPy.

## ADR-015 — System fonts · Accepted (2026-12-14; implemented 2026-12-12)

**Context.** A web-font CDN (e.g. Google Fonts) adds a third-party request on every page view and tells that party who visits.

**Decision.** System font stack only.

**Consequences.** No external requests for text rendering.

## ADR-016 — Documentation describes only what exists · Accepted (2026-12-14; in force for these docs)

**Context.** Documentation that describes features which do not exist misleads readers and future work alike.

**Decision.** Every component in the docs is labelled built or target. Numbers carry a date and method; estimates say "estimate".

## ADR-017 — CI output checks · Accepted (2026-12-14; implemented 2026-12-12)

**Decision.** `scripts/check-output.sh` fails the build if the output contains any of these:
- the Tailwind Play CDN (ADR-007), Google Fonts (ADR-015) or inline `onclick=`;
- a photo (`<img>` src or srcset) from any host other than `thumb.wikimedia.org` / `upload.wikimedia.org` (ADR-003, ADR-020);
- any root-relative `href`/`src` under the base path that has no matching file;
- any root-relative `href`/`src` outside the base path (e.g. `href=/` on a `/fleet-flow/` site);
- a model, list or term page without photos.

**Consequences.**
- These regressions cannot deploy.
- Verified to fail on an injected banned string, a broken link and an `href=/` that escapes the base path (2026-12-12), and on photos from two foreign hosts in `src` and `srcset` (2026-12-20).

## ADR-018 — No theme, no Hugo Modules · Accepted (2026-12-14; implemented 2026-12-12)

**Context.** The site has a handful of layouts. A theme or Hugo Modules would bring upgrades to track and markup nobody here wrote.

**Decision.**
- Hand-written layouts; no theme, no Hugo Modules.
- One Go module, `github.com/7nolikov/fleet-flow`, for the offline data tools (`cmd/`), standard library only; no `go.sum`.

**Consequences.** No theme or dependency upgrades to track.

## ADR-019 — Prerender same-site links with Speculation Rules · Accepted (2026-12-14; implemented 2026-12-12)

**Context.** The goal is that the next page feels instant. A static site can ask supporting browsers (Chromium-based) to prerender a page when the user shows intent.

**Decision.**
- One inline `<script type="speculationrules">` in `baseof.html`: prerender links under the site's base path, `eagerness: "moderate"` (hover or pointer-down).
- No JavaScript library, no prefetch of whole lists.

**Consequences.**
- Browsers without support ignore the script; nothing breaks.
- Moderate eagerness costs one extra page load per hovered link, and a prerendered page fetches its eager images too. Commons serves those, so this adds load to Wikimedia. Revisit if phase 2 moves images to own hosting.

## ADR-020 — Photos are never stored on our side · Accepted (2026-12-12)

**Context.**
- Self-hosting was measured on 30 random models (2026-12-12). JPEG thumbnails as Commons serves them: ~4.8 GB for the full ladder. Re-encoded to AVIF with SVT-AV1: ~2.6 GB at crf 30, ~1.8 GB at crf 38. That fits Cloudflare R2's free 10 GB, but needs a Cloudflare account, a DNS move and an upload pipeline.
- Commons thumbnails come from a CDN (`x-cache-status: hit-front` on a sample) with `access-control-allow-origin: *`. They are JPEG/PNG/GIF only: `Accept: image/avif` still returns `image/jpeg`. There is no `Cache-Control`; browsers cache them heuristically from `Last-Modified`.

**Decision (owner).** No image files are stored or served by this project. Photos are linked from Commons. Speed comes from:
1. **Placeholders:** a 10 px PNG data URI per photo (~280–460 bytes), made from the 330 px Commons thumbnail and stored in `data/models.json` as text. It is the `<img>` background, so the box shows the photo's colours from first paint. Photos with transparency get none, because the backdrop would show through.
2. **`preconnect`** to `thumb.wikimedia.org` on every page.
3. **Neighbour prefetch:** on a model page, once idle, the previous and next photos are fetched with the same `sizes`/`srcset`. The browser picks the same candidate it will need on the next page.
4. **Exact `sizes`**, computed from the grid and gutters, so no card downloads a larger width than it shows.

**Verification (`cmd/images`, `make images`).**
- The smallest variant (330 px, the one cards load) is downloaded for every model. It must be a displayable image, its aspect ratio must match the stored width/height, and it becomes the placeholder. Swapped dimensions (EXIF rotation) are corrected; other mismatches are reported. The 20 px step was tried first and dropped: almost never cached, so every request made Commons render one, and rendering is rate-limited (HTTP 429).
- The other variants are HEAD-checked for two groups. (1) All models whose thumbnail URLs are derived by us rather than returned by the API: original ≤ 960 px wide, or TIFF/SVG. (2) A random sample of 300 of the rest, which differ from an API-returned URL only in the width number. Checking every variant (~46k requests, 3–5 hours) was judged not worth it; `-sample -1` does it.
- Tiny originals (≤ 330 px) are not fetched: they come from the API, and original downloads are rate-limited.
- Failing variants are removed; a model with no working variant is dropped. Results: `data/images-report.json`.
- `scripts/check-images-browser.py` loads built pages in headless Chrome and fails if any `<img>` does not load or its decoded ratio differs from its attributes by more than 2%. Offline since 2026-12-14 (ADR-010 update).

**Results, 2026-12-12.**
- `cmd/images`: 9,592 models, 11,432 variants requested, 0 failures, 0 aspect-ratio mismatches, 0 models dropped. Placeholders for 9,537 models; none for 47 tiny originals (not fetched) and 8 photos with transparency. 11,432 requests, 45 min, no HTTP 429 once originals were no longer fetched.
- Variants not requested: 23,528, belonging to models whose URLs follow the API's own template. The 300-model random sample of those had 0 failures.
- Headless Chrome: all 200 list pages (9,592 cards) at DPR 1, and 111 model pages at DPR 2 (11 edge cases: TIFF, SVG, GIF, narrow originals; plus 100 random). 0 images failed to load or had a wrong ratio.
- Negative test: a corrupted URL and a wrong `height` attribute both fail the browser check.

**Consequences.**
- No AVIF: photos are ~40% heavier than self-hosted AVIF would be.
- Repeat visits depend on heuristic caching of Commons responses.
- Zero storage, zero hosting cost, zero upload pipeline. Pages stays well within its 1 GB limit.
- Phase 2 as written in ADR-009 is dropped. Phase 3 (similar cars) is unaffected: it needs vectors, not image files.

**Update 2026-12-13 (link rot).** Phase 3 downloaded every 330 px thumbnail once more. One of 9,545 URLs (Q113039685) returned 404 a day after verification: the Commons file had been renamed, and only the description page redirects, not the thumbnail. The snapshot entry was corrected by hand; the 4 new URLs answer 200. Hotlinking makes this a standing risk: re-run `make images` (or `cmd/thumbs`) before relying on an old snapshot.

## ADR-021 — Client-side catalog explorer · Accepted (2026-12-14; implemented 2026-12-13)

**Context.** The owner asked for the best possible browsing UX: search, sorting, filters, and other conveniences. The site is static on GitHub Pages (ADR-005, ADR-020); there is no server to query. Static term pages (ADR-013) cover one facet value at a time and no text search. This revises "no JavaScript" in ADR-011 and ADR-013 and the 60% facet rule of ADR-013, for the explorer only.

**Decision.**
- **One index.** Hugo renders `catalog-index.json` once per build, as a second output of the home page (`layouts/home.catalog.json`, `layouts/partials/search-index.html`): per model the label, slug, manufacturer/brand ids, Wikidata class, year, country, the first thumbnail URL and widths, aspect ratio, author, licence and the estimated attributes (ADR-022). Dictionaries hold the 921 manufacturers, 317 brands and licences. Placeholders are left out. 2.8 MB raw, 0.64 MB gzipped (Pages serves gzip), fetched once on first use.
- **Explorer on `/models/`** (`assets/js/explorer.js`):
  - instant search, accent-folded (Škoda = skoda), ranking title prefix above word match above other fields; it also matches brand, maker, class, colour, body and era words, so "red convertible" works;
  - filters with live disjunctive counts: production decade and in production now (ADR-023), body style, era (estimated, labelled), brand, manufacturer, country (Wikidata, labelled with their coverage), photo licence; OR within a filter, AND across;
  - sorts: newest first (the default without a query; within a year most popular first, ADR-024), most popular, best match (the default with one), name A–Z/Z–A, oldest first, manufacturer, shuffle (seeded, so a shuffled URL is stable);
  - all state in the URL (shareable; back/forward work; returning from a model page restores how far the list was scrolled);
  - incremental rendering (48 cards per batch, infinite scroll plus a button).
- **Site-wide** (`assets/js/ui.js`): header search on every page (`/` focuses it), random model (`R`), ←/→ for previous/next model, favourites in `localStorage` (heart on every card, a header counter, `?fav=1` view), dark theme (OS default, toggle remembered, no flash), full-screen photo view (largest standard thumbnail, never the original), share/copy link, instant filter on the brand and manufacturer indexes.
- **No Node, no framework.** Vanilla ES modules bundled and minified by Hugo's built-in esbuild (`js.Build`): 19 KB, 7.7 KB gzipped, one fingerprinted file with SRI. htmx was not needed.
- **Progressive enhancement.** Without JavaScript every page still works: the static paginated list, term pages, model pages.

**Verification.**
- `scripts/check-index.py` (in `make check` and CI) rebuilds what the JS derives from the index — every srcset URL, Commons page, licence, maker and brand — and compares it with `data/models.json` for all 9,592 models. On the first run it found a real bug: licences deduplicated by name lost their URL variants (`http` vs `https`) for 1,434 models; fixed by keying on name and URL.
- `scripts/check-images-browser.py --explorer` loads the explorer in headless Chrome with query strings and asserts on what it renders: all 9,592 models, a query (`lotus` ranks Lotus first), accent folding (`skoda`), a filter combination, a manufacturer filter equal to its term page (55), zero results showing the empty state, a sort keeping every model; and that every rendered image loads with the right ratio.
- Screenshots checked at 1280 px and 390 px, light and dark.

**Consequences.**
- `public/` 231 MB → 312 MB (31% of the 1 GB Pages limit), mostly the richer header on 10.8k pages. Repeated card classes were folded into five component classes (`.c-media`, `.c-img`, …) and icons into one SVG sprite to hold it there; the full-screen view is built by JS on demand.
- Model page ~5.5 KB gzipped (was ~3.7). List page of 48 cards ~22 KB gzipped.
- Favourites live only in the visitor's browser; nothing is sent anywhere.
- Back-navigation scroll restore is not covered by the automated checks.

**Update 2026-12-20 (within this decision): shortcuts, help, recently viewed.** At the owner's request the keyboard became a first-class way to browse. One table in `ui.js` (`KEYS`) defines every shortcut and feeds both the handler and the help dialog, so they cannot drift apart: `/` search, `J`/`K` next/previous card, `←`/`→` previous/next model, `F` favourite (the focused card, else the model on its page), `V` full-screen photo, `C` copy link, `R` random model, `T` theme, `G` then `H`/`M`/`B`/`N`/`F`/`A` go to home, models, brands, manufacturers, favourites, about; `?` opens the list (also a footer button), `Esc` closes it. Shortcuts are ignored while typing and with modifier keys. They work on any layout: a key that types a Latin letter or `/`/`?` is taken as typed (Dvorak, AZERTY), any other character falls back to the physical key read as US (on a Russian layout `о` is J, `.` is `/`); added 2026-12-20 with a Russian-layout scenario in the browser check. Model pages record their slug in `localStorage` (`ff:recent`, last 12); the home page shows up to 8 as "Recently viewed", with a Clear button, rendered from the index after the page is idle. `check-images-browser.py --explorer` now drives these too: `J J F ?` on the explorer, `F V` on a model page, and recently viewed on the home page (unknown slugs skipped).

## ADR-022 — Attributes estimated from the photo · Accepted (2026-12-14; implemented 2026-12-13)

**Context.** Filters need coverage. Wikidata has a class for 45% of models (437 values, the top one the generic "car"), a year for 6% and a country for 4%. The CLIP image embeddings of ADR-012 exist for 9,545 models.

**Decision.** `scripts/attributes.py` classifies each embedding zero-shot against prompt sets (several phrasings per value, averaged) for:
- **colour:** 10 values (not a filter since ADR-024; kept in the data and in text search) (red, orange, yellow, green, blue, purple/pink, brown/beige, white, silver/grey, black);
- **body style:** 12 values (veteran/vintage, sedan, hatchback, convertible, sports car, SUV/off-road, pickup, van/minibus, microcar, race car, truck, bus);
- **era:** 6 buckets: before 1920, 1920s–30s, 1940s–50s, 1960s–70s, 1980s–90s, 2000s and later.

A value is shown only when its softmax probability is at least 0.5. Results go to `data/attributes.json`; the vocabulary, labels and swatches to `data/vocab.json`, shared by templates and JS. Every place that shows them says "estimated from the photo".

**Measured (2026-12-13, `data/attributes-report.json`, with per-value precision).**
- Coverage at the 0.5 threshold: colour 91.7%, body 92.7%, era 96.3%.
- Era vs Wikidata year (563 models with both): exact bucket 72%, **within one bucket 96%**. Per bucket 53% (1960s–70s) to 83%.
- Body vs Wikidata class (1,538 models whose class maps onto one body style): 71%. Strong: sports car 91%, SUV 89%, truck 93%, van 81%, sedan 76%. Weak against Wikidata: convertible 19% and hatchback 36%, mostly overlapping labels (a convertible sports car is "sports car" in Wikidata). "Veteran / vintage" scores 0% against Wikidata only because Wikidata rarely classes cars that way; by eye it was 12/12 right.
- Colour has no ground truth; a contact sheet of 10 random models per colour was checked by eye: nearly all right (one bus among purple, a silver car among brown).
- Contact sheets of 12 random models per body value on the final version, checked by eye: vintage 12/12, sports car ~11, sedan ~10, hatchback ~8, convertible ~7 (closed coupés slip in). On the earlier version: race car ~8, microcar ~8.

**Iteration (same day).** The first version had "coupe" and "wagon" and split 2000s–10s from 2020s. Reviewing per-value precision and contact sheets showed:
- "wagon" caught sedans, vans and veteran cars (CLIP reads "wagon" as a carriage);
- "coupe" caught 1930s–50s sedans; precision against Wikidata was 6%;
- "2020s" was right 45% of the time.

Coupe and wagon were removed. A veteran/vintage class and better sedan prompts were added. The two newest eras were merged. Body accuracy went from 66% to 71%; era exact from 58% to 72%.

**Consequences.** Filters cover the whole catalog, at the cost of honest but imperfect labels. Logos and close-ups in the photo set get attributes too (e.g. a Fiat badge as "red").

## ADR-023 — Production years from Wikipedia; newest first by default · Accepted (2026-12-14; implemented 2026-12-13)

**Context.** The owner asked for newest models first by default and a focus on the last decade. Wikidata has a year (inception, P571) for 6% of the kept models; a probe of 150 models found any time-valued claim on 10. English Wikipedia articles exist for 71% of them, and their car infobox has a `production` field ("2019–present", "1957–1963").

**Decision.**
- `cmd/years` (`make years`, ~5 min, 328 requests, one at a time, the ADR-010 User-Agent): enwiki sitelinks from Wikidata (`wbgetentities`), then article wikitext 50 titles per request (`prop=revisions`, `redirects=1`). `internal/catalog.ParseProduction` reads the infobox `production` field, else `model_years`; it drops `<ref>`s and comments, takes the smallest and largest year in 1880–this year, and marks "present", "current", "to date" as still in production. Output: `data/years.json` (per QID: article title, section, from, to, ongoing) and `data/years-report.json`.
- **Redirects.** 539 sitelinks are redirects, usually one generation or variant redirected to the nameplate article, whose first infobox covers the whole nameplate (a generation from 2020 would get 2008). Only the section the redirect points to is read (`catalog.Section`); a redirect without a section gets no years. 32 get years this way (e.g. Volvo 740 → "Volvo 700 Series#Volvo 740", 1984–1992).
- **Year used:** Wikipedia production start, else the Wikidata year. Shown as "1984–1992" or "2019–present" on cards and model pages, with a link to the article (and section).
- **Order.** Newest production start first on `/models/`, every brand and manufacturer page, and previous/next; undated models come last. The explorer defaults to "Newest first" without a query. Ties within a year: see ADR-024 (originally: still in production, then latest end year).
- **Side effect handled.** `[frontmatter] lastmod = ["lastmod"]` keeps these dates out of the sitemap's `lastmod`.
- **Last decade.** New explorer filters "Production started" (by decade) and "In production now". The home page leads with the newest models and links to "2010s and 2020s" and "In production now".

**Measured (2026-12-13, `data/years-report.json`).**
- 6,792 of 9,592 models have an English article; 5,550 (57.9%) get production years (5,747 after multi-line infobox values were read whole, ADR-025); with the Wikidata fallback 5,711 (59.5%) have a year.
- 1,173 are still in production; 937 started production in 2017 or later; by decade of start: 2010s 981, 2020s 618 (1,007 and 631 with the Wikidata fallback; 1,638 together in the explorer).
- Against the Wikidata year (429 models with both): same year 311 (72%), within 1 year 380 (89%), within 3 years 397 (93%). Larger gaps are mostly a nameplate vs a generation, or a concept vs production.

**Consequences.**
- 40% of models still have no year; they sort last and fall back to the estimated era (ADR-022) for "oldest first" and for the card subtitle (marked "≈").
- English Wikipedia only; models without an English article get no year.
- Years can go stale as articles change; re-run `make years` with the snapshot.

## ADR-024 — Year, then popularity; colour is not a filter · Accepted (2026-12-14; implemented 2026-12-13)

**Context.** The owner (2026-12-13): colour is not a main criterion; year and generation are. The main order is by year, newest first, and the second by popularity. Generations are ADR-025.

**Decision.**
- **Popularity = English Wikipedia page views of the model's own article over the last 60 days.** It is fetched by `cmd/years` (`prop=pageviews&pvipdays=60`, 50 titles per request; the API returns about 10–17 titles per response, the rest through continuations). A model whose sitelink is a redirect has no article of its own. The redirect target is the nameplate or a sibling ("Suzuki Across" → "Toyota RAV4"), so such a model gets no views rather than borrowed ones. Output: `data/popularity.json` {QID: {views, rank}}.
  - Why not the sitelink count (number of language editions): it measures notability, not current interest, and it ranks old classics above current models.
- **Order everywhere:** production start year, newest first; within a year, most views first; then undated models, by views.
  - On static pages (`/models/`, brand and manufacturer pages, previous/next), the content adapter sets the page **weight** to `(2200 − year) × 100000 + popularity rank`, or `50000000 + rank` when there is no year. Hugo's default order uses weight first.
  - In the explorer, "Newest first" and "Oldest first" use the same keys. A new "Most popular" sort was added.
- **Colour removed** from the explorer filters, the home page tiles and the model-page chips. Old `?color=` links load the unfiltered list. The colour estimate stays in `data/attributes.json` and in text search.
- The home page has "Browse by decade" tiles instead of colour.

**Measured (2026-12-13).**
- 6,252 of 9,592 models (65%) have views.
- Most viewed: Tesla Roadster (160k), Tesla Cybertruck, Toyota Land Cruiser, Toyota RAV4, Volkswagen Beetle.
- `cmd/years` now makes 1,349 requests in 14.6 min (it was 328 in 5 min without views). Fetched data is cached in `.cache/enwiki.json` (125 MB, gitignored); `go run ./cmd/years -cached` re-derives offline.

**Verification.** Headless Chrome checks:
- the first card of the home page equals the first card of the explorer default;
- "Most popular" starts with the most viewed model;
- there is no colour filter, and an old `?color=red` link shows all models;
- a decade + body filter combination works.

**Consequences.**
- Page views drift; the order changes when `make years` is re-run.
- The 35% of models without views sort last within their year.
- Views reflect English-language interest.

## ADR-025 — Generations as separate cards · Accepted (2026-12-14; implemented 2026-12-13)

**Context.** The owner (2026-12-13): generations must be separate cards. Many catalog items are a whole nameplate. For example "Toyota RAV4" is one item covering 1994 to the present, with one photo. Wikidata rarely has generation items with photos. The English Wikipedia article usually has a section per generation ("Fifth generation (XA50; 2018)"), each with its own infobox, photo, years and model code.

**Decision.** `cmd/generations` (`make generations`) works from the Wikipedia cache that `cmd/years` writes, plus Commons imageinfo (45 requests). For every model whose sitelink is an article (not a redirect):
- **Parse** (`catalog.Generations`): a section counts when its heading names a generation ("Third generation", "3rd generation", "Generation 3"). It runs to the next heading of the same or a higher level, so facelift and market subsections stay inside it. A repeated ordinal keeps the first section. From the section's infobox it reads `production` (whole multi-line values), `model_code` and `image`. It also reads the section's own `{{Main}}`; a `{{Main}}` inside a subsection points to a variant and is ignored.
- **Existing items first.** A generation becomes an existing catalog item when that item already stands for it, matched in this order:
  - an item whose sitelink redirects to that section (by heading or anchor);
  - the section's `{{Main}}` article;
  - the same photo file.
  
  This prevents duplicate cards for generations that have their own item, such as the Honda Civic generations.
- **New cards otherwise**, when the section has a Commons photo under an accepted licence (ADR-004). Files local to enwiki, often non-free, are missing on Commons and are dropped.
  - Label: "Toyota RAV4 V (XA50)", from the article title without its disambiguator, a Roman numeral and the code.
  - Slug: the label plus the nameplate QID and `-g<n>`.
  - The card inherits the nameplate's brand, manufacturer, class, country and popularity (ADR-024). It has its own photo and years, and links to the article section.
  - No placeholder is generated: these cards are lazy and below the fold. No similar cars and no photo estimates are shown, since those belong to the nameplate photo.
- **Families.** A nameplate with at least two generation cards (new or existing) becomes a family.
  - Its page stays at the same URL, so favourites and similar-car links still work, and shows "N generations of …" with every generation. Generations without a free photo are listed as text.
  - It is left out of every list, the explorer and previous/next (`build.list = never`; `render = always` keeps the page), so a "1994–present" nameplate never sits next to its own generations.
  - Every generation page shows the same block with itself highlighted.

**Measured (2026-12-13, `data/generations-report.json`).**
- 849 articles with two or more generation sections, 2,777 sections in total.
- 737 families:
  - 2,128 new generation cards (2,120 with years);
  - 245 generations matched to existing items (via `{{Main}}`, photo or redirect);
  - 92 generations listed without a card.
- Overall, 321 sections had no photo, 30 had a photo under a disallowed licence, and 2 had a photo missing on Commons.
- The site lists 10,983 cards (9,592 − 737 + 2,128). `public/` 313 MB → 356 MB.
- Spot checks of random families (Ford Laser I–V, Nissan Primera P10/P11/P12, Toyota RAV4 XA10–XA60) were right.
- The parser fix also gave 197 more models production years: 5,550 → 5,747.

**Verification.**
- `check-index.py` applies `data/generations.json`: families are absent from the index, and generation cards carry the nameplate's makers and brands with their own photo.
- The explorer check finds the RAV4 generations as separate cards.
- In headless Chrome, 60 random generation pages loaded 318 images with 0 bad.

**Consequences.**
- Generation cards depend on Wikipedia section structure and English Wikipedia only.
- Years of a generation can cover several markets (Dacia Sandero I: 2007–2019, Brazil to Iran).
- "Most popular" groups the generations of a popular nameplate together, because they share its page views.
- Re-run `make years` then `make generations` together.

## ADR-026 — Within a year, order by units sold or built · Accepted (2026-12-14; implemented)

**Context.** The owner (2026-12-14): within a year, order models by popularity in the world, meaning sales, not Wikipedia page views (ADR-024). No open source has world sales per model; JATO and Focus2Move sell them (excluded by ADR-003 and free tiers only). Measured in the open sources (2026-12-14):
- Wikidata P1092 "total produced": 443 catalog models. Production, not sales, but the same order of magnitude for cars.
- Wikipedia infoboxes with a unit count ("1964–1968 (133 units)", "6.3 million units"): ~850 articles; 15 of 15 sampled were right.
- Wikipedia "Sales" tables: ~1,090 articles, each for different markets (196 China only; RAV4: US, Canada, Mexico, Japan, Europe). Summed, they measure which markets an article covers, not world sales. Not used.
- Totals in prose ("World production totalled 4.5 million units"): noisy; ~70% right on a broad pattern, ~80% with total markers.
- "List of best-selling automobiles": 3 of its 72 nameplates are catalog items (Corolla, Golf, Civic, Camry are not items; their generations are). Not used.
- Page views vs known units: log-log correlation r ≈ 0.4.

The owner was offered: known sales first, then views (chosen); sums of market tables; keep views; paid data. The owner asked for the best variant of the first.

**Decision.** `cmd/sales` (`make sales`, offline except one cached WDQS query) gives every listed card a score in units and a rank; the order is production year, then rank, on every list and in the explorer.
- **Known units**, in order of trust:
  1. the infobox count: a model's lead infobox, or a generation section's own infobox;
  2. Wikidata P1092;
  3. a total in the model article's prose: only in a sentence that says it is a total, not about a year, a market, a plant, a rate, another car or a part of the run; at least 100,000 (lower prose figures were mostly partial; small runs are in infoboxes). Section prose is never read: it often states the whole nameplate's total (e.g. "Rambler American III: 4,204,925").
- **A generation without its own figure** gets a share of its nameplate's total, in proportion to its years of production among the generations without figures. This is an estimate, but one made from sales. It applies to new generation cards and to existing items matched to a generation.
- **Otherwise, an estimate from page views.** The cards with both are cut into ten groups by views. Each group's median count is taken (made non-decreasing) and interpolated in log space; the curve is flat beyond the end groups. The median is conservative on purpose: a stated figure outranks a guess of the same size. It also stops hype: on a least-squares fit the Tesla Cybertruck was estimated at 499,000 units, above a Xiaomi SU7 with 381,000 delivered. The upper quartile was tried and let hype win again; the median was kept.
- **Order.** Score descending, then views, then key. Rank goes to Hugo's page weight (as in ADR-024) and to the explorer index (`r`), so both sort identically. "Most popular" is now "Best-selling (est.)".
- **Shown:** a model page shows "Units: N sold or built" with a link to its source, only for known figures. Estimates are not shown as numbers.

**Measured (2026-12-14, `data/sales-report.json`).**
- Listed cards (10,983): known units 1,219; nameplate share 144; estimated from views ~6,600; neither ~3,050 (mostly undated).
- By start decade, the share with a known figure or share: 1950s–1960s ~28%, 1980s ~22%, 2000s ~11%, 2010s ~6%, 2020s ~4%.
- Every text figure (110 after filtering, 144 before) was read. Excluded cases are in `internal/catalog/sales_test.go`.

**Consequences.**
- **Older years change a lot.** 1983: Golf Mk2 (6.3M), Peugeot 205 (5.3M), Ford Orion (3.5M), Corolla E80 (3.3M) lead. 1974: Volvo 200 (2.9M), Fiat 131, Citroën CX.
- **Recent years barely change.** In 2020–2025 few cards have figures, and the estimate keeps the views order among the rest. Changes come from the cards that do have one (Suzuki Swift IV, Xiaomi SU7, Honda N-Box III, BYD Atto 3, RAV4 VI).
- **Known gap:** mass-market cars without a figure are underestimated. The curve is calibrated on cars that state counts, which are mostly small runs (median known figure 6,644). Example: Golf Mk1 (~6.8M real) is estimated at ~145,000 and sorts below the Audi 50 (180,812 known) in 1974.
- Year-proportional shares are crude: early generations of growing nameplates get too much (RAV4 I: 3.3M, first in 1994), the newest too little (a 2025 generation gets one year's share).
- Re-run `make sales` after `make years` and `make generations`.


## ADR-027 — EU registrations (EEA) as a lower bound on units · Proposed (2026-12-20; plan, not built)

**Context.** ADR-026 estimates most cards from page views, and mass-market cars without a stated figure come out too low (Golf Mk1 ~145,000 estimated vs ~6.8M real). The best open source with counts per model is the EEA CO2 monitoring dataset of new passenger cars: one row per registered vehicle type with make (`Mk`), commercial name (`Cn`) and count (`r`), EU + Iceland + Norway, 2010–2025, CC BY 4.0, queryable through the Discodata SQL endpoint (`https://discodata.eea.europa.eu/sql`, tables such as `[CO2Emission].[latest].[co2cars_2025Pv31]`). Measured on our catalog (2026-12-20): 3,080 of 10,983 cards were produced in 2010 or later, 2,823 of them now estimated from views; 3,712 cards have no year and 4,255 ended before 2010, so EEA cannot touch them. Many 2010+ cards are barely or never sold in Europe (Chevrolet, Cadillac, Buick, Lincoln, Acura, GMC, Daihatsu, Wuling, Baojun, Roewe, Hongqi, Holden, Proton, US- and Japan-only Toyota/Honda/Nissan models): an estimated third to half.

**Availability.** On 2026-12-14 and 2026-12-20 every EEA host except the cached `www.eea.europa.eu` (Discodata, `sdi` catalogue, `climate-energy`, even `status.eea.europa.eu`) answered 503 with the page "Temporary disruption to European Environment Agency online services". Same answer with a browser User-Agent, so it is an outage, not bot blocking; the data needs no account or key. No official mirror found.

**Proposed decision.**
- EU registrations are a **lower bound** on world units, never a replacement: score = max(estimate from views, EU registrations over the card's production years). A figure from the infobox, Wikidata P1092 or prose (ADR-026) still wins. Europe-only counts would otherwise push US and Chinese best-sellers below European niche models, against the owner's "popularity in the world".
- Fetch once: about 16 aggregate queries (sum of `r` by `Mk`, `Cn`, year; one per year), one request at a time with the project User-Agent, cached in `.cache/` like P1092. Results go into `cmd/sales` as one more source.
- Generations: EEA has no generation; split a nameplate's registrations by the generation's production years, as ADR-026 does with nameplate totals.
- Credit "EEA, CC BY 4.0" on the About page.

**Plan.**
1. Wait until Discodata answers 200 (check with one light query, not repeatedly).
2. Prototype in a branch: download the aggregates, match `Mk`/`Cn` to catalog brands and titles (normalised, accent-folded; `Cn` is free text such as "GOLF", "GOLF VARIANT", "VW GOLF").
3. Report before changing the site: how many cards matched, a hand-checked sample of matches, and how the order moves in a few years (e.g. Dacia Sandero, Škoda Octavia, Opel Corsa).
4. The owner decides; if accepted, implement, add a check, and mark this ADR Accepted.

**Consequences (expected).** Only the order within 2010–2025 changes, and only for cars sold in Europe. Matching errors are the main risk, which is why the report comes first.
