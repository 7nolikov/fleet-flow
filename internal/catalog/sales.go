package catalog

import (
	"regexp"
	"strconv"
	"strings"
)

// Units is a count of cars sold or built, read from English Wikipedia (ADR-026).
type Units struct {
	Units  int64  `json:"units"`
	Source string `json:"source"` // "infobox" or "text"
	Quote  string `json:"quote"`  // the field value or sentence it came from, markup removed
}

// MinTextUnits is the smallest figure accepted from running text. Lower figures in prose
// are mostly partial: one market, one year, a special edition ("a total of 999 units of
// the V8 swansong"). Small production runs are stated in infoboxes, which are always read.
const MinTextUnits = 100_000

var (
	unitsFields = []string{"production", "sales", "units", "built", "number_built", "number built", "total_production", "units_sold"}
	reNumber    = `(\d{1,3}(?:,\d{3})+|\d+(?:\.\d+)?)\s*(million\b)?`
	reNoun      = `(?:units|vehicles|cars|examples|trucks|vans|automobiles)`
	reVerb      = `(?:sold|produced|built|manufactured|made|delivered)`
	reAbout     = `(?:over\s+|more\s+than\s+|about\s+|approximately\s+|around\s+|nearly\s+|some\s+|almost\s+|just\s+over\s+)?`
	// In an infobox value: "1964–1968 (133 units)", "326,070 produced", "6.3 million units".
	reFieldUnits = regexp.MustCompile(`(?i)` + reNumber + `\s*(?:units|built|produced|made|cars|examples|vehicles|sold)\b`)
	// In prose, four shapes: "N units were sold", "sales totalled N", "a total of N units",
	// "sold N units".
	reTextUnits = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b` + reAbout + reNumber + `\s+` + reNoun + `\s+(?:\w+\s+){0,3}?(?:were|had\s+been|have\s+been|was|being)\s+(?:\w+\s+){0,2}?` + reVerb + `\b`),
		regexp.MustCompile(`(?i)\b(?:sales|production)\s+(?:of\s+\S+\s+)?(?:totall?ed|reached|surpassed|exceeded|passed|topped|amounted\s+to)\s+` + reAbout + reNumber),
		regexp.MustCompile(`(?i)\b(?:total(?:\s+of)?|cumulative\s+sales\s+of)\s+` + reAbout + reNumber + `\s+` + reNoun),
		regexp.MustCompile(`(?i)\b` + reVerb + `\s+(?:a\s+total\s+of\s+)?` + reAbout + reNumber + `\s+` + reNoun),
		// "with over 27 million units sold", "worldwide sales of over 22 million"
		regexp.MustCompile(`(?i)\b` + reAbout + reNumber + `\s+` + reNoun + `\s+(?:sold|produced|built|delivered)\b`),
		regexp.MustCompile(`(?i)\b(?:sales|production|deliveries)\s+of\s+` + reAbout + reNumber),
	}
	// A prose figure counts only in a sentence that says it is a total, and not one about
	// a rate, a plan, a part of the run or another car.
	reTotal = regexp.MustCompile(`(?i)\b(total|totall?ed|in\s+all|altogether|cumulative|overall|worldwide|globally|global|lifetime|production\s+run|throughout|when\s+production\s+ended|by\s+the\s+(?:end|time)|more\s+than|over\s+\d|million|since\s+(?:its\s+)?(?:launch|introduction|debut))\b`)
	rePart  = regexp.MustCompile(`(?i)\b(per\s+(?:year|month|annum|week|day)|a\s+(?:year|month)|annually|monthly|each\s+year|in\s+its\s+first|first\s+(?:year|month|week|quarter)|half|quarter|orders?|reservations?|pre-?orders?|target|planned|expected|aims?|capacity|compared|rival|competitors?|whereas|than\s+the|of\s+which|of\s+these|of\s+those|including|export(?:ed|s)?|edition|replicas?|prototypes?|concepts?|homologation|market|industry|plants?|factory|factories|there|counterpart|country|calendar|model\s+year|year\s+model|repairs?|recalls?|only\s+in|(?:american|australian|brazilian|chilean|colombian|argentine|mexican|indian|japanese|chinese|european|british|german|french|italian|spanish|domestic|u\.?s\.?)\s+(?:\S+\s+)?(?:sales|production|market)|in\s+(?:japan|china|the\s+us|the\s+united\s+states|the\s+uk|britain|europe|germany|brazil|india|australia|canada|mexico|russia|spain|italy|france|korea|south\s+korea|north\s+america|thailand|indonesia|malaysia|turkey|argentina|iran|south\s+africa))\b`)
	// One calendar or model year: "In 1977, sales totaled …", "for the 1942 model year".
	reOneYear  = regexp.MustCompile(`(?i)\b(?:in|during|for)\s+(?:the\s+)?(?:19|20)\d\d\b(?:\s*(?:,|alone|model\s+year))`)
	reSentence = regexp.MustCompile(`[.!?]\s+|\n+`)
	reBreak    = regexp.MustCompile(`(?i)<br\s*/?>`)
	reTags     = regexp.MustCompile(`<[^>]*>`)
	reEntity   = regexp.MustCompile(`&(?:nbsp|ndash|mdash|thinsp);`)
	reNowrap   = regexp.MustCompile(`(?i)\{\{\s*(?:nowrap|nobr|nbsp)\s*\|([^{}]*)\}\}`)
	reUbl      = regexp.MustCompile(`(?i)\{\{\s*(?:ubl|unbulleted\s+list|plainlist|plain\s+list|flatlist)\s*\|`)
)

// LeadUnits reads the infobox of the article's lead (the text before the first heading),
// so a nameplate article's first generation section is never taken for the whole model.
func LeadUnits(wikitext string) (Units, bool) {
	text := reRef.ReplaceAllString(wikitext, "")
	if h := reHeading.FindStringIndex(text); h != nil {
		text = text[:h[0]]
	}
	return InfoboxUnits(text)
}

// InfoboxUnits reads a unit count from the first infobox in text: the production field
// and the few fields that some infoboxes use for totals.
func InfoboxUnits(text string) (Units, bool) {
	text = reRef.ReplaceAllString(text, "")
	if !strings.Contains(strings.ToLower(text), "{{infobox") {
		return Units{}, false
	}
	for _, name := range unitsFields {
		v, ok := infoboxField(text, name)
		if !ok {
			continue
		}
		v = plain(v)
		var best int64
		for _, m := range reFieldUnits.FindAllStringSubmatch(v, -1) {
			if n, ok := number(m[1], m[2]); ok && n > best {
				best = n
			}
		}
		if best > 0 {
			return Units{Units: best, Source: "infobox", Quote: clip(v)}, true
		}
	}
	return Units{}, false
}

// TextUnits returns the largest total stated in the prose, at least MinTextUnits.
func TextUnits(wikitext string) (Units, bool) {
	var best Units
	for _, s := range reSentence.Split(plain(reRef.ReplaceAllString(wikitext, "")), -1) {
		if !reTotal.MatchString(s) || rePart.MatchString(s) || reOneYear.MatchString(s) {
			continue
		}
		for _, re := range reTextUnits {
			for _, m := range re.FindAllStringSubmatch(s, -1) {
				if n, ok := number(m[1], m[2]); ok && n >= MinTextUnits && n > best.Units {
					best = Units{Units: n, Source: "text", Quote: clip(strings.TrimSpace(s))}
				}
			}
		}
	}
	return best, best.Units > 0
}

// number parses "1,642,587", "6.3" + "million" or "30591". Bare years (1800–2100) are
// not counts; nor is anything above 100 million (no model has sold that many).
func number(digits, million string) (int64, bool) {
	f, err := strconv.ParseFloat(strings.ReplaceAll(digits, ",", ""), 64)
	if err != nil || f <= 0 {
		return 0, false
	}
	if million != "" {
		f *= 1e6
	} else if f >= 1800 && f <= 2100 && !strings.ContainsAny(digits, ".,") {
		return 0, false
	}
	if f > 100e6 {
		return 0, false
	}
	return int64(f), true
}

// plain turns wikitext into sentences: links to their text, line-break and list
// templates to separators, other templates and tags removed.
func plain(s string) string {
	s = reBreak.ReplaceAllString(s, "; ")
	s = reEntity.ReplaceAllString(s, " ")
	s = reNowrap.ReplaceAllString(s, "$1")
	s = reUbl.ReplaceAllString(s, "{{x|")
	s = reLink.ReplaceAllString(s, "$1")
	for i := 0; i < 3; i++ {
		s = reTmpl.ReplaceAllStringFunc(s, func(t string) string {
			if strings.HasPrefix(t, "{{x|") {
				return strings.ReplaceAll(strings.TrimSuffix(strings.TrimPrefix(t, "{{x|"), "}}"), "|", "; ")
			}
			return ""
		})
	}
	s = reTags.ReplaceAllString(s, "")
	return strings.ReplaceAll(s, "'''", "")
}

func clip(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 200 {
		return string(r[:199]) + "…"
	}
	return s
}
