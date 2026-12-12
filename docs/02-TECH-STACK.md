# 02 — Tech stack

## Built (pinned)

| Tool | Version | Pinned in | Notes |
| --- | --- | --- | --- |
| Hugo Extended | 0.170.1 | `.github/workflows/hugo.yml` | Local builds must use the same version. Config uses `locale`, introduced in 0.158 |
| Tailwind CSS standalone CLI | 4.3.5 | `scripts/install-tailwind.sh` | SHA-256 verified per platform (macOS arm64/x64, Linux x64/arm64). Runs **before** Hugo (ADR-007) |
| GitHub Actions | `checkout@v7`, `configure-pages@v6`, `upload-pages-artifact@v5`, `deploy-pages@v5` (latest majors on 2026-12-12; the previous `deploy-pages@v4` triggered a Node 20 deprecation warning) | workflow | PRs build and check but do not deploy |
| Go | `go 1.25` in `go.mod` (developed on 1.27) | `go.mod` | Ingest CLI, standard library only. CI runs `go vet` and `go test` with the runner's preinstalled Go |
| Google Chrome (headless) + Python 3 | local only | — | `scripts/check-images-browser.py`; not in CI because it downloads every photo |
| Bash + coreutils | — | `scripts/` | `sha256sum` or `shasum` |

**Upgrading a pin:**
- **Hugo:** change `HUGO_VERSION` in the workflow and the row above, then run `make check` locally on the same version.
- **Tailwind:** change `VERSION` and all four checksums in `scripts/install-tailwind.sh`, copied from that release's `sha256sums.txt`.

## Target (not installed, not pinned yet)

| Tool | Purpose | Phase |
| --- | --- | --- |
| htmx | Progressive enhancement: facet filtering, similar cars. Not needed in phase 1: facets are plain links | 2–3 |
| Postgres + pgvector | Similar-cars endpoint, only if ADR-011 picks (B) | 3 |
| CLIP model + runtime (choice open) | Image embeddings (ADR-012) | 3 |

## Deliberately absent

| Not used | Why |
| --- | --- |
| Node.js, npm, PostCSS | The Tailwind standalone CLI needs no Node. One binary per tool (ADR-007) |
| Tailwind Play CDN | Tailwind documents it as development-only (ADR-007) |
| Hugo themes / modules (Hugoplate) | Never actually loaded before; removed (ADR-018) |
| Mantine | React component library; incompatible with Hugo + htmx (ADR-006) |
| Kafka | No stream: a snapshot taken by hand (ADR-006) |
| Third-party font CDN | System font stack; no third-party requests for text (ADR-015) |
| Booking, payment, analytics, cookies | Not a business (ADR-001) |
| Image storage, AVIF/WebP encoder, image CDN | Photos are linked from Commons, never stored (ADR-020) |
