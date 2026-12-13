#!/usr/bin/env python3
"""Load built pages in headless Chrome and check that every <img> actually displays.

For each page: all images must finish loading with naturalWidth > 0, and the decoded
aspect ratio must match the width/height attributes (within 2%), so the reserved box
is the photo's real shape. Lazy images are in view because the window is very tall.

Local tool, not run in CI (it downloads every photo from Commons).

Usage:
  scripts/check-images-browser.py public --lists            # every /models/page/N/
  scripts/check-images-browser.py public --models Q1610 Q406718 --dpr 2
  scripts/check-images-browser.py public --random-models 100
"""
import argparse
import functools
import html
import http.server
import json
import os
import random
import re
import subprocess
import sys
import tempfile
import threading

CHROME = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
BASE = "/fleet-flow/"

# Appended to HTML responses only for ?imgcheck: waits for every image, then
# replaces the document with a JSON verdict that --dump-dom prints.
PROBE = b"""<script>
(function(){
  function verdict(){
    var bad=[], n=0;
    document.querySelectorAll('img').forEach(function(i){
      n++;
      var w=+i.getAttribute('width'), h=+i.getAttribute('height');
      if(!i.complete||!i.naturalWidth){bad.push({src:i.currentSrc||i.src,why:'not loaded'});return;}
      if(w&&h){var r=(i.naturalWidth/i.naturalHeight)/(w/h);
        if(Math.abs(r-1)>0.02)bad.push({src:i.currentSrc,why:'ratio '+i.naturalWidth+'x'+i.naturalHeight+' vs '+w+'x'+h});}
    });
    var ex=document.querySelector('[data-explorer]'), exp=null;
    if(ex){var g=ex.querySelectorAll('[data-grid] > li');
      exp={ready:ex.dataset.ready==='1',status:(ex.querySelector('[data-status]')||{}).textContent,cards:g.length,
        first:g.length?g[0].querySelector('.c-title').textContent:'',
        sub:g.length?g[0].querySelector('.c-sub').textContent:'',
        empty:!ex.querySelector('[data-empty]').classList.contains('hidden'),
        staticHidden:document.querySelector('[data-static-list]').classList.contains('hidden')};}
    document.documentElement.innerHTML='<body><pre id=imgcheck>'+JSON.stringify({images:n,bad:bad,explorer:exp,act:acted})+'</pre></body>';
  }
  // ?act=1 (explorer) / ?act=2 (model page): click through the UI, then report.
  var act=new URLSearchParams(location.search).get('act'), acted=null;
  function later(f,ms){return new Promise(function(r){setTimeout(function(){r(f())},ms)})}
  async function interact(){
    var r={};
    if(act==='1'){
      var st=function(){return document.querySelector('[data-status]').textContent};
      r.before=st();
      r.colourFacet=!!document.querySelector('[data-facet="color"]');
      document.querySelector('[data-facet="decade"]').click();
      await later(function(){},400);
      r.afterFacet=st(); r.url=location.search;
      document.querySelector('[data-theme-toggle]').click();
      r.dark=document.documentElement.classList.contains('dark');
      document.querySelector('[data-grid] [data-fav]').click();
      await later(function(){},100);
      r.favCount=document.querySelector('[data-fav-count]').textContent;
      r.favPressed=document.querySelector('[data-grid] [data-fav]').getAttribute('aria-pressed');
    } else if(act==='2'){
      document.querySelector('[data-lightbox-open]').click();
      var t=Date.now();
      while(Date.now()-t<20000){var i=document.querySelector('dialog[open] img'); if(i&&i.complete&&i.naturalWidth)break; await later(function(){},200);}
      var i=document.querySelector('dialog[open] img');
      r.dialogOpen=!!document.querySelector('dialog[open]'); r.lightboxImage=i?i.naturalWidth:0;
      r.icons=[].filter.call(document.querySelectorAll('svg use'),function(u){return u.getAttribute('href').indexOf('icons.svg#')>=0}).length;
      document.dispatchEvent(new KeyboardEvent('keydown',{key:'Escape'}));
    }
    return r;
  }
  var t0=Date.now();
  (function wait(){
    var ex=document.querySelector('[data-explorer]');
    var pending=(ex&&ex.dataset.ready!=='1')||[].some.call(document.images,function(i){return !i.complete});
    if(pending&&Date.now()-t0<60000){setTimeout(wait,250);}
    else if(act&&acted===null){acted={};interact().then(function(r){acted=r;verdict();});}
    else{verdict();}
  })();
})();
</script>"""


