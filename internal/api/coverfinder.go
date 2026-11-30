package api

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/zachcurry13/novelcheck/internal/covers"
	"github.com/zachcurry13/novelcheck/internal/hardcover"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Books whose cover Calibre does not have (no cover.jpg, and nothing from Open Library by ISBN) show a drawn
// placeholder. The cover finder looks for a real one in the background (Open Library by ISBN, then Hardcover
// (hccover.go), then a title and author search in Open Library and Google Books), slowly and politely, and keeps what it finds. Only a result whose
// title really matches the book is used.

type coverJob struct {
	mu      sync.Mutex
	Running bool `json:"running"`
	stop    bool
	Checked int    `json:"checked"`
	Found   int    `json:"found"`
	Total   int    `json:"total"`
	Current string `json:"current"`
	Note    string `json:"note"`
	Skipped int    `json:"skipped"` // searched in the last week with nothing found, left out this time
	Free    int    `json:"free"`    // how many of Total are free books (events), looked for after the library's
	Retry   int    `json:"retry"`   // not found while a place refused to answer (Google's daily limit): looked at again next run
}

func (j *coverJob) state() coverJob {
	j.mu.Lock()
	defer j.mu.Unlock()
	return coverJob{Running: j.Running, Checked: j.Checked, Found: j.Found, Total: j.Total, Current: j.Current, Note: j.Note, Free: j.Free, Retry: j.Retry, Skipped: j.Skipped}
}

func (s *Server) coverName(id int64) string { return "book-" + strconv.FormatInt(id, 10) }

// hasCover says whether a book has a real cover somewhere NovelCheck can serve it from, without using the network.
func (s *Server) hasCover(b store.BriefBook) bool {
	copies, _ := s.Store.BookCopies(b.ID)
	if _, _, found := covers.Find(copies, s.insideCalibre); found {
		return true
	}
	if _, _, ok := s.Covers.Stored(s.coverName(b.ID)); ok {
		return true
	}
	// An audiobook's square cover from Audiobookshelf doesn't count: the finder still looks for the book-shaped one.
	return s.Covers.HasOpenLibrary(b.ISBN) || s.Store.DiscoverCoverURL(b.ID) != ""
}

// MissingCovers lists the library books with no real cover.
func (s *Server) MissingCovers() []store.BriefBook {
	books, _ := s.Store.LibraryBooks()
	left := s.Store.LeftOut()
	var out []store.BriefBook
	for _, b := range books {
		if !left[b.ID] && !s.hasCover(b) {
			out = append(out, b)
		}
	}
	return out
}

// handleLeaveOut: POST /api/admin/covers/leave-out {"id"}. "Not a book": it drops out of the cover lists for good.
func (s *Server) handleLeaveOut(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID int64 `json:"id"`
	}
	if !readJSON(w, r, &body, 1<<10) {
		return
	}
	if _, err := s.Store.BookByID(body.ID, nil); err != nil {
		writeStoreErr(w, err)
		return
	}
	if err := s.Store.LeaveOut(body.ID); err != nil {
		writeStoreErr(w, err)
		return
	}
	s.rcache.ver.Add(1) // the lists are kept for a minute: start them again
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// freeCoverLimit is how many free books one run looks at, newest first (a Stuff Your Kindle day lists up to a
// thousand); the next run takes the following ones.
const freeCoverLimit = 250

// MissingFreeCovers lists the free books (on a running event, not in a library) with no cover, newest first.
func (s *Server) MissingFreeCovers(limit int) []store.BriefBook {
	books, _ := s.Store.FreeBooks()
	var out []store.BriefBook
	for _, b := range books {
		if len(out) < limit && !s.hasCover(b) {
			out = append(out, b)
		}
	}
	return out
}

// isbn10 is an ASIN that is really a print book's ISBN-10 ("" for a Kindle ASIN like B00ABC1234).
func isbn10(asin string) string {
	a := strings.ToUpper(strings.TrimSpace(asin))
	if len(a) != 10 || strings.Trim(a[:9], "0123456789") != "" || strings.Trim(a[9:], "0123456789X") != "" {
		return ""
	}
	return a
}

