# fleet-flow

A hobby project: a catalog of car models whose photos open instantly. The data and photos are to come from Wikidata and Wikimedia Commons, with author and licence on every photo.

**Status (2026-12-12): not built.** The live site is a status page. The catalog, ingest tool, image pipeline and similar-cars search are **target**, not code. Rule for this repository: nothing is documented as existing unless it exists (ADR-016).

Live: https://7nolikov.dev/fleet-flow/

## What exists

| Built | Where |
| --- | --- |
| Status page (Hugo), compiled Tailwind CSS, SVG favicon, 404 page | `layouts/`, `content/`, `styles/`, `static/` |
| Pinned, checksum-verified Tailwind standalone CLI installer | `scripts/install-tailwind.sh` |
| Output check: banned strings + broken internal links | `scripts/check-output.sh` |
| CI: build, check, deploy to GitHub Pages | `.github/workflows/hugo.yml` |
| Documentation and decision log | `docs/` |

## Documentation

| File | Contents |
| --- | --- |
| [`docs/00-PROJECT.md`](docs/00-PROJECT.md) | Goal, non-goals, characteristics, built vs target, governance |
| [`docs/01-ARCHITECTURE.md`](docs/01-ARCHITECTURE.md) | Components, data flow, phases, external limits |
| [`docs/02-TECH-STACK.md`](docs/02-TECH-STACK.md) | Pinned toolchain and what is deliberately absent |
| [`docs/03-DECISIONS.md`](docs/03-DECISIONS.md) | ADR list with status: Accepted / Proposed / Open |
| [`docs/04-REMEDIATION-2026-12-12.md`](docs/04-REMEDIATION-2026-12-12.md) | Audit of the previous state: fixed and still open |

## Local development

Prerequisite: [Hugo Extended](https://gohugo.io/installation/) at the version pinned in `docs/02-TECH-STACK.md`. Node.js is **not** needed.

```bash
make tools   # install the pinned Tailwind CSS standalone CLI into ./bin
make dev     # Tailwind watcher + Hugo dev server: http://localhost:1313/fleet-flow/
make check   # production build + output checks (what CI runs)
make clean   # remove generated files
```

## Licence

Code: MIT, see [LICENSE](LICENSE). The MIT licence covers **code only**. Photos, once added, keep their own per-file licences (public domain, CC BY, CC BY-SA), and each must be shown with author, licence and source link (ADR-004).
