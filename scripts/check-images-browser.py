#!/usr/bin/env python3
"""Load built pages in headless Chrome and check that every <img> actually displays.

For each page: all images must finish loading with naturalWidth > 0, and the decoded
aspect ratio must match the width/height attributes (within 2%), so the reserved box
is the photo's real shape. Lazy images are in view because the window is very tall.

Offline by default: zero requests to Wikimedia. Every Commons URL in the served HTML,
JSON and JS is rewritten to this local server, which answers with an SVG stub whose
width is the URL's variant width and whose ratio is the photo's (from data/*.json, not
from the HTML attributes). Unknown URLs get 404 and fail. Chrome cannot resolve
*.wikimedia.org at all, so a URL that escapes the rewrite fails loudly instead of
reaching Commons. This proves the templates and JS render the data correctly; that the
data matches Commons is cmd/images' job (sequential, project User-Agent, Retry-After).

--live loads a few pages (at most LIVE_MAX_PAGES) against the real Commons, one at a
time with a pause. An image that does not load is re-checked with one HEAD request
under the project User-Agent: 404 fails; anything else (429, 200) is "inconclusive"
and stops the run.

Usage:
  scripts/check-images-browser.py public --lists --explorer       # offline
  scripts/check-images-browser.py public --models Q1610 --dpr 2
  scripts/check-images-browser.py public --live --random-models 3
"""
import argparse
import base64
import hashlib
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
import time
import urllib.error
import urllib.parse
import urllib.request

