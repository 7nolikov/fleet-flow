"""One-off CLIP image embeddings for the similar-cars feature (ADR-012, option a).

Reads data/models.json and the 330px thumbnails cached by `go run ./cmd/thumbs`,
writes L2-normalised float32 vectors to .cache/embeddings-<preprocess>.npy plus the
matching model IDs. Both stay local (gitignored); only neighbour lists are committed.

Usage: .cache/venv/bin/python -I scripts/embed.py [--preprocess crop|pad] [--limit N]
"""
import argparse
import json
import pathlib
import sys
import time

import numpy as np
import open_clip
import torch
from PIL import Image, ImageOps

MODEL = "ViT-B-32"
PRETRAINED = "laion2b_s34b_b79k"


def pad_square(img: Image.Image) -> Image.Image:
    """Letterbox to a square on mid-grey so the whole car stays in frame."""
    side = max(img.size)
    out = Image.new("RGB", (side, side), (128, 128, 128))
    out.paste(img, ((side - img.width) // 2, (side - img.height) // 2))
    return out


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--models", default="data/models.json")
    ap.add_argument("--thumbs", default=".cache/thumbs")
    ap.add_argument("--preprocess", choices=["crop", "pad"], default="crop")
    ap.add_argument("--limit", type=int, default=0)
    ap.add_argument("--batch", type=int, default=64)
    ap.add_argument("--device", default="mps" if torch.backends.mps.is_available() else "cpu")
    a = ap.parse_args()

    model, _, preprocess = open_clip.create_model_and_transforms(MODEL, pretrained=PRETRAINED)
    model.eval().to(a.device)
    models = json.load(open(a.models))
    ids, paths = [], []
    for m in models:
        p = pathlib.Path(a.thumbs) / (m["id"] + ".img")
        if p.exists():
            ids.append(m["id"])
            paths.append(p)
    if a.limit:
        ids, paths = ids[: a.limit], paths[: a.limit]
    print(f"{len(ids)} of {len(models)} models have a cached thumbnail; device {a.device}", file=sys.stderr)

    vecs = []
    start = time.time()
    with torch.no_grad():
        for i in range(0, len(paths), a.batch):
            imgs = []
            for p in paths[i : i + a.batch]:
                im = ImageOps.exif_transpose(Image.open(p)).convert("RGB")
                if a.preprocess == "pad":
                    im = pad_square(im)
                imgs.append(preprocess(im))
            v = model.encode_image(torch.stack(imgs).to(a.device)).float()
            vecs.append(torch.nn.functional.normalize(v, dim=-1).cpu().numpy())
    elapsed = time.time() - start
    out = np.concatenate(vecs).astype(np.float32)
    np.save(f".cache/embeddings-{a.preprocess}.npy", out)
    json.dump(
        {"model": MODEL, "pretrained": PRETRAINED, "open_clip": open_clip.__version__,
         "torch": torch.__version__, "device": a.device, "preprocess": a.preprocess,
         "images": len(ids), "seconds": round(elapsed, 1), "ids": ids},
        open(f".cache/embeddings-{a.preprocess}.json", "w"),
    )
    print(f"{len(ids)} images in {elapsed:.1f}s ({len(ids) / elapsed:.1f}/s)", file=sys.stderr)


if __name__ == "__main__":
    main()
