package titles

import "testing"

func TestFromFilename(t *testing.T) {
	cases := []struct {
		in    string
		first Guess
		last  Guess
	}{
		{"The Catcher in the Rye - J.D. Salinger_ef758c89-e01f-4561-a91a-c8b93b748491.epub",
			Guess{"The Catcher in the Rye", "J.D. Salinger"}, Guess{Title: "The Catcher in the Rye - J.D. Salinger"}},
		{"Lemony_Snicket_-_The_Hostile_Hospital.epub", Guess{"Lemony Snicket", "The Hostile Hospital"}, Guess{Title: "Lemony Snicket - The Hostile Hospital"}},
		{"Prayers-of-the-Rosary.epub", Guess{Title: "Prayers-of-the-Rosary"}, Guess{Title: "Prayers-of-the-Rosary"}},
		{"Dune (z-lib.org).epub", Guess{Title: "Dune"}, Guess{Title: "Dune"}},
	}
	for _, c := range cases {
		g := FromFilename(c.in)
		if len(g) == 0 || g[0] != c.first || g[len(g)-1] != c.last {
			t.Errorf("%q = %+v, want first %+v, last %+v", c.in, g, c.first, c.last)
		}
	}
	if g := FromFilename("  .epub "); g != nil {
		t.Errorf("empty name: %+v", g)
	}
	// The author-last-name check in MatchBook turns the right reading into a match;
	// both orders are offered.
	g := FromFilename("Frank Herbert - Dune.epub")
	if len(g) < 3 || g[0].Title != "Frank Herbert" || g[1] != (Guess{"Dune", "Frank Herbert"}) {
		t.Errorf("both readings should be offered: %+v", g)
	}
}

func TestFromFilenameBracketsAndTags(t *testing.T) {
	g := FromFilename("300 Things I Hope (Iain S. Thomas, Carla Kreuser) (z-lib.org).epub")
	if len(g) < 2 || g[0] != (Guess{"300 Things I Hope", "Iain S. Thomas"}) || g[1] != (Guess{Title: "300 Things I Hope"}) {
		t.Errorf("author in brackets: %+v", g)
	}
	g = FromFilename("Emma (Barnes & Noble Classics Series).epub")
	if len(g) == 0 || g[0] != (Guess{Title: "Emma"}) {
		t.Errorf("a series in brackets is not an author: %+v", g)
	}
}
