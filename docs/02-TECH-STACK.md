# 02 — Tech stack

## Built (pinned)

| Tool | Version | Pinned in | Notes |
| --- | --- | --- | --- |
| Hugo Extended | 0.170.1 | `.github/workflows/hugo.yml` | Local builds must use the same version. Config uses `locale`, introduced in 0.158 |
| Tailwind CSS standalone CLI | 4.3.5 | `scripts/install-tailwind.sh` | SHA-256 verified per platform (macOS arm64/x64, Linux x64/arm64). Runs **before** Hugo (ADR-007) |
| GitHub Actions | `checkout@v4`, `configure-pages@v5`, `upload-pages-artifact@v3`, `deploy-pages@v4` | workflow | PRs build and check but do not deploy |
| Bash + coreutils | — | `scripts/` | `sha256sum` or `shasum` |

**Upgrading a pin:**
- **Hugo:** change `HUGO_VERSION` in the workflow and the row above, then run `make check` locally on the same version.
- **Tailwind:** change `VERSION` and all four checksums in `scripts/install-tailwind.sh`, copied from that release's `sha256sums.txt`.

## Target (not installed, not pinned yet)

| Tool | Purpose | Phase |
| --- | --- | --- |
| Go (current stable) | Ingest CLI | 1 |
| htmx | Progressive enhancement: facet filtering, similar cars | 1–3 |
| AVIF/WebP encoder (choice open) | Image derivatives | 2 |
| Image host: a VPS or Cloudflare R2 + CDN | Serve images | 2 |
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
