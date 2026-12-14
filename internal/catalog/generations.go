package catalog

import (
	"regexp"
	"strconv"
	"strings"
)

// Generation is one generation section of a nameplate article on English Wikipedia
// (ADR-025): a heading such as "Third generation (B8; 2020)" with its own infobox.
type Generation struct {
	Heading    string     `json:"heading"`         // as written, markup removed
	Anchors    []string   `json:"-"`               // heading text and its {{anchor}}/<span id> names, for redirect fragments
	Ordinal    int        `json:"ordinal"`         // 3 for "Third generation", "3rd generation", "Generation 3"
	Code       string     `json:"code,omitempty"`  // infobox model_code, e.g. "B8"
	Image      string     `json:"image,omitempty"` // file name from the infobox, no "File:" prefix
	Main       string     `json:"main,omitempty"`  // {{Main|…}} article of the section, if any
	Production Production `json:"production"`
	HasYears   bool       `json:"-"`
	Units      Units      `json:"-"` // units sold or built, from the section's infobox (ADR-026)
	HasUnits   bool       `json:"-"`
}

var (
	reHeading = regexp.MustCompile(`(?m)^(={2,4})\s*(.+?)\s*={2,4}\s*$`)
	reGen     = regexp.MustCompile(`(?i)\b(?:(first|second|third|fourth|fifth|sixth|seventh|eighth|ninth|tenth|eleventh|twelfth|thirteenth|fourteenth|fifteenth)|(\d{1,2})(?:st|nd|rd|th))[\s-]+generation\b|\bgeneration\s+(\d{1,2})\b`)
	reAnchor  = regexp.MustCompile(`(?i)id="([^"]+)"|\{\{\s*anchors?\s*\|([^}]+)\}\}`)
	reMain    = regexp.MustCompile(`(?i)\{\{\s*main(?:\s+article)?\s*\|\s*([^}|]+)`)
	reLink    = regexp.MustCompile(`\[\[(?:[^|\]]*\|)?([^\]]*)\]\]`)
	reTmpl    = regexp.MustCompile(`\{\{[^{}]*\}\}`)
	ordinals  = map[string]int{"first": 1, "second": 2, "third": 3, "fourth": 4, "fifth": 5, "sixth": 6, "seventh": 7,
		"eighth": 8, "ninth": 9, "tenth": 10, "eleventh": 11, "twelfth": 12, "thirteenth": 13, "fourteenth": 14, "fifteenth": 15}
)

// Generations returns the generation sections of an article in order. A section counts
// when its heading names a generation ("Second generation", "2nd generation",
// "Generation 2"); its body runs to the next heading of the same or a higher level, so
// facelift or market subsections stay inside it. Ordinals must be distinct; a repeated
// ordinal (e.g. separate "First generation" sections for two body styles) keeps the first.
func Generations(wikitext string, maxYear int) []Generation {
	text := reRef.ReplaceAllString(wikitext, "")
	hs := reHeading.FindAllStringSubmatchIndex(text, -1)
	var out []Generation
	seen := map[int]bool{}
	for i, h := range hs {
		level := h[3] - h[2]
		raw := text[h[4]:h[5]]
		heading := cleanHeading(raw)
		m := reGen.FindStringSubmatch(heading)
		if m == nil {
			continue
		}
		ord := ordinals[strings.ToLower(m[1])]
		if ord == 0 {
			ord, _ = strconv.Atoi(m[2] + m[3])
		}
		if ord == 0 || seen[ord] {
			continue
		}
		end := len(text)
		for _, n := range hs[i+1:] {
			if n[3]-n[2] <= level {
				end = n[0]
				break
			}
		}
		body := text[h[1]:end]
		g := Generation{Heading: heading, Ordinal: ord, Anchors: []string{heading}}
		for _, a := range reAnchor.FindAllStringSubmatch(raw, -1) {
			for _, n := range strings.Split(a[1]+a[2], "|") {
				if n = strings.TrimSpace(n); n != "" {
					g.Anchors = append(g.Anchors, n)
				}
			}
		}
		// {{Main|…}} counts only before the first subsection: one in a subsection points
		// to a variant ("Toyota RAV4 EV"), not to this generation.
		lead := body
		if sub := reHeading.FindStringIndex(body); sub != nil {
			lead = body[:sub[0]]
		}
		if mm := reMain.FindStringSubmatch(lead); mm != nil && !strings.Contains(mm[1], "#") {
			g.Main = strings.TrimSpace(mm[1])
		}
		if strings.Contains(strings.ToLower(body), "{{infobox") {
			g.Production, g.HasYears = ParseProduction(body, maxYear)
			if v, ok := infoboxField(body, "model_code"); ok {
				g.Code = cleanValue(v)
			}
			if v, ok := infoboxField(body, "image"); ok {
				g.Image = imageFile(v)
			}
		}
		// Infobox only: a section's prose often states the whole nameplate's total.
		g.Units, g.HasUnits = InfoboxUnits(body)
		seen[ord] = true
		out = append(out, g)
	}
	return out
}

// cleanHeading removes wiki links and templates from a heading.
func cleanHeading(s string) string {
	s = regexp.MustCompile(`<[^>]*>`).ReplaceAllString(s, "")
	s = reLink.ReplaceAllString(s, "$1")
	s = reTmpl.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "'''", "")
	s = strings.ReplaceAll(s, "''", "")
	return strings.Join(strings.Fields(s), " ")
}

// cleanValue turns an infobox value into short plain text: links to their text, no
// templates, line breaks and lists flattened, at most 40 characters.
func cleanValue(s string) string {
	s = reLink.ReplaceAllString(s, "$1")
	for i := 0; i < 3; i++ {
		s = reTmpl.ReplaceAllString(s, "")
	}
	s = regexp.MustCompile(`(?i)<br\s*/?>`).ReplaceAllString(s, ", ")
	s = regexp.MustCompile(`<[^>]+>`).ReplaceAllString(s, "")
	s = strings.Trim(strings.Join(strings.Fields(s), " "), " ,;")
	if len(s) > 40 {
		return ""
	}
	return s
}

// imageFile extracts a file name from an infobox image value: "Foo.jpg",
// "File:Foo.jpg" or "[[File:Foo.jpg|250px]]". Empty for anything else (galleries,
// templates such as {{multiple image}}).
func imageFile(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "[[")
	if i := strings.IndexAny(v, "|]"); i >= 0 {
		v = v[:i]
	}
	for _, p := range []string{"File:", "Image:", "file:", "image:"} {
		v = strings.TrimPrefix(v, p)
	}
	v = strings.TrimSpace(strings.ReplaceAll(v, "_", " "))
	if v == "" || strings.ContainsAny(v, "{}<>=") || !regexp.MustCompile(`(?i)\.(jpe?g|png|webp|gif|tiff?)$`).MatchString(v) {
		return ""
	}
	return v
}

// MatchesAnchor reports whether a redirect fragment ("Third_generation", "B8") names this
// generation's heading or one of its anchors.
func (g Generation) MatchesAnchor(fragment string) bool {
	f := strings.TrimSpace(strings.ReplaceAll(fragment, "_", " "))
	for _, a := range g.Anchors {
		if strings.EqualFold(a, f) {
			return true
		}
	}
	return false
}

// Roman returns n as a Roman numeral (1–39).
func Roman(n int) string {
	var b strings.Builder
	for _, p := range []struct {
		v int
		s string
	}{{10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"}} {
		for n >= p.v {
			b.WriteString(p.s)
			n -= p.v
		}
	}
	return b.String()
}
