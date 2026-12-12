# 04 — Remediation, 2026-12-12

Audit of the repository as it stood at commit `494d98e`, and what this change did about each finding.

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
| 18 | CI could not catch regressions | Workflow runs the output check; PRs build and check without deploying | Workflow file; not yet run on GitHub |
| 19 | Docs described non-existent features | New docs labelled built/target, with ADRs | This folder |

## Still open

| # | Item | Why open | Next step |
| --- | --- | --- | --- |
| O1 | **The fictional business is still live** on https://7nolikov.dev/fleet-flow/ | This change is uncommitted, in the working tree of branch `hobby-catalog-reset`; Pages deploys only from `main` | Owner commits, opens a PR, merges to `main` → Pages redeploys |
| O2 | CI workflow not yet run on GitHub | Not committed or pushed | First PR run; watch the Tailwind install and output-check steps |
| O3 | Repository name "fleet-flow" no longer describes the project | Renaming changes the URL and Pages path; owner's call | Decide; if renamed, update `baseURL`, `params.repo` and docs |
| O4 | ADR-010, 011, 012, 013 | Owner decisions or data not yet available (WDQS outage) | See each ADR |
| O5 | Wikimedia standard thumbnail width ladder | Not confirmed from Wikimedia docs | Confirm before writing the ingest (ADR-009) |
| O6 | Git history still contains the old content and invented numbers | Rewriting public history is destructive; not done | Owner decides whether it matters |
