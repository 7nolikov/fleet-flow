package catalog

import (
	"regexp"
	"strconv"
	"strings"
)

// Commons thumbnail URLs look like
//
//	https://thumb.wikimedia.org/wikipedia/commons/thumb/2/2c/Name.jpg/960px-Name.jpg
//	.../thumb/x/xy/Name.svg/960px-Name.svg.png
//	.../thumb/x/xy/Name.tif/lossy-page1-960px-Name.tif.jpg
//	.../thumb/x/xy/<very long name>/960px-thumbnail.jpg
//
// so the safest template is the one Commons itself returned; deriving from the
// original URL is the fallback when the API returned no thumbnail (original
// narrower than the probe width).

const (
	thumbBase  = "https://thumb.wikimedia.org/wikipedia/commons/thumb/"
	uploadBase = "https://upload.wikimedia.org/wikipedia/commons/"
)

var widthToken = regexp.MustCompile(`^(.*?)(\d+)px-(.*)$`)

// ThumbTemplate produces a Commons thumbnail URL for any width.
type ThumbTemplate struct {
	dir, prefix, suffix string
}

func (t ThumbTemplate) URL(w int) string {
	return t.dir + "/" + t.prefix + strconv.Itoa(w) + "px-" + t.suffix
}

// TemplateFromThumb parses a thumbnail URL returned by Commons.
func TemplateFromThumb(u string) (ThumbTemplate, bool) {
	u = stripQuery(u)
	if !strings.Contains(u, "/wikipedia/commons/thumb/") {
		return ThumbTemplate{}, false
	}
	i := strings.LastIndexByte(u, '/')
	m := widthToken.FindStringSubmatch(u[i+1:])
	if m == nil {
		return ThumbTemplate{}, false
	}
	return ThumbTemplate{dir: u[:i], prefix: m[1], suffix: m[3]}, true
}

// TemplateFromOriginal derives the thumbnail template from an original file URL
// (https://upload.wikimedia.org/wikipedia/commons/x/xy/Name.ext).
func TemplateFromOriginal(u string) (ThumbTemplate, bool) {
	u = stripQuery(u)
	rest, ok := strings.CutPrefix(u, uploadBase)
	if !ok || strings.HasPrefix(rest, "thumb/") || strings.Count(rest, "/") != 2 {
		return ThumbTemplate{}, false
	}
	name := rest[strings.LastIndexByte(rest, '/')+1:]
	t := ThumbTemplate{dir: thumbBase + rest, suffix: name}
	switch ext(name) {
	case "jpg", "jpeg", "png", "gif", "webp":
	case "svg":
		t.suffix += ".png"
	case "tif", "tiff":
		t.prefix, t.suffix = "lossy-page1-", name+".jpg"
	default:
		return ThumbTemplate{}, false
	}
	return t, true
}

// OriginalFromThumb recovers the original file URL from a thumbnail URL.
func OriginalFromThumb(u string) string {
	u = stripQuery(u)
	rest, ok := strings.CutPrefix(u, thumbBase)
	if !ok {
		if rest, ok = strings.CutPrefix(u, uploadBase+"thumb/"); !ok {
			return ""
		}
	}
	i := strings.LastIndexByte(rest, '/')
	if i < 0 {
		return ""
	}
	return uploadBase + rest[:i]
}

// BrowserFormat reports whether every browser can display the original file.
func BrowserFormat(fileOrURL string) bool {
	switch ext(fileOrURL) {
	case "jpg", "jpeg", "png", "gif", "webp":
		return true
	}
	return false
}

func ext(name string) string {
	name = stripQuery(name)
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		return strings.ToLower(name[i+1:])
	}
	return ""
}

// Template picks the thumbnail template: the one Commons returned, else one
// derived from the original URL.
func Template(thumbURL, originalURL string) (ThumbTemplate, bool) {
	if t, ok := TemplateFromThumb(thumbURL); ok {
		return t, true
	}
	return TemplateFromOriginal(originalURL)
}

// Ladder builds the srcset variants (ADR-009): every SrcsetWidths step below the
// original width. The original file is used only when no step fits (original at
// most 330px wide) and browsers can display it: downloads of originals from
// upload.wikimedia.org are rate-limited hard (HTTP 429, Retry-After 600 seen on
// 2026-12-12), thumbnails much less. Never upscaled; never an off-step thumbnail.
func Ladder(thumbURL, originalURL string, originalWidth int) []Variant {
	originalURL = stripQuery(originalURL)
	if originalURL == "" {
		originalURL = OriginalFromThumb(thumbURL)
	}
	var out []Variant
	if t, ok := Template(thumbURL, originalURL); ok {
		for _, w := range SrcsetWidths {
			if w >= originalWidth {
				break
			}
			out = append(out, Variant{Width: w, URL: t.URL(w)})
		}
	}
	if len(out) == 0 && originalURL != "" && BrowserFormat(originalURL) {
		out = append(out, Variant{Width: originalWidth, URL: originalURL})
	}
	return out
}
