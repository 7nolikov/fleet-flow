// Command years adds production years and popularity from English Wikipedia to the
// snapshot (ADR-023, ADR-024).
//
// Wikidata has a start date for only ~6% of car models; the "production" field of the
// Wikipedia infobox covers far more. For every model:
//  1. its enwiki sitelink from Wikidata (wbgetentities, 50 IDs per request);
//  2. the article wikitext (action=query&prop=revisions, 50 titles per request,
//     redirects followed);
//  3. page views of each article over the last 60 days (redirected models get none) (prop=pageviews, 50
//     titles per request plus continuations);
//  4. catalog.ParseProduction on the infobox.
//
// Fetched data is cached in .cache/enwiki.json; -cached re-derives from it offline.
// Output: data/years.json {QID: {title, section, from, to, ongoing}},
// data/popularity.json {QID: {views, rank}} (rank 1 = most viewed; models without
// views are left out) and data/years-report.json.
// Facts only (years, view counts) are taken; the model page links the article.
// Requests are sequential with the client's pacing (ADR-010).
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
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
	viewDays     = 60
)

// cache is everything fetched from Wikidata and Wikipedia, so parsing can be re-run
// offline (-cached).
type cache struct {
	FetchedAt string              `json:"fetched_at"`
	Requests  int                 `json:"requests"`
	Duration  string              `json:"duration"`
	Sitelinks map[string]string   `json:"sitelinks"` // QID -> enwiki title as linked
	Redirects map[string]redirect `json:"redirects"` // linked title -> target
	Text      map[string]string   `json:"text"`      // article title -> wikitext
	Views     map[string]int      `json:"views"`     // article title -> page views, last viewDays days
}

type redirect struct {
	To       string `json:"to"`
	Fragment string `json:"fragment,omitempty"`
}

type popEntry struct {
	Views int `json:"views"` // enwiki page views over viewDays days
	Rank  int `json:"rank"`  // 1 = most viewed model
}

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
	WithViews    int    `json:"with_page_views"`
	ViewDays     int    `json:"page_view_days"`
	HTTPRequests int    `json:"http_requests"`
	Duration     string `json:"fetch_duration"`
}

func main() {
	in := flag.String("models", "data/models.json", "snapshot")
	out := flag.String("out", "data/years.json", "years output")
	pop := flag.String("popularity", "data/popularity.json", "page views output")
	rep := flag.String("report", "data/years-report.json", "report")
	cachePath := flag.String("cache", ".cache/enwiki.json", "fetched data")
	cached := flag.Bool("cached", false, "re-derive from the cache, no network")
	ua := flag.String("user-agent", "", "User-Agent (default: wikimedia.DefaultUA, see ADR-010)")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	models, err := snapshot.ReadModels(*in)
	check(err)
	var cc cache
	if *cached {
		b, err := os.ReadFile(*cachePath)
		check(err)
		check(json.Unmarshal(b, &cc))
	} else {
		cc = fetch(ctx, wikimedia.New(*ua), models)
		check(os.MkdirAll(filepath.Dir(*cachePath), 0o755))
		b, err := json.Marshal(cc)
		check(err)
		check(os.WriteFile(*cachePath, b, 0o644))
	}

	generated, err := time.Parse(time.RFC3339, cc.FetchedAt)
	check(err)
	thisYear := generated.Year()
	years := map[string]entry{}
	views := map[string]int{}
	rp := report{GeneratedAt: cc.FetchedAt, Models: len(models), WithArticle: len(cc.Sitelinks),
		ViewDays: viewDays, HTTPRequests: cc.Requests, Duration: cc.Duration}
	for _, m := range models {
		linked, ok := cc.Sitelinks[m.ID]
		if !ok {
			continue
		}
		t, body := linked, ""
		// A model item whose sitelink is a redirect usually is one generation of a
		// nameplate: the target article's infobox describes the whole nameplate (e.g.
		// "Dacia Sandero III" -> "Dacia Sandero", 2008 instead of 2020). Use only the
		// section the redirect points to; without a fragment, take no years at all.
		r, redirected := cc.Redirects[linked]
		if redirected {
			t = r.To
			body = catalog.Section(cc.Text[t], r.Fragment)
			rp.Redirects++
		} else {
			body = cc.Text[t]
		}
		// Popularity is the views of the model's own article. A redirect target is another
		// article (the nameplate: "Suzuki Across" -> "Toyota RAV4"), so no views then.
		if v := cc.Views[t]; v > 0 && !redirected {
			views[m.ID] = v
		}
		if pr, ok := catalog.ParseProduction(body, thisYear); ok {
			if redirected {
				rp.FromSection++
			}
			years[m.ID] = entry{Title: t, Section: r.Fragment, Production: pr}
		}
	}
	rp.WithYears, rp.WithViews = len(years), len(views)
	for _, e := range years {
		if e.Ongoing {
			rp.Ongoing++
		}
		if e.From > thisYear-10 {
			rp.FromLastTen++
		}
	}
	check(snapshot.WriteJSON(*out, years))
	ranked := sortedKeys(views)
	sort.SliceStable(ranked, func(i, j int) bool { return views[ranked[i]] > views[ranked[j]] })
	popularity := map[string]popEntry{}
	for i, q := range ranked {
		popularity[q] = popEntry{Views: views[q], Rank: i + 1}
	}
	check(snapshot.WriteJSON(*pop, popularity))
	check(snapshot.WriteJSON(*rep, rp))
	log.Printf("%d models: %d with an enwiki article, %d with production years (%d ongoing, %d started in the last 10 years), %d with page views",
		rp.Models, rp.WithArticle, rp.WithYears, rp.Ongoing, rp.FromLastTen, rp.WithViews)
}

