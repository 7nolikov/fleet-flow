package catalog

import (
	"reflect"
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
	thumb := "https://upload.wikimedia.org/wikipedia/commons/thumb/a/ab/Car.jpg/960px-Car.jpg"
	got := Ladder(thumb, 960, 1000, "https://upload.wikimedia.org/wikipedia/commons/a/ab/Car.jpg")
	want := []Variant{
		{330, "https://upload.wikimedia.org/wikipedia/commons/thumb/a/ab/Car.jpg/330px-Car.jpg"},
		{500, "https://upload.wikimedia.org/wikipedia/commons/thumb/a/ab/Car.jpg/500px-Car.jpg"},
		{960, thumb},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Ladder =\n%v\nwant\n%v", got, want)
	}
	// Tracking parameters from the API are dropped.
	tracked := Ladder(thumb+"?utm_source=commons.wikimedia.org&utm_content=thumbnail", 960, 1000, "")
	if tracked[0].URL != want[0].URL {
		t.Errorf("query not stripped: %s", tracked[0].URL)
	}
	// Original narrower than every step: use the original.
	small := Ladder("", 960, 300, "https://example.org/o.jpg")
	if len(small) != 1 || small[0].Width != 300 {
		t.Errorf("small original: got %v", small)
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
