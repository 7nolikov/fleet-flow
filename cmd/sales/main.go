// Command sales orders the catalog within a year by how many cars were sold or built
// (ADR-026), replacing page views as the second key (ADR-024).
//
// No open source has world sales per model. What exists, in order of trust:
//  1. the unit count in the Wikipedia infobox ("1964–1968 (133 units)", "6.3 million
//     units"): the lead infobox for a model, the section's infobox for a generation card;
//  2. Wikidata P1092 "total produced" (one WDQS query, cached);
//  3. a total stated in the article prose ("World production totalled 4.5 million units"),
//     at least catalog.MinTextUnits; lower prose figures are mostly partial.
//
// A generation card with no figure of its own gets a share of its nameplate's total
// ("over 15 million RAV4s sold"), in proportion to its years of production among all
// the nameplate's generations. That is an estimate, but one made from sales.
//
// Every listed card gets a score on one scale, units: the known count, or else an
// estimate from its page views. The cards that have both are cut into ten equal groups
// by views; each group's median count (made non-decreasing) is interpolated in log space.
// The median is conservative on purpose: a stated figure outranks a guess of the same
// size. Known counts over-represent small runs (infoboxes say "272 produced" for a
// Ferrari, rarely give a total for a Golf Mk1), so mass-market cars without a figure are
// underestimated; the upper quartile was tried and let hype win instead (a much-viewed
// Cybertruck above a Xiaomi SU7 with 381,000 delivered). Views correlate only weakly with
// units (r ≈ 0.4), so no curve fixes both. Beyond the first
// and last group the curve is flat, so a hyped model (many views, few sales) cannot be
// extrapolated past what the most viewed known models actually sold. Ties keep the views
// order. Rank 1 = highest score. A card with neither gets no score and sorts last.
//
// Input: data/models.json, data/generations.json, data/popularity.json and the Wikipedia
// cache written by cmd/years. Output: data/sales.json {QID or generation slug: {...}} and
// data/sales-report.json.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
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

type wdCache struct {
	FetchedAt string           `json:"fetched_at"`
	Query     string           `json:"query"`
	Produced  map[string]int64 `json:"produced"` // QID -> largest P1092 value
}

type family struct {
	Article     string   `json:"article"`
	Generations []member `json:"generations"`
}

type member struct {
	Heading string          `json:"heading"`
	From    int             `json:"from"`
	To      int             `json:"to"`
	Ongoing bool            `json:"ongoing"`
	Slug    string          `json:"slug"`
	Item    string          `json:"item"` // existing catalog item standing for this generation
	Label   string          `json:"label"`
	Image   json.RawMessage `json:"image"` // new cards only
}

type entry struct {
	Units  int64  `json:"units,omitempty"`  // known units sold or built
	Source string `json:"source,omitempty"` // infobox, wikidata, text; "nameplate share" for a generation's share of its nameplate's total
	Title  string `json:"title,omitempty"`  // Wikipedia article (and #section) the figure is from
	Quote  string `json:"quote,omitempty"`
	Share  int64  `json:"share,omitempty"` // generation's share of its nameplate's total
	Score  int64  `json:"score"`           // Units, else Share, else the estimate from page views
	Est    bool   `json:"est,omitempty"`   // Score is an estimate
	Rank   int    `json:"rank"`            // 1 = highest score
}

type report struct {
	GeneratedAt string           `json:"generated_at"`
	Cards       int              `json:"cards"`
	Known       map[string]int   `json:"known_units_by_source"`
	Shares      int              `json:"generation_shares_of_nameplate_totals"`
	Estimated   int              `json:"estimated_from_views"`
	Neither     int              `json:"no_units_no_views"`
	Fit         map[string]any   `json:"fit_log10_units_on_log10_views"`
	Top         []string         `json:"top_30"`
	Quantiles   map[string]int64 `json:"known_units_quantiles"`
}

const wdQuery = `SELECT ?m ?p WHERE { ?m wdt:P1092 ?p . ?m wdt:P31/wdt:P279* wd:Q3231690 }`

