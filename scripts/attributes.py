"""Zero-shot photo attributes from the CLIP embeddings (ADR-022): colour, body style and
era for every embedded model, so filters cover the whole catalog instead of the 45% (class)
or 6% (year) that Wikidata has. Each value is an estimate from one photo and is labelled so
on the site.

Era is validated against Wikidata years and body style against Wikidata classes where both
exist; the numbers go to data/attributes-report.json. Writes data/attributes.json:
{QID: [colour, body, era]} (empty string = no confident guess).

Usage: .cache/venv/bin/python -I scripts/attributes.py [--preprocess pad]
"""
import argparse
import collections
import json

import numpy as np
import open_clip
import torch

MODEL = "ViT-B-32"
PRETRAINED = "laion2b_s34b_b79k"

COLOURS = {
    "red": ["red"], "orange": ["orange"], "yellow": ["yellow"], "green": ["green", "dark green"],
    "blue": ["blue", "light blue", "dark blue"], "brown": ["brown", "beige", "gold"],
    "white": ["white", "cream"], "silver": ["silver", "grey"], "black": ["black"],
    "purple": ["purple", "pink"],
}
BODIES = {
    "vintage": ["an antique veteran car from the early 1900s", "a brass era automobile", "a vintage car from the 1920s",
                "an early motor car that looks like a carriage"],
    "sedan": ["a four-door sedan", "a saloon car", "a family sedan", "a 1950s sedan", "a luxury limousine"],
    "hatchback": ["a small hatchback", "a compact hatchback car", "a city car"],
    # No "coupe" or "wagon": on 2026-12-13 contact sheets only about half were right (coupe
    # caught 1930s-50s sedans; wagon caught sedans, vans and, as "wagon", carriages).
    "convertible": ["a convertible with the top down", "an open roadster", "a cabriolet"],
    "suv": ["an SUV", "a sport utility vehicle", "an off-road vehicle"],
    "pickup": ["a pickup truck"], "van": ["a van", "a minivan", "a minibus"],
    "truck": ["a truck", "a lorry"], "microcar": ["a microcar", "a tiny bubble car"],
    "sports car": ["a sports car", "a supercar"], "race car": ["a race car on a track", "a formula racing car", "a racing prototype"],
    "bus": ["a bus"],
}
ERAS = {
    "pre-1920": ["a veteran car from the 1900s", "a brass era automobile", "an antique car from the 1910s"],
    "1920s–30s": ["a vintage car from the 1920s", "a classic car from the 1930s"],
    "1940s–50s": ["a car from the 1940s", "a classic car from the 1950s"],
    "1960s–70s": ["a classic car from the 1960s", "a car from the 1970s"],
    "1980s–90s": ["a car from the 1980s", "a car from the 1990s"],
    # One bucket from 2000: separate "2020s" was right only 45% of the time (2026-12-13).
    "2000s+": ["a car from the 2000s", "a modern car from the 2010s", "a new car from the 2020s"],
}
ERA_OF_DECADE = {1890: "pre-1920", 1900: "pre-1920", 1910: "pre-1920", 1920: "1920s–30s", 1930: "1920s–30s",
                 1940: "1940s–50s", 1950: "1940s–50s", 1960: "1960s–70s", 1970: "1960s–70s",
                 1980: "1980s–90s", 1990: "1980s–90s", 2000: "2000s+", 2010: "2000s+", 2020: "2000s+"}
# Wikidata classes that map unambiguously onto a body style, for validation only.
BODY_OF_CLASS = {
    "sedan": "sedan", "saloon": "sedan", "hatchback": "hatchback", "convertible": "convertible",
    "roadster": "convertible", "sport utility vehicle": "suv", "compact sport utility vehicle": "suv",
    "mid-size sport utility vehicle": "suv", "full-size sport utility vehicle": "suv",
    "off-road vehicle": "suv", "pickup truck": "pickup", "minivan": "van", "van": "van",
    "truck": "truck", "microcar": "microcar", "sports car": "sports car", "supercar": "sports car",
    "race car": "race car", "racing car": "race car", "bus": "bus",
    "kei car": "microcar", "city car": "hatchback", "hot hatch": "hatchback", "minibus": "van",
    "microbus": "van", "microvan": "van", "race car prototype": "race car", "racing automobile": "race car",
    "formula one car": "race car", "limousine": "sedan", "sports sedan": "sedan", "antique car": "vintage",
    "veteran car": "vintage", "vintage car": "vintage", "brass era car": "vintage",
}


