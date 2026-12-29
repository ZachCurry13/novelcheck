package db

import (
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
)

// migrate upgrades databases created by older versions. schema.sql uses
// CREATE TABLE IF NOT EXISTS, so constraint changes on existing tables must
// be applied here.
func migrate(d *sqlx.DB) error {
	if err := addEditorRole(d); err != nil {
		return err
	}
	if err := addColumn(d, "users", "guide_seen", "INTEGER NOT NULL DEFAULT 0"); err != nil {
		return err
	}
	if err := addColumn(d, "api_keys", "diagnostics", "INTEGER NOT NULL DEFAULT 0"); err != nil {
		return err
	}
	if err := addColumn(d, "api_keys", "agent", "INTEGER NOT NULL DEFAULT 0"); err != nil {
		return err
	}
	if err := addColumn(d, "api_keys", "connector", "INTEGER NOT NULL DEFAULT 0"); err != nil {
		return err
	}
	if err := addColumn(d, "api_keys", "expires_at", "INTEGER NOT NULL DEFAULT 0"); err != nil {
		return err
	}
	if err := addColumn(d, "sessions", "remember", "INTEGER NOT NULL DEFAULT 1"); err != nil {
		return err
	}
	if err := addColumn(d, "books", "approved", "INTEGER NOT NULL DEFAULT 0"); err != nil {
		return err
	}
	for _, c := range [][3]string{
		{"books", "approved_by", "TEXT NOT NULL DEFAULT ''"},
		{"books", "age_level", "INTEGER NOT NULL DEFAULT 0"},
		{"books", "age_set_by", "TEXT NOT NULL DEFAULT ''"},
		{"users", "age_level", "INTEGER NOT NULL DEFAULT 0"},
		{"users", "max_spice", "INTEGER NOT NULL DEFAULT -1"},
		{"books", "spice_level", "INTEGER"},
		{"books", "spice_reason", "TEXT NOT NULL DEFAULT ''"},
		{"books", "rules_version", "INTEGER NOT NULL DEFAULT 0"},
		{"books", "flags_version", "INTEGER NOT NULL DEFAULT 0"},
		{"books", "rated_modified", "TEXT NOT NULL DEFAULT ''"},
		{"catalog_books", "modified", "TEXT NOT NULL DEFAULT ''"},
		{"books", "series", "TEXT NOT NULL DEFAULT ''"},
		{"books", "series_index", "REAL NOT NULL DEFAULT 0"},
		{"books", "title_fix", "TEXT NOT NULL DEFAULT ''"},
		{"books", "name_checked", "INTEGER NOT NULL DEFAULT 0"},
		{"books", "title_suggest", "TEXT NOT NULL DEFAULT ''"},
		{"sessions", "viewed_by", "INTEGER NOT NULL DEFAULT 0"},
		{"events", "group_name", "TEXT NOT NULL DEFAULT ''"},
		{"users", "claim_catalog", "INTEGER NOT NULL DEFAULT 0"},
		{"books", "hc_rating", "REAL NOT NULL DEFAULT 0"},
		{"books", "hc_ratings", "INTEGER NOT NULL DEFAULT 0"},
		{"books", "hc_rated_at", "INTEGER NOT NULL DEFAULT 0"},
		{"books", "hc_warnings", "TEXT NOT NULL DEFAULT ''"},
		{"books", "hc_moods", "TEXT NOT NULL DEFAULT ''"},
		{"book_parts", "when_key", "TEXT NOT NULL DEFAULT ''"},
		{"book_parts", "why", "TEXT NOT NULL DEFAULT ''"},
		{"book_parts", "checked", "TEXT NOT NULL DEFAULT ''"},
		{"book_themes", "match", "REAL NOT NULL DEFAULT -1"},
		{"book_themes", "set_then", "INTEGER NOT NULL DEFAULT 0"},
		{"books", "hc_id", "INTEGER NOT NULL DEFAULT 0"},
		{"books", "hc_pages", "INTEGER NOT NULL DEFAULT 0"}, // the printed page count Hardcover has
		{"books", "tags", "TEXT NOT NULL DEFAULT ''"},
		{"books", "genres", "TEXT NOT NULL DEFAULT ''"},
		{"books", "kind", "TEXT NOT NULL DEFAULT ''"},
		{"books", "genre_source", "TEXT NOT NULL DEFAULT ''"},
		{"books", "hc_genres", "TEXT NOT NULL DEFAULT ''"},
		{"rating_memory", "hc_genres", "TEXT NOT NULL DEFAULT ''"},
		{"books", "calibre_added", "TEXT NOT NULL DEFAULT ''"},
		{"books", "cover_url", "TEXT NOT NULL DEFAULT ''"},
		{"suggestion_votes", "reason", "TEXT NOT NULL DEFAULT ''"},
		{"catalogs", "owner_id", "INTEGER REFERENCES users(id) ON DELETE SET NULL"},
		{"catalogs", "private", "INTEGER NOT NULL DEFAULT 0"},
		{"deep_reads", "checks", "INTEGER NOT NULL DEFAULT 1"},
		{"deep_reads", "held", "INTEGER NOT NULL DEFAULT 0"},
		{"deep_reads", "proposed_level", "INTEGER"},
		{"deep_reads", "proposal", "TEXT NOT NULL DEFAULT ''"},
		{"token_usage", "cost", "REAL"},
		{"books", "content_version", "INTEGER NOT NULL DEFAULT 0"},
		{"books", "content_amounts", "TEXT NOT NULL DEFAULT ''"},
		{"books", "premise", "TEXT NOT NULL DEFAULT ''"},
		{"catalogs", "physical", "INTEGER NOT NULL DEFAULT 0"},
		{"device_info", "version_since", "INTEGER NOT NULL DEFAULT 0"}, // when the reported version last changed (0 = not known: its last report)
		{"device_info", "signs_as", "TEXT NOT NULL DEFAULT ''"},        // the name its own progress sync signs with
		{"users", "only_collections", "INTEGER NOT NULL DEFAULT 0"},
		{"deep_reads", "position", "INTEGER NOT NULL DEFAULT 0"},
		{"users", "ai_features", "INTEGER NOT NULL DEFAULT 0"},
		{"users", "can_upload", "INTEGER NOT NULL DEFAULT 0"},
		{"users", "start_page", "TEXT NOT NULL DEFAULT ''"},
		{"token_usage", "seconds", "REAL NOT NULL DEFAULT 0"},
		{"books", "confidence", "TEXT NOT NULL DEFAULT ''"},
		{"events", "ends_at", "TEXT NOT NULL DEFAULT ''"},
		{"events", "archived_at", "TEXT NOT NULL DEFAULT ''"},
		{"users", "theme", "TEXT NOT NULL DEFAULT ''"},
		{"users", "font", "TEXT NOT NULL DEFAULT ''"},
		{"users", "motion", "TEXT NOT NULL DEFAULT ''"},
		{"users", "kosync_code", "TEXT NOT NULL DEFAULT ''"},
		{"users", "kindle_autoadd", "INTEGER NOT NULL DEFAULT 1"},
		{"users", "share_profile", "INTEGER NOT NULL DEFAULT 0"},
		{"users", "share_current", "INTEGER NOT NULL DEFAULT 0"},
		{"device_books", "author", "TEXT NOT NULL DEFAULT ''"},
		{"device_books", "ignored", "INTEGER NOT NULL DEFAULT 0"},
		{"device_books", "percent", "REAL NOT NULL DEFAULT 0"}, // how far into the book (KOReader), for the duplicates on a Kindle
		{"koreader_books", "ignored", "INTEGER NOT NULL DEFAULT 0"},
		{"koreader_books", "highlights", "INTEGER NOT NULL DEFAULT 0"},
		{"koreader_books", "notes", "INTEGER NOT NULL DEFAULT 0"},
		{"queue_items", "hidden", "INTEGER NOT NULL DEFAULT 0"},
		{"users", "pin_hash", "TEXT NOT NULL DEFAULT ''"},
		{"users", "owner", "INTEGER NOT NULL DEFAULT 0"},
		{"users", "hardcover_token", "TEXT NOT NULL DEFAULT ''"},
		{"users", "libby_library", "TEXT NOT NULL DEFAULT ''"},
		{"users", "hardcover_push", "INTEGER NOT NULL DEFAULT 0"},
		{"users", "libby_name", "TEXT NOT NULL DEFAULT ''"},
		{"users", "admin_areas", "TEXT NOT NULL DEFAULT ''"},
		{"books", "narrator", "TEXT NOT NULL DEFAULT ''"},
		{"books", "duration_sec", "INTEGER NOT NULL DEFAULT 0"},
		{"wishlist", "format", "TEXT NOT NULL DEFAULT ''"},
		{"collections", "only_read", "INTEGER NOT NULL DEFAULT 0"},
		{"file_fingerprints", "modified", "TEXT NOT NULL DEFAULT ''"},
		{"device_books", "matched_by", "TEXT NOT NULL DEFAULT ''"}, // how the report found the library book (store.matchDevice) // 1: the AI fills it only with books NovelCheck read in full
		{"users", "abs_token", "TEXT NOT NULL DEFAULT ''"},
		{"users", "abs_user", "TEXT NOT NULL DEFAULT ''"},
		{"hardcover_books", "finished_at", "TEXT NOT NULL DEFAULT ''"},
		{"hardcover_books", "pages", "INTEGER NOT NULL DEFAULT 0"},
		{"hardcover_books", "rating", "REAL NOT NULL DEFAULT 0"},
		{"books", "big_rules", "INTEGER NOT NULL DEFAULT 0"},
		{"device_books", "opened_at", "INTEGER NOT NULL DEFAULT 0"}, // when Amazon's reader last opened it (the Kindle app)
		{"users", "content_warn", "TEXT NOT NULL DEFAULT ''"},       // Heads-up content keys (contentprefs.go)
		{"users", "warn_spice", "INTEGER NOT NULL DEFAULT -1"},
		{"hardcover_pushed", "day", "TEXT NOT NULL DEFAULT ''"},       // the finish day sent with it
		{"kindle_unknown", "adding", "INTEGER NOT NULL DEFAULT 0"},    // 1: goes into Calibre by itself, 2: an admin chose it
		{"kindle_unknown", "why", "TEXT NOT NULL DEFAULT ''"},         // why it waits for an admin
		{"imported_reads", "by_device", "INTEGER NOT NULL DEFAULT 0"}, // 1: a reader's own "finished" mark, which can come days after the last page
		{"imported_reads", "set_at", "INTEGER NOT NULL DEFAULT 0"},    // when the person set the day by hand (Unix seconds)
		{"books", "published", "TEXT NOT NULL DEFAULT ''"},            // the day it came out, by Calibre ('' = unknown): the order of a series with novellas
		{"books", "hc_released", "TEXT NOT NULL DEFAULT ''"},          // … and by Hardcover, which comes first (or only the year)
	} {
		if err := addColumn(d, c[0], c[1], c[2]); err != nil {
			return err
		}
	}
	// the books of a series, and all series by name (not in schema.sql, which runs before an old database has the column)
	if _, err := d.Exec(`CREATE INDEX IF NOT EXISTS idx_books_series ON books(LOWER(series), author, series)`); err != nil {
		return err
	}
	if err := wishlistFormats(d); err != nil {
		return err
	}
	if err := firstOwner(d); err != nil {
		return err
	}
	if err := moveLGBTQ(d); err != nil {
		return err
	}
	if err := addFriendRole(d); err != nil {
		return err
	}
	if err := ratingMemory(d); err != nil {
		return err
	}
	if err := hideOldSecrets(d); err != nil {
		return err
	}
	if err := nameOldAgent(d); err != nil {
		return err
	}
	if err := dropNYT(d); err != nil {
		return err
	}
	return makeViews(d)
}

