package catalog

import "testing"

func TestInfoboxUnits(t *testing.T) {
	cases := []struct {
		text string
		want int64
	}{
		{"{{Infobox automobile\n| production = 1964–1968 (133 units)\n}}", 133},
		{"{{Infobox automobile\n| production = 1970–1996<br />326,070 produced\n| layout = FR\n}}", 326070},
		{"{{Infobox automobile\n| production = September 1983–1992<br>6.3 million units\n}}", 6300000},
		{"{{Infobox automobile\n| production = {{ubl|1932–1935|approx. 4,700 produced}}\n}}", 4700},
		{"{{Infobox automobile\n| production = 1966 (1 produced)\n}}", 1},
		{"{{Infobox automobile\n| production = 1984&ndash;1987<br />272 produced<ref>{{cite web|title=1,000 units}}</ref>\n}}", 272},
		{"{{Infobox automobile\n| production = 2019–present\n}}", 0},
		{"no infobox, 500 units produced", 0},
	}
	for _, c := range cases {
		got, ok := InfoboxUnits(c.text)
		if got.Units != c.want || ok != (c.want > 0) {
			t.Errorf("InfoboxUnits(%q) = %d, %v; want %d", c.text, got.Units, ok, c.want)
		}
	}
}

func TestLeadUnitsIgnoresSections(t *testing.T) {
	text := "{{Infobox automobile\n| production = 1990–2020\n}}\nLead.\n== First generation ==\n{{Infobox automobile\n| production = 1990–1995 (50,000 units)\n}}"
	if u, ok := LeadUnits(text); ok {
		t.Errorf("LeadUnits took a section's infobox: %+v", u)
	}
}

func TestTextUnits(t *testing.T) {
	cases := []struct {
		text string
		want int64
	}{
		// totals
		{"World production totalled approximately 4.5 million units.", 4500000},
		{"In total, Chevrolet manufactured 1,642,587 examples of the model line during its production run.", 1642587},
		{"In total, approximately 2.5 million vehicles were produced; the Plymouth Horizon is the final model.", 2500000},
		{"A cumulative total of 3.5 million units were sold worldwide.", 3500000},
		{"Having sold over 15{{nbsp}}million units worldwide {{as of|2025|lc=yes}}, the RAV4 is the [[List of best-selling automobiles|best-selling]] SUV of all time.", 15000000},
		{"It is one of [[List of best-selling automobiles|the best-selling automobiles in history]], with over 27 million units sold through 2021.", 27000000},
		{"The Camry is one of the best-selling automobiles of all time, with worldwide sales of over 22 million {{as of|2026|lc=yes}}.", 22000000},
		// below MinTextUnits: small runs belong to infoboxes
		{"A total of 30,286 units of the KR200 were built.", 0},
		// parts of the run, rates, other cars, single markets or years
		{"Due to poor sales of the Almera Tino, which had sold 200,000 cars in 7 years compared to its main rival, the Scénic, which had sold 1,400,000 cars.", 0},
		{"In 1977, sales totaled 224,327 S coupes and 186,711 Landau coupes.", 0},
		{"It has sold well in Britain, with more than 167,000 units sold in the UK market.", 0},
		{"The factory has a capacity of 300,000 units per year.", 0},
		{"Over 150,000 orders were taken in the first month.", 0},
		{"Sales in China totalled 410,000 units.", 0},
		{"Ford had announced that they would shut the Genk plant down after 50 years and 14 million vehicles produced there.", 0},
		{"The industry sold 8.2 million units, a drop of more than 2.5 million from the record pace in 1973.", 0},
		{"American Z-car sales reached 1 million in 1990.", 0},
		{"Australian production totaled 130,000 vehicles.", 0},
		{"Its 578,914 units sold during calendar 1970 is the highest-ever total for a first year.", 0},
		{"For the introductory 1984 model year, Ford sold a total of 531,468 examples of the Tempo and Topaz combined.", 0},
		{"Thomas Assembly Plant produced over 1.5 million examples of the Crown Victoria, second only to its Mercury counterpart, which saw more than 1.7 million.", 0},
		// no total marker
		{"Toyota built 120,000 cars that year.", 0},
		// a year is not a count
		{"Production of more than 2010 cars ended.", 0},
	}
	for _, c := range cases {
		got, ok := TextUnits(c.text)
		if got.Units != c.want || ok != (c.want > 0) {
			t.Errorf("TextUnits(%q) = %d, %v; want %d", c.text, got.Units, ok, c.want)
		}
	}
}
