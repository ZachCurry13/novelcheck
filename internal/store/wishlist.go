package store

import (
	"errors"
	"strings"
)

// Wish is a book someone would like the family to get.
type Wish struct {
	ID         int64  `db:"id" json:"id"`
	UserID     int64  `db:"user_id" json:"-"`
	BookID     int64  `db:"book_id" json:"book_id"`
	Title      string `db:"title" json:"title"`
	Author     string `db:"author" json:"author"`
	SpiceLevel *int   `db:"spice_level" json:"spice_level"`
	Username   string `db:"username" json:"username"`
	Note       string `db:"note" json:"note"`
	Format     string `db:"format" json:"format"` // "" = the book itself; "audio" or "ebook" = that format of it
	Status     string `db:"status" json:"status"` // wanted | approved | acquired | declined
	DecidedBy  string `db:"decided_by" json:"decided_by"`
	CreatedAt  string `db:"created_at" json:"created_at"`
	UpdatedAt  string `db:"updated_at" json:"updated_at"`
}

// ErrAlreadyWished means the person already has this book on the wishlist.
var ErrAlreadyWished = errors.New("this book is already on your wishlist")

// ownedCond is true when the book (alias b) is in a real library, not only
// looked up with Check a book or listed in Discover.
// (A split box set's books count as owned through the box set's copies.)
const ownedCond = `EXISTS (SELECT 1 FROM catalog_books oc JOIN catalogs ocat ON ocat.id = oc.catalog_id
	WHERE (oc.book_id = b.id OR oc.book_id IN (SELECT obm.box_id FROM box_members obm WHERE obm.book_id = b.id)) AND ocat.name NOT IN ('` + LookedUpCatalog + `', '` + DiscoverCatalog + `', '` + EventsCatalog + `'))`

const wishCols = `w.id, w.user_id, w.book_id, b.title, b.author, b.spice_level, w.username, w.note, w.format, w.status, w.decided_by,
	w.created_at, w.updated_at`

// formatCond is true for a copy (alias cb) in the wished-for format.
var formatCond = map[string]string{
	"audio": "cb.format = 'audio'",
	"ebook": "cb.format NOT IN ('', 'list', 'paper', 'audio')",
}

// AddWish puts a book on the person's wishlist.
func (s *Store) AddWish(bookID int64, u *User, note string) error {
	return s.AddWishFormat(bookID, u, note, "")
}

// AddWishFormat wishes for a book the family has in one format but not the
// other: "audio" (the audiobook) or "ebook". "" is the book itself.
func (s *Store) AddWishFormat(bookID int64, u *User, note, format string) error {
	if _, ok := formatCond[format]; !ok && format != "" {
		return errors.New("format must be audio or ebook")
	}
	_, err := s.DB.Exec(`INSERT INTO wishlist (book_id, user_id, username, note, format) VALUES (?, ?, ?, ?, ?)`,
		bookID, u.ID, u.Username, strings.TrimSpace(note), format)
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return ErrAlreadyWished
	}
	return err
}

// RemoveWish takes a book off the person's wishlist (while it's still open).
func (s *Store) RemoveWish(bookID, userID int64) error { return s.RemoveWishFormat(bookID, userID, "") }

// RemoveWishFormat takes the wish for the book in that format off the list.
func (s *Store) RemoveWishFormat(bookID, userID int64, format string) error {
	_, err := s.DB.Exec(`DELETE FROM wishlist WHERE book_id = ? AND user_id = ? AND format = ? AND status IN ('wanted', 'approved')`, bookID, userID, format)
	return err
}

// MyWish is the person's open wish for a book, or nil.
func (s *Store) MyWish(bookID, userID int64) *Wish { return s.MyWishFormat(bookID, userID, "") }

// MyWishFormat is the person's open wish for the book in that format, or nil.
func (s *Store) MyWishFormat(bookID, userID int64, format string) *Wish {
	var w Wish
	if err := s.DB.Get(&w, `SELECT `+wishCols+` FROM wishlist w JOIN books b ON b.id = w.book_id
		WHERE w.book_id = ? AND w.user_id = ? AND w.format = ? AND w.status IN ('wanted', 'approved')`, bookID, userID, format); err != nil {
		return nil
	}
	return &w
}

// Wishes lists the wishlist, newest first: everyone's (for parents) or one
// person's. Books that have since arrived in a library are marked acquired.
func (s *Store) Wishes(userID int64, everyone bool) ([]Wish, error) {
	s.MarkAcquired()
	q := `SELECT ` + wishCols + ` FROM wishlist w JOIN books b ON b.id = w.book_id`
	args := []any{}
	if !everyone {
		q += ` WHERE w.user_id = ?`
		args = append(args, userID)
	}
	out := []Wish{}
	err := s.DB.Select(&out, q+` ORDER BY w.status NOT IN ('wanted', 'approved'), w.id DESC LIMIT 200`, args...)
	return out, err
}

