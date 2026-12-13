"""Contact sheet for eyeballing similar-car quality: random models, each followed by
its neighbours, built from the local thumbnail cache. Output: .cache/sheet.html
(open it, or screenshot it with headless Chrome). Never published.

Usage: python3 -I scripts/contact-sheet.py [--similar data/similar.json] [--n 20] [--seed 2]
"""
import argparse
import html
import json
import pathlib
import random


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--similar", default="data/similar.json")
    ap.add_argument("--n", type=int, default=20)
    ap.add_argument("--seed", type=int, default=2)
    ap.add_argument("--out", default=".cache/sheet.html")
    a = ap.parse_args()
    models = json.load(open("data/models.json"))
    by_slug = {m["slug"]: m for m in models}
    by_id = {m["id"]: m for m in models}
    sim = json.load(open(a.similar))
    thumbs = pathlib.Path(".cache/thumbs").resolve()

    def cell(m, first=False):
        mf = ", ".join(m.get("manufacturer", []))
        border = "border:3px solid #e11d48;" if first else ""
        return (f'<figure><img style="{border}" src="file://{thumbs}/{m["id"]}.img">'
                f'<figcaption>{html.escape(m["label"])}<br><i>{html.escape(mf)}</i></figcaption></figure>')

    rows = []
    for qid in random.Random(a.seed).sample(sorted(sim), a.n):
        s = sim[qid]
        cells = [cell(by_id[qid], True)] + [cell(by_slug[x]) for x in s["all"]] + ['<b>|</b>'] + [cell(by_slug[x]) for x in s["mfr"]]
        rows.append('<div class="row">' + "".join(cells) + "</div>")
    page = ("<style>body{font:10px sans-serif;margin:4px}.row{display:flex;gap:4px;margin-bottom:6px;align-items:flex-start}"
            "figure{margin:0;width:110px}img{width:110px;height:74px;object-fit:cover;display:block}"
            "figcaption{height:3.6em;overflow:hidden}</style>" + "".join(rows))
    pathlib.Path(a.out).write_text(page)
    print(a.out)


if __name__ == "__main__":
    main()
