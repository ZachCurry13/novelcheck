package calibre_test

import (
	"path/filepath"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/zachcurry13/novelcheck/internal/calibre"
	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Calibre has a book twice: a copy added later says it stands elsewhere in the series and spells it another way. The first entry
// counts, the copy fills in what that doesn't say, and it takes over when the first one is gone.
func TestTheFirstOfTwoEntriesCounts(t *testing.T) {
	lib := makeLibrary(t)
	cdb, err := sqlx.Open("sqlite", filepath.Join(lib, "metadata.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer cdb.Close()
	cdb.MustExec(`ALTER TABLE books ADD COLUMN series_index REAL NOT NULL DEFAULT 1.0;
		ALTER TABLE books ADD COLUMN pubdate TIMESTAMP;
		CREATE TABLE series (id INTEGER PRIMARY KEY, name TEXT);
		CREATE TABLE books_series_link (id INTEGER PRIMARY KEY, book INTEGER, series INTEGER);
		CREATE TABLE tags (id INTEGER PRIMARY KEY, name TEXT);
		CREATE TABLE books_tags_link (id INTEGER PRIMARY KEY, book INTEGER, tag INTEGER);
		INSERT INTO series VALUES (1, 'Tidewater: The Lost Logs'), (2, 'Tidewater');
		INSERT INTO tags VALUES (1, 'Fantasy');
		INSERT INTO authors VALUES (9, 'Mara Ellison');
		INSERT INTO books (id, title, path, series_index, pubdate) VALUES (10, 'The Lantern (Tidewater, #5)', 'Mara Ellison/The Lantern (10)', 5, ''),
			(20, 'The lantern', 'Mara Ellison/The lantern (20)', 2.7, '2013-05-14 00:00:00+00:00');
		INSERT INTO books_authors_link VALUES (10, 10, 9), (20, 20, 9);
		INSERT INTO books_series_link VALUES (1, 10, 1), (2, 20, 2);
		INSERT INTO books_tags_link VALUES (1, 20, 1);
		INSERT INTO data VALUES (10, 10, 'EPUB', 'The Lantern'), (20, 20, 'EPUB', 'The lantern')`)
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	read := func(title, untidy, series string, index float64) {
		t.Helper()
		if _, err := calibre.Sync(st, lib); err != nil {
			t.Fatal(err)
		}
		var got struct {
			Title, Series, Published, Genres string
			Untidy                           string  `db:"title_fix"`
			Index                            float64 `db:"series_index"`
		}
		if err := d.Get(&got, `SELECT title, title_fix, series, series_index, published, genres FROM books WHERE author = 'Mara Ellison'`); err != nil ||
			got.Title != title || got.Untidy != untidy || got.Series != series || got.Index != index || got.Published != "2013-05-14" || got.Genres != ",fantasy," {
			t.Fatalf("%+v %v, want %s in %s #%g", got, err, title, series, index)
		}
	}
	read("The Lantern", "The Lantern (Tidewater, #5)", "Tidewater: The Lost Logs", 5)
	read("The Lantern", "The Lantern (Tidewater, #5)", "Tidewater: The Lost Logs", 5)

	// An older entry of another title, joined to it by hand, says nothing about it either.
	cdb.MustExec(`INSERT INTO books (id, title, path, series_index, pubdate) VALUES (5, 'Lost logs 5', 'Mara Ellison/Lost logs 5 (5)', 3, '');
		INSERT INTO books_authors_link VALUES (5, 5, 9); INSERT INTO books_series_link VALUES (3, 5, 2); INSERT INTO data VALUES (5, 5, 'EPUB', 'Lost logs 5')`)
	if _, err := calibre.Sync(st, lib); err != nil {
		t.Fatal(err)
	}
	var lantern, fifth int64
	_ = d.Get(&lantern, `SELECT id FROM books WHERE title = 'The Lantern'`)
	_ = d.Get(&fifth, `SELECT id FROM books WHERE title = 'Lost logs 5'`)
	if _, err := st.MergeKeeping(lantern, fifth, lantern); err != nil {
		t.Fatal(err)
	}
	read("The Lantern", "The Lantern (Tidewater, #5)", "Tidewater: The Lost Logs", 5)

	cdb.MustExec(`DELETE FROM books WHERE id IN (5, 10); DELETE FROM data WHERE book IN (5, 10)`)
	read("The lantern", "", "Tidewater", 2.7)
}
