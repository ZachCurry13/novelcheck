package kosync

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// Page turns close together are one sitting; a long pause starts another; each book has its own.
func TestReadSessions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "statistics.sqlite3")
	MakeStats(t, path)
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	// Dune: a second sitting an hour later, pages 180 to 182, one page left open for 2 hours (counts 10 minutes).
	if _, err := db.Exec(`INSERT INTO page_stat_data VALUES (1, 180, 4000, 60, 400), (1, 181, 4060, 7200, 400), (1, 182, 11300, 40, 400)`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	s, err := ReadSessions(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(s) != 4 {
		t.Fatalf("want Dune twice... got %d: %+v", len(s), s)
	}
	first := s[0]
	if first.Title != "Dune" || first.Start != 100 || first.End != 330 || first.Seconds != 90 || first.Pages != 3 || first.FromPct != 0.025 || first.ToPct != 0.43 {
		t.Fatalf("first sitting: %+v", first)
	}
	second := s[1]
	if second.Start != 4000 || second.Seconds != 60+600 || second.Pages != 2 {
		t.Fatalf("second sitting (a page left open counts 10 minutes): %+v", second)
	}
	if s[2].Start != 11300 || s[3].Title != "Mort" || s[3].Authors != "Terry Pratchett" {
		t.Fatalf("after a long pause a new sitting; Mort on its own: %+v %+v", s[2], s[3])
	}
}
