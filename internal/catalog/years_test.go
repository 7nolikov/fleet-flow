package catalog

import "testing"

func TestParseProduction(t *testing.T) {
	cases := []struct {
		name, text string
		want       Production
		ok         bool
	}{
		{"range", "{{Infobox automobile\n| name = X\n| production = 1957–1963\n}}", Production{1957, 1963, false}, true},
		{"ongoing", "{{Infobox automobile\n| production = September 2019 – present\n}}", Production{2019, 2019, true}, true},
		{"generations", "{{Infobox automobile\n|production=1997–2003 (Japan)<br>1999–2004 (Europe)\n}}", Production{1997, 2004, false}, true},
		{"ref removed", "{{Infobox automobile\n| production = 2015–2020<ref>{{cite web|access-date=2024-01-02}}</ref>\n}}", Production{2015, 2020, false}, true},
		{"model years fallback", "{{Infobox automobile\n| production = \n| model_years = 1988–1991\n}}", Production{1988, 1991, false}, true},
		{"future ignored", "{{Infobox automobile\n| production = 2024–2031\n}}", Production{2024, 2024, false}, true},
		{"field outside infobox", "| production = 1950\nno infobox here", Production{}, false},
		{"no years", "{{Infobox automobile\n| production = unknown\n}}", Production{}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := ParseProduction(c.text, 2026)
			if ok != c.ok || got != c.want {
				t.Errorf("got %+v %v, want %+v %v", got, ok, c.want, c.ok)
			}
		})
	}
}

func TestSection(t *testing.T) {
	text := "{{Infobox automobile\n| production = 2008–present\n}}\n== First generation ==\n{{Infobox automobile\n| production = 2008–2012\n}}\n=== Facelift ===\ntext\n== Third generation ==\n{{Infobox automobile\n| production = 2020–present\n}}\n== Sales ==\n"
	got, ok := ParseProduction(Section(text, "Third_generation"), 2026)
	if !ok || got != (Production{2020, 2020, true}) {
		t.Errorf("third generation: got %+v %v", got, ok)
	}
	got, ok = ParseProduction(Section(text, "First generation"), 2026)
	if !ok || got != (Production{2008, 2012, false}) {
		t.Errorf("first generation (with subsection): got %+v %v", got, ok)
	}
	if s := Section(text, "Missing"); s != "" {
		t.Errorf("missing section: %q", s)
	}
}
