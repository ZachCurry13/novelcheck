package store

import "testing"

func TestByWords(t *testing.T) {
	library := newWordIndex([]wordBook{
		newWordBook(1, "The Glass Harbor", "Mara Ellison", "Tidewater Chronicles", 1),
		newWordBook(2, "The Salt Road", "Mara Ellison", "Tidewater Chronicles", 2),
		newWordBook(3, "The Lost Letters: The Lighthouse", "Mara Ellison", "Tidewater Chronicles: The Lost Letters", 3),
		newWordBook(4, "Harbor", "Tomas Reed", "", 0),
		newWordBook(5, "The Legend of Sigrún & Brand", "Ellison, Mara & Ida Voss", "", 0),
		newWordBook(6, "Quiet Water", "Ida Voss", "", 0),
		newWordBook(7, "Quiet Water", "Ida Voss", "", 0), // the same book twice in the library
		newWordBook(8, "North Wind", "Ida Voss", "", 0),
		newWordBook(9, "North Wind", "Tomas Reed", "", 0),
	})
	for _, c := range []struct {
		title, author string
		id, perhaps   int64
	}{
		{"Glass Harbor, The", "Mara Ellison (4006)", 1, 0},                                           // Calibre's own file names
		{"The Glass Harbor Book One Of The Tidewater Chronicles", "Mara Ellison", 1, 0},              // a store's title
		{"Mara Ellison", "The Glass Harbor", 1, 0},                                                   // the wrong way round
		{"Tidewater-Chronicles-2---The-Salt-Road-Enhanced-Edition", "", 2, 0},                        // no author, dashes
		{"Tidewater Chronicles 2", "Ellison, Mara (77)", 2, 0},                                       // only the series and number
		{"2", "Mara Ellison", 2, 0},                                                                  //
		{"The Salt Road The Tide", "M. Ellison", 2, 0},                                               // cut short
		{"The Lighthouse", "Mara Ellison", 3, 0},                                                     // without the series name in front
		{"The-Legend-of-Sigrn-and-Brand", "", 5, 0},                                                  // an accent lost
		{"The Salt Road LK3J5H6G7F8D9S0A1P2O3I4U5Y6T7R8E", "", 2, 0},                                 // Amazon's code
		{"The Salt Road -- Ellison, Mara -- Bergen, 2018 -- North Press -- 9780000000002", "", 2, 0}, // an archive's
		{"Quiet Water", "Ida Voss", 6, 0},
		{"North Wind", "", 0, 8},                                     // two books of that name
		{"The Glass Harbor Trilogy", "Mara Ellison", 0, 1},           // may be another book
		{"The Glass Harbor: The Lost Letters", "Mara Ellison", 0, 1}, // a spin-off
		{"Tidewater Chronicles 1-3", "Mara Ellison", 0, 0},
		{"Tidewater Chronicles 3", "Tomas Reed", 0, 0}, // someone else's
		{"The Glass Harbor", "Tomas Reed", 0, 0},
		{"The-Lighthouse", "", 0, 3}, // one word and no author
		{"A Dictionary of Everything", "", 0, 0},
		{"", "", 0, 0},
	} {
		if id, perhaps := byWords(library, c.title, c.author); id != c.id || perhaps != c.perhaps {
			t.Errorf("%q by %q = %d (perhaps %d), want %d (perhaps %d)", c.title, c.author, id, perhaps, c.id, c.perhaps)
		}
	}
}
