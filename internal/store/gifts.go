package store

import (
	"errors"
	"strings"
	"time"
)

// GiftIdea is one book on someone's gift list. Buyer is only filled in for people other than the one it is for.
type GiftIdea struct {
	ID       int64  `db:"id" json:"id"`
	ForUser  int64  `db:"for_user" json:"for_user"`
	ForName  string `db:"for_name" json:"for_name"`
	BookID   *int64 `db:"book_id" json:"book_id"`
	Title    string `db:"title" json:"title"`
	Author   string `db:"author" json:"author"`
	Note     string `db:"note" json:"note"`
	Buyer    *int64 `db:"buyer" json:"-"`
	Bought   bool   `db:"-" json:"bought"`      // someone is buying it (never shown to the person it is for)
	BuyingIt bool   `db:"-" json:"buying_it"`   // the viewer is the one buying it
	Spice    *int   `db:"-" json:"spice"`       // the book's peppers, when NovelCheck rated it
	Above    bool   `db:"-" json:"above_limit"` // above the spice level the person it's for chose (never shown to them)
}

// ErrGift means the gift idea isn't there or isn't this person's to change.
var ErrGift = errors.New("no such gift idea")

// AddGiftIdea puts a book on someone's own gift list.
func (s *Store) AddGiftIdea(userID int64, bookID *int64, title, author, note string) (int64, error) {
	title, author, note = strings.TrimSpace(title), strings.TrimSpace(author), strings.TrimSpace(note)
	if title == "" || len(title) > 300 || len(author) > 200 || len(note) > 300 {
		return 0, errors.New("a gift idea needs a title (and short words)")
	}
	res, err := s.DB.Exec(`INSERT INTO gift_ideas (for_user, book_id, title, author, note, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		userID, bookID, title, author, note, time.Now().Unix())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// RemoveGiftIdea takes a book off the viewer's own list.
func (s *Store) RemoveGiftIdea(userID, id int64) error {
	res, err := s.DB.Exec(`DELETE FROM gift_ideas WHERE id = ? AND for_user = ?`, id, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrGift
	}
	return nil
}

// SetGiftBuyer marks (buy = true) or unmarks a gift as being bought by the viewer. Nobody buys their own gift, and a
// gift someone else is already buying stays theirs.
func (s *Store) SetGiftBuyer(viewer, id int64, buy bool) error {
	q := `UPDATE gift_ideas SET buyer = ? WHERE id = ? AND for_user != ? AND buyer IS NULL`
	args := []any{viewer, id, viewer}
	if !buy {
		q, args = `UPDATE gift_ideas SET buyer = NULL WHERE id = ? AND buyer = ?`, []any{id, viewer}
	}
	res, err := s.DB.Exec(q, args...)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrGift
	}
	return nil
}

// GiftIdeas lists every family member's gift list as the viewer may see it: on their own list, nothing about buying;
// on others', whether someone is buying and whether it is them. Friends' accounts have no lists.
func (s *Store) GiftIdeas(viewer int64) ([]GiftIdea, error) {
	var out []GiftIdea
	err := s.DB.Select(&out, `SELECT g.id, g.for_user, u.username AS for_name, g.book_id, g.title, g.author, g.note, g.buyer
		FROM gift_ideas g JOIN users u ON u.id = g.for_user WHERE u.role != ?
		ORDER BY g.for_user = ? DESC, u.username COLLATE NOCASE, g.created_at DESC`, RoleFriend, viewer)
	for i := range out {
		if out[i].ForUser != viewer && out[i].Buyer != nil {
			out[i].Bought, out[i].BuyingIt = true, *out[i].Buyer == viewer
		}
	}
	return out, err
}
