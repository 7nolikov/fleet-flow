#!/usr/bin/env bash
# Scans a built site for things that must never ship (third-party CDNs and fonts, inline
# event handlers, photos from anywhere but Wikimedia Commons), checks that every
# root-relative href/src under the base path resolves to a file in the output, that no
# root-relative link escapes the base path, and that catalog pages show photos.
# Usage: scripts/check-output.sh public
set -euo pipefail

OUT="${1:-public}"
[[ -d "$OUT" ]] || { echo "no build output at $OUT" >&2; exit 1; }

status=0

# Tailwind Play CDN (development only, ADR-007), Google Fonts (ADR-015), inline handlers.
BANNED='cdn\.tailwindcss|onclick=|fonts\.googleapis'
if grep -rIiEn "$BANNED" "$OUT"; then
  echo "FAIL: banned strings found in $OUT (see above)" >&2
  status=1
fi

# Photos come only from Wikimedia Commons (ADR-003, ADR-020): every absolute <img> src
# and srcset candidate must be on thumb.wikimedia.org or upload.wikimedia.org.
# Minified HTML has unquoted attributes, so take every URL inside each <img> tag.
foreign=$(grep -rhoE '<img[^>]*>' "$OUT" --include='*.html' \
  | grep -oE 'https?://[^/ ",>]+' | grep -vE '^https://(thumb|upload)\.wikimedia\.org$' | sort -u || true)
if [[ -n "$foreign" ]]; then
  echo "FAIL: photos from hosts other than Wikimedia Commons:" >&2
  printf '%s\n' "$foreign" >&2
  status=1
fi

# Every href/src that starts with the site's base path must exist on disk.
BASE_PATH="${BASE_PATH:-/fleet-flow/}"
while IFS= read -r ref; do
  rel="${ref#"$BASE_PATH"}"
  rel="${rel%%#*}"; rel="${rel%%\?*}"
  rel="$(printf '%b' "${rel//%/\\x}")"   # percent-decode: files on disk use raw UTF-8 names
  target="$OUT/$rel"
  [[ -z "$rel" || "$rel" == */ ]] && target="$OUT/${rel}index.html"
  if [[ ! -e "$target" ]]; then
    echo "FAIL: broken internal link $ref -> $target" >&2
    status=1
  fi
done < <(grep -rhoE "(href|src)=\"?${BASE_PATH}[^\" >]*" "$OUT" --include='*.html' | sed -E 's/^(href|src)="?//' | sort -u)

# Root-relative links that escape the base path (e.g. href=/ on a /fleet-flow/ site) break
# on GitHub Pages project sites. Only checked when the site lives under a sub-path.
if [[ "$BASE_PATH" != "/" ]]; then
  while IFS= read -r ref; do
    [[ "$ref" == "$BASE_PATH"* || "$ref" == //* ]] && continue
    echo "FAIL: root-relative link outside base path $BASE_PATH: $ref" >&2
    status=1
  done < <(grep -rhoE '(href|src)="?/[^" >]*' "$OUT" --include='*.html' | sed -E 's/^(href|src)="?//' | sort -u)
fi

# Every catalog page must show photos: model pages, model list pages and every brand or
# manufacturer term page (and its pagination). Catches pages rendered with the wrong
# template, e.g. term pages falling back to the taxonomy layout (Hugo 0.146+ lookup).
for dir in models brands manufacturers; do
  [[ -d "$OUT/$dir" ]] || continue
  # page/1/ files are Hugo's redirect aliases, not pages.
  empty=$(find "$OUT/$dir" -mindepth 2 -name index.html -not -path '*/page/1/*' -exec grep -L '<img' {} + || true)
  [[ "$dir" == models ]] && empty=$(printf '%s\n' "$empty"; grep -L '<img' "$OUT/models/index.html" || true)
  if [[ -n "${empty//[[:space:]]/}" ]]; then
    echo "FAIL: $(printf '%s\n' "$empty" | grep -c .) $dir page(s) without photos, e.g.:" >&2
    printf '%s\n' "$empty" | grep . | head -5 >&2
    status=1
  fi
done

[[ $status -eq 0 ]] && echo "OK: $OUT passed output checks"
exit $status
