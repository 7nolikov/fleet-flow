# fleet-flow

A hobby project: a catalog of car models whose photos open instantly. The data comes from Wikidata and the photos from Wikimedia Commons, with author and licence on every photo.

**Status (2026-12-14): complete for the planned scope; every ADR Accepted.** Phases 1–4 are built, plus production years, generations as separate cards, and an order by year, then units sold or built (ADR-026): 10,983 cards from a committed Wikidata/Commons/Wikipedia snapshot of 9,592 models, with brand and manufacturer indexes. Photos are linked from Commons at standard widths and never stored here (ADR-020); every URL is verified. The 9,592 snapshot models have an inlined placeholder; the 2,128 generation cards do not (ADR-025). Each model page lists similar cars, found by CLIP image embeddings and precomputed offline (ADR-011, ADR-012); no server. Rule for this repository: nothing is documented as existing unless it exists (ADR-016).

Live: https://7nolikov.dev/fleet-flow/

## What exists

| Built | Where |
| --- | --- |
| Ingest CLI: Wikidata + Commons → `data/models.json` + `data/ingest-report.json` | `cmd/ingest`, `internal/` |
| Catalog: a page per model, paginated list, brand and manufacturer indexes, per-photo credit | `content/models/_content.gotmpl`, `layouts/` |
| Responsive images (`srcset` over standard Commons widths), placeholders, preconnect, neighbour prefetch, prerender on hover | `layouts/partials/photo.html`, `layouts/models/single.html`, `layouts/_default/baseof.html` |
| Photo verification: every URL on Commons, ratio, placeholders; headless-Chrome display check | `cmd/images`, `scripts/check-images-browser.py` |
| Similar cars: thumbnail cache, CLIP embeddings, exact neighbours → `data/similar.json` (`make similar`) | `cmd/thumbs`, `scripts/embed.py`, `scripts/similar.py`, `scripts/contact-sheet.py` |
| Production years from English Wikipedia infoboxes → `data/years.json` (`make years`); page views → `data/popularity.json` | `cmd/years`, `internal/catalog/years.go` |
| Order within a year by units sold or built: infobox counts, Wikidata P1092, prose totals, generation shares of nameplate totals, else an estimate from page views → `data/sales.json` (`make sales`) | `cmd/sales`, `internal/catalog/sales.go` |
| Generations: nameplates split into one card per generation (photo, years, code from the Wikipedia section) → `data/generations.json` (`make generations`) | `cmd/generations`, `internal/catalog/generations.go`, `layouts/partials/generations.html` |
| Explorer: instant search, filters (production decade, in production now, body, era, brand, maker, country, licence) with counts, sorting, URL state; favourites, recently viewed, dark theme, keyboard shortcuts (`?` lists them), full-screen photo | `assets/js/`, `layouts/partials/search-index.html`, `scripts/attributes.py` |
| About page (sources, ordering, privacy, shortcuts); description and Open Graph tags per page | `content/about.md`, `layouts/partials/meta.html` |
| Compiled Tailwind CSS, SVG icon sprite, favicon, 404 page | `styles/`, `static/` |
| Pinned, checksum-verified Tailwind standalone CLI installer | `scripts/install-tailwind.sh` |
| Output check: banned strings, photos only from Commons, broken internal links | `scripts/check-output.sh` |
| CI: Go vet/test, build, check, deploy to GitHub Pages | `.github/workflows/hugo.yml` |
| Documentation and decision log | `docs/` |

## Documentation

| File | Contents |
| --- | --- |
| [`docs/00-PROJECT.md`](docs/00-PROJECT.md) | Goal, non-goals, characteristics, built vs target, governance |
| [`docs/01-ARCHITECTURE.md`](docs/01-ARCHITECTURE.md) | Components, data flow, phases, external limits |
| [`docs/02-TECH-STACK.md`](docs/02-TECH-STACK.md) | Pinned toolchain and what is deliberately absent |
| [`docs/03-DECISIONS.md`](docs/03-DECISIONS.md) | ADR list; all Accepted (2026-12-14) |
| [`docs/05-QUANTIZATION.md`](docs/05-QUANTIZATION.md) | `halfvec` / binary vectors: recall@10 against memory (ADR-014) |

## Local development

Prerequisites: [Hugo Extended](https://gohugo.io/installation/) at the version pinned in `docs/02-TECH-STACK.md`; Go only for the ingest, `make years`, `make generations` and `make sales`; Python 3 only for `make similar` (it creates its own venv in `.cache/`). Node.js is **not** needed.

```bash
make tools   # install the pinned Tailwind CSS standalone CLI into ./bin
make dev     # Tailwind watcher + Hugo dev server: http://localhost:1313/fleet-flow/
make check   # production build + output checks (what CI runs)
make test    # go vet + go test
make ingest  # re-snapshot Wikidata/Commons (~45 min, network; commit data/ afterwards)
make images  # verify every photo URL + placeholders (hours, network); run after ingest
make years   # production years + page views from Wikipedia (~15 min, network); run after ingest
make generations  # generation cards from the same Wikipedia data (~1 min, Commons); run after years
make sales   # order within a year by units sold or built (seconds; one cached Wikidata query); run after generations
make check-images  # headless Chrome, offline: every <img> on every list page displays; no Commons requests
make check-images-live  # the same against real Commons, 3 pages (capped at 5)
make clean   # remove generated files
```

## Licence

Code: MIT, see [LICENSE](LICENSE). The MIT licence covers **code only**. Photos keep their own per-file licences (public domain, CC0, CC BY, CC BY-SA), and each must be shown with author, licence and source link (ADR-004).
