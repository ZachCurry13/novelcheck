package api

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// More for the bug link: the family's own filters (their names and what the AI looks for) and each Kindle backup's
// size, newest file and unfinished pieces (a restore is only as good as the backup).

func (s *Server) writeFamilyFilters(b *strings.Builder) {
	flags, _ := s.Store.CustomFlags()
	fmt.Fprintf(b, "\n== The family's own filters (%d) ==\n", len(flags))
	for _, f := range flags {
		fmt.Fprintf(b, "%s · %q · looks for: %s\n", f.Key, f.Label, orNone(f.Description))
	}
}

var kbCache struct {
	sync.Mutex
	at   time.Time
	text string
}

// writeKindleBackups lists the backup folders; walking thousands of files made this page slow, so the answer is kept five minutes.
func (s *Server) writeKindleBackups(b *strings.Builder) {
	kbCache.Lock()
	defer kbCache.Unlock()
	if time.Since(kbCache.at) > 5*time.Minute || kbCache.text == "" {
		var one strings.Builder
		s.scanKindleBackups(&one)
		kbCache.at, kbCache.text = time.Now(), one.String()
	}
	b.WriteString(kbCache.text)
}

func (s *Server) scanKindleBackups(b *strings.Builder) {
	root := filepath.Join(s.Cfg.DataDir, "kindle-backup")
	b.WriteString("\n== Kindle backups (user / device: files, size, newest file, unfinished pieces) ==\n")
	users, _ := os.ReadDir(root)
	for _, u := range users {
		devs, _ := os.ReadDir(filepath.Join(root, u.Name()))
		for _, d := range devs {
			files, parts := 0, 0
			var bytes int64
			var newest time.Time
			_ = filepath.WalkDir(filepath.Join(root, u.Name(), d.Name()), func(p string, e os.DirEntry, err error) error {
				if err != nil || e.IsDir() {
					return nil
				}
				if strings.HasSuffix(p, ".part") {
					parts++
					return nil
				}
				if fi, err := e.Info(); err == nil {
					files++
					bytes += fi.Size()
					if fi.ModTime().After(newest) {
						newest = fi.ModTime()
					}
				}
				return nil
			})
			fmt.Fprintf(b, "%s / %s: %d files, %.1f MB, newest %s UTC, %d unfinished\n", u.Name(), d.Name(), files, float64(bytes)/1e6,
				newest.UTC().Format("2006-01-02 15:04"), parts)
		}
	}
}

// writeUnmatched lists the e-reader books NovelCheck couldn't match to a library book (per person and device,
// with a few examples), so a matching problem shows without anyone reporting it.
func (s *Server) writeUnmatched(b *strings.Builder) {
	var rows []struct {
		User   string `db:"username"`
		Device string `db:"device"`
		Count  int    `db:"n"`
		Some   string `db:"some"`
	}
	_ = s.Store.DB.Select(&rows, `SELECT u.username, d.device, COUNT(*) AS n,
		(SELECT GROUP_CONCAT(x.t, ' | ') FROM (SELECT COALESCE(NULLIF(e.title, ''), e.filename) || COALESCE(' · ' || NULLIF(e.author, ''), '') AS t
			FROM device_books e WHERE e.user_id = d.user_id AND e.device = d.device AND e.book_id IS NULL AND e.ignored = 0 LIMIT 12) x) AS some
		FROM device_books d JOIN users u ON u.id = d.user_id WHERE d.book_id IS NULL AND d.ignored = 0
		GROUP BY d.user_id, d.device ORDER BY n DESC`)
	b.WriteString("\n== E-reader books NovelCheck couldn't match (person / device: how many, a few of them) ==\n")
	for _, r := range rows {
		fmt.Fprintf(b, "%s / %s: %d · %s\n", r.User, r.Device, r.Count, r.Some)
	}
	if len(rows) == 0 {
		b.WriteString("(none)\n")
	}
	// Matches made by a guess can be wrong (a Kindle book opening another library book): how each was found.
	var guessed []struct {
		User, Device, Title, Lib, How string
		ID                            int64
	}
	_ = s.Store.DB.Select(&guessed, `SELECT u.username AS user, d.device, d.title, COALESCE(k.title, '') AS lib, d.matched_by AS how, d.book_id AS id
		FROM device_books d JOIN users u ON u.id = d.user_id LEFT JOIN books k ON k.id = d.book_id
		WHERE d.book_id IS NOT NULL AND d.matched_by IN ('', 'fingerprint', 'file name', 'title only', 'words') AND lower(d.title) != lower(COALESCE(k.title, ''))
		ORDER BY d.reported_at DESC LIMIT 40`)
	b.WriteString("\n== E-reader books matched to a library book with another title (person / device: on the device → library #id, how) ==\n")
	for _, g := range guessed {
		if g.How == "" {
			g.How = "not recorded before 2.1.76"
		}
		fmt.Fprintf(b, "%s / %s: %s → #%d %s (%s)\n", g.User, g.Device, g.Title, g.ID, g.Lib, g.How)
	}
	if len(guessed) == 0 {
		b.WriteString("(none)\n")
	}
}

// writeAppSeen lists when each person's Kindle app last asked NovelCheck for an update (it does that every time it
// opens with Wi-Fi), with the version and the name it gave: whether the app reaches the server at all.
func (s *Server) writeAppSeen(b *strings.Builder) {
	all, _ := s.Store.AllSettings()
	b.WriteString("\n== Kindle app: last time it asked for an update (person · when · name · version) ==\n")
	n := 0
	for k, v := range all {
		if id, ok := strings.CutPrefix(k, "app_seen_"); ok {
			who := id
			if uid, err := strconv.ParseInt(id, 10, 64); err == nil {
				if u, err := s.Store.UserByID(uid); err == nil && u != nil {
					who = u.Username
				}
			}
			fmt.Fprintf(b, "%s · %s\n", who, v)
			n++
		}
	}
	if n == 0 {
		b.WriteString("(never)\n")
	}
}

// writeUploads lists the latest books added by drag and drop: who, when and the Calibre number.
func (s *Server) writeUploads(b *strings.Builder) {
	b.WriteString("\n== Books added by drag and drop (newest first: person · when · Calibre #) ==\n")
	list := s.Store.RecentUploads(30)
	for _, u := range list {
		fmt.Fprintf(b, "%s · %s UTC · #%s\n", u.Username, u.At, u.CalibreID)
	}
	if len(list) == 0 {
		b.WriteString("(none)\n")
	}
}

// writeRemovals lists the books removed from Calibre through NovelCheck, and for each which Kindles report a file with that title
// (a book that comes back after it was removed is usually a Kindle file being copied or matched again).
func (s *Server) writeRemovals(b *strings.Builder) {
	rem := s.Store.CalibreRemovals(40)
	fmt.Fprintf(b, "\n== Removed from Calibre through NovelCheck (newest first, %d) ==\n", len(rem))
	for _, r := range rem {
		held := s.Store.DevicesHoldingTitle(r.Title)
		fmt.Fprintf(b, "%s UTC · %s · %s · Calibre #%d · %s · on a Kindle now: %s\n", r.At, orNone(r.By), r.Tool, r.CalibreID, orNone(r.Title), orNone(strings.Join(held, "; ")))
	}
}
