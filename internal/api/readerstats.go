package api

import (
	"encoding/json"

	"github.com/zachcurry13/novelcheck/internal/store"
)

const maxStatHours = 60000 // about 7 years of every hour of the day

type statBook struct {
	Title       string   `json:"title"`
	Author      string   `json:"author"`
	BookID      *int64   `json:"book_id"`
	Pages       int      `json:"pages"`
	PrintPages  int      `json:"print_pages,omitempty"` // the printed length Hardcover has; Pages is what the e-reader counted, which depends on its font
	Percent     float64  `json:"percent"`
	ReadSeconds int64    `json:"read_seconds"`
	LastOpen    int64    `json:"last_open"`
	DoneAt      int64    `json:"done_at,omitempty"` // when it was finished, if its last hour of reading isn't the end
	DoneOn      string   `json:"done_on,omitempty"` // the same, when only the day is known (YYYY-MM-DD)
	Highlights  int      `json:"highlights"`
	Notes       int      `json:"notes"`
	Kind        string   `json:"kind,omitempty"` // fiction or nonfiction, when known
	Genres      []string `json:"genres,omitempty"`
	Spice       *int     `json:"spice,omitempty"` // pepper level (not for kids' accounts)
	Series      string   `json:"series,omitempty"`
	SeriesTotal int      `json:"series_total,omitempty"` // books in that series in the library
	Rating      float64  `json:"rating,omitempty"`       // the owner's own stars (their own page only)
}

// readingStatsFor is owner's reading for the Reading stats page, as viewer may
// see it: the books they've opened on any reader and their reading by the hour
// (UTC); the browser works out days, weeks and streaks in its own time zone. When viewer
// is someone else, only books viewer is allowed to see are included (kids'
// content rules apply), books that are not in the library (personal files) and
// highlights and notes are left out, and kids' accounts never see pepper levels.
func (s *Server) readingStatsFor(owner, viewer *store.User) map[string]any {
	own := owner.ID == viewer.ID
	books, hours := s.allReading(owner.ID)

	visible := make([]bool, len(books))
	var ids []int64
	for i, b := range books {
		switch {
		case own:
			visible[i] = true
		case b.BookID != nil:
			if _, err := s.Store.BookByID(*b.BookID, viewer); err == nil {
				visible[i] = true
			}
		}
		if visible[i] && b.BookID != nil {
			ids = append(ids, *b.BookID)
		}
	}
	briefs := s.Store.BookBriefs(ids)
	var ratings map[int64]float64
	if own {
		ratings = s.Store.RatingsFor(owner.ID, ids)
	}
	var seriesNames []string
	seenSeries := map[string]bool{}
	for _, br := range briefs {
		if br.Series != "" && !seenSeries[br.Series] {
			seenSeries[br.Series] = true
			seriesNames = append(seriesNames, br.Series)
		}
	}
	seriesTotals := s.Store.SeriesCounts(seriesNames)

	index := map[int64]int64{} // place in books -> place in outBooks
	outBooks := make([]statBook, 0, len(books))
	for i, b := range books {
		if !visible[i] {
			continue
		}
		index[int64(i)] = int64(len(outBooks))
		x := statBook{Title: b.Title, Author: b.Authors, BookID: b.BookID, Pages: b.Pages, Percent: b.Percent, ReadSeconds: b.ReadSeconds, LastOpen: b.LastOpen}
		if b.done != nil {
			x.DoneAt, x.DoneOn = b.done.at, b.done.on
		}
		if own { // highlights and notes are personal
			x.Highlights, x.Notes = b.Highlights, b.Notes
		}
		if b.BookID != nil {
			x.Rating = ratings[*b.BookID]
			if br, ok := briefs[*b.BookID]; ok {
				x.Kind, x.Genres, x.Series, x.SeriesTotal, x.PrintPages = br.Kind, br.GenreList(), br.Series, seriesTotals[br.Series], br.HCPages
				if x.Pages == 0 { // never opened in KOReader
					x.Pages = br.HCPages
				}
				if viewer.Role != store.RoleRestricted {
					x.Spice = br.Spice
				}
			}
		}
		outBooks = append(outBooks, x)
	}
	rows := make([][]int64, 0, len(hours)) // see allReading
	for _, h := range hours {
		if i, ok := index[h[1]]; ok {
			h[1] = i
			rows = append(rows, h)
		}
	}
	var synced int64
	if _, at := s.statsPath(owner.ID); !at.IsZero() {
		synced = at.Unix()
	}
	out := map[string]any{"books": outBooks, "hours": rows, "synced_at": synced}
	if own {
		if hr := s.Store.HardcoverFinished(owner.ID); len(hr) > 0 {
			out["hardcover_read"] = hr // finished elsewhere (paper, audio): Wrapped counts them too
		}
		if un := s.Store.ImportedUndated(owner.ID); len(un) > 0 {
			out["imported_undated"] = un // on a list's "read" shelf with no day: Reading stats asks for one
		}
		if ir := s.Store.ReadOnADay(owner.ID); len(ir) > 0 {
			out["imported_read"] = s.withBriefs(ir) // every book of the library they have read; the page adds those without reading time
		}
		if g := s.Store.HardcoverGoals(owner.ID); g != "" {
			out["hardcover_goals"] = json.RawMessage(g)
		}
	}
	return out
}

// elsewhereRead is a book finished somewhere other than KOReader, with what the library knows about it.
type elsewhereRead struct {
	store.ImportedRead
	Kind   string   `json:"kind,omitempty"`
	Genres []string `json:"genres,omitempty"`
	Series string   `json:"series,omitempty"`
}

// withBriefs adds each book's kind, genres and series, so trophies and awards can count it like any other.
func (s *Server) withBriefs(list []store.ImportedRead) []elsewhereRead {
	var ids []int64
	for _, h := range list {
		if h.BookID != nil {
			ids = append(ids, *h.BookID)
		}
	}
	briefs := s.Store.BookBriefs(ids)
	out := make([]elsewhereRead, 0, len(list))
	for _, h := range list {
		e := elsewhereRead{ImportedRead: h}
		if h.BookID != nil {
			if br, ok := briefs[*h.BookID]; ok {
				e.Kind, e.Genres, e.Series = br.Kind, br.GenreList(), br.Series
			}
		}
		out = append(out, e)
	}
	return out
}
