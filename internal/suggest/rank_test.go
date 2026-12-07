package suggest

import (
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
)

func book(id int64, title, author, series string, idx float64, desc string) store.SuggestBook {
	return store.SuggestBook{ID: id, Title: title, Author: author, Series: series, SeriesIndex: idx, Description: desc, Spice: 1}
}

var pool = []store.SuggestBook{
	book(1, "Men at Arms", "Terry Pratchett", "Discworld", 9, "The city watch of Ankh-Morpork hunts a killer with a strange weapon."),
	book(2, "Eric", "Terry Pratchett", "Discworld", 10, "A demonologist summons a wizard by mistake."),
	book(3, "Good Omens", "Terry Pratchett & Neil Gaiman", "", 0, "An angel and a demon try to stop the apocalypse."),
	book(4, "Dragonflight", "Anne McCaffrey", "", 0, "Riders bond with telepathic dragons to fight the deadly thread falling on Pern."),
	book(5, "Pride and Prejudice", "Jane Austen", "", 0, "Elizabeth Bennet and Mr Darcy in regency England."),
}

func signal(b store.SuggestBook, w float64) store.SuggestSignal {
	return store.SuggestSignal{SuggestBook: b, Weight: w}
}

func TestRank(t *testing.T) {
	signals := []store.SuggestSignal{
		signal(book(10, "Guards! Guards!", "Terry Pratchett", "Discworld", 8, "The night watch of Ankh-Morpork faces a dragon."), 3),
		signal(book(11, "Dragon Rider", "Cornelia Funke", "", 0, "A young silver dragon and his riders search for the rim of heaven, where dragons live safe."), 2),
	}
	picks := Rank(pool, signals, nil, 10)
	reasons := map[string]string{}
	for _, p := range picks {
		reasons[p.Book.Title] = p.Reason
	}
	if len(picks) == 0 || picks[0].Book.Title != "Men at Arms" || reasons["Men at Arms"] != "Next in Discworld after Guards! Guards!" {
		t.Fatalf("the next book in the series comes first: %+v", picks)
	}
	if _, ok := reasons["Eric"]; ok {
		t.Fatal("one book per series at a time")
	}
	if reasons["Good Omens"] != "More by Terry Pratchett" || reasons["Dragonflight"] != "Like Dragon Rider" {
		t.Fatalf("author and description matches: %v", reasons)
	}
	if _, ok := reasons["Pride and Prejudice"]; ok {
		t.Fatal("unrelated books aren't suggested")
	}

	// A 👎 on another dragon book by the same author pushes Dragonflight out.
	down := append(signals, signal(book(0, "Dragonsong", "Anne McCaffrey", "", 0, "dragons of Pern"), -1))
	for _, p := range Rank(pool, down, nil, 10) {
		if p.Book.Title == "Dragonflight" {
			t.Fatalf("similar to a 👎: %+v", p)
		}
	}
}

func TestRankWithNothingToGoOn(t *testing.T) {
	picks := Rank(pool, nil, map[int64]int{5: 2}, 10)
	if len(picks) != 1 || picks[0].Book.Title != "Pride and Prejudice" || picks[0].Reason != "Popular in your family" {
		t.Fatalf("family favorites: %+v", picks)
	}
	if len(Rank(pool, nil, nil, 10)) != 0 {
		t.Fatal("nothing to suggest yet")
	}
}

func titles(picks []Pick) map[string]string {
	out := map[string]string{}
	for _, p := range picks {
		out[p.Book.Title] = p.Reason
	}
	return out
}

