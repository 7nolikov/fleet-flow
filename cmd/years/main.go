// Command years adds production years from English Wikipedia to the snapshot (ADR-023).
//
// Wikidata has a start date for only ~6% of car models; the "production" field of the
// Wikipedia infobox covers far more. For every model:
//  1. its enwiki sitelink from Wikidata (wbgetentities, 50 IDs per request);
//  2. the article wikitext (action=query&prop=revisions, 50 titles per request,
//     redirects followed);
//  3. catalog.ParseProduction on the infobox.
//
// Output: data/years.json {QID: {title, from, to, ongoing}} and data/years-report.json.
// Facts only (years) are taken; the model page links the article as the source.
// Requests are sequential with the client's pacing (ADR-010).
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/7nolikov/fleet-flow/internal/catalog"
	"github.com/7nolikov/fleet-flow/internal/snapshot"
	"github.com/7nolikov/fleet-flow/internal/wikimedia"
)

const (
	wikidataAPI  = "https://www.wikidata.org/w/api.php"
	wikipediaAPI = "https://en.wikipedia.org/w/api.php"
	batch        = 50
)

type entry struct {
	Title   string `json:"title"`
	Section string `json:"section,omitempty"` // redirect fragment the years came from
	catalog.Production
}

type report struct {
	GeneratedAt  string `json:"generated_at"`
	Models       int    `json:"models"`
	WithArticle  int    `json:"with_enwiki_article"`
	WithYears    int    `json:"with_production_years"`
	Ongoing      int    `json:"still_in_production"`
	Redirects    int    `json:"sitelinks_that_redirect"`
	FromSection  int    `json:"years_from_a_redirect_section"`
	FromLastTen  int    `json:"production_started_in_last_10_years"`
	HTTPRequests int    `json:"http_requests"`
	Duration     string `json:"duration"`
}

func main() {
	in := flag.String("models", "data/models.json", "snapshot")
	out := flag.String("out", "data/years.json", "output")
	rep := flag.String("report", "data/years-report.json", "report")
	ua := flag.String("user-agent", "", "User-Agent (default: wikimedia.DefaultUA, see ADR-010)")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	models, err := snapshot.ReadModels(*in)
	check(err)
	c := wikimedia.New(*ua)
	start := time.Now()
	thisYear := start.Year()

	// 1. enwiki titles.
	titleOf := map[string]string{} // QID -> title
	for i := 0; i < len(models); i += batch {
		var ids []string
		for _, m := range models[i:min(i+batch, len(models))] {
			ids = append(ids, m.ID)
		}
		var r struct {
			Entities map[string]struct {
				Sitelinks map[string]struct {
					Title string `json:"title"`
				} `json:"sitelinks"`
			} `json:"entities"`
		}
		p := url.Values{"action": {"wbgetentities"}, "format": {"json"}, "props": {"sitelinks"},
			"sitefilter": {"enwiki"}, "ids": {strings.Join(ids, "|")}}
		check(c.GetJSON(ctx, wikidataAPI, p, "application/json", &r))
		for id, e := range r.Entities {
			if s, ok := e.Sitelinks["enwiki"]; ok {
				titleOf[id] = s.Title
			}
		}
		if (i/batch)%40 == 0 {
			log.Printf("sitelinks: %d/%d models, %d articles", min(i+batch, len(models)), len(models), len(titleOf))
		}
	}

	// 2-3. wikitext and years.
	var qids []string
	for _, m := range models {
		if _, ok := titleOf[m.ID]; ok {
			qids = append(qids, m.ID)
		}
	}
	result := map[string]entry{}
	var redirects, fromSection int
	for i := 0; i < len(qids); i += batch {
		chunk := qids[i:min(i+batch, len(qids))]
		var titles []string
		for _, q := range chunk {
			titles = append(titles, titleOf[q])
		}
		var r struct {
			Query struct {
				Normalized []struct{ From, To string } `json:"normalized"`
				Redirects  []struct {
					From       string `json:"from"`
					To         string `json:"to"`
					ToFragment string `json:"tofragment"`
				} `json:"redirects"`
				Pages []struct {
					Title     string `json:"title"`
					Revisions []struct {
						Slots struct {
							Main struct {
								Content string `json:"content"`
							} `json:"main"`
						} `json:"slots"`
					} `json:"revisions"`
				} `json:"pages"`
			} `json:"query"`
		}
		p := url.Values{"action": {"query"}, "format": {"json"}, "formatversion": {"2"}, "prop": {"revisions"},
			"rvprop": {"content"}, "rvslots": {"main"}, "redirects": {"1"}, "titles": {strings.Join(titles, "|")}}
		check(c.GetJSON(ctx, wikipediaAPI, p, "application/json", &r))
		text := map[string]string{}
		for _, pg := range r.Query.Pages {
			if len(pg.Revisions) > 0 {
				text[pg.Title] = pg.Revisions[0].Slots.Main.Content
			}
		}
		// A model item whose sitelink is a redirect usually is one generation of a
		// nameplate: the target article's infobox describes the whole nameplate (e.g.
		// "Dacia Sandero III" -> "Dacia Sandero", 2008 instead of 2020). Use only the
		// section the redirect points to; without a fragment, take no years at all.
		resolve := func(t string) (string, string, bool) {
			for _, n := range r.Query.Normalized {
				if n.From == t {
					t = n.To
				}
			}
			for _, n := range r.Query.Redirects {
				if n.From == t {
					return n.To, n.ToFragment, true
				}
			}
			return t, "", false
		}
		for _, q := range chunk {
			t, frag, redirected := resolve(titleOf[q])
			body := text[t]
			if redirected {
				body = catalog.Section(body, frag)
				redirects++
			}
			if pr, ok := catalog.ParseProduction(body, thisYear); ok {
				if redirected {
					fromSection++
				}
				result[q] = entry{Title: t, Section: frag, Production: pr}
			}
		}
		if (i/batch)%40 == 0 {
			log.Printf("articles: %d/%d, %d with years", min(i+batch, len(qids)), len(qids), len(result))
		}
	}

	rp := report{GeneratedAt: start.UTC().Format(time.RFC3339), Models: len(models), WithArticle: len(titleOf),
		WithYears: len(result), Redirects: redirects, FromSection: fromSection, HTTPRequests: c.Requests, Duration: time.Since(start).Round(time.Second).String()}
	for _, e := range result {
		if e.Ongoing {
			rp.Ongoing++
		}
		if e.From > thisYear-10 {
			rp.FromLastTen++
		}
	}
	check(snapshot.WriteJSON(*out, result))
	check(snapshot.WriteJSON(*rep, rp))
	log.Printf("%d models: %d with an enwiki article, %d with production years (%d ongoing, %d started in the last 10 years); %d requests; %s",
		rp.Models, rp.WithArticle, rp.WithYears, rp.Ongoing, rp.FromLastTen, rp.HTTPRequests, rp.Duration)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "years:", err)
		os.Exit(1)
	}
}
