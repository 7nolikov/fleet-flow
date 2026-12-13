# 04 — Remediation, 2026-12-12

Audit of the repository as it stood at commit `494d98e` (pre-squash; no longer on `main` since 2026-12-13, see O6), and what this change did about each finding.

**Verification method:**
- `make check`: Tailwind CLI → Hugo 0.170.1 production build → `scripts/check-output.sh`.
- Plus a negative test: an injected banned string and a broken link make the check fail.

## Fixed and verified

| # | Finding | Fix | Verified by |
| --- | --- | --- | --- |
| 1 | Fictional business on the personal domain: phone/WhatsApp numbers, address, customer counts, GDPR and payment claims | Content, params, menus and layouts removed; status page instead | Output check: no banned strings |
| 2 | Cal.com booking links returned 404 | Removed with the booking feature | Output check (`cal.com` banned) |
| 3 | Footer links `/privacy/`, `/terms/`, `/faq/` returned 404 | Removed; footer links only to the repository | Output check: every root-relative link resolves and stays under the base path |
| 4 | Logo `/images/logo.png` and favicon referenced but missing | Text wordmark; `static/favicon.svg` added | Output check: favicon link resolves |
| 5 | Photos hotlinked from Unsplash, whose licence forbids compiling a similar service | All Unsplash references removed | Output check (`unsplash` banned) |
| 6 | Tailwind Play CDN in production | Standalone CLI 4.3.5, checksum-verified; compiled, minified, fingerprinted CSS with SRI | Output check (`cdn.tailwindcss` banned); CSS contains used classes |
| 7 | npm / PostCSS / `tailwind.config.js` unused | Removed; Node not required | Build passes without Node |
| 8 | README claimed a Hugoplate module; nothing imported it | Theme claim and stale `go.mod`/`go.sum` (wrong module path) removed (ADR-018) | `hugo mod graph` was empty before; no Go module now |
| 9 | `module.toml` mounted a nonexistent `data/` directory | File removed; Hugo's default mounts apply | Build passes |
| 10 | Google Fonts requested on every page | System font stack | Output check (`fonts.googleapis` banned) |
| 11 | Inline `onclick` handlers (gallery, mobile menu) | Removed with those layouts; no JavaScript on the status page | Output check (`onclick=` banned) |
| 12 | `make clean` used Windows `cmd` syntax | Portable `rm -rf` | `make clean` on macOS |
| 13 | Phantom `test`/`lint` targets; `mod-init` with the wrong module path; `new-car` archetype with `cal_link` | Removed; Makefile has `tools css dev build check clean` | `make help` |
| 14 | Deprecated `languageCode` (warning since Hugo 0.158); CI pinned 0.148.2 | `locale = "en-US"`, `.Language.Locale`; CI pinned to 0.170.1 | Build has no deprecation warning |
| 15 | Unused taxonomies, RSS and JSON outputs (the JSON home output had no template: no `index.json` layout in the tree at `494d98e`) | Disabled until the facet set exists (ADR-013) | Build output lists only `index.html`, `404.html`, CSS, favicon, robots, sitemap |
| 16 | `goldmark.unsafe = true` to allow raw HTML in content | `unsafe = false`; content is plain Markdown | Build passes |
| 17 | `security.exec` widened for `npx`, `postcss`, `go` | Back to defaults; Hugo runs no external binaries | Build passes |
| 18 | CI could not catch regressions | Workflow runs the output check; PRs build and check without deploying | PR #1 CI run green; deploy run log shows the output check passing |
| 19 | Docs described non-existent features | New docs labelled built/target, with ADRs | This folder |

## Still open

| # | Item | Why open | Next step |
| --- | --- | --- | --- |
| O4 | Owner's yes on ADR-011/012 | ADR-011 (A) and ADR-012 (a) were implemented on 2026-12-13 as Proposed | See each ADR |

## Resolved after this audit

| # | Item | Resolution |
| --- | --- | --- |
| O1 | The fictional business was still live | PR #1 merged to `main` on 2026-12-12; the live page returns the status page, and `/about/`, `/contact/`, `/cars/`, `/privacy/` return 404 |
| O2 | CI had never run on GitHub | First PR and deploy runs green on 2026-12-12 |
| O5 | Thumbnail width ladder unconfirmed | Confirmed from MediaWiki's `$wgThumbnailSteps` list; used by the ingest (ADR-009) |
| O3 | Repository name "fleet-flow" no longer describes the project | Owner, 2026-12-13: keep the name. `baseURL` and the Pages path stay |
| O6 | Git history contained the old content and invented numbers | Owner, 2026-12-13: history squashed into one commit and force-pushed to `main`. Old commits stay reachable on GitHub through the PR pages (#1–#5) until GitHub removes them |
| O4 (part) | ADR-010 User-Agent contact | Owner delegated the choice, 2026-12-13: the public repository URL (ADR-010 Accepted) |
| B1 | Every brand and manufacturer page (1,238) showed only the title, no models, since phase 1. Hugo 0.146+ template lookup picked `_default/taxonomy.html` for term pages over `_default/term.html`. Reported by the owner on 2026-12-13 | Templates moved to `layouts/term.html` and `layouts/taxonomy.html`. `check-output.sh` now fails if any model, list or term page has no `<img>` (negative test: the old layout fails with 317 brand pages). `make check-images` also loads 100 random term pages; the 4 reported pages plus 40 random ones: 419 images, 0 bad |