func TestDislikeReasons(t *testing.T) {
	guards := signal(book(10, "Guards! Guards!", "Terry Pratchett", "Discworld", 8, "The night watch of Ankh-Morpork faces a dragon."), 3)
	down := func(b store.SuggestBook, reason string) store.SuggestSignal {
		s := signal(b, -1)
		s.Reason, s.Status = reason, "down"
		return s
	}
	// "Already read it" is reading history: the series moves on past it.
	read := signal(pool[0], 1.5) // Men at Arms, #9
	read.Status, read.Reason = "read", "read"
	if got := titles(Rank(pool[1:], []store.SuggestSignal{guards, read}, nil, 10)); got["Eric"] != "Next in Discworld after Men at Arms" {
		t.Fatalf("after a book already read: %v", got)
	}

	// "Not my kind of story" drops books described alike, not the whole author.
	dragons := signal(book(11, "Dragon Rider", "Cornelia Funke", "", 0, "A young silver dragon and his riders search for the rim of heaven, where dragons live safe."), 2)
	story := down(book(0, "Dragonsdawn", "Someone Else", "", 0, "Telepathic dragons and their riders fight the thread falling on Pern."), "story")
	if got := titles(Rank(pool, []store.SuggestSignal{guards, dragons, story}, nil, 10)); got["Dragonflight"] != "" || got["Men at Arms"] == "" {
		t.Fatalf("not my kind of story: %v", got)
	}

	// "Too spicy" drops books at that pepper level or higher.
	hot := book(6, "Night Watch", "Terry Pratchett", "Discworld", 29, "The watch again.")
	hot.Spice = 4
	spicy := down(book(0, "Something Steamy", "Anyone", "", 0, "x"), "spicy")
	spicy.Spice = 3
	if got := titles(Rank([]store.SuggestBook{hot}, []store.SuggestSignal{guards, spicy}, nil, 10)); len(got) != 0 {
		t.Fatalf("too spicy: %v", got)
	}

	// "Not this author" and "Not this series".
	author := down(book(0, "Coraline", "Neil Gaiman", "", 0, "x"), "author")
	omens := book(7, "Neverwhere", "Neil Gaiman", "", 0, "A night watch of London below.")
	if got := titles(Rank([]store.SuggestBook{omens}, []store.SuggestSignal{guards, author}, nil, 10)); len(got) != 0 {
		t.Fatalf("not this author: %v", got)
	}
	series := down(book(0, "Mort", "Terry Pratchett", "Discworld", 4, "x"), "series")
	if got := titles(Rank(pool[:2], []store.SuggestSignal{guards, series}, nil, 10)); len(got) != 0 {
		t.Fatalf("not this series: %v", got)
	}
}

func TestSample(t *testing.T) {
	for i := 0; i < 20; i++ { // shuffled, so try a few times
		got := Sample(pool, nil, map[int64]bool{5: true}, 3)
		if len(got) != 3 || got[0].SeriesIndex > 1 {
			t.Fatalf("a first-in-series or stand-alone book first, then filled up: %+v", got)
		}
		for _, b := range got {
			if b.ID == 5 {
				t.Fatal("books on screen are left out")
			}
		}
	}
	if all := Sample(pool, nil, nil, 20); len(all) != len(pool) {
		t.Fatalf("a small library shows everything: %d", len(all))
	}
}

// A book finished in a few days pulls its look-alikes up and says so; a book far spicier than the reader usually
// finishes drops.
func TestQuickFinishesAndUsualSpice(t *testing.T) {
	sig := func(id int64, title, desc string, spice int) store.SuggestSignal {
		return store.SuggestSignal{SuggestBook: store.SuggestBook{ID: id, Title: title, Description: desc, Spice: spice}, Weight: 3, Status: "finished"}
	}
	signals := []store.SuggestSignal{
		sig(1, "Red Rising", "rebellion mars colony warrior caste uprising", 1),
		sig(2, "Slow Tea", "gardening tea leaves quiet porch afternoon", 1),
		sig(3, "A", "x", 0), sig(4, "B", "y", 1), sig(5, "C", "z", 1),
	}
	Quick(signals, map[int64]int{1: 4, 2: 40})
	if signals[0].Weight != 4.5 || signals[0].Days != 4 || signals[1].Weight != 3 {
		t.Fatalf("quick finishes weigh more: %+v %+v", signals[0], signals[1])
	}
	pool := []store.SuggestBook{
		{ID: 10, Title: "Mars Revolt", Description: "rebellion on a mars colony, a warrior caste uprising", Spice: 1},
		{ID: 11, Title: "Mars Heat", Description: "rebellion on a mars colony, a warrior caste uprising", Spice: 4},
	}
	picks := Rank(pool, signals, nil, 5)
	if len(picks) == 0 || picks[0].Book.ID != 10 || picks[0].Reason != "Like Red Rising, which you finished in 4 days" {
		t.Fatalf("picks: %+v", picks)
	}
	if len(picks) > 1 && picks[1].Score >= picks[0].Score*0.7 {
		t.Fatalf("the far spicier twin drops: %+v", picks)
	}
}
