package store

// Series: the family's books grouped by the series Calibre gives them, in
// order, with what the viewer has read and what comes next.

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"
)

// SeriesSummary is one series as someone sees it.
type SeriesSummary struct {
	Name    string   `db:"name" json:"name"`
	Books   int      `db:"books" json:"books"`
	Read    int      `db:"read" json:"read"`       // the viewer finished them
	Reading int      `db:"reading" json:"reading"` // the viewer is reading them
	Top     float64  `db:"top" json:"top"`         // the highest number the family has
	IDs     string   `db:"ids" json:"-"`
	Covers  []int64  `json:"covers"`         // the first few books' ids, for covers
	With    []string `json:"with,omitempty"` // the other series that belong to it (seriesorder.go), which are counted in
}

// SeriesBook is a book of a series with where the viewer is with it.
type SeriesBook struct {
	Book
	MyStatus  string `db:"my_status" json:"my_status"`   // "", queued, reading or finished
	Published string `db:"published" json:"published"`   // the day it came out ("" = unknown): Calibre's, and from SeriesBooks on the best one known
	Released  string `db:"released" json:"-"`            // … by Hardcover
	Side      string `db:"-" json:"-"`                   // the series that has it when it isn't the main one of the list ("The Lost Logs")
	Named     string `db:"-" json:"-"`                   // what its number is of, in a list of more than one series
	Place     string `db:"-" json:"place"`               // "Book 4" or "#4.5", and "Tidewater #4" or "The Lost Logs #2" in a list of more than one series
	Order     string `db:"-" json:"order"`               // its number in the list: "4", and "4.1" for a novella after that (see counter)
	Also      string `db:"-" json:"also,omitempty"`      // its place, when that number doesn't say it
	Nth       int    `db:"-" json:"-"`                   // the how manieth to read it is, those the family doesn't have counted
	Short     string `db:"-" json:"short,omitempty"`     // see ShortTitle
	Owned     bool   `db:"owned" json:"owned"`           // in one of the family's libraries; false: only looked up
	Missing   string `db:"-" json:"missing,omitempty"`   // then what is said of it: it isn't here, or when it comes out
	Asked     bool   `db:"asked" json:"asked,omitempty"` // the viewer has asked for it
}

// seriesWhere is the series' books the family has that the viewer may see.
func seriesWhere(u *User) (string, []any) {
	vis, args := visibilityClause(u)
	return ` AND NOT ` + splitBoxCond + ` AND ` + ownedCond + vis, args
}

// SeriesList returns every series the viewer can see, by name; those that belong together are one.
func (s *Store) SeriesList(u *User) ([]SeriesSummary, error) {
	where, args := seriesWhere(u)
	uid := viewerID(u)
	out := []SeriesSummary{}
	err := s.DB.Select(&out, `SELECT MIN(b.series) AS name, COUNT(*) AS books,
		SUM(`+haveRead+`) AS read,
		SUM(EXISTS (SELECT 1 FROM queue_items q WHERE q.book_id = b.id AND q.user_id = ? AND q.status = 'reading')) AS reading,
		MAX(b.series_index) AS top, GROUP_CONCAT(b.id) AS ids
		FROM (SELECT b.* FROM books b WHERE b.series != ''`+where+` ORDER BY b.series_index, b.id) b
		GROUP BY LOWER(b.series) ORDER BY sort_title(MIN(b.series))`, append([]any{uid, uid}, args...)...)
	for i := range out {
		for _, f := range strings.Split(out[i].IDs, ",") {
			if id, err := strconv.ParseInt(f, 10, 64); err == nil && len(out[i].Covers) < 3 {
				out[i].Covers = append(out[i].Covers, id)
			}
		}
		if out[i].Covers == nil {
			out[i].Covers = []int64{}
		}
	}
	return s.joinFamilies(out), err
}

