"""Exact nearest neighbours from the CLIP embeddings, plus the quality report
(ADR-011 option A: precomputed at build time; ADR-014: quantization recall).

Writes data/similar.json (committed, small): per model QID, the slugs of the K most
similar models overall ("all"), and the K_MFR most similar models of the same
manufacturer that are not already in "all" ("mfr"). Models that share the very same Commons file are never each other's neighbours.

Usage: .cache/venv/bin/python -I scripts/similar.py [--preprocess crop|pad] [--write]
"""
import argparse
import collections
import json
import sys

import numpy as np

K = 8
K_MFR = 4


def topk(sims: np.ndarray, k: int) -> np.ndarray:
    idx = np.argpartition(-sims, k, axis=1)[:, :k]
    order = np.take_along_axis(sims, idx, 1).argsort(axis=1)[:, ::-1]
    return np.take_along_axis(idx, order, 1)


def recall(approx: np.ndarray, exact: np.ndarray) -> float:
    return float(np.mean([len(set(a) & set(e)) / len(e) for a, e in zip(approx, exact)]))


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--preprocess", choices=["crop", "pad"], default="crop")
    ap.add_argument("--write", action="store_true", help="write data/similar.json and data/similar-report.json")
    a = ap.parse_args()

    meta = json.load(open(f".cache/embeddings-{a.preprocess}.json"))
    vec = np.load(f".cache/embeddings-{a.preprocess}.npy")
    ids = meta["ids"]
    models = {m["id"]: m for m in json.load(open("data/models.json"))}
    ms = [models[i] for i in ids]
    n = len(ids)

    sims = vec @ vec.T
    np.fill_diagonal(sims, -np.inf)
    by_file = collections.defaultdict(list)
    for i, m in enumerate(ms):
        by_file[m["image"]["file"]].append(i)
    for group in by_file.values():
        for i in group:
            for j in group:
                sims[i, j] = -np.inf
    exact = topk(sims, K)

    # Same-manufacturer list: mask everything else out.
    mfr_of = [frozenset(m.get("manufacturer", [])) for m in ms]
    by_mfr = collections.defaultdict(list)
    for i, s in enumerate(mfr_of):
        for x in s:
            by_mfr[x].append(i)
    mfr_lists = []
    for i in range(n):
        cand = sorted({j for x in mfr_of[i] for j in by_mfr[x]} - {i} - set(exact[i].tolist()))
        cand = [j for j in cand if np.isfinite(sims[i, j])]
        cand.sort(key=lambda j: -sims[i, j])
        mfr_lists.append(cand[:K_MFR])

    # Quality proxy: share of top-K neighbours with a shared manufacturer, among models
    # that have one, against the same share for random pairs.
    has = [i for i in range(n) if mfr_of[i]]
    shared = np.mean([np.mean([bool(mfr_of[i] & mfr_of[j]) for j in exact[i]]) for i in has])
    rng = np.random.default_rng(1)
    pairs = rng.choice(has, size=(200_000, 2))
    baseline = np.mean([bool(mfr_of[i] & mfr_of[j]) for i, j in pairs if i != j])

    # ADR-014: recall@10 of quantized search against exact float search.
    ex10 = topk(sims, 10)
    half = vec.astype(np.float16)
    hs = (half @ half.T).astype(np.float32)
    hs[~np.isfinite(sims)] = -np.inf
    # Binary quantization keeps the sign bit. For ±1 vectors b·b' = d - 2·Hamming, so
    # ranking by -b·b' is ranking by Hamming distance.
    b = np.where(vec > 0, 1.0, -1.0).astype(np.float32)
    ham = -(b @ b.T)
    ham[~np.isfinite(sims)] = np.inf
    bin10 = topk(-ham, 10)
    rerank = []
    cand = topk(-ham, 100)
    for i in range(n):
        c = cand[i]
        rerank.append(c[np.argsort(-sims[i, c])[:10]])
    rep = {
        "embedding": {k: meta[k] for k in ("model", "pretrained", "open_clip", "torch", "device", "preprocess", "images", "seconds")},
        "k": K,
        "same_manufacturer_share_topk": round(float(shared), 4),
        "same_manufacturer_share_random_pairs": round(float(baseline), 4),
        "models_with_manufacturer": len(has),
        "models_sharing_a_photo": sum(len(g) for g in by_file.values() if len(g) > 1),
        "recall_at_10": {
            "halfvec": round(recall(topk(hs, 10), ex10), 4),
            "binary": round(recall(bin10, ex10), 4),
            "binary_top100_float_rerank": round(recall(np.array(rerank), ex10), 4),
        },
        "bytes_per_vector": {"vector": vec.shape[1] * 4, "halfvec": vec.shape[1] * 2, "binary": vec.shape[1] // 8},
    }
    json.dump(rep, sys.stdout, indent=1)
    print()
    if a.write:
        slug = [m["slug"] for m in ms]
        out = {ids[i]: {"all": [slug[j] for j in exact[i]], "mfr": [slug[j] for j in mfr_lists[i]]} for i in range(n)}
        with open("data/similar.json", "w") as f:
            f.write("{\n" + ",\n".join(f"{json.dumps(k)}:{json.dumps(out[k], separators=(',', ':'))}" for k in sorted(out)) + "\n}\n")
        json.dump(rep, open("data/similar-report.json", "w"), indent=1)


if __name__ == "__main__":
    main()
