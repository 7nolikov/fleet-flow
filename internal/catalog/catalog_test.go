package catalog

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"reflect"
	"strings"
	"testing"
)

func TestLicenseAllowed(t *testing.T) {
	cases := map[string]bool{
		"Public domain":        true,
		"PD-self":              true,
		"CC0":                  true,
		"CC0 1.0":              true,
		"CC BY 2.0":            true,
		"CC BY-SA 3.0":         true,
		"CC BY-SA 3.0 de":      true,
		"CC BY-SA 2.5 my":      true,
		"CC BY-SA 4.0":         true,
		"CC-BY-SA-4.0":         true,
		"CC BY-NC 2.0":         false,
		"CC BY-NC-SA 4.0":      false,
		"CC BY-ND 4.0":         false,
		"GFDL":                 false,
		"Attribution":          false,
		"":                     false,
		"Copyrighted free use": false,
	}
	for in, want := range cases {
		if got := LicenseAllowed(in); got != want {
			t.Errorf("LicenseAllowed(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestPlainText(t *testing.T) {
	in := `<a href="//commons.wikimedia.org/wiki/User:X" title="User:X">Jane&nbsp;Doe</a> &amp; <bdi>Co</bdi>`
	if got, want := PlainText(in), "Jane Doe & Co"; got != want {
		t.Errorf("PlainText = %q, want %q", got, want)
	}
}

func TestLadder(t *testing.T) {
	const T = "https://thumb.wikimedia.org/wikipedia/commons/thumb/"
	const U = "https://upload.wikimedia.org/wikipedia/commons/"
	cases := []struct {
		name        string
		thumb, orig string
		width       int
		want        []Variant
	}{
		{"large jpg from API thumb", T + "a/ab/Car.jpg/960px-Car.jpg?utm_source=x", "", 3000, []Variant{
			{330, T + "a/ab/Car.jpg/330px-Car.jpg"}, {500, T + "a/ab/Car.jpg/500px-Car.jpg"},
			{960, T + "a/ab/Car.jpg/960px-Car.jpg"}, {1280, T + "a/ab/Car.jpg/1280px-Car.jpg"}}},
		{"original between steps is not linked (rate-limited)", T + "a/ab/Car.jpg/960px-Car.jpg", "", 1000, []Variant{
			{330, T + "a/ab/Car.jpg/330px-Car.jpg"}, {500, T + "a/ab/Car.jpg/500px-Car.jpg"},
			{960, T + "a/ab/Car.jpg/960px-Car.jpg"}}},
		{"API returned the original (narrower than probe)", U + "1/14/Pontiac.jpg", U + "1/14/Pontiac.jpg", 914, []Variant{
			{330, T + "1/14/Pontiac.jpg/330px-Pontiac.jpg"}, {500, T + "1/14/Pontiac.jpg/500px-Pontiac.jpg"}}},
		{"tiff uses the lossy-page1 jpg thumbnail, never the original", T + "f/f0/W.tif/lossy-page1-960px-W.tif.jpg", U + "f/f0/W.tif", 6024, []Variant{
			{330, T + "f/f0/W.tif/lossy-page1-330px-W.tif.jpg"}, {500, T + "f/f0/W.tif/lossy-page1-500px-W.tif.jpg"},
			{960, T + "f/f0/W.tif/lossy-page1-960px-W.tif.jpg"}, {1280, T + "f/f0/W.tif/lossy-page1-1280px-W.tif.jpg"}}},
		{"tiff derived from the original", U + "f/f0/W.tif", U + "f/f0/W.tif", 600, []Variant{
			{330, T + "f/f0/W.tif/lossy-page1-330px-W.tif.jpg"}, {500, T + "f/f0/W.tif/lossy-page1-500px-W.tif.jpg"}}},
		{"svg derived from the original", "", U + "3/39/Q.svg", 680, []Variant{
			{330, T + "3/39/Q.svg/330px-Q.svg.png"}, {500, T + "3/39/Q.svg/500px-Q.svg.png"}}},
		{"long names keep the API's thumbnail.jpg form", T + "b/bc/Long.jpg/960px-thumbnail.jpg", "", 2000, []Variant{
			{330, T + "b/bc/Long.jpg/330px-thumbnail.jpg"}, {500, T + "b/bc/Long.jpg/500px-thumbnail.jpg"},
			{960, T + "b/bc/Long.jpg/960px-thumbnail.jpg"}, {1280, T + "b/bc/Long.jpg/1280px-thumbnail.jpg"}}},
		{"small gif: original only", U + "5/56/NW_J.gif", U + "5/56/NW_J.gif", 280, []Variant{{280, U + "5/56/NW_J.gif"}}},
		{"file named like a width", T + "7/73/330px_car.jpg/960px-330px_car.jpg", "", 1500, []Variant{
			{330, T + "7/73/330px_car.jpg/330px-330px_car.jpg"}, {500, T + "7/73/330px_car.jpg/500px-330px_car.jpg"},
			{960, T + "7/73/330px_car.jpg/960px-330px_car.jpg"}, {1280, T + "7/73/330px_car.jpg/1280px-330px_car.jpg"}}},
	}
	for _, c := range cases {
		if got := Ladder(c.thumb, c.orig, c.width); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %v\nwant %v", c.name, got, c.want)
		}
	}
}

func TestYearAndDecade(t *testing.T) {
	if y := YearFromTime("+1974-00-00T00:00:00Z"); y != 1974 {
		t.Errorf("year = %d", y)
	}
	if y := YearFromTime("-0500-00-00T00:00:00Z"); y != 0 {
		t.Errorf("BCE year = %d, want 0", y)
	}
	if d := Decade(1974); d != "1970s" {
		t.Errorf("decade = %q", d)
	}
	if d := Decade(0); d != "" {
		t.Errorf("zero decade = %q", d)
	}
}

func TestSlug(t *testing.T) {
	if s := Slug("Škoda Octavia (1996)", "Q214346"); s != "skoda-octavia-1996-q214346" {
		t.Errorf("slug = %q", s)
	}
	if s := Slug("", "Q1"); s != "q1" {
		t.Errorf("empty-label slug = %q", s)
	}
}

func TestPlaceholder(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 20, 13))
	for i := range img.Pix {
		img.Pix[i] = 200
		if i%4 == 3 {
			img.Pix[i] = 255
		}
	}
	uri, ok := Placeholder(img)
	if !ok || !strings.HasPrefix(uri, "data:image/png;base64,") {
		t.Fatalf("opaque image: ok=%v uri=%q", ok, uri)
	}
	raw, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(uri, "data:image/png;base64,"))
	got, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if b := got.Bounds(); b.Dx() != 10 || b.Dy() != 7 {
		t.Errorf("placeholder size %v, want 10x7", b)
	}
	if len(uri) > 400 {
		t.Errorf("placeholder too large: %d bytes", len(uri))
	}
	img.Pix[3] = 0 // one transparent pixel
	if _, ok := Placeholder(img); ok {
		t.Error("transparent image must not get a placeholder")
	}
}

func TestRatioMatches(t *testing.T) {
	if !RatioMatches(20, 13, 3008, 1933) { // 12.85 -> 13
		t.Error("rounded height rejected")
	}
	if RatioMatches(20, 30, 3008, 1933) { // portrait thumb of a landscape original
		t.Error("rotated thumbnail accepted")
	}
}