func (s *Store) joinFamilies(list []SeriesSummary) []SeriesSummary {
	byName := map[string]*SeriesSummary{}
	for i := range list {
		byName[strings.ToLower(list[i].Name)] = &list[i]
	}
	families, out := s.seriesFamilies(), []SeriesSummary{}
	done := map[*[]string]bool{}
	for _, x := range list {
		names := families[strings.ToLower(x.Name)]
		if names == nil || len(*names) == 1 {
			out = append(out, x)
			continue
		}
		if done[names] {
			continue
		}
		done[names] = true
		var one SeriesSummary
		for _, n := range *names {
			switch o := byName[strings.ToLower(n)]; {
			case o == nil: // nothing of it that the viewer can see
			case one.Name == "":
				one = *o
			default:
				one.Books, one.Read, one.Reading = one.Books+o.Books, one.Read+o.Read, one.Reading+o.Reading
				if side := sideOf(one.Name, o.Name); side != "" {
					one.With = append(one.With, side)
				}
			}
		}
		out = append(out, one)
	}
	return out
}

// SeriesBooks returns a series' books in order, with the viewer's status: the books the family has, and the
// ones filled in from a series lookup (looked-up books, not in a library, that can be requested or borrowed). A book that only
// such a list has in this series (SettleSeries) stands where the list has it.
func (s *Store) SeriesBooks(name string, u *User) ([]SeriesBook, error) {
	where, args := seriesWhere(u)
	where = strings.Replace(where, " AND "+ownedCond, " AND ("+ownedCond+" OR EXISTS (SELECT 1 FROM catalog_books lk JOIN catalogs lc ON lc.id = lk.catalog_id WHERE lk.book_id = b.id AND lc.name = '"+LookedUpCatalog+"'))", 1)
	name = strings.TrimSpace(name)
	out := []SeriesBook{}
	err := s.DB.Select(&out, `SELECT `+bookCols+derivedCols+`, '' AS catalogs, b.hc_released AS released, b.published, `+ownedCond+` AS owned,
		EXISTS (SELECT 1 FROM wishlist w WHERE w.book_id = b.id AND w.user_id = ? AND w.format != 'audio' AND w.status IN ('wanted', 'approved')) AS asked,
		COALESCE((SELECT IIF(q.status != 'reading' AND `+haveRead+`, 'finished', q.status) FROM queue_items q WHERE q.book_id = b.id AND q.user_id = ?),
			IIF(`+haveRead+`, 'finished', '')) AS my_status
		FROM books b WHERE (b.series != '' AND LOWER(b.series) = LOWER(?) OR b.id IN (SELECT book_id FROM series_places WHERE series = ?))`+where+` ORDER BY sort_title(b.title)`,
		append([]any{viewerID(u), viewerID(u), viewerID(u), viewerID(u), name, name}, args...)...)
	placed := s.placesIn(name)
	for i := range out {
		b := &out[i]
		b.Published = dayOut(b.Released, b.Published)
		if at, ok := placed[b.ID]; ok {
			b.Series, b.SeriesIndex = name, at
		}
	}
	slices.SortStableFunc(out, func(a, b SeriesBook) int { // those without a number last
		if (a.SeriesIndex == 0) != (b.SeriesIndex == 0) {
			return cmp.Compare(b.SeriesIndex, a.SeriesIndex)
		}
		return cmp.Compare(a.SeriesIndex, b.SeriesIndex)
	})
	return out, err
}

// NextInSeries is the book to read next: the first unread one after the furthest the viewer has finished or is reading, or the
// first book if they haven't started. 0 when there's none.
func NextInSeries(books []SeriesBook) int64 {
	after := -1
	for i, b := range books {
		if b.MyStatus == "finished" || b.MyStatus == "reading" {
			after = i
		}
	}
	return NextAfter(books, after)
}

// NextAfter is the first unread book after one of the list (its index, -1 for the start); 0 when there's none. One the family
// doesn't have counts like any other, as it can be asked for. Only someone who has passed over the novellas so far (a series of
// their own, or "#2.5") isn't sent to the next of them.
func NextAfter(books []SeriesBook, after int) int64 {
	type kind struct {
		series string
		half   bool
	}
	of := func(b SeriesBook) kind { return kind{b.Series, b.SeriesIndex != math.Trunc(b.SeriesIndex)} }
	passed, begun := map[kind]bool{}, map[kind]bool{}
	for i, b := range books {
		if b.MyStatus != "" {
			begun[of(b)] = true
		} else if i <= after {
			passed[of(b)] = true
		}
	}
	for _, b := range books[after+1:] {
		if k := of(b); b.MyStatus != "finished" && (begun[k] || !passed[k]) {
			return b.ID
		}
	}
	return 0
}
