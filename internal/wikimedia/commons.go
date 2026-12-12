package wikimedia

import (
	"context"
	"net/url"
	"strconv"
	"strings"
)

// FileInfo is what the catalog needs from a Commons file description.
type FileInfo struct {
	File           string // requested name, spaces not underscores
	Width, Height  int
	Mime           string
	OriginalURL    string
	DescriptionURL string
	ThumbURL       string // thumbnail at ThumbWidth (a standard step), or "" if none
	ThumbWidth     int
	License        string // extmetadata LicenseShortName
	LicenseURL     string
	ArtistHTML     string // extmetadata Artist, HTML as delivered
	Missing        bool
}

// FileInfos fetches imageinfo for up to 50 files per request. thumbWidth should be a
// standard thumbnail step (see StandardWidths).
func (c *Client) FileInfos(ctx context.Context, files []string, thumbWidth int) (map[string]FileInfo, error) {
	out := make(map[string]FileInfo, len(files))
	for start := 0; start < len(files); start += 50 {
		end := min(start+50, len(files))
		titles := make([]string, 0, end-start)
		for _, f := range files[start:end] {
			titles = append(titles, "File:"+f)
		}
		params := url.Values{
			"action": {"query"}, "titles": {strings.Join(titles, "|")}, "prop": {"imageinfo"},
			"iiprop":                {"url|size|mime|extmetadata"},
			"iiurlwidth":            {strconv.Itoa(thumbWidth)},
			"iiextmetadatafilter":   {"LicenseShortName|LicenseUrl|Artist"},
			"iiextmetadatalanguage": {"en"},
			"format":                {"json"}, "formatversion": {"2"},
		}
		var resp struct {
			Query struct {
				Normalized []struct{ From, To string } `json:"normalized"`
				Pages      []struct {
					Title     string `json:"title"`
					Missing   bool   `json:"missing"`
					Imageinfo []struct {
						Width          int    `json:"width"`
						Height         int    `json:"height"`
						Mime           string `json:"mime"`
						URL            string `json:"url"`
						DescriptionURL string `json:"descriptionurl"`
						ThumbURL       string `json:"thumburl"`
						ThumbWidth     int    `json:"thumbwidth"`
						Extmetadata    map[string]struct {
							Value any `json:"value"`
						} `json:"extmetadata"`
					} `json:"imageinfo"`
				} `json:"pages"`
			} `json:"query"`
		}
		if err := c.GetJSON(ctx, CommonsAPI, params, "application/json", &resp); err != nil {
			return nil, err
		}
		// Map normalized titles back to the requested names.
		back := map[string]string{}
		for _, t := range titles {
			back[t] = t
		}
		for _, n := range resp.Query.Normalized {
			back[n.To] = n.From
		}
		for _, p := range resp.Query.Pages {
			req := strings.TrimPrefix(back[p.Title], "File:")
			if req == "" {
				req = strings.TrimPrefix(p.Title, "File:")
			}
			fi := FileInfo{File: req, Missing: p.Missing || len(p.Imageinfo) == 0}
			if !fi.Missing {
				ii := p.Imageinfo[0]
				fi.Width, fi.Height, fi.Mime = ii.Width, ii.Height, ii.Mime
				fi.OriginalURL, fi.DescriptionURL = ii.URL, ii.DescriptionURL
				fi.ThumbURL, fi.ThumbWidth = ii.ThumbURL, ii.ThumbWidth
				fi.License = metaString(ii.Extmetadata["LicenseShortName"].Value)
				fi.LicenseURL = metaString(ii.Extmetadata["LicenseUrl"].Value)
				fi.ArtistHTML = metaString(ii.Extmetadata["Artist"].Value)
			}
			out[req] = fi
		}
	}
	return out, nil
}

func metaString(v any) string {
	s, _ := v.(string)
	return strings.TrimSpace(s)
}
