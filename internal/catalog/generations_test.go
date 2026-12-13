package catalog

import "testing"

func TestGenerations(t *testing.T) {
	text := `{{Infobox automobile
| name = Dacia Sandero
| image = Lead.jpg
| production = 2008–present
}}
Lead text.
== First generation (B90; 2008) ==
{{Infobox automobile
| image = [[File:Dacia_Sandero_I.jpg|250px]]
| model_code = B90
| production = 2008–2012<ref>cited 2019</ref>
}}
=== Facelift ===
{{Infobox automobile
| image = Facelift.jpg
| production = 2010–2012
}}
== Second generation (B52; 2012) ==
{{Main|Dacia Sandero II}}
== 3rd generation ==
{{Infobox automobile
| image = {{multiple image|a.jpg|b.jpg}}
| production = 2020–present
}}
== First generation (van) ==
{{Infobox automobile
| image = Van.jpg
}}
== Sales ==
`
	got := Generations(text, 2026)
	if len(got) != 3 {
		t.Fatalf("got %d generations: %+v", len(got), got)
	}
	g := got[0]
	if g.Ordinal != 1 || g.Image != "Dacia Sandero I.jpg" || g.Code != "B90" || g.Production != (Production{2008, 2012, false}) {
		t.Errorf("first: %+v", g)
	}
	if g := got[1]; g.Ordinal != 2 || g.Main != "Dacia Sandero II" || g.Image != "" || g.HasYears {
		t.Errorf("second: %+v", g)
	}
	if g := got[2]; g.Ordinal != 3 || g.Image != "" || g.Production != (Production{2020, 2020, true}) {
		t.Errorf("third: %+v", g)
	}
}

func TestRoman(t *testing.T) {
	for n, want := range map[int]string{1: "I", 4: "IV", 9: "IX", 12: "XII", 14: "XIV"} {
		if got := Roman(n); got != want {
			t.Errorf("Roman(%d) = %q, want %q", n, got, want)
		}
	}
}
