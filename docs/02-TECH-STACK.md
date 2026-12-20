# 02 — Tech stack

## Built (pinned)

| Tool | Version | Pinned in | Notes |
| --- | --- | --- | --- |
| Hugo Extended | 0.172.3 | `.github/workflows/hugo.yml` | Local builds must use the same version. Config uses `locale`, introduced in 0.158 |
| Tailwind CSS standalone CLI | 4.3.5 | `scripts/install-tailwind.sh` | SHA-256 verified per platform (macOS arm64/x64, Linux x64/arm64). Runs **before** Hugo (ADR-007) |
| GitHub Actions | `checkout@v7`, `configure-pages@v6`, `upload-pages-artifact@v5`, `deploy-pages@v5` (latest majors on 2026-12-12; the previous `deploy-pages@v4` triggered a Node 20 deprecation warning) | workflow | PRs build and check but do not deploy |
| Go | `go 1.25` in `go.mod` (developed on 1.27) | `go.mod` | Ingest CLI, standard library only. CI runs `go vet` and `go test` with the runner's preinstalled Go |
| Google Chrome (headless) + Python 3 | local only | — | `scripts/check-images-browser.py`; offline by default (Commons URLs answered by local SVG stubs, `*.wikimedia.org` unresolvable), `--live` capped at 5 pages. Not in CI: the script uses the macOS Chrome path |
| Python venv: torch 2.15.0, open_clip_torch 4.3.0, Pillow 13.0.0, NumPy 2.5.5 | developed on Python 3.15.2 | `scripts/requirements-embed.txt` | Local only, in `.cache/venv` (`make similar`). CLIP weights: Hugging Face `laion/CLIP-ViT-B-32-laion2B-s34B-b79K` revision `1a25a446712ba5ee05982a381eed697ef9b435cf` (ADR-012). Not in CI |
| JavaScript | ES2020 modules, no framework, no npm | bundled by Hugo `js.Build` (esbuild inside Hugo) | `assets/js/`; one fingerprinted file with SRI (ADR-021) |
| Bash + coreutils | — | `scripts/` | `sha256sum` or `shasum` |

**Upgrading a pin:**
- **Hugo:** change `HUGO_VERSION` in the workflow and the row above, then run `make check` locally on the same version.
- **Tailwind:** change `VERSION` and all four checksums in `scripts/install-tailwind.sh`, copied from that release's `sha256sums.txt`.

## Not planned (only if a decision is revisited)

| Tool | Would be for | Condition |
| --- | --- | --- |
| Postgres + pgvector | Similar-cars endpoint with arbitrary facets | a new ADR superseding ADR-011 (A) with option (B) |

## Deliberately absent

| Not used | Why |
| --- | --- |
| Node.js, npm, PostCSS | The Tailwind standalone CLI needs no Node. One binary per tool (ADR-007) |
| Tailwind Play CDN | Tailwind documents it as development-only (ADR-007) |
| Hugo themes / modules | Hand-written layouts (ADR-018) |
| Mantine | React component library; incompatible with Hugo + htmx (ADR-006) |
| Kafka | No stream: a snapshot taken by hand (ADR-006) |
| Third-party font CDN | System font stack; no third-party requests for text (ADR-015) |
| Accounts, payment, analytics, cookies | A hobby catalog needs none (ADR-001); favourites and theme stay in the browser |
| Image storage, AVIF/WebP encoder, image CDN | Photos are linked from Commons, never stored (ADR-020) |
