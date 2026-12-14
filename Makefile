# fleet-flow — run `make help` for targets.
# Hugo Extended must be installed separately; pinned version: docs/02-TECH-STACK.md.

TAILWIND := $(CURDIR)/bin/tailwindcss

CSS_IN  := styles/main.css
CSS_OUT := assets/css/main.css

.PHONY: help tools css dev build check test ingest images years generations sales check-images check-images-live similar clean

help:
	@echo "make tools  - install the pinned Tailwind CSS standalone CLI into ./bin"
	@echo "make css    - compile $(CSS_IN) -> $(CSS_OUT) with Tailwind"
	@echo "make dev    - Tailwind watcher + Hugo dev server on http://localhost:1313/fleet-flow/"
	@echo "make build  - production build into ./public"
	@echo "make check  - production build + scan the output for known-bad strings and broken links"
	@echo "make test   - go vet + go test for the ingest"
	@echo "make ingest - re-snapshot Wikidata/Commons into data/ (slow, ~45 min; network)"
	@echo "make images - verify every photo URL on Commons + add placeholders (slow, hours; network)"
	@echo "make years  - production years + page views from English Wikipedia into data/years.json, data/popularity.json (~15 min; network; cached in .cache/enwiki.json)"
	@echo "make generations - split nameplates into generation cards from the Wikipedia cache of make years -> data/generations.json (~1 min; Commons)"
	@echo "make sales  - order within a year by units sold or built -> data/sales.json (seconds; one cached WDQS query; run after generations)"
	@echo "make check-images - headless Chrome, offline (0 Wikimedia requests): every <img> on every list page and 100 random term pages displays with the right ratio; explorer scenarios"
	@echo "make check-images-live - the same against real Commons for 3 random model pages (capped at 5 pages)"
	@echo "make similar - cache thumbnails, CLIP-embed them, write data/similar.json + data/attributes.json (~25 min; network)"
	@echo "make clean  - remove generated files"

tools:
	@./scripts/install-tailwind.sh

css: tools
	$(TAILWIND) --input $(CSS_IN) --output $(CSS_OUT) --minify

dev: css
	@trap 'kill 0' INT TERM EXIT; \
	$(TAILWIND) --input $(CSS_IN) --output $(CSS_OUT) --watch=always & \
	hugo server --bind 127.0.0.1 --port 1313

build: css
	hugo --minify --gc --cleanDestinationDir

check: build
	@./scripts/check-output.sh public
	@python3 -I scripts/check-index.py public data/models.json

test:
	go vet ./...
	go test ./...

ingest: test
	go run ./cmd/ingest

images: test
	go run ./cmd/images

years: test
	go run ./cmd/years

generations: test
	go run ./cmd/generations

sales: test
	go run ./cmd/sales

check-images: build
	python3 -I scripts/check-images-browser.py public --lists --random-terms 100 --explorer

check-images-live: build
	python3 -I scripts/check-images-browser.py public --live --random-models 3

# Local venv for the one-off embedding batch (ADR-012); gitignored like the caches.
VENV := .cache/venv
$(VENV)/bin/python: scripts/requirements-embed.txt
	python3 -m venv $(VENV)
	$(VENV)/bin/pip install -q -r scripts/requirements-embed.txt
	@touch $@

similar: test $(VENV)/bin/python
	go run ./cmd/thumbs
	$(VENV)/bin/python -I scripts/embed.py
	$(VENV)/bin/python -I scripts/similar.py --write
	$(VENV)/bin/python -I scripts/attributes.py

clean:
	rm -rf public resources $(CSS_OUT) .hugo_build.lock
