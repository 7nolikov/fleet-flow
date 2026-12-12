#!/usr/bin/env bash
# Installs the pinned Tailwind CSS standalone CLI into ./bin/tailwindcss and verifies
# its SHA-256 against the values below (copied from the release's sha256sums.txt).
# Used by `make tools` locally and by the GitHub Actions workflow. See ADR-007.
set -euo pipefail

VERSION="4.3.5"

case "$(uname -s)-$(uname -m)" in
  Darwin-arm64)              ASSET="tailwindcss-macos-arm64"; SHA="f3f4f5d1727e2b693b8f1c9a1492b5dd87008c86ea286bee1589cb458e6235fc" ;;
  Darwin-x86_64)             ASSET="tailwindcss-macos-x64";   SHA="a63702686a3ed048b3135d84a73be49ea9d47f880c9b20e54b3ef60934ad8cdf" ;;
  Linux-x86_64)              ASSET="tailwindcss-linux-x64";   SHA="e47695cee3f0d90623a91f3939b08bdee610eb5ad99340adff9d4145b284d6cc" ;;
  Linux-aarch64|Linux-arm64) ASSET="tailwindcss-linux-arm64"; SHA="ffcd0d21dbd7c605dc12743ff0c0b47debc963c86b399674084c1c8f2c96ecad" ;;
  *) echo "unsupported platform: $(uname -s)-$(uname -m)" >&2; exit 1 ;;
esac

DEST_DIR="$(cd "$(dirname "$0")/.." && pwd)/bin"
DEST="$DEST_DIR/tailwindcss"
mkdir -p "$DEST_DIR"

if [[ -x "$DEST" ]] && "$DEST" --help 2>/dev/null | grep -q "v$VERSION"; then
  echo "tailwindcss v$VERSION already installed at $DEST"
  exit 0
fi

TMP="$(mktemp)"
trap 'rm -f "$TMP"' EXIT
curl -fsSL -o "$TMP" "https://github.com/tailwindlabs/tailwindcss/releases/download/v$VERSION/$ASSET"

if command -v sha256sum >/dev/null 2>&1; then
  ACTUAL="$(sha256sum "$TMP" | cut -d' ' -f1)"
else
  ACTUAL="$(shasum -a 256 "$TMP" | cut -d' ' -f1)"
fi
if [[ "$ACTUAL" != "$SHA" ]]; then
  echo "checksum mismatch for $ASSET: expected $SHA, got $ACTUAL" >&2
  exit 1
fi

install -m 0755 "$TMP" "$DEST"
echo "installed tailwindcss v$VERSION at $DEST"
