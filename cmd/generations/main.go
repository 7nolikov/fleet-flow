// Command generations splits nameplates into generation cards (ADR-025).
//
// Many catalog items are a whole nameplate ("Toyota RAV4", 1994–present) whose English
// Wikipedia article has a section per generation, each with its own infobox, photo and
// years. For every model whose sitelink is an article (not a redirect) with at least two
// generation sections (catalog.Generations), each generation becomes:
//   - an existing catalog item, when one already stands for it: an item whose sitelink
//     redirects to that section, the section's {{Main}} article, or the same photo;
//   - otherwise a new generation card, when the section's infobox has a Commons photo
//     under an accepted licence (the same gates as the ingest, ADR-004);
//   - otherwise it is listed on the nameplate page without a card.
//
// A nameplate with two or more generation cards (existing or new) becomes a "family":
// lists show the generation cards and the nameplate page shows the generations.
//
// Input: data/models.json, data/popularity.json and the Wikipedia cache written by
// cmd/years (.cache/enwiki.json). Network: Commons imageinfo, 50 files per request.
// Output: data/generations.json {nameplate QID: family} and data/generations-report.json.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"time"

	"github.com/7nolikov/fleet-flow/internal/catalog"
	"github.com/7nolikov/fleet-flow/internal/snapshot"
	"github.com/7nolikov/fleet-flow/internal/wikimedia"
)

type wikiCache struct {
	FetchedAt string            `json:"fetched_at"`
	Sitelinks map[string]string `json:"sitelinks"`
	Redirects map[string]struct {
		To       string `json:"to"`
		Fragment string `json:"fragment"`
	} `json:"redirects"`
	Text map[string]string `json:"text"`
}

// member is one generation of a family.
type member struct {
	Ordinal int    `json:"n"`
	Heading string `json:"heading"`
	Code    string `json:"code,omitempty"`
	catalog.Production
	Slug  string         `json:"slug,omitempty"`  // page slug: the existing item's or the new card's
	Item  string         `json:"item,omitempty"`  // existing catalog item standing for this generation
	Via   string         `json:"via,omitempty"`   // how the item was matched: redirect, main, photo
	Label string         `json:"label,omitempty"` // new cards only
	Image *catalog.Image `json:"image,omitempty"` // new cards only
}

type family struct {
	Article     string   `json:"article"`
	Name        string   `json:"name"` // article title without a disambiguator
	Slug        string   `json:"slug"` // the nameplate's page
	Generations []member `json:"generations"`
}

type report struct {
	GeneratedAt       string         `json:"generated_at"`
	Articles          int            `json:"articles_with_2plus_generation_sections"`
	Sections          int            `json:"generation_sections"`
	Families          int            `json:"families"`
	NewCards          int            `json:"new_generation_cards"`
	ExistingItems     map[string]int `json:"generations_matched_to_existing_items"`
	WithoutCard       map[string]int `json:"generations_without_a_card"`
	Licences          map[string]int `json:"new_card_licences"`
	CommonsRequests   int            `json:"commons_requests"`
	NewCardsWithYears int            `json:"new_cards_with_years"`
}

var reDisambig = regexp.MustCompile(`\s*\([^)]*\)$`)