func main() {
	modelsPath := flag.String("models", "data/models.json", "snapshot")
	gensPath := flag.String("generations", "data/generations.json", "generation cards")
	popPath := flag.String("popularity", "data/popularity.json", "page views from cmd/years")
	cachePath := flag.String("cache", ".cache/enwiki.json", "Wikipedia cache from cmd/years")
	wdPath := flag.String("wikidata-cache", ".cache/wikidata-p1092.json", "cached WDQS result")
	refresh := flag.Bool("refresh", false, "re-run the WDQS query even if cached")
	out := flag.String("out", "data/sales.json", "output")
	rep := flag.String("report", "data/sales-report.json", "report")
	ua := flag.String("user-agent", "", "User-Agent (default: wikimedia.DefaultUA, see ADR-010)")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	models, err := snapshot.ReadModels(*modelsPath)
	check(err)
	var cc wikiCache
	check(snapshot.ReadJSON(*cachePath, &cc))
	var fams map[string]family
	check(snapshot.ReadJSON(*gensPath, &fams))
	var pop map[string]struct {
		Views int `json:"views"`
	}
	check(snapshot.ReadJSON(*popPath, &pop))
	wd := wikidata(ctx, *wdPath, *refresh, *ua)

	cards := map[string]*entry{}
	views := map[string]int{}
	labels := map[string]string{}
	for _, m := range models {
		e := &entry{}
		cards[m.ID], views[m.ID], labels[m.ID] = e, pop[m.ID].Views, m.Label
		u, title, fromWiki := modelUnits(cc, m.ID)
		switch n := wd.Produced[m.ID]; {
		case fromWiki && u.Source == "infobox":
			setUnits(e, u, title)
		case n > 0:
			e.Units, e.Source = n, "wikidata"
		case fromWiki:
			setUnits(e, u, title)
		}
	}
	fetched, err := time.Parse(time.RFC3339, cc.FetchedAt)
	check(err)
	thisYear := fetched.Year()
	for nameplate, f := range fams {
		var sections []catalog.Generation
		if t, ok := cc.Text[f.Article]; ok {
			sections = catalog.Generations(t, thisYear)
		}
		total := cards[nameplate] // the nameplate's own figure, if any
		var span, known int64
		for _, g := range f.Generations {
			span += years(g.From, g.To, g.Ongoing, thisYear)
		}
		for _, g := range f.Generations {
			if len(g.Image) == 0 || g.Slug == "" {
				continue // existing item (scored as a model) or no card
			}
			e := &entry{}
			cards[g.Slug], views[g.Slug], labels[g.Slug] = e, pop[nameplate].Views, g.Label
			for _, s := range sections {
				if s.Heading == g.Heading && s.HasUnits {
					setUnits(e, s.Units, f.Article+"#"+s.Heading)
					known += s.Units.Units
				}
			}
		}
		if total == nil || total.Units == 0 || span == 0 {
			continue
		}
		// Share of what the generations without a figure of their own sold together. A
		// generation is a new card (by slug) or an existing catalog item (by QID).
		card := func(g member) *entry {
			if g.Item != "" {
				return cards[g.Item]
			}
			if len(g.Image) > 0 && g.Slug != "" {
				return cards[g.Slug]
			}
			return nil
		}
		for _, g := range f.Generations {
			if e := card(g); e != nil && e.Units > 0 && g.Item != "" {
				known += e.Units
			}
		}
		rest := total.Units - known
		var restSpan int64
		for _, g := range f.Generations {
			if e := card(g); e == nil || e.Units == 0 {
				restSpan += years(g.From, g.To, g.Ongoing, thisYear)
			}
		}
		if rest <= 0 || restSpan == 0 {
			continue
		}
		for _, g := range f.Generations {
			e := card(g)
			if e == nil || e.Units > 0 {
				continue
			}
			if y := years(g.From, g.To, g.Ongoing, thisYear); y > 0 {
				e.Share = rest * y / restSpan
				e.Source, e.Title = "nameplate share", total.Title
			}
		}
	}

	rp := report{GeneratedAt: time.Now().UTC().Format(time.RFC3339), Cards: len(cards), Known: map[string]int{}}
	cv, r, n := fit(cards, views)
	pts := []string{}
	for i := range cv.x {
		pts = append(pts, fmt.Sprintf("%.0f views -> %.0f units", math.Pow(10, cv.x[i]), math.Pow(10, cv.y[i])))
	}
	rp.Fit = map[string]any{"r": round(r, 3), "n": n, "curve": pts,
		"note": "median known units per views decile, non-decreasing, interpolated in log space; r is the log-log correlation"}
	var known []int64
	for k, e := range cards {
		switch {
		case e.Units > 0:
			e.Score = e.Units
			rp.Known[e.Source]++
			known = append(known, e.Units)
		case e.Share > 0:
			e.Score, e.Est = e.Share, true
			rp.Shares++
		case views[k] > 0:
			e.Score, e.Est = int64(math.Round(math.Pow(10, cv.at(math.Log10(float64(views[k])))))), true
			rp.Estimated++
		default:
			rp.Neither++
		}
	}
	keys := make([]string, 0, len(cards))
	for k := range cards {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		x, y := cards[keys[i]], cards[keys[j]]
		if x.Score != y.Score {
			return x.Score > y.Score
		}
		if views[keys[i]] != views[keys[j]] {
			return views[keys[i]] > views[keys[j]]
		}
		return keys[i] < keys[j]
	})
	for i, k := range keys {
		cards[k].Rank = i + 1
		if i < 30 {
			e := cards[k]
			src := e.Source
			if e.Est && e.Share == 0 {
				src = "estimate from views"
			}
			rp.Top = append(rp.Top, fmt.Sprintf("%s: %d (%s)", labels[k], e.Score, src))
		}
	}
	sort.Slice(known, func(i, j int) bool { return known[i] < known[j] })
	rp.Quantiles = map[string]int64{}
	for _, q := range []float64{0.1, 0.25, 0.5, 0.75, 0.9} {
		if len(known) > 0 {
			rp.Quantiles["p"+strconv.Itoa(int(q*100))] = known[int(q*float64(len(known)-1))]
		}
	}
	check(snapshot.WriteJSON(*out, cards))
	check(snapshot.WriteJSON(*rep, rp))
	log.Printf("%d cards: known units %v, nameplate shares %d, estimated from views %d, neither %d; fit r=%.2f over %d cards",
		rp.Cards, rp.Known, rp.Shares, rp.Estimated, rp.Neither, r, n)
}

