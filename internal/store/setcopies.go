package store

import (
	"slices"
	"strings"
)

// A book split out of a box set stands in no library itself. It is where the set is, in the set's formats, unless it has a file
// of its own: then only that one counts (Originals).

const ownFile = `EXISTS (SELECT 1 FROM catalog_books o WHERE o.book_id = b.id AND o.format NOT IN ('', 'list', 'paper'))`

// hasCopy is the condition for a book (b) with a copy (x) for which cond, a condition without arguments, holds.
func hasCopy(cond string) string {
	return `(EXISTS (SELECT 1 FROM catalog_books x WHERE x.book_id = b.id AND ` + cond + `)
		OR EXISTS (SELECT 1 FROM box_members bm JOIN catalog_books x ON x.book_id = bm.box_id WHERE bm.book_id = b.id AND ` + cond + ` AND NOT ` + ownFile + `))`
}

// placeInSets gives the listed books without a file of their own the formats and libraries of the split set they are in.
func (s *Store) placeInSets(books []Book) {
	at, ids := map[int64]*Book{}, []int64{}
	for i := range books {
		if f := books[i].Formats; f == "" || f == "PAPER" {
			at[books[i].ID], ids = &books[i], append(ids, books[i].ID)
		}
	}
	if len(ids) == 0 {
		return
	}
	var rows []struct {
		Book    int64  `db:"book_id"`
		Format  string `db:"format"`
		Library string `db:"name"`
	}
	_ = s.DB.Select(&rows, `SELECT DISTINCT bm.book_id, UPPER(cb.format) AS format, c.name FROM box_members bm JOIN catalog_books cb ON cb.book_id = bm.box_id
		JOIN catalogs c ON c.id = cb.catalog_id WHERE cb.format NOT IN ('', 'list') AND bm.book_id IN (`+idList(ids)+`) ORDER BY c.name, format`)
	add := func(list *string, sep, v string) {
		if have := strings.Split(*list, sep); *list == "" {
			*list = v
		} else if !slices.Contains(have, v) {
			*list += sep + v
		}
	}
	for _, r := range rows {
		add(&at[r.Book].Formats, ",", r.Format)
		add(&at[r.Book].Catalogs, ", ", r.Library)
	}
}