// findCovers goes through the books with no cover, one every second or so, until done or stopped: the
// library's, then the free books of the running events (freeOnly: only those, for the quick pass that gives new
// free books a cover soon). again (Find covers now, pressed by a person) looks again at books searched in the
// last week; the daily run skips them and says how many it skipped.
func (s *Server) findCovers(again, freeOnly bool) {
	j := &s.covers
	defer func() { s.missing.mu.Lock(); s.missing.ok = false; s.missing.mu.Unlock() }() // covers were found: the missing list is new
	var missing []store.BriefBook
	if !freeOnly {
		missing = s.MissingCovers()
	}
	nLibrary := len(missing)
	free := s.MissingFreeCovers(freeCoverLimit)
	missing = append(missing, free...)
	if checked, _ := s.Store.LookedUpBooks(100); len(checked) > 0 { // books only checked, which no library list reaches
		for _, b := range checked {
			if !s.hasCover(b) {
				missing = append(missing, b)
			}
		}
	}
	var nothing []store.BriefBook // library books searched with nothing found: left out below, so nobody has to go through them
	j.mu.Lock()
	j.Running, j.stop, j.Checked, j.Found, j.Total, j.Note, j.Skipped, j.Free, j.Retry = true, false, 0, 0, len(missing), "", 0, len(free), 0
	j.mu.Unlock()
	defer func() {
		j.mu.Lock()
		stopped := j.stop
		j.mu.Unlock()
		if !freeOnly && !stopped { // the quick pass for free books, or a stopped run, saw only some of the books: it must not forget the sightings
			s.leaveOutNothingFound(nothing)
		}
		j.mu.Lock()
		j.Running, j.Current = false, ""
		found, total, note, skipped, nfree, retry := j.Found, j.Total, j.Note, j.Skipped, j.Free, j.Retry
		j.mu.Unlock()
		if total > 0 && (!freeOnly || found > 0) && (found > 0 || total > skipped) { // the quick pass only says something when it found one; a run that only skipped books searched this week says nothing
			msg := fmt.Sprintf("Cover finder: found covers for %d of %d books that had none.%s", found, total, note)
			if nfree > 0 {
				msg += fmt.Sprintf(" %d of them were free books.", nfree)
			}
			if retry > 0 {
				msg += fmt.Sprintf(" Google Books refused %d of them (its daily limit was used up), so they are looked at again on the next run.", retry)
			}
			if skipped > 0 {
				msg += fmt.Sprintf(" %d were searched in the last week with nothing found, so they were skipped; Find covers now looks at them again.", skipped)
			}
			if found < total {
				s.cleanupNote("Cover finder", fmt.Sprintf("no cover found for %d of %d books (%d skipped as searched this week, %d refused by Google). Some: %s", total-found, total, skipped, retry, s.coverMisses(missing, 25)))
			}
			s.Store.NotifyRoutine("covers-found", msg, "#/admin?tab=cleanup")
		}
	}()
	ctx := context.Background()
	var hc *hardcover.Client // Hardcover as a cover source, when someone in the family connected it
	if token := s.Store.RatingsToken(); token != "" {
		hc = &hardcover.Client{Token: token, URL: hardcoverURL}
	}
	cv := s.Covers
	cv.NoGoogle = freeOnly // the quick pass for free books leaves Google's small daily limit to the library
	var backup map[string]string
	if !freeOnly {
		backup = s.kindleBackupFiles()
	}
	for i, b := range missing {
		j.mu.Lock()
		stop := j.stop
		j.Current = b.Title
		j.mu.Unlock()
		if stop {
			j.mu.Lock()
			j.Note = " (stopped)"
			j.mu.Unlock()
			return
		}
		if s.adoptOldCover(b.ID) { // the book was deleted and came back: its cover was kept
			j.mu.Lock()
			j.Checked++
			j.Found++
			j.mu.Unlock()
			continue
		}
		if again {
			s.Covers.Forget(s.coverName(b.ID))
		} else if s.Covers.Missed(s.coverName(b.ID)) {
			j.mu.Lock()
			j.Checked++
			j.Skipped++
			j.mu.Unlock()
			if i < nLibrary {
				nothing = append(nothing, b)
			}
			continue
		}
		ok, refused := s.findOneCover(ctx, cv, hc, b, backup)
		j.mu.Lock()
		if !ok && refused {
			j.Retry++
		}
		j.Checked++
		if ok {
			j.Found++
		}
		j.mu.Unlock()
		if !ok && !refused && i < nLibrary {
			nothing = append(nothing, b)
		}
		time.Sleep(900 * time.Millisecond) // be gentle with the places we ask
	}
}

// StartCoverFinder runs the finder unless it already runs; it says whether it started one.
func (s *Server) StartCoverFinder(again bool) bool { return s.startCovers(again, false) }

func (s *Server) startCovers(again, freeOnly bool) bool {
	j := &s.covers
	j.mu.Lock()
	if j.Running {
		j.mu.Unlock()
		return false
	}
	j.Running = true // claimed here, so two clicks do not start two
	j.mu.Unlock()
	go s.findCovers(again, freeOnly)
	return true
}

// CoverLoop looks for missing covers once a day (and a little after start), so new books get one, and for the
// free books of the running events every three hours (the events are checked at that pace), so a free book has a
// cover while it is still free.
func (s *Server) CoverLoop(ctx context.Context) {
	wait := 10 * time.Minute
	daily := time.Now().Add(wait)
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		if time.Now().Before(daily) { // a three-hourly pass
			s.startCovers(false, true)
		} else {
			daily = time.Now().Add(24 * time.Hour)
			s.StartCoverFinder(false)
		}
		wait = 3 * time.Hour
	}
}

// missingCache keeps the books-with-no-cover list for a minute: working it out looks at every book's files, and
// the page asks for it again and again while the cover finder runs.
type missingCache struct {
	mu   sync.Mutex
	list []store.BriefBook
	at   time.Time
	ok   bool
	ver  uint64
}

