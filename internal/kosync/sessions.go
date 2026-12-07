package kosync

import (
	"database/sql"
	"fmt"
	"strings"
)

// StatSession is one sitting with one book in KOReader's statistics: page turns no more than sessionGap apart.
type StatSession struct {
	Title, Authors, MD5 string
	Start, End          int64 // Unix seconds
	Seconds             int64 // reading time (each page counts at most maxPageSeconds)
	Pages               int   // different pages seen
	FromPct, ToPct      float64
}

// sessionGap: a longer pause between two page turns starts a new session.
const sessionGap = 10 * 60

// ReadSessions reads the sittings in a statistics.sqlite3 file, oldest first per book.
func ReadSessions(path string) ([]StatSession, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT COALESCE(b.title, ''), COALESCE(b.authors, ''), COALESCE(b.md5, ''), p.id_book, p.page,
		p.start_time, p.duration, COALESCE(p.total_pages, 0)
		FROM page_stat_data p JOIN book b ON b.id = p.id_book
		WHERE p.start_time > 0 AND p.duration > 0 ORDER BY p.id_book, p.start_time`)
	if err != nil {
		return nil, fmt.Errorf("not a KOReader statistics file: %w", err)
	}
	defer rows.Close()
	var out []StatSession
	var cur *StatSession
	var curBook int64 = -1
	seen := map[int]bool{}
	for rows.Next() {
		var title, authors, md5 string
		var book, start, dur int64
		var page, total int
		if err := rows.Scan(&title, &authors, &md5, &book, &page, &start, &dur, &total); err != nil {
			return nil, err
		}
		if title = strings.TrimSpace(title); title == "" {
			continue
		}
		pct := 0.0
		if total > 0 {
			pct = min(float64(page)/float64(total), 1)
		}
		if cur == nil || book != curBook || start-cur.End > sessionGap {
			if cur != nil {
				out = append(out, *cur)
			}
			authors, _, _ = strings.Cut(strings.TrimSpace(authors), "\n")
			cur = &StatSession{Title: title, Authors: authors, MD5: strings.ToLower(strings.TrimSpace(md5)), Start: start, End: start, FromPct: pct, ToPct: pct}
			curBook, seen = book, map[int]bool{}
		}
		cur.Seconds += min(dur, maxPageSeconds)
		cur.End = max(cur.End, start+min(dur, maxPageSeconds))
		cur.FromPct, cur.ToPct = min(cur.FromPct, pct), max(cur.ToPct, pct)
		if !seen[page] {
			seen[page] = true
			cur.Pages++
		}
	}
	if cur != nil {
		out = append(out, *cur)
	}
	return out, rows.Err()
}