func fetch(ctx context.Context, c *wikimedia.Client, models []catalog.Model) cache {
	start := time.Now()
	cc := cache{FetchedAt: start.UTC().Format(time.RFC3339), Sitelinks: map[string]string{},
		Redirects: map[string]redirect{}, Text: map[string]string{}, Views: map[string]int{}}

	// 1. enwiki titles.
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
				cc.Sitelinks[id] = s.Title
			}
		}
		if (i/batch)%40 == 0 {
			log.Printf("sitelinks: %d/%d models, %d articles", min(i+batch, len(models)), len(models), len(cc.Sitelinks))
		}
	}

	// 2. wikitext, following redirects.
	linked := map[string]bool{}
	for _, t := range cc.Sitelinks {
		linked[t] = true
	}
	titles := sortedKeys(linked)
	for i := 0; i < len(titles); i += batch {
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
		chunk := titles[i:min(i+batch, len(titles))]
		p := url.Values{"action": {"query"}, "format": {"json"}, "formatversion": {"2"}, "prop": {"revisions"},
			"rvprop": {"content"}, "rvslots": {"main"}, "redirects": {"1"}, "titles": {strings.Join(chunk, "|")}}
		check(c.GetJSON(ctx, wikipediaAPI, p, "application/json", &r))
		for _, pg := range r.Query.Pages {
			if len(pg.Revisions) > 0 {
				cc.Text[pg.Title] = pg.Revisions[0].Slots.Main.Content
			}
		}
		norm := map[string]string{}
		for _, n := range r.Query.Normalized {
			norm[n.From] = n.To
		}
		for _, t := range chunk {
			n := t
			if v, ok := norm[t]; ok {
				n = v
			}
			for _, rd := range r.Query.Redirects {
				if rd.From == n {
					cc.Redirects[t] = redirect{To: rd.To, Fragment: rd.ToFragment}
				}
			}
		}
		if (i/batch)%40 == 0 {
			log.Printf("articles: %d/%d", min(i+batch, len(titles)), len(titles))
		}
	}

	// 3. page views of every article that was fetched (redirect targets included).
	articles := sortedKeys(cc.Text)
	for i := 0; i < len(articles); i += batch {
		chunk := articles[i:min(i+batch, len(articles))]
		cont := url.Values{}
		for {
			var r struct {
				Continue map[string]string `json:"continue"`
				Query    struct {
					Pages []struct {
						Title     string          `json:"title"`
						Pageviews map[string]*int `json:"pageviews"`
					} `json:"pages"`
				} `json:"query"`
			}
			p := url.Values{"action": {"query"}, "format": {"json"}, "formatversion": {"2"}, "prop": {"pageviews"},
				"pvipdays": {fmt.Sprint(viewDays)}, "titles": {strings.Join(chunk, "|")}}
			for k, v := range cont {
				p[k] = v
			}
			check(c.GetJSON(ctx, wikipediaAPI, p, "application/json", &r))
			// Each page's views arrive in exactly one response of the continuation chain.
			for _, pg := range r.Query.Pages {
				if len(pg.Pageviews) == 0 {
					continue
				}
				sum := 0
				for _, v := range pg.Pageviews {
					if v != nil {
						sum += *v
					}
				}
				cc.Views[pg.Title] = sum
			}
			if r.Continue["pvipcontinue"] == "" {
				break
			}
			cont = url.Values{}
			for k, v := range r.Continue {
				cont.Set(k, v)
			}
		}
		if (i/batch)%20 == 0 {
			log.Printf("page views: %d/%d articles, %d requests", min(i+batch, len(articles)), len(articles), c.Requests)
		}
	}
	cc.Requests = c.Requests
	cc.Duration = time.Since(start).Round(time.Second).String()
	return cc
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "years:", err)
		os.Exit(1)
	}
}
