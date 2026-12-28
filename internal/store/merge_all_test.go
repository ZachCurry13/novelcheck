package store

import (
	"regexp"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
)

// Every table that points at a book is moved when two entries are joined, or is named here with the reason it stays: a new
// table nobody thought of would lose its rows with the entry that goes.
func TestMergeForgetsNoTable(t *testing.T) {
	stays := map[string]string{
		"book_flags":    "goes with the rating, and the better rated entry is the one kept",
		"book_content":  "goes with the rating",
		"book_colors":   "worked out from the cover again",
		"book_identity": "read from the file again",
		"story_ends":    "read from the file again",
		"libby_audio":   "asked for again",
		"season_books":  "made again every day",
		"hidden_books":  "hiding the double must not hide the book",
	}
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	moved := map[string]bool{}
	for _, q := range bookMoves {
		m := regexp.MustCompile(`^UPDATE (?:OR IGNORE )?(\w+) SET (\w+) = `).FindStringSubmatch(q)
		moved[m[1]+"."+m[2]] = true
	}
	var cols []struct {
		Table string `db:"t"`
		Col   string `db:"c"`
	}
	if err := d.Select(&cols, `SELECT m.name AS t, f."from" AS c FROM sqlite_master m, pragma_foreign_key_list(m.name) f WHERE m.type = 'table' AND f."table" = 'books'
		UNION SELECT m.name, i.name FROM sqlite_master m, pragma_table_info(m.name) i WHERE m.type = 'table' AND i.name = 'book_id'`); err != nil || len(cols) < 40 {
		t.Fatalf("%d columns, %v", len(cols), err)
	}
	for _, c := range cols {
		if !moved[c.Table+"."+c.Col] && stays[c.Table] == "" {
			t.Errorf("%s.%s points at a book and is neither moved nor named as staying", c.Table, c.Col)
		}
	}
	for name := range stays {
		if strings.Contains(strings.Join(bookMoves, "\n"), " "+name+" ") {
			t.Errorf("%s is moved after all", name)
		}
	}
}