// firstOwner runs once, on the first start of a version with a main admin:
// the earliest admin becomes the main admin, and the other admins keep
// reaching everything (as before) until the main admin changes it.
func firstOwner(d *sqlx.DB) error {
	var owners, admins int
	if err := d.Get(&owners, `SELECT COUNT(*) FROM users WHERE owner = 1`); err != nil || owners > 0 {
		return err
	}
	if err := d.Get(&admins, `SELECT COUNT(*) FROM users WHERE role = 'admin'`); err != nil || admins == 0 {
		return err
	}
	if _, err := d.Exec(`UPDATE users SET owner = 1 WHERE id = (SELECT MIN(id) FROM users WHERE role = 'admin')`); err != nil {
		return err
	}
	_, err := d.Exec(`UPDATE users SET admin_areas = 'ai,deep,calibre,services,system,users' WHERE role = 'admin' AND owner = 0`)
	return err
}

// moveLGBTQ turns the LGBTQ+ flag and hide rule (before v1.19) into the
// content item "lgbtq". The old columns are cleared, so it runs only once.
func moveLGBTQ(d *sqlx.DB) error {
	tx, err := d.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, stmt := range []string{
		`INSERT OR IGNORE INTO book_content (book_id, key, source)
			SELECT id, 'lgbtq', CASE WHEN analysis_model LIKE 'manual:%' THEN 'parent'
				WHEN analysis_model LIKE 'deep:%' THEN 'deep' ELSE 'ai' END
			FROM books WHERE lgbtq_content = 1`,
		`UPDATE books SET lgbtq_content = 0 WHERE lgbtq_content = 1`,
		`INSERT OR IGNORE INTO user_hidden_content (user_id, key) SELECT id, 'lgbtq' FROM users WHERE hide_lgbtq = 1`,
		`UPDATE users SET hide_lgbtq = 0 WHERE hide_lgbtq = 1`,
	} {
		if _, err := tx.Exec(stmt); err != nil {
			return fmt.Errorf("move LGBTQ+ to content items: %w", err)
		}
	}
	return tx.Commit()
}

