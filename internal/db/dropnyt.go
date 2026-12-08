package db

import "github.com/jmoiron/sqlx"

// dropNYT removes what the New York Times lists left behind (its API closed in January 2027): the listed books,
// the now useless key, and the last refresh time so the new lists are fetched straight away. Once.
func dropNYT(d *sqlx.DB) error {
	var n int
	if err := d.Get(&n, `SELECT (SELECT COUNT(*) FROM discover_items WHERE list LIKE 'nyt:%') +
		(SELECT COUNT(*) FROM settings WHERE key IN ('nyt_api_key', 'discover_nyt_fetched'))`); err != nil || n == 0 {
		return err
	}
	_, err := d.Exec(`DELETE FROM discover_items WHERE list LIKE 'nyt:%';
		DELETE FROM settings WHERE key IN ('nyt_api_key', 'discover_nyt_fetched', 'discover_last_refresh')`)
	return err
}
