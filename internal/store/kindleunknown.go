package store

import "github.com/zachcurry13/novelcheck/internal/titles"

// KindleUnknown is a book file from an e-reader's backup that the library doesn't have.
type KindleUnknown struct {
	ID       int64  `db:"id" json:"id"`
	UserID   int64  `db:"user_id" json:"-"`
	Person   string `db:"username" json:"person"`
	Device   string `db:"device" json:"device"`
	Path     string `db:"path" json:"path"`
	Filename string `db:"filename" json:"filename"`
	Title    string `db:"title" json:"title"`
	Author   string `db:"author" json:"author"`
	Size     int64  `db:"size" json:"size"`
	Adding   int    `db:"adding" json:"adding"` // it goes into Calibre: AddingItself or AddingChosen
	Why      string `db:"why" json:"why"`       // why it waits for a person
}

// How a file comes to be added to Calibre.
const (
	AddingItself = 1
	AddingChosen = 2 // an admin ticked it
)

const unknownSQL = `SELECT k.id, k.user_id, u.username, k.device, k.path, k.filename, k.title, k.author, k.size, k.adding, k.why
	FROM kindle_unknown k JOIN users u ON u.id = k.user_id `

// NoteKindleUnknown keeps a file (once per path), with the reading of its name that looks most like a title and author. adding
// marks it to go into Calibre by itself; else it waits for an admin, with the reason.
func (s *Store) NoteKindleUnknown(userID int64, device, rel, filename string, size int64, adding int, why string) {
	title, author := "", ""
	if gs := titles.FromFilename(filename); len(gs) > 0 {
		title, author = TidyBookTitle(gs[0].Title), calibreNumber.ReplaceAllString(gs[0].Author, "")
	}
	_, _ = s.DB.Exec(`INSERT INTO kindle_unknown (user_id, device, path, filename, title, author, size, adding, why) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(user_id, path) DO UPDATE SET device = excluded.device, size = excluded.size, adding = MAX(adding, excluded.adding), why = excluded.why`,
		userID, device, rel, filename, title, author, size, adding, why)
}

// KindleUnknowns lists everyone's files that wait for an admin or for Calibre.
func (s *Store) KindleUnknowns() []KindleUnknown {
	out := []KindleUnknown{}
	_ = s.DB.Select(&out, unknownSQL+`ORDER BY k.title COLLATE NOCASE LIMIT 2000`)
	return out
}

// KindleUnknownsToAdd are the files that are to go into Calibre, the oldest first.
func (s *Store) KindleUnknownsToAdd() []KindleUnknown {
	var out []KindleUnknown
	_ = s.DB.Select(&out, unknownSQL+`WHERE k.adding > 0 ORDER BY k.id LIMIT 200`)
	return out
}

// KindleUnknown is one of the files.
func (s *Store) KindleUnknown(id int64) (KindleUnknown, bool) {
	var k KindleUnknown
	err := s.DB.Get(&k, unknownSQL+`WHERE k.id = ?`, id)
	return k, err == nil
}

// MarkKindleUnknown has a file added to Calibre (adding), or wait for an admin with the reason.
func (s *Store) MarkKindleUnknown(id int64, adding int, why string) {
	_, _ = s.DB.Exec(`UPDATE kindle_unknown SET adding = ?, why = ? WHERE id = ?`, adding, why, id)
}

// DropKindleUnknown takes a file off the list.
func (s *Store) DropKindleUnknown(id int64) {
	_, _ = s.DB.Exec(`DELETE FROM kindle_unknown WHERE id = ?`, id)
}
