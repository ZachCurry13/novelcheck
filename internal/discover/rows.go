package discover

import (
	"strings"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// The lists NovelCheck keeps. The Hardcover ones need someone's Hardcover
// token; Open Library fills in without it ("ol:classics" is always fetched).
const (
	listPopular    = "hc:popular"
	listNew        = "hc:new"
	listNonfiction = "hc:nonfiction"
	listTeen       = "hc:teen"
	listKids       = "hc:kids"
	listClassics   = "ol:classics"
	listTrending   = "ol:trending"
	listTeenOL     = "ol:young_adult_fiction"
	listKidsOL     = "ol:juvenile_fiction"
)

var hardcoverLists = []string{listPopular, listNew, listNonfiction, listTeen, listKids}

// thin is how few books make a teen or kids row worth topping up from Open Library.
const thin = 6

// Row is one strip on the Discover tab.
type Row struct {
	Key   string               `json:"key"`
	Icon  string               `json:"icon"`
	Title string               `json:"title"`
	Books []store.DiscoverBook `json:"books"`
}

type rowDef struct {
	key, icon, title string
	list             string
	fallback         string // fills in when the list has fewer than least books
	least            int
}

var rowDefs = []rowDef{
	{"popular", "🔥", "Popular now", listPopular, listTrending, 1},
	{"new", "🆕", "New and popular", listNew, "", 0},
	{"nonfiction", "📰", "Popular nonfiction", listNonfiction, "", 0},
	{"new_in_library", "📚", "New in your libraries", "", "", 0},
	{"family", "❤️", "Popular in the family", "", "", 0},
	{"teen", "🧑‍🎓", "Top teen books", listTeen, listTeenOL, thin},
	{"kids", "🧒", "Top kids' books", listKids, listKidsOL, thin},
	{"classics", "🏛️", "All-time classics", listClassics, "", 0},
}

// kidOrder puts the rows for a kid's age first: young kids and middle grade
// see kids' books first, teens see teen books first.
var kidOrder = map[int][]string{
	1: {"kids", "classics", "family", "new_in_library", "teen"},
	2: {"kids", "teen", "classics", "family", "new_in_library"},
	3: {"teen", "kids", "classics", "family", "new_in_library"},
	4: {"teen", "classics", "family", "new_in_library"},
}

const perRow = 20

// olFetch is how many books an Open Library list asks for: more than a row
// shows, because books the family already has are left out of the rows.
const olFetch = 60

// Compose builds the rows the viewer sees from the listed books and the
// family's own new and favorite books. Empty rows are left out. Discover is
// for finding books, so the outside lists leave out books the family already
// has unless withOwned; owned says how many listed books were left out.
func Compose(items, newInLibrary, family []store.DiscoverBook, u *store.User, withOwned bool) (rows []Row, owned int) {
	byList := map[string][]store.DiscoverBook{}
	ownedIDs := map[int64]bool{}
	for _, b := range items {
		if b.Owned && !withOwned {
			ownedIDs[b.ID] = true
			continue
		}
		byList[b.List] = append(byList[b.List], b)
	}
	books := map[string][]store.DiscoverBook{"new_in_library": newInLibrary, "family": family}
	for _, d := range rowDefs {
		if d.list == "" {
			continue
		}
		bs := byList[d.list]
		if len(bs) < d.least {
			bs = append(bs[:len(bs):len(bs)], byList[d.fallback]...)
		}
		books[d.key] = bs
	}
	for _, d := range ordered(u) {
		if bs := unique(books[d.key]); len(bs) > 0 {
			rows = append(rows, Row{Key: d.key, Icon: d.icon, Title: d.title, Books: bs})
		}
	}
	return rows, len(ownedIDs)
}

// ordered returns the row definitions in the order the viewer sees them.
func ordered(u *store.User) []rowDef {
	first := []string(nil)
	if u != nil && u.Role == store.RoleRestricted {
		first = kidOrder[u.AgeLevel]
	}
	var out []rowDef
	for _, k := range first {
		for _, d := range rowDefs {
			if d.key == k {
				out = append(out, d)
			}
		}
	}
	for _, d := range rowDefs {
		if !contains(first, d.key) {
			out = append(out, d)
		}
	}
	return out
}

// unique drops repeats (a book on two lists) and caps the row.
func unique(bs []store.DiscoverBook) []store.DiscoverBook {
	seen := map[int64]bool{}
	var out []store.DiscoverBook
	for _, b := range bs {
		if !seen[b.ID] && len(out) < perRow {
			seen[b.ID] = true
			out = append(out, b)
		}
	}
	return out
}

// FromHardcover reports whether any row shows Hardcover's books (to say where they come from).
func FromHardcover(rows []Row) bool {
	for _, r := range rows {
		for _, b := range r.Books {
			if strings.HasPrefix(b.List, "hc:") {
				return true
			}
		}
	}
	return false
}