class Handler(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *a):
        pass

    def do_GET(self):
        if "imgcheck" not in self.path:
            return super().do_GET()
        path = self.translate_path(self.path.split("?")[0])  # query params reach the page's JS
        if os.path.isdir(path):
            path = os.path.join(path, "index.html")
        with open(path, "rb") as f:
            body = f.read().replace(b"</body>", PROBE + b"</body>")
        self.send_response(200)
        self.send_header("Content-Type", "text/html; charset=utf-8")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)


def check_page(port, path, dpr):
    url = f"http://127.0.0.1:{port}{path}{'&' if '?' in path else '?'}imgcheck"
    out = subprocess.run(
        [CHROME, "--headless=new", "--disable-gpu", "--no-first-run", "--hide-scrollbars",
         f"--force-device-scale-factor={dpr}", "--window-size=1280,6000",
         "--virtual-time-budget=90000", "--dump-dom", url],
        capture_output=True, text=True, timeout=180)
    m = re.search(r"<pre id=\"?imgcheck\"?>(.*?)</pre>", out.stdout, re.S)
    if not m:
        return {"images": 0, "bad": [{"src": path, "why": "no verdict (page did not finish)"}]}
    return json.loads(m.group(1).replace("&quot;", '"').replace("&amp;", "&"))


