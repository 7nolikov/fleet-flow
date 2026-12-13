// Command images verifies every photo in data/models.json against Commons and adds
// the inlined placeholders (ADR-020: photos are never stored on our side).
//
// Per model:
//  1. rebuild the srcset ladder from the stored URLs (catalog.Ladder);
//  2. GET the smallest srcset variant (330px, the one cards load, so usually already
//     in the Commons cache), check its aspect ratio against the stored width/height,
//     and turn it into a 10px PNG placeholder. An uncached size makes Commons render
//     it, and rendering is rate-limited (HTTP 429), so tiny sizes such as 20px are
//     avoided;
//  3. HEAD srcset URLs: each must answer 200 with a browser-displayable image type.
//
// Which URLs get the HEAD check (-sample): every variant of models whose thumbnail
// URLs are derived by us rather than returned by the Commons API (original at most
// ProbeWidth wide, or not a browser format), plus all variants of a random sample of
// the rest. The rest differ from an API-returned URL only by the width number, so a
// clean sample bounds their failure rate without ~33k requests. -sample -1 checks all.
//
// Variants that fail are removed; a model with no working variant is dropped. All of
// it is written to data/images-report.json. Requests are sequential (ADR-010).
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/7nolikov/fleet-flow/internal/catalog"
	"github.com/7nolikov/fleet-flow/internal/snapshot"
	"github.com/7nolikov/fleet-flow/internal/wikimedia"
)

type failure struct {
	Model  string `json:"model"`
	URL    string `json:"url"`
	Status int    `json:"status,omitempty"`
	Type   string `json:"content_type,omitempty"`
	Error  string `json:"error,omitempty"`
}

type report struct {
	GeneratedAt       string    `json:"generated_at"`
	Models            int       `json:"models_checked"`
	ModelsKept        int       `json:"models_kept"`
	ModelsDropped     []string  `json:"models_dropped"`
	DerivedModels     int       `json:"derived_models_head_checked"`
	SampledModels     int       `json:"sampled_models_head_checked"`
	VariantsUnchecked int       `json:"variants_not_head_checked"`
	VariantsChecked   int       `json:"variants_checked"`
	VariantsOK        int       `json:"variants_ok"`
	VariantFailures   []failure `json:"variant_failures"`
	Placeholders      int       `json:"placeholders"`
	NoPlaceholder     []failure `json:"no_placeholder"`
	DimensionsSwapped []string  `json:"dimensions_swapped"`
	RatioMismatch     []failure `json:"ratio_mismatch"`
	HTTPRequests      int       `json:"http_requests"`
	Duration          string    `json:"duration"`
}