// audioPicture says whether an audiobook has the (square) cover Audiobookshelf holds: the app shows it, so the book is not
// "without a picture", only without a book-shaped one. Asking Audiobookshelf keeps the answer on disk after the first time.
func (s *Server) audioPicture(b store.BriefBook) bool {
	item := s.Store.AudioItemID(b.ID)
	if item == "" {
		return false
	}
	_, _, ok := s.audioCover(context.Background(), item)
	return ok
}

// withoutAPicture is the books the finder couldn't help that the app also shows nothing for.
func (s *Server) withoutAPicture(books []store.BriefBook) []store.BriefBook {
	var out []store.BriefBook
	for _, b := range books {
		if !s.audioPicture(b) {
			out = append(out, b)
		}
	}
	return out
}

func (s *Server) missingForPage() []store.BriefBook {
	c := &s.missing
	c.mu.Lock()
	defer c.mu.Unlock()
	if v := s.rcache.ver.Load(); !c.ok || c.ver != v || time.Since(c.at) > time.Minute {
		c.list, c.at, c.ok, c.ver = s.withoutAPicture(s.MissingCovers()), time.Now(), true, v
	}
	return c.list
}

func (s *Server) handleMissingCovers(w http.ResponseWriter, r *http.Request) {
	missing := s.missingForPage()
	limit := 50
	if n, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && n > 0 && n <= 2000 {
		limit = n // Review covers goes through them all
	}
	list := missing[:min(len(missing), limit)]
	writeJSON(w, http.StatusOK, map[string]any{"count": len(missing), "books": list, "job": s.covers.state(), "left_out": len(s.Store.LeftOut())})
}

func (s *Server) handleFindCovers(w http.ResponseWriter, r *http.Request) {
	if !s.StartCoverFinder(true) {
		writeErr(w, http.StatusConflict, "the cover finder is already running")
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]bool{"started": true})
}

func (s *Server) handleStopCovers(w http.ResponseWriter, r *http.Request) {
	s.covers.mu.Lock()
	s.covers.stop = true
	s.covers.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// coverMisses names up to n of the books still without a cover after a run (title · author · ISBN), for the cleanup log.
func (s *Server) coverMisses(books []store.BriefBook, n int) string {
	var out []string
	for _, b := range books {
		if len(out) >= n {
			break
		}
		if !s.hasCover(b) {
			out = append(out, b.Title+" · "+b.Author+" · "+orNone(b.ISBN))
		}
	}
	return strings.Join(out, " | ")
}

// leaveOutNothingFound leaves out the library books the finder searched with nothing found anywhere, so the lists hold only
// what a person can still fix. Audiobooks that show Audiobookshelf's cover are not touched. "Show them again" undoes it.
func (s *Server) leaveOutNothingFound(books []store.BriefBook) {
	n := 0
	var names []string
	var missing []store.BriefBook
	var ids []int64
	for _, b := range books {
		if !s.hasCover(b) && !s.audioPicture(b) {
			missing, ids = append(missing, b), append(ids, b.ID)
		}
	}
	sure := map[int64]bool{}
	for _, id := range s.Store.ConfirmNothingFound(ids, time.Now(), 20*time.Hour) { // not on one search alone: a site may have been down
		sure[id] = true
	}
	for _, b := range missing {
		if !sure[b.ID] {
			continue
		}
		if s.Store.LeaveOut(b.ID) == nil {
			n++
			if len(names) < 25 {
				names = append(names, b.Title)
			}
		}
	}
	if n > 0 {
		s.cleanupNote("Cover finder: left out", fmt.Sprintf("%d books with no cover on any site: %s", n, strings.Join(names, " | ")))
		s.Store.NotifyRoutine("covers-left-out", fmt.Sprintf("Cover finder: %d books have no cover on any site it searches, so they are left out of the cover lists (Fix titles and covers → Show them again).", n), "#/admin?tab=cleanup")
	}
}

// handleShowLeftOut: POST /api/admin/covers/leave-out/reset puts every left-out book back in the cover lists.
func (s *Server) handleShowLeftOut(w http.ResponseWriter, r *http.Request) {
	if err := s.Store.ShowAllLeftOut(); err != nil {
		writeStoreErr(w, err)
		return
	}
	s.rcache.ver.Add(1)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// coverNow looks for a book's cover at once (Check a book: the person is looking at the result, so its cover comes with it, in
// at most a few seconds). The cover finder goes on looking later when this finds nothing.
func (s *Server) coverNow(ctx context.Context, b *store.Book) {
	brief := store.BriefBook{ID: b.ID, Title: b.Title, Author: b.Author, ISBN: b.ISBN}
	if s.Covers.Dir == "" || s.hasCover(brief) { // (no cover folder: a test, which must not reach the internet)
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	var hc *hardcover.Client
	if token := s.Store.RatingsToken(); token != "" {
		hc = &hardcover.Client{Token: token, URL: hardcoverURL}
	}
	s.findOneCover(ctx, s.Covers, hc, brief, nil)
}