// modelUnits reads a model's own article: the lead infobox, else the prose. A sitelink
// that redirects into a section reads only that section; one that redirects to a whole
// article (usually the nameplate) reads nothing, as for years (ADR-023).
func modelUnits(cc wikiCache, qid string) (catalog.Units, string, bool) {
	linked, ok := cc.Sitelinks[qid]
	if !ok {
		return catalog.Units{}, "", false
	}
	if r, redirected := cc.Redirects[linked]; redirected {
		if r.Fragment == "" {
			return catalog.Units{}, "", false
		}
		// A section's prose often states the whole nameplate's total ("making the
		// production total of 4,204,925" in the last generation's section), so only the
		// section's infobox is read.
		u, ok := catalog.InfoboxUnits(catalog.Section(cc.Text[r.To], r.Fragment))
		return u, r.To + "#" + r.Fragment, ok
	}
	text := cc.Text[linked]
	if u, ok := catalog.LeadUnits(text); ok {
		return u, linked, true
	}
	u, ok := catalog.TextUnits(text)
	return u, linked, ok
}

// years is the length of a production run in years, counting both ends; 0 if unknown.
func years(from, to int, ongoing bool, thisYear int) int64 {
	if from == 0 {
		return 0
	}
	if ongoing || to < from {
		to = max(to, thisYear)
	}
	return int64(to - from + 1)
}

