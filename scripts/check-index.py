#!/usr/bin/env python3
"""Parity check for the client-side catalog index (ADR-021), run by `make check` and CI.

Rebuilds what assets/js/catalog.js derives from public/catalog-index.json, with the same
rules, and compares it with data/models.json: every srcset URL, the Commons page, licence,
manufacturers and brands; and checks that every model, brand and manufacturer path in the
index exists in the built site.

Usage: python3 -I scripts/check-index.py public data/models.json
(data/generations.json next to it is applied when present.)
"""
import json
import os
import re
import sys

THUMB = "https://thumb.wikimedia.org/wikipedia/commons/thumb/"


def variants(m):  # mirrors catalog.js variants()
    if m["i"].startswith("http"):
        return [(m["w"][0], m["i"])]
    full = THUMB + m["i"]
    head, last = full.rsplit("/", 1)
    return [(w, head + "/" + re.sub(r"^(lossy-page1-)?\d+px-", lambda g: f"{g.group(1) or ''}{w}px-", last)) for w in m["w"]]


def file_of(thumb):  # mirrors catalog.js fileOf()
    from urllib.parse import unquote
    return unquote(thumb.split("/")[-1] if thumb.startswith("http") else thumb.split("/")[2])


def main():
    public, data = sys.argv[1], sys.argv[2]
    ix = json.load(open(os.path.join(public, "catalog-index.json")))
    models = {m["slug"]: m for m in json.load(open(data))}
    sales_key = {slug: m["id"] for slug, m in models.items()}  # data/sales.json key: QID, or a generation's slug
    # Generations (ADR-025): nameplates with a family are not listed; their new generation
    # cards are, with the nameplate's makers and brands and their own photo.
    gens_path = os.path.join(os.path.dirname(data), "generations.json")
    if os.path.exists(gens_path):
        by_id = {m["id"]: m for m in models.values()}
        for q, f in json.load(open(gens_path)).items():
            parent = by_id[q]
            models.pop(parent["slug"])
            for g in f["generations"]:
                if g.get("image"):
                    models[g["slug"]] = {**parent, "slug": g["slug"], "label": g["label"], "image": g["image"]}
                    sales_key[g["slug"]] = g["slug"]
    sales_path = os.path.join(os.path.dirname(data), "sales.json")
    sales = json.load(open(sales_path)) if os.path.exists(sales_path) else None
    errors = []
    err = lambda *a: errors.append(" ".join(map(str, a)))
    if len(ix["m"]) != len(models):
        err("model count", len(ix["m"]), "vs", len(models))
    for r in ix["m"]:
        m = models.get(r["s"])
        if not m:
            err("unknown slug", r["s"]); continue
        img = m["image"]
        want = [(v["w"], v["url"]) for v in img["sources"]]
        if variants(r) != want:
            err("srcset", r["s"], variants(r)[:1], want[:1])
        page = r.get("p") or "https://commons.wikimedia.org/wiki/File:" + file_of(r["i"]).replace(" ", "_")
        if page != img["page"]:
            err("page", r["s"], page, img["page"])
        lic = ix["L"][r["l"]]
        if lic["n"] != img["license"] or lic["u"] != img.get("license_url", ""):
            err("licence", r["s"], lic, img["license"])
        if r["t"] != m["label"] or r.get("a") != img["artist"] or (r["x"], r["h"]) != (img["width"], img["height"]):
            err("fields", r["s"])
        for key, src in (("m", "manufacturer"), ("b", "brand")):
            names = sorted(ix["M" if key == "m" else "B"][i]["n"].lower() for i in r.get(key, []))
            if names != sorted({x.lower() for x in m.get(src, [])}):
                err(src, r["s"], names, m.get(src))
        # Order within a year (ADR-026): the index carries the same rank as Hugo's weights.
        if sales is not None and r.get("r") != sales.get(sales_key[r["s"]], {}).get("rank"):
            err("rank", r["s"], r.get("r"), sales.get(sales_key[r["s"]], {}).get("rank"))
        if not os.path.exists(os.path.join(public, "models", r["s"], "index.html")):
            err("no page", r["s"])
    for t in ix["M"] + ix["B"]:
        from urllib.parse import unquote
        if not os.path.exists(os.path.join(public, unquote(t["u"]), "index.html")):
            err("no term page", t["u"])
    for e in errors[:20]:
        print("FAIL:", e, file=sys.stderr)
    if errors:
        print(f"FAIL: {len(errors)} index mismatches", file=sys.stderr)
        sys.exit(1)
    print(f"OK: catalog index matches {len(models)} models, {len(ix['M'])} manufacturers, {len(ix['B'])} brands")


if __name__ == "__main__":
    main()
