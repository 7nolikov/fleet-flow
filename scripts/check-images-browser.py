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
    document.documentElement.innerHTML='<body><pre id=imgcheck>'+JSON.stringify({images:n,bad:bad})+'</pre></body>';
  }
  var t0=Date.now();
  (function wait(){
    var pending=[].some.call(document.images,function(i){return !i.complete});
    if(pending&&Date.now()-t0<60000){setTimeout(wait,250);}else{verdict();}
  })();
})();
</script>"""


class Handler(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *a):
        pass

    def do_GET(self):
        if "imgcheck" not in self.path:
            return super().do_GET()
        path = self.translate_path(self.path.split("?")[0])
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
    url = f"http://127.0.0.1:{port}{path}?imgcheck"
    out = subprocess.run(
        [CHROME, "--headless=new", "--disable-gpu", "--no-first-run", "--hide-scrollbars",
         f"--force-device-scale-factor={dpr}", "--window-size=1280,6000",
         "--virtual-time-budget=90000", "--dump-dom", url],
        capture_output=True, text=True, timeout=180)
    m = re.search(r"<pre id=\"?imgcheck\"?>(.*?)</pre>", out.stdout, re.S)
    if not m:
        return {"images": 0, "bad": [{"src": path, "why": "no verdict (page did not finish)"}]}
    return json.loads(m.group(1).replace("&quot;", '"').replace("&amp;", "&"))


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("public")
    ap.add_argument("--lists", action="store_true", help="every page of /models/")
    ap.add_argument("--models", nargs="*", default=[], help="QIDs of model pages")
    ap.add_argument("--random-models", type=int, default=0)
    ap.add_argument("--paths", nargs="*", default=[], help="site paths, e.g. brands/lotus/")
    ap.add_argument("--random-terms", type=int, default=0, help="random brand/manufacturer pages")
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