def explorer_scenarios(port, public):
    """The explorer renders from JS, invisible to the static output check: load it with
    query strings and assert on what it shows."""
    # Listed models: nameplates split into generations (ADR-025) keep a page but are not listed.
    n_models = len(json.load(open(os.path.join(public, "catalog-index.json")))["m"])
    term = open(os.path.join(public, "manufacturers", "lotus-cars", "index.html")).read()
    lotus_cars = int(re.search(r">([0-9,]+) models?<", term).group(1).replace(",", ""))
    first_year = lambda e: int((re.findall(r"\b(1[89]\d\d|20\d\d)\b", e["sub"]) or ["0"])[0])
    years = json.load(open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "data", "years.json")))
    newest = max(y["from"] for y in years.values())
    home_first = html.unescape(re.search(r'class="?c-title"?>([^<]*)<', open(os.path.join(public, "index.html")).read()).group(1))
    pop = json.load(open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "data", "popularity.json")))
    labels = {m["id"]: m["label"] for m in json.load(open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "data", "models.json")))}
    most_viewed = labels[min(pop, key=lambda q: pop[q]["rank"])]
    count = lambda e: int(re.sub(r"[^0-9]", "", e["status"].split(" ")[0]) or 0)
    cases = [
        ("models/", lambda e: count(e) == n_models and 48 <= e["cards"] < n_models and first_year(e) == newest and e["first"] == home_first,
         f"all {n_models} models in batches, newest first, same first card as the home page ({home_first})"),
        ("models/?q=lotus", lambda e: 0 < count(e) < 100 and "lotus" in e["first"].lower(), "query ranks Lotus first"),
        ("models/?q=skoda", lambda e: count(e) > 10 and "koda" in e["first"].lower(), "accent folding: skoda finds Škoda"),
        ("models/?decade=2010s&body=suv", lambda e: 0 < count(e) < 1000 and first_year(e) >= 2010, "filter combination"),
        ("models/?color=red", lambda e: count(e) == n_models, "old colour links load unfiltered"),
        ("models/?sort=popular", lambda e: count(e) == n_models and e["first"] == most_viewed, f"most popular first ({most_viewed})"),
        ("models/?maker=lotus-cars", lambda e: count(e) == lotus_cars, f"maker filter equals the term page ({lotus_cars})"),
        ("models/?q=zzqqxx", lambda e: count(e) == 0 and e["empty"] and e["cards"] == 0, "zero results show the empty state"),
        ("models/?sort=old", lambda e: count(e) == n_models and 0 < first_year(e) < 1900, "oldest first keeps every model"),
        ("models/?decade=2020s,2010s", lambda e: 0 < count(e) < n_models and first_year(e) >= 2010, "last-decade filter"),
        ("models/?q=toyota%20rav4", lambda e: count(e) >= 6 and "RAV4" in e["first"], "generations are separate cards"),
        ("models/?status=now", lambda e: 0 < count(e) < n_models and "present" in e["sub"], "in-production filter"),
    ]
    bad = []
    v = check_page(port, BASE + "models/?act=1", 1)
    r = v.get("act") or {}
    passed = (r.get("before", "").replace(",", "").startswith(str(n_models)) and r.get("afterFacet") != r.get("before")
              and r.get("url", "").startswith("?decade=2020s") and r.get("colourFacet") is False and r.get("dark") is True
              and r.get("favCount") == "1" and r.get("favPressed") == "true")
    print(f"{'ok  ' if passed else 'FAIL'} click: decade filter (no colour filter), theme toggle, favourite -> {r}", flush=True)
    if not passed:
        bad.append({"page": "models/?act=1", "why": "interaction", "act": r})
    v = check_page(port, BASE + "models/isetta-q720835/?act=2", 1)
    r = v.get("act") or {}
    passed = r.get("dialogOpen") and r.get("lightboxImage", 0) >= 960 and r.get("icons", 0) >= 5 and not v["bad"]
    print(f"{'ok  ' if passed else 'FAIL'} click: full-screen photo, icon sprite -> {r}", flush=True)
    if not passed:
        bad.append({"page": "isetta?act=2", "why": "lightbox", "act": r})
    for path, ok, what in cases:
        v = check_page(port, BASE + path, 1)
        e = v.get("explorer") or {}
        passed = bool(e) and e.get("ready") and e.get("staticHidden") and ok(e) and not v["bad"]
        print(f"{'ok  ' if passed else 'FAIL'} {path}: {what} -> {e.get('status')!r}, {e.get('cards')} cards, first {e.get('first')!r}, {len(v['bad'])} bad images", flush=True)
        if not passed:
            bad.append({"page": path, "why": what, "explorer": e, "bad_images": v["bad"][:3]})
    return bad


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("public")
    ap.add_argument("--lists", action="store_true", help="every page of /models/")
    ap.add_argument("--models", nargs="*", default=[], help="QIDs of model pages")
    ap.add_argument("--random-models", type=int, default=0)
    ap.add_argument("--paths", nargs="*", default=[], help="site paths, e.g. brands/lotus/")
    ap.add_argument("--random-terms", type=int, default=0, help="random brand/manufacturer pages")
    ap.add_argument("--explorer", action="store_true", help="explorer scenarios on /models/ (JS)")
    ap.add_argument("--dpr", type=float, default=1)
    ap.add_argument("--data", default="data/models.json")
    a = ap.parse_args()

    root = tempfile.mkdtemp()
    os.symlink(os.path.abspath(a.public), os.path.join(root, BASE.strip("/")))
    srv = http.server.ThreadingHTTPServer(("127.0.0.1", 0), functools.partial(Handler, directory=root))
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    port = srv.server_address[1]

    paths = []
    if a.lists:
        paths.append(BASE + "models/")
        pages = sorted(int(d) for d in os.listdir(os.path.join(a.public, "models", "page")) if d.isdigit())
        paths += [f"{BASE}models/page/{p}/" for p in pages if p > 1]
    models = json.load(open(a.data))
    by_id = {m["id"]: m for m in models}
    ids = list(a.models)
    if a.random_models:
        ids += [m["id"] for m in random.Random(1).sample(models, a.random_models)]
    paths += [f"{BASE}models/{by_id[i]['slug']}/" for i in ids]
    paths += [BASE + p.strip("/") + "/" for p in a.paths]
    if a.random_terms:
        terms = [f"{t}/{d}" for t in ("brands", "manufacturers")
                 for d in sorted(os.listdir(os.path.join(a.public, t))) if os.path.isdir(os.path.join(a.public, t, d))]
        paths += [f"{BASE}{p}/" for p in random.Random(1).sample(terms, a.random_terms)]

    total, failures = 0, []
    if a.explorer:
        failures += explorer_scenarios(port, a.public)
    for n, p in enumerate(paths, 1):
        v = check_page(port, p, a.dpr)
        total += v["images"]
        for b in v["bad"]:
            failures.append({"page": p, **b})
        if n % 20 == 0 or v["bad"]:
            print(f"{n}/{len(paths)} pages, {total} images, {len(failures)} bad", flush=True)
    srv.shutdown()
    print(json.dumps({"pages": len(paths), "images": total, "dpr": a.dpr, "bad": failures}, indent=1))
    sys.exit(1 if failures else 0)


if __name__ == "__main__":
    main()
