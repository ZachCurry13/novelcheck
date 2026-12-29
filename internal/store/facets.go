package store

// Browsing the library by author, series, genre and fiction/nonfiction, and
// the choices (with counts) the filters offer.

import (
	"sort"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/genres"
)

// browseConds adds the author, series, genre and fiction/nonfiction filters.
func browseConds(f BookFilter, where []string, args []any) ([]string, []any) {
	if a := strings.TrimSpace(f.Author); a != "" {
		where = append(where, "b.author LIKE ?")
		args = append(args, "%"+a+"%")
	}
	if s := strings.TrimSpace(f.Series); s != "" {
		where = append(where, "b.series LIKE ?")
		args = append(args, "%"+s+"%")
	}
	if n := strings.TrimSpace(f.Narrator); n != "" {
		where = append(where, "b.narrator LIKE ?")
		args = append(args, "%"+n+"%")
	}
	if f.MinHours > 0 {
		where = append(where, "b.duration_sec >= ?")
		args = append(args, int(f.MinHours*3600))
	}
	if f.MaxHours > 0 {
		where = append(where, "b.duration_sec > 0 AND b.duration_sec <= ?")
		args = append(args, int(f.MaxHours*3600))
	}
	var anyGenre []string // one genre, or any of several ticked ("fantasy,romance")
	for _, g := range strings.Split(f.Genre, ",") {
		if g = strings.TrimSpace(g); genres.Valid(g) {
			anyGenre = append(anyGenre, "b.genres LIKE ?")
			args = append(args, "%,"+g+",%")
		}
	}
	if len(anyGenre) > 0 {
		where = append(where, "("+strings.Join(anyGenre, " OR ")+")")
	}
	switch f.Kind {
	case "fiction", "nonfiction":
		where = append(where, "b.kind = ?")
		args = append(args, f.Kind)
	case "unknown":
		where = append(where, "b.kind = ''")
	}
	return where, args
}

// Facet is one choice in a filter, with how many books it has.
type Facet struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

// Facets are the author, series, genre and fiction/nonfiction choices for
// the books viewer may see, most books first (genres in their usual order).
type Facets struct {
	Genres    []Facet  `json:"genres"`
	Kinds     []Facet  `json:"kinds"`
	Authors   []string `json:"authors"`
	Series    []string `json:"series"`
	Narrators []string `json:"narrators"`
}

func (s *Store) Facets(viewer *User) (Facets, error) {
	where, args := visibilityClause(viewer)
	var rows []struct {
		Author   string `db:"author"`
		Series   string `db:"series"`
		Genres   string `db:"genres"`
		Kind     string `db:"kind"`
		Narrator string `db:"narrator"`
	}
	if err := s.DB.Select(&rows, `SELECT b.author, b.series, b.genres, b.kind, b.narrator FROM books b
		WHERE `+ownedCond+where, args...); err != nil {
		return Facets{}, err
	}
	genreN, kindN, authorN, seriesN, narrN := map[string]int{}, map[string]int{}, map[string]int{}, map[string]int{}, map[string]int{}
	for _, r := range rows {
		for _, g := range genres.Split(r.Genres) {
			genreN[g]++
		}
		kindN[r.Kind]++
		for _, a := range strings.Split(r.Author, " & ") {
			if a = strings.TrimSpace(a); a != "" {
				authorN[a]++
			}
		}
		if r.Series != "" {
			seriesN[r.Series]++
		}
		for _, n := range strings.Split(r.Narrator, ",") {
			if n = strings.TrimSpace(n); n != "" {
				narrN[n]++
			}
		}
	}
	var f Facets
	for _, g := range genres.All {
		if n := genreN[g.Key]; n > 0 {
			f.Genres = append(f.Genres, Facet{g.Key, g.Label, n})
		}
	}
	f.Kinds = []Facet{{"fiction", "Fiction", kindN["fiction"]}, {"nonfiction", "Nonfiction", kindN["nonfiction"]}, {"unknown", "Not sorted yet", kindN[""]}}
	f.Authors, f.Series, f.Narrators = byCount(authorN, 3000), byCount(seriesN, 3000), byCount(narrN, 1500)
	return f, nil
}

// byCount lists names, most books first, then alphabetically.
func byCount(m map[string]int, limit int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool {
		if m[out[i]] != m[out[j]] {
			return m[out[i]] > m[out[j]]
		}
		return out[i] < out[j]
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// GenreBook is a book the AI is asked to put in categories.
type GenreBook struct {
	ID          int64  `db:"id"`
	Title       string `db:"title"`
	Author      string `db:"author"`
	Description string `db:"description"`
}

// ownedNoGenre: library books with no categories from Calibre's tags or the AI yet.
const ownedNoGenre = `b.genre_source = '' AND ` + ownedCond

// MissingGenres returns up to n library books without categories.
func (s *Store) MissingGenres(n int) ([]GenreBook, error) {
	out := []GenreBook{}
	err := s.DB.Select(&out, `SELECT b.id, b.title, b.author,
		CASE WHEN b.description != '' THEN b.description ELSE b.blurb END AS description
		FROM books b WHERE `+ownedNoGenre+` ORDER BY b.id LIMIT ?`, n)
	return out, err
}

// CountMissingGenres is how many library books have no categories.
func (s *Store) CountMissingGenres() int {
	var n int
	_ = s.DB.Get(&n, `SELECT COUNT(*) FROM books b WHERE `+ownedNoGenre)
	return n
}

// SetAIGenres saves the AI's categories for a book (never over Calibre's or
// Hardcover's). Empty keys still mark the book as done.
func (s *Store) SetAIGenres(id int64, keys []string, kind string) error {
	_, err := s.DB.Exec(`UPDATE books SET genres = ?, kind = CASE WHEN ? != '' THEN ? ELSE kind END, genre_source = 'ai'
		WHERE id = ? AND genre_source NOT IN ('calibre', 'hardcover')`, genres.Join(keys), kind, kind, id)
	return err
}

// SetHCGenres keeps the categories Hardcover's readers give a book: they count beside Calibre's and take the place of the AI's
// guess. False: none of the tags is a category, and nothing changes.
func (s *Store) SetHCGenres(id int64, tags []string) bool {
	keys, kind := genres.FromReaders(tags)
	if len(keys) == 0 {
		return false
	}
	var was struct {
		Genres string `db:"genres"`
		Source string `db:"genre_source"`
	}
	_ = s.DB.Get(&was, `SELECT genres, genre_source FROM books WHERE id = ?`, id)
	all := keys
	if was.Source == "calibre" {
		all = genres.Merge(genres.Split(was.Genres), keys)
	}
	_, _ = s.DB.Exec(`UPDATE books SET hc_genres = ?, genres = ?, kind = CASE WHEN ? != '' AND (kind = '' OR genre_source != 'calibre') THEN ? ELSE kind END,
		genre_source = CASE genre_source WHEN 'calibre' THEN 'calibre' ELSE 'hardcover' END WHERE id = ?`, genres.Join(keys), genres.Join(all), kind, kind, id)
	return true
}
