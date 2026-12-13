package catalog

import (
	"regexp"
	"strconv"
	"strings"
)

// Production is a model's production span from a Wikipedia infobox (ADR-023).
type Production struct {
	From    int  `json:"from"`
	To      int  `json:"to"`                // last year mentioned; equals From for one-year runs
	Ongoing bool `json:"ongoing,omitempty"` // "present", "current", "to date"
}

var (
	reRef       = regexp.MustCompile(`(?is)<ref[^>/]*/>|<ref[^>]*>.*?</ref>|<!--.*?-->`)
	reYear      = regexp.MustCompile(`\b(18[89]\d|19\d\d|20\d\d)\b`)
	reOngoing   = regexp.MustCompile(`(?i)\b(present|current|to date|ongoing)\b`)
	infoboxFlds = []string{"production", "model_years", "model years"}
)

// ParseProduction reads the production years from article wikitext: the "production"
// field of the infobox, else "model_years". References and comments are removed first
// (citations carry access dates). Years after maxYear are ignored.
func ParseProduction(wikitext string, maxYear int) (Production, bool) {
	text := reRef.ReplaceAllString(wikitext, "")
	for _, name := range infoboxFlds {
		v, ok := infoboxField(text, name)
		if !ok {
			continue
		}
		var years []int
		for _, m := range reYear.FindAllString(v, -1) {
			if y, _ := strconv.Atoi(m); y <= maxYear {
				years = append(years, y)
			}
		}
		if len(years) == 0 {
			continue
		}
		p := Production{From: years[0], To: years[0], Ongoing: reOngoing.MatchString(v)}
		for _, y := range years {
			p.From = min(p.From, y)
			p.To = max(p.To, y)
		}
		return p, true
	}
	return Production{}, false
}

// Section returns the wikitext of the section whose heading matches anchor (a redirect
// fragment such as "Third_generation"), up to the next heading of the same or a higher
// level; "" if there is no such heading.
func Section(wikitext, anchor string) string {
	name := strings.TrimSpace(strings.ReplaceAll(anchor, "_", " "))
	if name == "" {
		return ""
	}
	re := regexp.MustCompile(`(?im)^(=+)\s*` + regexp.QuoteMeta(name) + `\s*=+\s*$`)
	m := re.FindStringSubmatchIndex(wikitext)
	if m == nil {
		return ""
	}
	level := m[3] - m[2]
	rest := wikitext[m[1]:]
	next := regexp.MustCompile(`(?m)^={1,` + strconv.Itoa(level) + `}[^=]`).FindStringIndex(rest)
	if next != nil {
		rest = rest[:next[0]]
	}
	return rest
}

// infoboxField returns the value of "| name = value" from the first infobox in the text.
// The value runs to the next "|" or "}}" outside nested templates and links, so
// multi-line values ({{unbulleted list|…}}, {{plainlist}}) are read whole.
func infoboxField(text, name string) (string, bool) {
	start := strings.Index(strings.ToLower(text), "{{infobox")
	if start < 0 {
		return "", false
	}
	re := regexp.MustCompile(`(?im)^\s*\|\s*` + regexp.QuoteMeta(name) + `\s*=`)
	m := re.FindStringIndex(text[start:])
	if m == nil {
		return "", false
	}
	pos := start + m[1]
	end, depth := pos, 0
	for end < len(text) && end-pos < 4000 {
		two := text[end:min(end+2, len(text))]
		switch {
		case two == "{{" || two == "[[":
			depth++
			end += 2
			continue
		case two == "}}" || two == "]]":
			if depth == 0 {
				goto done
			}
			depth--
			end += 2
			continue
		case text[end] == '|' && depth == 0:
			goto done
		}
		end++
	}
done:
	v := strings.TrimSpace(text[pos:end])
	return v, v != ""
}