// addColumn adds a column if an older database doesn't have it yet.
func addColumn(d *sqlx.DB, table, column, def string) error {
	var n int
	if err := d.Get(&n, `SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?`, table, column); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	_, err := d.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, column, def))
	return err
}

// addEditorRole widens users.role to allow 'editor' (added in v1.1). SQLite
// can't alter a CHECK constraint, so the table is rebuilt with foreign keys
// temporarily off (otherwise dropping users would cascade to sessions and
// queues).
func addEditorRole(d *sqlx.DB) error {
	var ddl string
	if err := d.Get(&ddl, `SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'users'`); err != nil {
		return err
	}
	if strings.Contains(ddl, "'editor'") {
		return nil
	}
	newDDL := strings.Replace(ddl, "CHECK (role IN ('admin', 'restricted'))",
		"CHECK (role IN ('admin', 'editor', 'restricted'))", 1)
	if newDDL == ddl {
		return fmt.Errorf("users table has an unexpected role constraint; cannot migrate")
	}
	newDDL = strings.Replace(newDDL, "CREATE TABLE users", "CREATE TABLE users_new", 1)
	newDDL = strings.Replace(newDDL, "CREATE TABLE IF NOT EXISTS users", "CREATE TABLE users_new", 1)

	if _, err := d.Exec(`PRAGMA foreign_keys = OFF`); err != nil {
		return err
	}
	defer d.Exec(`PRAGMA foreign_keys = ON`)
	tx, err := d.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, stmt := range []string{
		newDDL,
		`INSERT INTO users_new SELECT * FROM users`,
		`DROP TABLE users`,
		`ALTER TABLE users_new RENAME TO users`,
	} {
		if _, err := tx.Exec(stmt); err != nil {
			return fmt.Errorf("migrate users table: %w", err)
		}
	}
	return tx.Commit()
}

// wishlistFormats lets one person wish for the same title in two formats
// (the e-book and the audiobook): the open-wish index now includes the format.
func wishlistFormats(d *sqlx.DB) error {
	if _, err := d.Exec(`DROP INDEX IF EXISTS idx_wishlist_open`); err != nil {
		return err
	}
	_, err := d.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_wishlist_open_fmt ON wishlist(book_id, user_id, format) WHERE status IN ('wanted', 'approved')`)
	return err
}