func main() {
	in := flag.String("models", "data/models.json", "snapshot to verify and update in place")
	rep := flag.String("report", "data/images-report.json", "report output")
	limit := flag.Int("limit", 0, "check only the first N models (others are kept unchanged)")
	from := flag.Int("from", 0, "resume: skip the first N models (already checked); the existing report is extended")
	pause := flag.Duration("pause", 50*time.Millisecond, "pause between requests")
	ua := flag.String("user-agent", "", "User-Agent (default: wikimedia.DefaultUA, see ADR-010)")
	sample := flag.Int("sample", 300, "HEAD-check all variants of this many random API-templated models; -1 = all")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	models, err := snapshot.ReadModels(*in)
	check(err)
	c := wikimedia.New(*ua)
	c.Pause = *pause
	start := time.Now()
	r := report{GeneratedAt: start.UTC().Format(time.RFC3339)}
	var prevDuration time.Duration
	if *from > 0 {
		check(snapshot.ReadJSON(*rep, &r))
		prevDuration, _ = time.ParseDuration(r.Duration)
		c.Requests = r.HTTPRequests
	}

	n := len(models)
	if *limit > 0 && *limit < n {
		n = *limit
	}
	sampled := map[string]bool{}
	var apiTemplated []int
	for i, m := range models {
		if !derived(m.Image) {
			apiTemplated = append(apiTemplated, i)
		}
	}
	rng := rand.New(rand.NewSource(1))
	for k, j := range rng.Perm(len(apiTemplated)) {
		if *sample >= 0 && k >= *sample {
			break
		}
		sampled[models[apiTemplated[j]].ID] = true
	}
	kept := make([]catalog.Model, 0, len(models))
	lastSaved := *from
	for i, m := range models {
		if i >= n || i < *from {
			kept = append(kept, m)
			continue
		}
		if ctx.Err() != nil {
			log.Printf("interrupted; resume with -from %d", lastSaved)
			os.Exit(130)
		}
		r.Models++
		head := derived(m.Image) || sampled[m.ID]
		switch {
		case derived(m.Image):
			r.DerivedModels++
		case head:
			r.SampledModels++
		}
		if ok := verify(ctx, c, &m, &r, head); ok {
			kept = append(kept, m)
		} else {
			r.ModelsDropped = append(r.ModelsDropped, m.ID)
		}
		if (i+1)%500 == 0 {
			// Checkpoint: checked models so far plus the untouched rest.
			r.HTTPRequests, r.Duration = c.Requests, (prevDuration + time.Since(start)).Round(time.Second).String()
			r.ModelsKept = r.Models - len(r.ModelsDropped)
			check(snapshot.WriteModels(*in, append(append([]catalog.Model{}, kept...), models[i+1:]...)))
			check(snapshot.WriteJSON(*rep, r))
			lastSaved = len(kept)
			log.Printf("%d/%d models, %d requests, %d variant failures, %s (saved; resume with -from %d)",
				i+1, n, c.Requests, len(r.VariantFailures), r.Duration, lastSaved)
		}
	}
	r.ModelsKept = r.Models - len(r.ModelsDropped)
	r.HTTPRequests = c.Requests
	r.Duration = (prevDuration + time.Since(start)).Round(time.Second).String()
	check(snapshot.WriteModels(*in, kept))
	check(snapshot.WriteJSON(*rep, r))
	log.Printf("checked %d models: kept %d, dropped %d; variants ok %d/%d; placeholders %d; %d requests; %s",
		r.Models, r.ModelsKept, len(r.ModelsDropped), r.VariantsOK, r.VariantsChecked,
		r.Placeholders, r.HTTPRequests, r.Duration)
}

