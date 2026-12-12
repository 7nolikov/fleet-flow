// Package catalog turns raw Wikidata/Commons records into the committed snapshot
// (data/models.json) and the ingest report. Pure functions only: no I/O here.
package catalog

import (
	"html"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// StandardWidths are the Wikimedia production thumbnail steps ($wgThumbnailSteps,
// used on Commons since January 2026). Requests off these steps are rate-limited (ADR-009).
var StandardWidths = []int{20, 40, 60, 120, 250, 330, 500, 960, 1280, 1920, 3840}

// SrcsetWidths is the ladder the catalog uses, a subset of StandardWidths.
var SrcsetWidths = []int{330, 500, 960, 1280}

// ProbeWidth is the width requested from the Commons API to learn the thumbnail URL pattern.
const ProbeWidth = 960

// Model is one catalog entry as written to data/models.json.
type Model struct {
	ID           string   `json:"id"`
	Label        string   `json:"label"`
	Slug         string   `json:"slug"`
	Manufacturer []string `json:"manufacturer,omitempty"`
	Brand        []string `json:"brand,omitempty"`
	Country      []string `json:"country,omitempty"`
	Body         []string `json:"body,omitempty"`
	Year         int      `json:"year,omitempty"`   // first year from inception / production start
	Decade       string   `json:"decade,omitempty"` // e.g. "1970s"
	Image        Image    `json:"image"`
}

// Image is the photo of a model with everything needed to show and credit it.
type Image struct {
	File       string    `json:"file"`
	Width      int       `json:"width"`
	Height     int       `json:"height"`
	Page       string    `json:"page"`    // Commons file description page
	License    string    `json:"license"` // e.g. "CC BY-SA 4.0"
	LicenseURL string    `json:"license_url,omitempty"`
	Artist     string    `json:"artist"`  // plain text
	Sources    []Variant `json:"sources"` // ascending width
}

// Variant is one entry of the srcset ladder.
type Variant struct {
	Width int    `json:"w"`
	URL   string `json:"url"`
}

var allowedLicense = regexp.MustCompile(`(?i)^(public domain|pd\b.*|cc0( 1\.0)?|cc[ -]by(-sa)?[ -]\d(\.\d)?(\s.*)?)$`)

// LicenseAllowed reports whether a Commons LicenseShortName is accepted (ADR-004):
// public domain, CC0, CC BY, CC BY-SA. Everything else (GFDL-only, unknown, fair use,
// non-commercial, no-derivatives) is rejected.
func LicenseAllowed(short string) bool {
	s := strings.TrimSpace(short)
	if s == "" {
		return false
	}
	low := strings.ToLower(s)
	if strings.Contains(low, "-nc") || strings.Contains(low, "-nd") || strings.Contains(low, "non-commercial") {
		return false
	}
	return allowedLicense.MatchString(s)
}

var tagRe = regexp.MustCompile(`<[^>]*>`)
var spaceRe = regexp.MustCompile(`\s+`)

// PlainText strips HTML tags and entities from an extmetadata value.
func PlainText(h string) string {
	s := tagRe.ReplaceAllString(h, " ")
	s = strings.ReplaceAll(html.UnescapeString(s), "\u00a0", " ")
	return strings.TrimSpace(spaceRe.ReplaceAllString(s, " "))
}

// Ladder builds the srcset variants from a probe thumbnail URL at probeWidth.
// Widths above the original are dropped; the original is never upscaled. If the
// original is narrower than every ladder step, the single original URL is used.
func Ladder(thumbURL string, probeWidth, originalWidth int, originalURL string) []Variant {
	marker := "/" + strconv.Itoa(probeWidth) + "px-"
	thumbURL = stripQuery(thumbURL) // the API appends utm_* tracking parameters
	originalURL = stripQuery(originalURL)
	var out []Variant
	if thumbURL != "" && strings.Contains(thumbURL, marker) {
		for _, w := range SrcsetWidths {
			if w >= originalWidth {
				break
			}
			out = append(out, Variant{Width: w, URL: strings.Replace(thumbURL, marker, "/"+strconv.Itoa(w)+"px-", 1)})
		}
	}
	if len(out) == 0 && originalURL != "" {
		out = append(out, Variant{Width: originalWidth, URL: originalURL})
	}
	return out
}

func stripQuery(u string) string {
	if i := strings.IndexByte(u, '?'); i >= 0 {
		return u[:i]
	}
	return u
}

// YearFromTime parses the year of a Wikidata time value such as "+1974-00-00T00:00:00Z".
func YearFromTime(t string) int {
	t = strings.TrimPrefix(t, "+")
	if strings.HasPrefix(t, "-") || len(t) < 4 {
		return 0
	}
	y, err := strconv.Atoi(t[:4])
	if err != nil || y < 1850 || y > 2100 {
		return 0
	}
	return y
}

// Decade formats a year as "1970s"; zero stays empty.
func Decade(y int) string {
	if y == 0 {
		return ""
	}
	return strconv.Itoa(y/10*10) + "s"
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// Slug builds a stable URL segment: label words plus the lowercased Q-id, which keeps
// slugs unique when labels collide ("Golf" made by different manufacturers).
func Slug(label, qid string) string {
	s := strings.ToLower(label)
	s = strings.NewReplacer("ä", "a", "ö", "o", "ü", "u", "ß", "ss", "é", "e", "è", "e", "ë", "e",
		"á", "a", "à", "a", "â", "a", "ç", "c", "č", "c", "ć", "c", "š", "s", "ž", "z", "đ", "d",
		"í", "i", "ó", "o", "ú", "u", "ñ", "n", "ø", "o", "å", "a", "ş", "s", "ğ", "g", "ı", "i").Replace(s)
	s = strings.Trim(nonSlug.ReplaceAllString(s, "-"), "-")
	if len(s) > 60 {
		s = strings.Trim(s[:60], "-")
	}
	if s == "" {
		return strings.ToLower(qid)
	}
	return s + "-" + strings.ToLower(qid)
}

// SortedUnique returns the distinct non-empty strings in order.
func SortedUnique(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}