// DecideWish approves ("to get"), declines, or marks a wish acquired.
func (s *Store) DecideWish(id int64, action, by string) (bool, error) {
	status := map[string]string{"approve": "approved", "decline": "declined", "acquired": "acquired"}[action]
	if status == "" {
		return false, errors.New("action must be approve, decline or acquired")
	}
	res, err := s.DB.Exec(`UPDATE wishlist SET status = ?, decided_by = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND status IN ('wanted', 'approved')`, status, by, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// PendingWishes counts wishes waiting for a parent's decision.
func (s *Store) PendingWishes() int {
	var n int
	_ = s.DB.Get(&n, `SELECT COUNT(*) FROM wishlist WHERE status = 'wanted'`)
	return n
}

// OwnedCond is ownedCond for other packages: the SQL test for "the book (alias b) is in a real library".
const OwnedCond = ownedCond

// MarkAcquired marks every open wish whose book has arrived in a real library (in the format asked for) as acquired, and tells
// OnWishAcquired about each one once. It runs when the wishlist is read and every few minutes, so the person is told soon.
func (s *Store) MarkAcquired() {
	const lib = `c.name NOT IN ('` + LookedUpCatalog + `', '` + DiscoverCatalog + `', '` + EventsCatalog + `')`
	type rule struct {
		where string
		args  []any
	}
	rules := []rule{{`w.format = '' AND w.book_id IN (SELECT b.id FROM books b WHERE ` + ownedCond + `)`, nil}}
	for f, cond := range formatCond {
		rules = append(rules, rule{`w.format = ? AND w.book_id IN (SELECT cb.book_id FROM catalog_books cb JOIN catalogs c ON c.id = cb.catalog_id WHERE ` + lib + ` AND ` + cond + `)`, []any{f}})
	}
	for _, r := range rules {
		var got []Wish
		if err := s.DB.Select(&got, `SELECT `+wishCols+` FROM wishlist w JOIN books b ON b.id = w.book_id WHERE w.status IN ('wanted', 'approved') AND `+r.where, r.args...); err != nil {
			continue
		}
		for _, w := range got {
			s.acquire(w)
		}
	}
	// A second look: the wish's book may be another record of the same book (a spelling the library keeps apart, as Cress and
	// "Cress (The Lunar Chronicles)"). If a record with the same title and author surname is in a real library in the wished-for
	// format, the wish is met. Wishes with no author are left to the exact match above.
	var open []Wish
	if err := s.DB.Select(&open, `SELECT `+wishCols+` FROM wishlist w JOIN books b ON b.id = w.book_id WHERE w.status IN ('wanted', 'approved')`); err != nil {
		return
	}
	for _, w := range open {
		if strings.TrimSpace(w.Author) == "" {
			continue
		}
		for id := range s.looseCandidates(w.Title, w.Author) {
			if id != w.BookID && s.ownedAs(id, w.Format) {
				s.acquire(w)
				break
			}
		}
	}
}

// acquire marks one open wish acquired and tells OnWishAcquired, once.
func (s *Store) acquire(w Wish) {
	res, err := s.DB.Exec(`UPDATE wishlist SET status = 'acquired', decided_by = 'in the library now', updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND status IN ('wanted', 'approved')`, w.ID)
	if err != nil {
		return
	}
	if n, _ := res.RowsAffected(); n > 0 && s.OnWishAcquired != nil {
		s.OnWishAcquired(w)
	}
}

// ownedAs reports whether the book is in a real library in the wished-for format ("" = any).
func (s *Store) ownedAs(bookID int64, format string) bool {
	var n int
	if format == "" {
		_ = s.DB.Get(&n, `SELECT COUNT(*) FROM books b WHERE b.id = ? AND `+ownedCond, bookID)
		return n > 0
	}
	cond, ok := formatCond[format]
	if !ok {
		return false
	}
	_ = s.DB.Get(&n, `SELECT COUNT(*) FROM catalog_books cb JOIN catalogs c ON c.id = cb.catalog_id
		WHERE cb.book_id = ? AND c.name NOT IN ('`+LookedUpCatalog+`', '`+DiscoverCatalog+`', '`+EventsCatalog+`') AND `+cond, bookID)
	return n > 0
}

// OpenEbookWishes are the wishes still waiting (not audiobooks) for books that are not in a library yet, oldest first.
func (s *Store) OpenEbookWishes() []Wish {
	out := []Wish{}
	_ = s.DB.Select(&out, `SELECT `+wishCols+` FROM wishlist w JOIN books b ON b.id = w.book_id
		WHERE w.status IN ('wanted', 'approved') AND w.format != 'audio' AND NOT `+ownedCond+` ORDER BY w.id LIMIT 100`)
	return out
}
