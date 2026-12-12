// Command ingest snapshots Wikidata car models and their Commons photos into
// data/models.json and writes data/ingest-report.json (ADR-008).
//
// It is run by hand, never during a site build:
//
//	go run ./cmd/ingest                 # full snapshot
//	go run ./cmd/ingest -limit 200      # quick sample, for development
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"time"

	"github.com/7nolikov/fleet-flow/internal/catalog"
	"github.com/7nolikov/fleet-flow/internal/wikimedia"
)

// Facet properties (ADR-013). Year falls back from inception to service entry.
const (
	propManufacturer = "P176"
	propBrand        = "P1716"
	propCountry      = "P495"
	propInception    = "P571"
	propServiceEntry = "P729"
	propSubclassOf   = "P279"
)

type report struct {
	GeneratedAt     string         `json:"generated_at"`
	ModelsListed    int            `json:"models_listed"`
	ModelsKept      int            `json:"models_kept"`
	Dropped         map[string]int `json:"dropped"`
	Licenses        map[string]int `json:"licenses_kept"`
	FacetCoverage   map[string]int `json:"facet_coverage_kept"`
	PropertyProfile []propCount    `json:"property_profile_listed"`
	HTTPRequests    int            `json:"http_requests"`
	Duration        string         `json:"duration"`
}

type propCount struct {
	Property string  `json:"property"`
	Label    string  `json:"label"`
	Count    int     `json:"count"`
	Share    float64 `json:"share"`
}

func main() {
	out := flag.String("out", "data/models.json", "snapshot output path")
	rep := flag.String("report", "data/ingest-report.json", "report output path")
	limit := flag.Int("limit", 0, "process only the first N models (0 = all)")
	ua := flag.String("user-agent", wikimedia.DefaultUA, "HTTP User-Agent (ADR-010)")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	start := time.Now()
	c := wikimedia.New(*ua)

	log.Print("listing car models with an image (WDQS)…")
	list, err := c.CarModelsWithImage(ctx)
	check(err)
	if *limit > 0 && *limit < len(list) {
		list = list[:*limit]
	}
	log.Printf("%d models", len(list))

	ids := make([]string, len(list))
	for i, m := range list {
		ids[i] = m.QID
	}
	log.Print("fetching entities (Wikidata Action API)…")
	ents, err := c.Entities(ctx, ids, true)
	check(err)

	// Property profile over everything listed, to decide facets with data (ADR-013).
	propN := map[string]int{}
	for _, e := range ents {
		for p := range e.Claims {
			propN[p]++
		}
	}
	profile := topProps(propN, len(list), 40)

	refs := map[string]bool{}
	for _, e := range ents {
		for _, p := range []string{propManufacturer, propBrand, propCountry, propSubclassOf} {
			for _, v := range e.Claims[p] {
				if v.Item != "" {
					refs[v.Item] = true
				}
			}
		}
	}
	for _, pc := range profile {
		refs[pc.Property] = true
	}
	refIDs := keys(refs)
	log.Printf("resolving %d labels…", len(refIDs))
	labels, err := c.Entities(ctx, refIDs, false)
	check(err)
	for i := range profile {
		profile[i].Label = labels[profile[i].Property].Label
	}

	files := make([]string, len(list))
	for i, m := range list {
		files[i] = m.File
	}
	log.Print("fetching image metadata (Commons)…")
	infos, err := c.FileInfos(ctx, files, catalog.ProbeWidth)
	check(err)

	r := report{
		ModelsListed: len(list), Dropped: map[string]int{}, Licenses: map[string]int{},
		FacetCoverage: map[string]int{}, PropertyProfile: profile,
	}
	var models []catalog.Model
	for _, m := range list {
		e := ents[m.QID]
		fi, ok := infos[m.File]
		switch {
		case e.Label == "":
			r.Dropped["no_english_label"]++
			continue
		case !ok || fi.Missing:
			r.Dropped["image_missing_on_commons"]++
			continue
		case !catalog.LicenseAllowed(fi.License):
			r.Dropped["licence_not_allowed"]++
			continue
		}
		year := firstYear(e, propInception)
		if year == 0 {
			year = firstYear(e, propServiceEntry)
		}
		model := catalog.Model{
			ID: m.QID, Label: e.Label, Slug: catalog.Slug(e.Label, m.QID),
			Manufacturer: labelsOf(e, propManufacturer, labels),
			Brand:        labelsOf(e, propBrand, labels),
			Country:      labelsOf(e, propCountry, labels),
			Body:         labelsOf(e, propSubclassOf, labels),
			Year:         year, Decade: catalog.Decade(year),
			Image: catalog.Image{
				File: fi.File, Width: fi.Width, Height: fi.Height, Page: fi.DescriptionURL,
				License: fi.License, LicenseURL: fi.LicenseURL,
				Artist:  catalog.PlainText(fi.ArtistHTML),
				Sources: catalog.Ladder(fi.ThumbURL, catalog.ProbeWidth, fi.Width, fi.OriginalURL),
			},
		}
		if model.Image.Artist == "" {
			model.Image.Artist = "Unknown author (see file page)"
		}
		if fi.Width == 0 || fi.Height == 0 || len(model.Image.Sources) == 0 {
			r.Dropped["no_usable_dimensions"]++
			continue
		}
		models = append(models, model)
		r.Licenses[fi.License]++
		for name, has := range map[string]bool{
			"manufacturer": len(model.Manufacturer) > 0, "brand": len(model.Brand) > 0,
			"country": len(model.Country) > 0, "subclass_of": len(model.Body) > 0, "year": model.Year > 0,
		} {
			if has {
				r.FacetCoverage[name]++
			}
		}
	}
	r.ModelsKept = len(models)
	r.HTTPRequests = c.Requests
	r.Duration = time.Since(start).Round(time.Second).String()
	r.GeneratedAt = time.Now().UTC().Format(time.RFC3339)

	check(writeModels(*out, models))
	check(writeJSON(*rep, r))
	log.Printf("kept %d of %d models; %d HTTP requests; %s", r.ModelsKept, r.ModelsListed, r.HTTPRequests, r.Duration)
}

