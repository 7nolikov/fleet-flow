# 05 — Vector quantization: recall against memory (ADR-014)

**Question.** How much nearest-neighbour quality do smaller vector encodings lose on this catalog's CLIP embeddings? This decides whether similar-cars search could run in the browser or on a tiny database, instead of from precomputed lists (ADR-011).

**Data.** 9,545 OpenCLIP `ViT-B-32` / `laion2b_s34b_b79k` image embeddings, 512 dimensions, L2-normalised, photos letterboxed to a square (ADR-012). Snapshot of 2026-12-13.

**Method** (`scripts/similar.py`, numbers in `data/similar-report.json`):
- Ground truth: exact top-10 by cosine similarity in float32, over all pairs. A model is never its own neighbour, nor a neighbour of a model using the same photo.
- Each encoding ranks the same candidates; recall@10 is the mean share of the true top-10 it returns.
- `halfvec`: float16 vectors, same dot product. Binary: one sign bit per dimension, ranked by Hamming distance. Binary + rerank: top-100 by Hamming, then re-ranked by the float32 dot product.
- Exact search throughout (no HNSW), so the numbers measure the encoding alone, not an index. pgvector's `halfvec` and `bit` types store the same encodings.

**Results (2026-12-13):**

| Encoding | Bytes per vector | Whole catalog | Recall@10 |
| --- | --- | --- | --- |
| `vector` (float32) | 2,048 | 19.5 MB | 1 (ground truth) |
| `halfvec` (float16) | 1,024 | 9.8 MB | 0.994 |
| binary (sign bits) | 64 | 0.61 MB | 0.533 |
| binary top-100 → float32 rerank | 64 + float32 for reranking | 0.61 MB + 19.5 MB | 0.974 |

**Reading:**
- `halfvec` is free: half the memory, recall 0.994.
- Binary alone is 32× smaller and loses half of the true neighbours. Fine for a "roughly similar" shortlist, not as a final ranking.
- Binary shortlist + float rerank recovers 0.974, but the rerank needs the full vectors, so it saves memory only where the full vectors can live elsewhere (disk, a server).
- For a browser-side search the honest option is binary-only at ~0.6 MB with recall ~0.53, or `halfvec` at ~9.8 MB with near-exact results. Neither beats the precomputed lists (exact, zero bytes of vectors) while the site has one facet.

**Not measured:** HNSW or IVF index recall, latency, other CLIP models, product quantization.