// verify updates m in place and reports whether it still has a working photo.
func verify(ctx context.Context, c *wikimedia.Client, m *catalog.Model, r *report, head bool) bool {
	img := &m.Image
	thumb, orig := "", ""
	for _, s := range img.Sources {
		if _, ok := catalog.TemplateFromThumb(s.URL); ok {
			if thumb == "" {
				thumb = s.URL
			}
		} else {
			orig = s.URL
		}
	}
	if orig == "" {
		orig = catalog.OriginalFromThumb(thumb)
	}
	img.Sources = catalog.Ladder(thumb, orig, img.Width)

	// Placeholder and aspect-ratio check from the smallest variant; the same
	// request verifies that variant, so it is not HEAD-checked again.
	img.Placeholder = ""
	if len(img.Sources) == 0 {
		return false
	}
	first := img.Sources[0]
	if isOriginal(first.URL) {
		// Only tiny originals are linked (catalog.Ladder). Their downloads are
		// rate-limited hard, and the URL came from the API, so it is not fetched.
		r.VariantsUnchecked += len(img.Sources)
		r.NoPlaceholder = append(r.NoPlaceholder, failure{Model: m.ID, URL: first.URL, Error: "original file, not fetched"})
		return true
	}
	r.VariantsChecked++
	resp, err := c.Fetch(ctx, http.MethodGet, first.URL, "image/*")
	switch {
	case err != nil:
		r.VariantFailures = append(r.VariantFailures, failure{Model: m.ID, URL: first.URL, Error: err.Error()})
		img.Sources = img.Sources[1:]
	case resp.Status != http.StatusOK || !displayable(resp.Header.Get("Content-Type")):
		r.VariantFailures = append(r.VariantFailures, failure{Model: m.ID, URL: first.URL, Status: resp.Status, Type: resp.Header.Get("Content-Type")})
		img.Sources = img.Sources[1:]
	default:
		r.VariantsOK++
		decoded, _, err := image.Decode(bytes.NewReader(resp.Body))
		if err != nil {
			r.NoPlaceholder = append(r.NoPlaceholder, failure{Model: m.ID, URL: first.URL, Error: err.Error()})
			break
		}
		b := decoded.Bounds()
		switch {
		case catalog.RatioMatches(b.Dx(), b.Dy(), img.Width, img.Height):
		case catalog.RatioMatches(b.Dx(), b.Dy(), img.Height, img.Width):
			// Commons reports pre-rotation size for some EXIF-rotated photos;
			// thumbnails are rotated, so the page must use the swapped ratio.
			img.Width, img.Height = img.Height, img.Width
			r.DimensionsSwapped = append(r.DimensionsSwapped, m.ID)
			// Thumbnails cannot be wider than the (now known) real width.
			var fit []catalog.Variant
			for _, v := range img.Sources {
				if v.Width < img.Width || catalog.OriginalFromThumb(v.URL) == "" {
					fit = append(fit, v)
				}
			}
			img.Sources = fit
		default:
			r.RatioMismatch = append(r.RatioMismatch, failure{Model: m.ID, URL: first.URL,
				Error: fmt.Sprintf("variant %dx%d vs original %dx%d", b.Dx(), b.Dy(), img.Width, img.Height)})
		}
		if uri, ok := catalog.Placeholder(decoded); ok {
			img.Placeholder = uri
			r.Placeholders++
		} else {
			r.NoPlaceholder = append(r.NoPlaceholder, failure{Model: m.ID, URL: first.URL, Error: "transparent"})
		}
	}
	verified := []catalog.Variant{}
	if err == nil && resp.Status == http.StatusOK && displayable(resp.Header.Get("Content-Type")) {
		verified = append(verified, first)
		img.Sources = img.Sources[1:]
	}

	if !head {
		r.VariantsUnchecked += len(img.Sources)
		img.Sources = append(verified, img.Sources...)
		return len(img.Sources) > 0
	}
	// Every remaining srcset URL must be a displayable image.
	good := verified
	for _, s := range img.Sources {
		r.VariantsChecked++
		resp, err := c.Fetch(ctx, http.MethodHead, s.URL, "image/*")
		if err != nil {
			r.VariantFailures = append(r.VariantFailures, failure{Model: m.ID, URL: s.URL, Error: err.Error()})
			continue
		}
		ct := resp.Header.Get("Content-Type")
		if resp.Status != http.StatusOK || !displayable(ct) {
			r.VariantFailures = append(r.VariantFailures, failure{Model: m.ID, URL: s.URL, Status: resp.Status, Type: ct})
			continue
		}
		r.VariantsOK++
		good = append(good, s)
	}
	img.Sources = good
	return len(good) > 0
}

// derived reports whether the model's thumbnail URLs are built by us from the
// original URL: the API returns no thumbnail for originals at most ProbeWidth wide,
// and non-browser formats (TIFF, SVG) use special thumbnail names.
func derived(img catalog.Image) bool {
	return img.Width <= catalog.ProbeWidth || !catalog.BrowserFormat(img.File)
}

func isOriginal(u string) bool {
	return strings.HasPrefix(u, "https://upload.wikimedia.org/") && !strings.Contains(u, "/thumb/")
}

func displayable(contentType string) bool {
	ct, _, _ := strings.Cut(contentType, ";")
	switch strings.TrimSpace(strings.ToLower(ct)) {
	case "image/jpeg", "image/png", "image/gif", "image/webp", "image/avif", "image/svg+xml":
		return true
	}
	return false
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "images:", err)
		os.Exit(1)
	}
}