func main() {
	in := flag.String("models", "data/models.json", "snapshot")
	cachePath := flag.String("cache", ".cache/enwiki.json", "Wikipedia cache from cmd/years")
	out := flag.String("out", "data/generations.json", "output")
	rep := flag.String("report", "data/generations-report.json", "report")
	ua := flag.String("user-agent", "", "User-Agent (default: wikimedia.DefaultUA, see ADR-010)")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	models, err := snapshot.ReadModels(*in)
	check(err)
	b, err := os.ReadFile(*cachePath)
	check(err)
	var cc wikiCache
	check(json.Unmarshal(b, &cc))
	fetched, err := time.Parse(time.RFC3339, cc.FetchedAt)
	check(err)

	byID := map[string]catalog.Model{}
	articleItem := map[string]string{} // article title -> QID linking it directly
	type sectionLink struct{ qid, fragment string }
	redirectItems := map[string][]sectionLink{} // target article -> items redirecting into it
	byFile := map[string]string{}               // photo file -> QID
	for _, m := range models {
		byID[m.ID] = m
		byFile[m.Image.File] = m.ID
		t, ok := cc.Sitelinks[m.ID]
		if !ok {
			continue
		}
		if r, red := cc.Redirects[t]; red {
			if r.Fragment != "" {
				redirectItems[r.To] = append(redirectItems[r.To], sectionLink{m.ID, r.Fragment})
			}
		} else {
			articleItem[t] = m.ID
		}
	}

	rp := report{GeneratedAt: time.Now().UTC().Format(time.RFC3339), ExistingItems: map[string]int{},
		WithoutCard: map[string]int{}, Licences: map[string]int{}}
	families := map[string]*family{}
	var files []string
	for _, m := range models {
		t, ok := cc.Sitelinks[m.ID]
		if !ok {
			continue
		}
		if _, red := cc.Redirects[t]; red {
			continue
		}
		gens := catalog.Generations(cc.Text[t], fetched.Year())
		if len(gens) < 2 {
			continue
		}
		rp.Articles++
		rp.Sections += len(gens)
		f := &family{Article: t, Name: reDisambig.ReplaceAllString(t, ""), Slug: m.Slug}
		used := map[string]bool{m.ID: true}
		for _, g := range gens {
			mb := member{Ordinal: g.Ordinal, Heading: g.Heading, Code: g.Code, Production: g.Production}
			match := func(q, via string) bool {
				if q == "" || used[q] {
					return false
				}
				used[q] = true
				mb.Item, mb.Via, mb.Slug = q, via, byID[q].Slug
				return true
			}
			found := false
			for _, s := range redirectItems[t] {
				if g.MatchesAnchor(s.fragment) && match(s.qid, "redirect") {
					found = true
					break
				}
			}
			if !found && g.Main != "" {
				q := articleItem[g.Main]
				if r, red := cc.Redirects[g.Main]; red && r.Fragment == "" {
					q = articleItem[r.To]
				}
				found = match(q, "main")
			}
			if !found && g.Image != "" && byFile[g.Image] != m.ID {
				found = match(byFile[g.Image], "photo")
			}
			switch {
			case found:
				rp.ExistingItems[mb.Via]++
			case g.Image == "":
				rp.WithoutCard["no_photo_in_section"]++
			default:
				mb.Image = &catalog.Image{File: g.Image}
				files = append(files, g.Image)
			}
			f.Generations = append(f.Generations, mb)
		}
		families[m.ID] = f
	}

	// Photos of new cards: the same checks as the ingest.
	c := wikimedia.New(*ua)
	infos, err := c.FileInfos(ctx, catalog.SortedUnique(files), catalog.ProbeWidth)
	check(err)
	rp.CommonsRequests = c.Requests
	out2 := map[string]family{}
	for q, f := range families {
		parent := byID[q]
		cards := 0
		for i := range f.Generations {
			mb := &f.Generations[i]
			if mb.Image == nil {
				if mb.Item != "" {
					cards++
				}
				continue
			}
			fi, ok := infos[mb.Image.File]
			reason := ""
			switch {
			case !ok || fi.Missing:
				reason = "photo_not_on_commons" // local enwiki files, often non-free
			case !catalog.LicenseAllowed(fi.License):
				reason = "licence_not_allowed"
			case fi.Width == 0 || fi.Height == 0:
				reason = "no_usable_dimensions"
			}
			var sources []catalog.Variant
			if reason == "" {
				if sources = catalog.Ladder(fi.ThumbURL, fi.OriginalURL, fi.Width); len(sources) == 0 {
					reason = "no_usable_dimensions"
				}
			}
			if reason != "" {
				rp.WithoutCard[reason]++
				mb.Image = nil
				continue
			}
			artist := catalog.PlainText(fi.ArtistHTML)
			if artist == "" {
				artist = "Unknown author (see file page)"
			}
			mb.Image = &catalog.Image{File: fi.File, Width: fi.Width, Height: fi.Height, Page: fi.DescriptionURL,
				License: fi.License, LicenseURL: fi.LicenseURL, Artist: artist, Sources: sources}
			mb.Label = genLabel(f.Name, *mb)
			mb.Slug = catalog.Slug(mb.Label, fmt.Sprintf("%s-g%d", parent.ID, mb.Ordinal))
			cards++
		}
		if cards < 2 {
			continue // not worth splitting: the nameplate card stays as it is
		}
		for _, mb := range f.Generations {
			if mb.Image != nil {
				rp.NewCards++
				rp.Licences[mb.Image.License]++
				if mb.From > 0 {
					rp.NewCardsWithYears++
				}
			}
		}
		out2[q] = *f
	}
	rp.Families = len(out2)
	check(snapshot.WriteJSON(*out, out2))
	check(snapshot.WriteJSON(*rep, rp))
	log.Printf("%d articles with generation sections (%d sections) -> %d families, %d new generation cards, existing items %v, no card %v; %d Commons requests",
		rp.Articles, rp.Sections, rp.Families, rp.NewCards, rp.ExistingItems, rp.WithoutCard, rp.CommonsRequests)
}

// genLabel: "Toyota RAV4 V (XA50)"; the code only when it is short and not already
// in the name.
func genLabel(name string, mb member) string {
	l := name + " " + catalog.Roman(mb.Ordinal)
	if mb.Code != "" && len(mb.Code) <= 16 && !strings.Contains(name, mb.Code) {
		l += " (" + mb.Code + ")"
	}
	return l
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "generations:", err)
		os.Exit(1)
	}
}
