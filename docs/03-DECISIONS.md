# 03 — Decisions (ADR list)

Format: context → decision → consequences.

**Status values:**
- **Accepted** — decided by the owner.
- **Proposed** — written by the assistant, needs the owner's yes. Implemented changes that rest on a Proposed ADR are marked.
- **Open** — needs a decision; options listed.

An Accepted ADR is never edited into a different decision. A new ADR supersedes it.

| ADR | Title | Status |
| --- | --- | --- |
| 001 | Repurpose fleet-flow as a hobby car photo catalog; remove the fictional rental business | Accepted |
| 002 | Hobby governance: no deadline, metrics, launch or revenue | Accepted |
| 003 | Open sources only: Wikidata + Wikimedia Commons; no Unsplash, no press photos | Proposed |
| 004 | Licence filter and per-photo attribution; MIT covers code only | Proposed |
| 005 | Static site with Hugo, htmx, Tailwind | Accepted |
| 006 | No Kafka, no Mantine | Proposed |
| 007 | Tailwind compiled by the standalone CLI before Hugo; no Play CDN, no Node | Proposed (implemented) |
| 008 | Snapshot data with an offline Go ingest; builds never query Wikidata | Proposed |
| 009 | Images: standard Commons widths in phase 1; self-hosted derivatives in phase 2 | Proposed |
| 010 | Wikimedia client etiquette and the User-Agent contact | Open |
| 011 | Similar cars with facets: build-time precompute vs runtime pgvector endpoint | Open |
| 012 | Where CLIP embeddings are computed | Open |
| 013 | Facet set | Open |
| 014 | Vector quantization as a separate chapter | Accepted |
| 015 | System fonts; no third-party font CDN | Proposed (implemented) |
| 016 | Documentation describes only what exists, or labels it "target" | Proposed (in force for these docs) |
| 017 | CI fails on banned strings and broken internal links | Proposed (implemented) |
| 018 | No theme, no Hugo Modules; Go module removed until the ingest exists | Proposed (implemented) |

---

## ADR-001 — Repurpose as a hobby car photo catalog · Accepted (2026-12-12)

**Context.** The site presented "AutoRent", a rental business in Barcelona that does not exist:
- invented phone and WhatsApp numbers, address, customer counts, a GDPR claim and cash-payment terms;
- booking links that returned 404.

It ran on the owner's personal domain with no demo label. The invented numbers could belong to real people.

**Decision.** Remove all rental-business content and config. The repository becomes a hobby car photo catalog.

**Consequences.**
- The live site is a status page until phase 1 exists.
- The fictional business disappears from the domain on the first deploy from `main` after this change.

## ADR-002 — Hobby governance · Accepted (2026-12-12)

**Context.** The owner chose this project for enjoyment: instant car photos.

**Decision.**
- No deadline, traffic goal, launch or monetisation.
- The project continues while working on it is enjoyable; if it starts to feel like unpaid work, stop or reclassify it.

**Consequences.** Scope grows only when the owner wants it to.

## ADR-003 — Open sources only · Proposed

**Context.** The owner requires open data. The old site hotlinked Unsplash photos. Unsplash's licence forbids compiling its photos into a similar or competing service. Manufacturer press photos are not openly licensed.

**Decision.** Use Wikidata for models and facets, and Wikimedia Commons for photos. Nothing else.

**Consequences.**
- Photos are uneven: different angles, backgrounds and generations.
- Coverage is 76% of Wikidata car models (2026-12-12).

## ADR-004 — Licence filter and attribution · Proposed

**Context.** Most sampled Commons photos are CC BY or CC BY-SA, which require author, licence and source. BY-SA derivatives (resized copies) remain BY-SA.

**Decision.**
- The ingest keeps only photos whose `LicenseShortName` is public domain, CC0, CC BY or CC BY-SA, and drops everything else.
- Every displayed photo shows author, licence (linked) and the Commons file page.
- The repository's MIT licence covers code only.

**Consequences.** Some models will lose their photo. The filter's drop rate gets reported by the ingest.

## ADR-005 — Hugo, htmx, Tailwind · Accepted (2026-12-12)

**Decision.** The owner chose Hugo + htmx + Tailwind. htmx is added only when a page needs it.

## ADR-006 — No Kafka, no Mantine · Proposed

**Context.** The owner allowed Kafka "if needed" and named Mantine as an option.

**Decision.**
- **No Kafka.** There is no stream: the data is a snapshot taken by hand.
- **No Mantine.** It is a React library, and React conflicts with Hugo + htmx server-rendered pages.

**Consequences.** Revisit Kafka only if a real event stream appears.

## ADR-007 — Tailwind via the standalone CLI before Hugo · Proposed (implemented 2026-12-12)

**Context.**
- The old site loaded the Tailwind Play CDN, which Tailwind documents as development-only. The npm, PostCSS and `tailwind.config.js` files were dead weight.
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
- The generated CSS is gitignored. Compiled CSS for the status page: 8,260 bytes.

## ADR-008 — Snapshot with an offline Go ingest · Proposed

**Context.**
- WDQS rate-limited to 1 request/min during an outage on 2026-12-12.
- A build must not depend on a third-party service.