def classify(model, tok, img, groups, template):
    names, cols = list(groups), []
    with torch.no_grad():
        for n in names:
            t = model.encode_text(tok([template.format(p) for p in groups[n]])).float()
            t = torch.nn.functional.normalize(t, dim=-1).mean(0)
            cols.append(torch.nn.functional.normalize(t, dim=0).numpy())
    logits = 100 * img @ np.stack(cols).T
    p = np.exp(logits - logits.max(1, keepdims=True))
    p /= p.sum(1, keepdims=True)
    return names, p


def precision(pred, truth):
    """Per predicted value: how often it matches the reference, among models that have one."""
    n, hit = collections.Counter(), collections.Counter()
    for i, t in truth.items():
        if i in pred:
            n[pred[i]] += 1
            hit[pred[i]] += pred[i] == t
    return {k: {"n": n[k], "precision": round(hit[k] / n[k], 2)} for k in sorted(n)}


def accuracy(pred, truth):
    pairs = [(pred[i], t) for i, t in truth.items()]
    hit = sum(a == b for a, b in pairs)
    return {"n": len(pairs), "accuracy": round(hit / len(pairs), 3) if pairs else None}


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--preprocess", choices=["crop", "pad"], default="pad")
    ap.add_argument("--min-prob", type=float, default=0.5, help="below this, no guess is shown")
    a = ap.parse_args()
    meta = json.load(open(f".cache/embeddings-{a.preprocess}.json"))
    vec = np.load(f".cache/embeddings-{a.preprocess}.npy")
    ids = meta["ids"]
    models = {m["id"]: m for m in json.load(open("data/models.json"))}
    model, _, _ = open_clip.create_model_and_transforms(MODEL, pretrained=PRETRAINED)
    model.eval()
    tok = open_clip.get_tokenizer(MODEL)

    out = {i: ["", "", ""] for i in ids}
    rep = {"min_prob": a.min_prob, "images": len(ids)}
    for slot, (key, groups, template) in enumerate([
        ("colour", COLOURS, "a photo of a {} car"),
        ("body", BODIES, "a photo of {}"),
        ("era", ERAS, "a photo of {}"),
    ]):
        names, p = classify(model, tok, vec, groups, template)
        best = p.argmax(1)
        pred = {ids[i]: names[best[i]] for i in range(len(ids))}
        conf = {ids[i]: float(p[i, best[i]]) for i in range(len(ids))}
        shown = {i: v for i, v in pred.items() if conf[i] >= a.min_prob}
        for i, v in shown.items():
            out[i][slot] = v
        r = {"coverage": round(len(shown) / len(ids), 3), "counts": dict(collections.Counter(shown.values()).most_common())}
        if key == "era":
            truth = {i: ERA_OF_DECADE.get(models[i]["year"] // 10 * 10) for i in ids if models[i].get("year")}
            truth = {i: t for i, t in truth.items() if t}
            r["vs_wikidata_year_all"] = accuracy(pred, truth)
            r["vs_wikidata_year_shown"] = accuracy(shown, {i: t for i, t in truth.items() if i in shown})
            order = list(ERAS)
            near = [abs(order.index(shown[i]) - order.index(t)) <= 1 for i, t in truth.items() if i in shown]
            r["vs_wikidata_year_shown"]["within_one_step"] = round(sum(near) / len(near), 3)
            r["precision_by_value"] = precision(shown, truth)
        if key == "body":
            truth = {}
            for i in ids:
                hits = {BODY_OF_CLASS[c.lower()] for c in models[i].get("body", []) if c.lower() in BODY_OF_CLASS}
                if len(hits) == 1:
                    truth[i] = hits.pop()
            r["vs_wikidata_class_all"] = accuracy(pred, truth)
            r["vs_wikidata_class_shown"] = accuracy(shown, {i: t for i, t in truth.items() if i in shown})
            r["precision_by_value"] = precision(shown, truth)
        rep[key] = r
    with open("data/attributes.json", "w") as f:
        f.write("{\n" + ",\n".join(f"{json.dumps(k)}:{json.dumps(out[k], ensure_ascii=False, separators=(',', ':'))}" for k in sorted(out)) + "\n}\n")
    json.dump(rep, open("data/attributes-report.json", "w"), indent=1, ensure_ascii=False)
    print(json.dumps({k: {kk: vv for kk, vv in v.items() if kk != "counts"} if isinstance(v, dict) else v for k, v in rep.items()}, indent=1, ensure_ascii=False))


if __name__ == "__main__":
    main()