CHROME = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
BASE = "/fleet-flow/"
WM_HOSTS = (b"thumb.wikimedia.org", b"upload.wikimedia.org")
STUB = "/__wm/"  # local stand-in for https://<host>/
LIVE_MAX_PAGES = 5
LIVE_PAUSE_S = 5
LIVE_MAX_RECHECKS = 5
# Same contact as internal/wikimedia.DefaultUA (ADR-010).
UA = "fleet-flow/1.0 (https://github.com/7nolikov/fleet-flow; contact: GitHub issues) check-images-browser"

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
  // ?act=1 (explorer) / ?act=2 (model page): click through the UI; ?act=3 (explorer) /
  // ?act=4 (model page): keyboard shortcuts; ?act=5 (home): recently viewed. Then report.
  var act=new URLSearchParams(location.search).get('act'), acted=null;
  // Runs before the module scripts, so ui.js finds this history on load.
  if(act==='5'){try{localStorage.setItem('ff:recent',JSON.stringify(['isetta-q720835','no-such-model','volkswagen-golf-mk2-q1393500']))}catch(e){}}
  // ?ru=1: send what a Russian layout types for the same physical keys (Cyrillic key, code KeyJ).
  var RU={j:['\\u043e','KeyJ'],k:['\\u043b','KeyK'],f:['\\u0430','KeyF'],v:['\\u043c','KeyV'],'?':[',','Slash',true]};
  var ru=new URLSearchParams(location.search).get('ru')==='1';
  function key(k){var o={key:k,bubbles:true};
    if(ru&&RU[k]){o.key=RU[k][0];o.code=RU[k][1];o.shiftKey=!!RU[k][2];}
    document.body.dispatchEvent(new KeyboardEvent('keydown',o))}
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
    } else if(act==='3'){
      key('j'); key('j');
      var a=document.activeElement;
      r.focusedCard=!!(a&&a.closest&&a.closest('[data-grid] li.group'));
      r.focusedTitle=a&&a.querySelector?((a.querySelector('.c-title')||{}).textContent||''):'';
      key('f'); await later(function(){},100);
      r.favCount=document.querySelector('[data-fav-count]').textContent;
      key('?');
      var d=document.querySelector('dialog[open]');
      r.helpRows=d?d.querySelectorAll('tr').length:0;
    } else if(act==='4'){
      key('f'); await later(function(){},100);
      r.favPressed=document.querySelector('aside [data-fav]').getAttribute('aria-pressed');
      key('v');
      var t3=Date.now();
      while(Date.now()-t3<20000){var j=document.querySelector('dialog[open] img'); if(j&&j.complete&&j.naturalWidth)break; await later(function(){},200);}
      r.lightbox=!!document.querySelector('dialog[open] img');
    } else if(act==='5'){
      var box=document.querySelector('[data-recent]'), t2=Date.now();
      while(box.hidden&&Date.now()-t2<20000){await later(function(){},200);}
      r.recentShown=!box.hidden; r.recentCards=box.querySelectorAll('li').length;
      r.recentFirst=(box.querySelector('.c-title')||{}).textContent||'';
    }
    return r;
  }
  var t0=Date.now();
  (function wait(){
    var ex=document.querySelector('[data-explorer]');
    // readyState 'complete' comes after deferred module scripts ran, so handlers exist even
    // when every image is already complete on the first tick (offline stubs).
    var pending=document.readyState!=='complete'||(ex&&ex.dataset.ready!=='1')||[].some.call(document.images,function(i){return !i.complete});
    if(pending&&Date.now()-t0<60000){setTimeout(wait,250);}
    else if(act&&acted===null){acted={};interact().then(function(r){acted=r;verdict();});}
    else{verdict();}
  })();
})();
</script>"""


def norm(url):
    """Comparable form of an image URL: host + decoded path, no scheme."""
    return urllib.parse.unquote(url.split("://", 1)[-1])


def image_sizes(data_dir):
    """Every image URL the data knows -> (variant width or 0 for the original, photo w, photo h)."""
    out = {}

    def add(img):
        for s in img.get("sources", []):
            orig = "/thumb/" not in s["url"]
            out[norm(s["url"])] = (0 if orig else s["w"], img["width"], img["height"])

    for m in json.load(open(os.path.join(data_dir, "models.json"))):
        if m.get("image"):
            add(m["image"])
    for fam in json.load(open(os.path.join(data_dir, "generations.json"))).values():
        for g in fam.get("generations", []):
            if g.get("image"):
                add(g["image"])
    return out


def sri(body):
    return "sha256-" + base64.b64encode(hashlib.sha256(body).digest()).decode()


def rewrite(body, origin):
    # Absolute, so code that tells originals from thumbnails by "http" still sees a URL.
    for h in WM_HOSTS:
        body = body.replace(b"https://" + h, origin + STUB.encode() + h)
    return body


class Handler(http.server.SimpleHTTPRequestHandler):
    offline = True
    sizes = {}

    def log_message(self, *a):
        pass

    def send_body(self, body, ctype, status=200):
        self.send_response(status)
        self.send_header("Content-Type", ctype)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def origin(self):
        return f"http://127.0.0.1:{self.server.server_address[1]}".encode()

    def read(self, url_path):
        path = self.translate_path(url_path)
        if os.path.isdir(path):
            path = os.path.join(path, "index.html")
        with open(path, "rb") as f:
            return f.read()

    def stub(self):
        hit = self.sizes.get(norm(self.path[len(STUB):].split("?")[0]))
        if not hit:
            return self.send_body(b"unknown image URL", "text/plain", 404)
        vw, w, h = hit
        sw = vw or w
        sh = max(1, round(sw * h / w))
        svg = (f'<svg xmlns="http://www.w3.org/2000/svg" width="{sw}" height="{sh}" viewBox="0 0 {sw} {sh}">'
               f'<rect width="100%" height="100%" fill="#8a8f98"/></svg>').encode()
        self.send_body(svg, "image/svg+xml")

    def do_GET(self):
        url_path = self.path.split("?")[0]  # query params reach the page's JS
        if self.offline and self.path.startswith(STUB):
            return self.stub()
        is_html = "imgcheck" in self.path
        if not self.offline and not is_html:
            return super().do_GET()
        if not (is_html or url_path.endswith((".js", ".json"))):
            return super().do_GET()
        try:
            body = self.read(url_path)
        except OSError:
            return super().do_GET()
        if self.offline:
            if is_html:
                body = self.fix_sri(body)
            body = rewrite(body, self.origin())
        if is_html:
            body = body.replace(b"</body>", PROBE + b"</body>")
        ctype = {".js": "text/javascript", ".json": "application/json"}.get(os.path.splitext(url_path)[1], "text/html; charset=utf-8")
        self.send_body(body, ctype)

    def fix_sri(self, page):
        """The rewrite changes the JS bundle, so its SRI hash must change too. First prove the
        published hash matches the published file, so SRI itself stays checked."""
        def repl(m):
            src, integrity = m.group(2).decode(), m.group(4).decode()
            orig = self.read(src)
            if sri(orig) != integrity:
                raise SystemExit(f"SRI mismatch for {src}: page says {integrity}, file is {sri(orig)}")
            return m.group(1) + m.group(2) + m.group(3) + sri(rewrite(orig, self.origin())).encode() + m.group(5)
        return re.sub(rb'(<script[^>]*?src="?)([^" >]+\.js)("?[^>]*?integrity=")([^"]+)(")', repl, page)


def check_page(port, path, dpr):
    url = f"http://127.0.0.1:{port}{path}{'&' if '?' in path else '?'}imgcheck"
    # Offline: Wikimedia hosts do not resolve, so nothing can reach Commons by accident.
    block = ["--host-resolver-rules=MAP *.wikimedia.org ~NOTFOUND"] if Handler.offline else []
    out = subprocess.run(
        [CHROME, "--headless=new", "--disable-gpu", "--no-first-run", "--hide-scrollbars",
         f"--force-device-scale-factor={dpr}", "--window-size=1280,6000",
         "--virtual-time-budget=90000", *block, "--dump-dom", url],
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
    # Best-selling sort (ADR-026): the listed card with the lowest sales rank comes first.
    best_selling = min(json.load(open(os.path.join(public, "catalog-index.json")))["m"], key=lambda r: r.get("r", 1e9))["t"]
    count = lambda e: int(re.sub(r"[^0-9]", "", e["status"].split(" ")[0]) or 0)
    cases = [
        ("models/", lambda e: count(e) == n_models and 48 <= e["cards"] < n_models and first_year(e) == newest and e["first"] == home_first,
         f"all {n_models} models in batches, newest first, same first card as the home page ({home_first})"),
        ("models/?q=lotus", lambda e: 0 < count(e) < 100 and "lotus" in e["first"].lower(), "query ranks Lotus first"),
        ("models/?q=skoda", lambda e: count(e) > 10 and "koda" in e["first"].lower(), "accent folding: skoda finds Škoda"),
        ("models/?decade=2010s&body=suv", lambda e: 0 < count(e) < 1000 and first_year(e) >= 2010, "filter combination"),
        ("models/?color=red", lambda e: count(e) == n_models, "old colour links load unfiltered"),
        ("models/?sort=popular", lambda e: count(e) == n_models and e["first"] == best_selling, f"best-selling first ({best_selling})"),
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
    # Keyboard shortcuts (ui.js) and recently viewed.
    for path, check, what in (
        ("models/?act=3", lambda r: r.get("focusedCard") and r.get("favCount") == "1" and r.get("helpRows", 0) >= 15,
         "keys: j j focuses the 2nd card, f saves it, ? opens the shortcut list"),
        ("models/?act=3&ru=1", lambda r: r.get("focusedCard") and r.get("favCount") == "1" and r.get("helpRows", 0) >= 15,
         "keys on a Russian layout: о о а , (J J F ?) do the same"),
        ("models/isetta-q720835/?act=4&ru=1", lambda r: r.get("favPressed") == "true" and r.get("lightbox"),
         "keys on a Russian layout on a model page: а м (F V)"),
        ("models/isetta-q720835/?act=4", lambda r: r.get("favPressed") == "true" and r.get("lightbox"),
         "keys on a model page: f saves the model, v opens the full-screen photo"),
        ("?act=5", lambda r: r.get("recentShown") and r.get("recentCards") == 2 and r.get("recentFirst") == "Isetta",
         "home: recently viewed shows the 2 known models of 3, newest first"),
    ):
        v = check_page(port, BASE + path, 1)
        r = v.get("act") or {}
        passed = bool(check(r)) and not v["bad"]
        print(f"{'ok  ' if passed else 'FAIL'} {what} -> {r}{'' if passed else ' ' + str(v["bad"][:3])}", flush=True)
        if not passed:
            bad.append({"page": path, "why": what, "act": r, "bad_images": v["bad"][:3]})
    for path, ok, what in cases:
        v = check_page(port, BASE + path, 1)
        e = v.get("explorer") or {}
        passed = bool(e) and e.get("ready") and e.get("staticHidden") and ok(e) and not v["bad"]
        print(f"{'ok  ' if passed else 'FAIL'} {path}: {what} -> {e.get('status')!r}, {e.get('cards')} cards, first {e.get('first')!r}, {len(v['bad'])} bad images", flush=True)
        if not passed:
            bad.append({"page": path, "why": what, "explorer": e, "bad_images": v["bad"][:3]})
    return bad


def live_recheck(bad):
    """One sequential HEAD per failed image, under the project User-Agent. Only a 404 or a
    non-image answer is a real failure; anything else means Commons is throttling us."""
    real = []
    for b in bad[:LIVE_MAX_RECHECKS]:
        if b["why"] != "not loaded":
            real.append(b)
            continue
        req = urllib.request.Request(b["src"], method="HEAD", headers={"User-Agent": UA})
        try:
            with urllib.request.urlopen(req, timeout=30) as r:
                status, ctype = r.status, r.headers.get("Content-Type", "")
        except urllib.error.HTTPError as e:
            status, ctype = e.code, ""
        time.sleep(1)
        if status == 404 or (status == 200 and not ctype.startswith("image/")):
            real.append({**b, "why": f"not loaded; HEAD {status} {ctype}"})
        else:
            sys.exit(f"inconclusive: {b['src']} did not load in Chrome but HEAD says {status}. "
                     "Commons is probably throttling this IP; stop and retry later, offline checks are unaffected.")
    return real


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
    ap.add_argument("--live", action="store_true",
                    help=f"real Commons images; at most {LIVE_MAX_PAGES} pages, no --explorer/--lists")
    a = ap.parse_args()
    Handler.offline = not a.live
    if a.live and (a.lists or a.explorer):
        sys.exit("--live is for a small sample only: use --models, --random-models, --paths or --random-terms")
    if not a.live:
        Handler.sizes = image_sizes(os.path.dirname(os.path.abspath(a.data)))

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

    if a.live and len(paths) > LIVE_MAX_PAGES:
        sys.exit(f"--live: {len(paths)} pages requested, the limit is {LIVE_MAX_PAGES} (be gentle with Commons)")

    total, failures = 0, []
    if a.explorer:
        failures += explorer_scenarios(port, a.public)
    for n, p in enumerate(paths, 1):
        if a.live and n > 1:
            time.sleep(LIVE_PAUSE_S)
        v = check_page(port, p, a.dpr)
        if a.live and v["bad"]:
            v["bad"] = live_recheck(v["bad"])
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
