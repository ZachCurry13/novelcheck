package db

import (
	"strings"

	"github.com/jmoiron/sqlx"
)

// Views are made anew at every start, after the tables have all their columns, so that a changed one needs no repair.
var views = []string{
	// How far into a book its end is: the last 3 percent, or 4 before a sample of the next book (story_ends), as pages with a
	// picture or a heading shift what a reader calls a percent.
	`CREATE VIEW book_ends AS SELECT b.id AS book_id,
		COALESCE((SELECT IIF(e.part < 1, e.part - 0.04, 0.97) FROM story_ends e WHERE e.book_id = b.id), 0.97) AS pct FROM books b`,
	// When a reader was last at the end of a book: its measured sittings say it best, else the last place it sent. A reader's
	// own "finished" mark isn't a place (store.FinishOnDevice); an Xteink's comes as 100 percent.
	`CREATE VIEW reader_ends AS
	WITH far AS (SELECT r.user_id, r.book_id, COALESCE(MAX(r.ended_at) FILTER (WHERE r.seconds >= 60), MAX(r.ended_at)) AS at
		FROM reading_sessions r JOIN book_ends e ON e.book_id = r.book_id WHERE r.to_pct >= e.pct GROUP BY r.user_id, r.book_id)
	SELECT user_id, book_id, at FROM far
	UNION ALL
	SELECT p.user_id, p.book_id, MAX(p.at) FROM (
			SELECT user_id, book_id, percent, last_open AS at FROM koreader_books WHERE book_id IS NOT NULL AND ignored = 0
			UNION ALL
			SELECT k.user_id, d.book_id, k.percentage, k.updated_at FROM kosync_progress k JOIN kosync_docs d ON d.document = k.document
			UNION ALL
			SELECT user_id, book_id, percent, opened_at FROM device_books WHERE book_id IS NOT NULL AND ignored = 0 AND opened_at > 0 AND percent < 1
		) p JOIN book_ends e ON e.book_id = p.book_id
		WHERE p.percent >= e.pct AND NOT EXISTS (SELECT 1 FROM far f WHERE f.user_id = p.user_id AND f.book_id = p.book_id)
		GROUP BY p.user_id, p.book_id`,
	// The books someone has read and the day ('' when nobody knows it), for every page that asks: the person's own word or an
	// imported list, what a reader says, the Nightstand, and Hardcover. Most of these hear of it later than it happened, so the
	// day is the last one the book was read on. What the person says themself, a day they set or that they haven't read it
	// (not_read), beats everything from before they said it.
	`CREATE VIEW books_read AS
	SELECT i.user_id, i.book_id, IIF(i.by_device, ` + lastRead("i", "i.finished") + `, i.finished) AS day FROM imported_reads i
		WHERE NOT EXISTS (SELECT 1 FROM not_read n WHERE n.user_id = i.user_id AND n.book_id = i.book_id)
	UNION ALL
	SELECT e.user_id, e.book_id, date(e.at, 'unixepoch', 'localtime') FROM reader_ends e
		WHERE NOT EXISTS (SELECT 1 FROM not_read n WHERE n.user_id = e.user_id AND n.book_id = e.book_id AND n.at >= e.at)
		AND NOT EXISTS (SELECT 1 FROM imported_reads i WHERE i.user_id = e.user_id AND i.book_id = e.book_id AND i.set_at >= e.at)
	UNION ALL
	SELECT q.user_id, q.book_id, ` + lastRead("q", "date(q.updated_at, 'localtime')") + ` FROM queue_items q WHERE q.status = 'finished'
		AND NOT EXISTS (SELECT 1 FROM reader_ends e WHERE e.user_id = q.user_id AND e.book_id = q.book_id)
		AND NOT EXISTS (SELECT 1 FROM imported_reads i WHERE i.user_id = q.user_id AND i.book_id = q.book_id)
		AND NOT EXISTS (SELECT 1 FROM not_read n WHERE n.user_id = q.user_id AND n.book_id = q.book_id AND n.at >= CAST(strftime('%s', q.updated_at) AS INTEGER))
	UNION ALL
	SELECT h.user_id, h.book_id, ` + lastRead("h", "h.finished_at") + ` FROM hardcover_books h WHERE h.status = 3 AND h.book_id IS NOT NULL
		AND NOT EXISTS (SELECT 1 FROM reader_ends e WHERE e.user_id = h.user_id AND e.book_id = h.book_id AND date(e.at, 'unixepoch', 'localtime') <= h.finished_at)
		AND NOT EXISTS (SELECT 1 FROM imported_reads i WHERE i.user_id = h.user_id AND i.book_id = h.book_id AND i.finished != ''
			AND (i.finished <= h.finished_at OR i.set_at >= h.updated_at))
		AND NOT EXISTS (SELECT 1 FROM not_read n WHERE n.user_id = h.user_id AND n.book_id = h.book_id AND n.at >= h.updated_at)`,
}

// lastRead is the last day the book of row t was read on or before day, when the person got past half of it and their reading
// log goes that far; else day.
func lastRead(t, day string) string {
	return strings.NewReplacer("T.", t+".", "DAY", day).Replace(`COALESCE(
		CASE WHEN EXISTS (SELECT 1 FROM reading_sessions x WHERE x.user_id = T.user_id AND x.ended_at >= CAST(strftime('%s', DAY, 'utc') AS INTEGER)) THEN
			(SELECT IIF(MAX(r.to_pct) >= 0.5 OR MAX(r.source = 'xteink'), date(MAX(r.ended_at), 'unixepoch', 'localtime'), NULL) FROM reading_sessions r
			WHERE r.user_id = T.user_id AND r.book_id = T.book_id AND r.seconds >= 60 AND r.ended_at < CAST(strftime('%s', DAY, '+1 day', 'utc') AS INTEGER))
		END, DAY)`)
}

func makeViews(d *sqlx.DB) error {
	for _, name := range []string{"books_read", "reader_ends", "book_ends"} {
		if _, err := d.Exec(`DROP VIEW IF EXISTS ` + name); err != nil {
			return err
		}
	}
	for _, v := range views {
		if _, err := d.Exec(v); err != nil {
			return err
		}
	}
	return nil
}