func firstYear(e wikimedia.Entity, prop string) int {
	best := 0
	for _, v := range e.Claims[prop] {
		if y := catalog.YearFromTime(v.Time); y != 0 && (best == 0 || y < best) {
			best = y
		}
	}
	return best
}

func labelsOf(e wikimedia.Entity, prop string, labels map[string]wikimedia.Entity) []string {
	var out []string
	for _, v := range e.Claims[prop] {
		if l := labels[v.Item].Label; l != "" {
			out = append(out, l)
		}
	}
	return catalog.SortedUnique(out)
}

func topProps(n map[string]int, total, k int) []propCount {
	var out []propCount
	for p, c := range n {
		out = append(out, propCount{Property: p, Count: c, Share: round3(float64(c) / float64(max(total, 1)))})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Property < out[j].Property
	})
	if len(out) > k {
		out = out[:k]
	}
	return out
}

func round3(f float64) float64 { return float64(int(f*1000+0.5)) / 1000 }

func keys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// writeModels writes a JSON array with one model per line, so diffs stay readable.
func writeModels(path string, models []catalog.Model) error {
	sort.Slice(models, func(i, j int) bool { return wikimedia.QIDLess(models[i].ID, models[j].ID) })
	var buf bytes.Buffer
	buf.WriteString("[\n")
	for i, m := range models {
		b, err := json.Marshal(m)
		if err != nil {
			return err
		}
		buf.Write(b)
		if i < len(models)-1 {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	buf.WriteString("]\n")
	return writeFile(path, buf.Bytes())
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(path, append(b, '\n'))
}

func writeFile(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "ingest:", err)
		os.Exit(1)
	}
}