**Decision.**
- A Go CLI produces `data/models.json`, which is committed.
- WDQS only for the model list; the Action API (`wbgetentities`, 50 IDs per request) for fields; Commons `imageinfo` for licence and size.
- Retries honour `Retry-After`.

**Consequences.**
- Data is as fresh as the last manual run.
- Diffs of `data/models.json` show what changed upstream.

## ADR-009 — Image delivery in two phases · Proposed

**Context.**
- GitHub Pages caps a published site at 1 GB (per older and Enterprise Server docs), against an **estimated** ~3 GB for 10k photos × 4 widths × 2 formats.
- Wikimedia restricts non-standard thumbnail sizes (2026).

**Decision.**
- **Phase 1:** link Commons thumbnails at standard widths only, with attribution.
- **Phase 2:** download each photo once at standard widths and encode AVIF/WebP with content-hashed names. Serve them from a VPS or R2 + CDN with immutable caching.

**Consequences.**
- Phase 1 is not "instant"; phase 2 is where the instant-image techniques apply.
- The standard width ladder must be confirmed against Wikimedia documentation before the ingest is written.

## ADR-010 — Wikimedia client etiquette and User-Agent contact · Open

**Context.** Wikimedia's User-Agent policy asks clients to identify themselves with contact information. Putting the owner's handle, repository or email in requests discloses identity to a third party. That is the owner's call.

**Options:**
- (a) a generic UA with no contact;
- (b) a UA naming the public repository URL;
- (c) a UA with a dedicated contact address.

**Fixed regardless:**
- single-threaded requests;
- standard sizes only;
- honour `Retry-After`;
- one-time downloads.

## ADR-011 — Similar cars with facets: where the query runs · Open

**Context.** Hugo's precompute only works while the query space is enumerable. For k independent facets with nᵢ values it costs ∏(nᵢ+1) result sets.

**Options:**
- **(A) Build-time precompute.** Top-k per model per facet value, as static HTML/JSON. No server. Breaks with many combined facets.
- **(B) Runtime Go endpoint with Postgres + pgvector on a VPS, called by htmx.** Arbitrary filter combinations. Adds a server, a database and their operations. Filtered HNSW recall is a known risk; verify pgvector's iterative index scans before relying on them.

**Decide after** ADR-013 fixes the facet set and its cardinalities.

## ADR-012 — Where CLIP embeddings are computed · Open

**Context.** The Go ecosystem has no mainstream CLIP inference. ~10k images is a one-off batch.

**Options:**
- (a) a Python batch script run once, outputting vectors to a file;
- (b) ONNX Runtime from Go;
- (c) a hosted embedding API.

Whether CPU is fast enough for 10k images is **unverified**.

## ADR-013 — Facet set · Open

**Context.** Candidate facets: manufacturer, body style, decade of introduction, country of origin. Which Wikidata properties carry them, and with what coverage, is **not profiled**: the profiling query hit the WDQS outage on 2026-12-12.

**Decision pending** a coverage profile of the candidate properties over the 10,386 models. Facets under ~60% coverage are dropped.

## ADR-014 — Vector quantization as a separate chapter · Accepted (2026-12-12)

**Decision.** When phase 3 exists, add a chapter comparing `halfvec` and binary quantization against `vector`: recall@10 versus memory, on the same CLIP embeddings.

## ADR-015 — System fonts · Proposed (implemented 2026-12-12)

**Context.** The old site loaded Google Fonts, a third-party request on every page view.

**Decision.** System font stack only.

**Consequences.** No external requests for text rendering.

## ADR-016 — Documentation describes only what exists · Proposed (in force for these docs)

**Context.** The previous README described features that were not there: a Hugoplate module, Cal.com booking, filtering, "no custom JavaScript".

**Decision.** Every component in the docs is labelled built or target. Numbers carry a date and method; estimates say "estimate".

## ADR-017 — CI output checks · Proposed (implemented 2026-12-12)

**Decision.** `scripts/check-output.sh` fails the build if the output contains any of these:
- the old placeholders: business name, `cal.com`, `wa.me`, the invented phone numbers;
- `unsplash`;
- the Tailwind Play CDN;
- inline `onclick=`;
- Google Fonts;
- any root-relative `href`/`src` under the base path that has no matching file;
- any root-relative `href`/`src` outside the base path (e.g. `href=/` on a `/fleet-flow/` site).

**Consequences.**
- Regressions to the old content cannot deploy.
- Verified to fail on an injected banned string, a broken link and an `href=/` that escapes the base path (2026-12-12).

## ADR-018 — No theme, no Hugo Modules, no Go module yet · Proposed (implemented 2026-12-12)

**Context.** The old README claimed Hugoplate as a Hugo Module. Nothing imported it (`hugo mod graph` was empty), and `go.mod` held only a stale indirect requirement under a module path that did not match the repository.

**Decision.**
- Hand-written layouts; no theme, no Hugo Modules.
- `go.mod` / `go.sum` are removed. They return when the ingest CLI exists, under `github.com/7nolikov/fleet-flow`.

**Consequences.** No theme upgrades to track.
