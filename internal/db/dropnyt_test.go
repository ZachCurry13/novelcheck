package db

import "testing"

// An upgraded server loses the New York Times lists and key once, and keeps everything else.
func TestDropNYT(t *testing.T) {
	d, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	d.MustExec(`INSERT INTO books (title, author, norm_key) VALUES ('A', 'B', 'a|b')`)
	d.MustExec(`INSERT INTO discover_items (list, rank, book_id) VALUES ('nyt:picture-books', 1, 1), ('ol:classics', 1, 1)`)
	d.MustExec(`INSERT INTO settings (key, value) VALUES ('nyt_api_key', 'k'), ('discover_last_refresh', 'x'), ('smart_read', 'true')`)
	for range 2 {
		if err := dropNYT(d); err != nil {
			t.Fatal(err)
		}
	}
	var lists, settings int
	_ = d.Get(&lists, `SELECT COUNT(*) FROM discover_items WHERE list = 'ol:classics'`)
	_ = d.Get(&settings, `SELECT COUNT(*) FROM settings WHERE key IN ('nyt_api_key', 'discover_last_refresh', 'discover_items')`)
	var all int
	_ = d.Get(&all, `SELECT COUNT(*) FROM discover_items`)
	if lists != 1 || all != 1 || settings != 0 {
		t.Fatalf("lists %d of %d, settings %d", lists, all, settings)
	}
}