func setUnits(e *entry, u catalog.Units, title string) {
	e.Units, e.Source, e.Title, e.Quote = u.Units, u.Source, title, u.Quote
}

type curve struct{ x, y []float64 } // log10 views -> log10 units, x increasing

func (c curve) at(x float64) float64 {
	if x <= c.x[0] {
		return c.y[0]
	}
	for i := 1; i < len(c.x); i++ {
		if x <= c.x[i] {
			t := (x - c.x[i-1]) / (c.x[i] - c.x[i-1])
			return c.y[i-1] + t*(c.y[i]-c.y[i-1])
		}
	}
	return c.y[len(c.y)-1]
}

// fit builds the views -> units curve from cards with both (see the package comment) and
// returns the log-log correlation for the report.
func fit(cards map[string]*entry, views map[string]int) (curve, float64, int) {
	type pt struct{ x, y float64 }
	var ps []pt
	for k, e := range cards {
		if e.Units > 0 && views[k] > 0 {
			ps = append(ps, pt{math.Log10(float64(views[k])), math.Log10(float64(e.Units))})
		}
	}
	n := len(ps)
	if n < 100 {
		log.Fatalf("only %d cards with both units and views; too few for the curve", n)
	}
	sort.Slice(ps, func(i, j int) bool { return ps[i].x < ps[j].x })
	var c curve
	const groups = 10
	for g := 0; g < groups; g++ {
		part := ps[g*n/groups : (g+1)*n/groups]
		xs, ys := make([]float64, len(part)), make([]float64, len(part))
		for i, p := range part {
			xs[i], ys[i] = p.x, p.y
		}
		sort.Float64s(ys)
		c.x = append(c.x, median(xs))
		y := median(ys)
		if len(c.y) > 0 {
			y = max(y, c.y[len(c.y)-1])
		}
		c.y = append(c.y, y)
	}
	var mx, my float64
	for _, p := range ps {
		mx += p.x
		my += p.y
	}
	mx, my = mx/float64(n), my/float64(n)
	var sxy, sxx, syy float64
	for _, p := range ps {
		sxy += (p.x - mx) * (p.y - my)
		sxx += (p.x - mx) * (p.x - mx)
		syy += (p.y - my) * (p.y - my)
	}
	return c, sxy / math.Sqrt(sxx*syy), n
}

func median(sorted []float64) float64 {
	n := len(sorted)
	if n%2 == 1 {
		return sorted[n/2]
	}
	return (sorted[n/2-1] + sorted[n/2]) / 2
}

// wikidata returns P1092 per QID, from the cache unless refresh is set or there is none.
func wikidata(ctx context.Context, path string, refresh bool, ua string) wdCache {
	var c wdCache
	if !refresh {
		if err := snapshot.ReadJSON(path, &c); err == nil && c.Query == wdQuery {
			return c
		}
	}
	var resp struct {
		Results struct {
			Bindings []struct {
				M struct{ Value string } `json:"m"`
				P struct{ Value string } `json:"p"`
			} `json:"bindings"`
		} `json:"results"`
	}
	params := url.Values{"query": {wdQuery}, "format": {"json"}}
	check(wikimedia.New(ua).GetJSON(ctx, wikimedia.WDQSEndpoint, params, "application/sparql-results+json", &resp))
	c = wdCache{FetchedAt: time.Now().UTC().Format(time.RFC3339), Query: wdQuery, Produced: map[string]int64{}}
	for _, b := range resp.Results.Bindings {
		qid := b.M.Value[strings.LastIndex(b.M.Value, "/")+1:]
		f, err := strconv.ParseFloat(b.P.Value, 64)
		if err != nil || f < 1 {
			continue
		}
		if n := int64(f); n > c.Produced[qid] {
			c.Produced[qid] = n
		}
	}
	check(os.MkdirAll(filepath.Dir(path), 0o755))
	check(snapshot.WriteJSON(path, c))
	return c
}

func round(x float64, d int) float64 {
	p := math.Pow(10, float64(d))
	return math.Round(x*p) / p
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
