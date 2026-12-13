package wikimedia

import (
	"context"
	"net/url"
	"sort"
	"strings"
)

// ModelImage is one row of the WDQS model list: a car model and one P18 file name.
type ModelImage struct {
	QID  string
	File string // Commons file name without the "File:" prefix, spaces not underscores
}

// CarModelsWithImage lists car model items (P31 = Q3231690) that have an image (P18).
// Items with several images keep the alphabetically first file, so reruns are stable.
func (c *Client) CarModelsWithImage(ctx context.Context) ([]ModelImage, error) {
	const q = `SELECT ?m ?img WHERE { ?m wdt:P31 wd:Q3231690 ; wdt:P18 ?img . }`
	var resp struct {
		Results struct {
			Bindings []struct {
				M   struct{ Value string } `json:"m"`
				Img struct{ Value string } `json:"img"`
			} `json:"bindings"`
		} `json:"results"`
	}
	params := url.Values{"query": {q}, "format": {"json"}}
	if err := c.GetJSON(ctx, WDQSEndpoint, params, "application/sparql-results+json", &resp); err != nil {
		return nil, err
	}
	first := map[string]string{}
	for _, b := range resp.Results.Bindings {
		qid := b.M.Value[strings.LastIndex(b.M.Value, "/")+1:]
		file := FileNameFromFilePath(b.Img.Value)
		if file == "" {
			continue
		}
		if cur, ok := first[qid]; !ok || file < cur {
			first[qid] = file
		}
	}
	out := make([]ModelImage, 0, len(first))
	for qid, file := range first {
		out = append(out, ModelImage{QID: qid, File: file})
	}
	sort.Slice(out, func(i, j int) bool { return QIDLess(out[i].QID, out[j].QID) })
	return out, nil
}

// FileNameFromFilePath turns http://commons.wikimedia.org/wiki/Special:FilePath/A%20b.jpg into "A b.jpg".
func FileNameFromFilePath(u string) string {
	const marker = "Special:FilePath/"
	i := strings.Index(u, marker)
	if i < 0 {
		return ""
	}
	name, err := url.PathUnescape(u[i+len(marker):])
	if err != nil {
		return ""
	}
	return strings.ReplaceAll(name, "_", " ")
}

// QIDLess orders Q-ids numerically (Q2 < Q10).
func QIDLess(a, b string) bool {
	if len(a) != len(b) {
		return len(a) < len(b)
	}
	return a < b
}

// Entity is the subset of a Wikidata entity the ingest uses.
type Entity struct {
	ID     string
	Label  string
	Claims map[string][]Value // property -> best-rank values
}

// Value is a simplified statement value: an item id or a time string.
type Value struct {
	Item string // e.g. "Q123" for wikibase-item values
	Time string // e.g. "+1974-00-00T00:00:00Z" for time values
}

// Entities fetches labels (en) and claims for up to 50 ids per request.
func (c *Client) Entities(ctx context.Context, ids []string, withClaims bool) (map[string]Entity, error) {
	out := make(map[string]Entity, len(ids))
	props := "labels"
	if withClaims {
		props = "labels|claims"
	}
	for start := 0; start < len(ids); start += 50 {
		end := min(start+50, len(ids))
		params := url.Values{
			"action": {"wbgetentities"}, "ids": {strings.Join(ids[start:end], "|")},
			"props": {props}, "languages": {"en"}, "format": {"json"}, "formatversion": {"2"},
		}
		var resp struct {
			Entities map[string]rawEntity `json:"entities"`
		}
		if err := c.GetJSON(ctx, WikidataAPI, params, "application/json", &resp); err != nil {
			return nil, err
		}
		for id, re := range resp.Entities {
			out[id] = re.simplify(id)
		}
	}
	return out, nil
}

type rawEntity struct {
	Labels map[string]struct {
		Value string `json:"value"`
	} `json:"labels"`
	Claims map[string][]struct {
		Rank     string `json:"rank"`
		Mainsnak struct {
			Snaktype  string `json:"snaktype"`
			Datavalue struct {
				Type  string          `json:"type"`
				Value jsonRawOrString `json:"value"`
			} `json:"datavalue"`
		} `json:"mainsnak"`
	} `json:"claims"`
}

func (r rawEntity) simplify(id string) Entity {
	e := Entity{ID: id, Label: r.Labels["en"].Value, Claims: map[string][]Value{}}
	for prop, stmts := range r.Claims {
		var preferred, normal []Value
		for _, s := range stmts {
			if s.Mainsnak.Snaktype != "value" || s.Rank == "deprecated" {
				continue
			}
			v, ok := s.Mainsnak.Datavalue.Value.toValue(s.Mainsnak.Datavalue.Type)
			if !ok {
				continue
			}
			if s.Rank == "preferred" {
				preferred = append(preferred, v)
			} else {
				normal = append(normal, v)
			}
		}
		if len(preferred) > 0 {
			e.Claims[prop] = preferred
		} else if len(normal) > 0 {
			e.Claims[prop] = normal
		} else {
			e.Claims[prop] = nil // property present, no usable value: still counted by the profile
		}
	}
	return e
}
