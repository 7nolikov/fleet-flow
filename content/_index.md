---
title: "fleet-flow"
description: "Hobby project: a catalog of car photos from Wikidata and Wikimedia Commons, every photo credited."
---

A hobby catalog of car models, one photo each. The model list comes from Wikidata; the photos come from Wikimedia Commons, and every photo is shown with its author and licence.

## Status

- **Built:** catalog pages from a committed snapshot, brand and manufacturer indexes. Photos are linked straight from Wikimedia Commons and never copied. Every photo URL is checked, every photo has a colour placeholder from first paint, and the next and previous photos are fetched ahead.
- **Built:** on every model page, "similar cars" picked by an image model (CLIP) from the photos alone, and the most similar models of the same manufacturer. The lists are computed once, offline; nothing runs on a server.
- **Built:** instant search with filters by colour, body style, era, brand, manufacturer, country and photo licence, and several sort orders. Colour, body style and era are estimated from the photos by the same image model and labelled as estimates. Favourites stay in your browser.

## History

Until 2026-12-12 this address showed a demo car-rental site for a business that does not exist. Its phone numbers, address, prices and booking links were placeholders. That content has been removed.
