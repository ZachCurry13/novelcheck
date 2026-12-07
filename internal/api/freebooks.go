package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/calibresrv"
	"github.com/zachcurry13/novelcheck/internal/freebooks"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Free books: a book in the public domain (Project Gutenberg) can be put in the family library with one tap, from Check a book, the
// KOReader plugin or the Kindle app. It goes into Calibre the way an upload does (checked with Hardcover), then shows up in the
// library like any book. Only a book whose title and author agree with the catalog's is offered, and only a person who may add
// books can add one (admins, parents and people an admin allowed).

var freeClientOnce sync.Once
var freeClientDefault *freebooks.Client

func (s *Server) freeClient() *freebooks.Client {
	if s.Free != nil {
		return s.Free
	}
	freeClientOnce.Do(func() { freeClientDefault = freebooks.New() })
	return freeClientDefault
}

// freeMatch is the free copy of a book, if any (the answer is kept for hours, so this is cheap to ask again).
func (s *Server) freeMatch(ctx context.Context, title, author string) (freebooks.Match, bool) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second) // a page must not wait long for a third party (and after one failure nothing waits for ten minutes)
	defer cancel()
	return s.freeClient().Find(ctx, title, author)
}

var warming sync.Map // titles being looked up in the background

// freeKnown is whether a free copy exists, from what is already known: it never waits for the internet. When it is not known yet it
// is looked up in the background, so the next time the answer is there (the book's window also asks for it separately).
func (s *Server) freeKnown(title, author string) bool {
	c := s.freeClient()
	if m, ok, known := c.Cached(title, author); known {
		_ = m
		return ok
	}
	key := strings.ToLower(title + "|" + author)
	if _, busy := warming.LoadOrStore(key, true); busy {
		return false
	}
	go func() {
		defer warming.Delete(key)
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		c.Find(ctx, title, author)
	}()
	return false
}

// mayAddFree: who may put a free book in the library.
func mayAddFree(u *store.User) bool {
	return u != nil && u.Role != store.RoleFriend && (u.MayUpload() || u.CanManage())
}

// addFree fetches the free copy and adds it to Calibre. It returns the title it was added as.
func (s *Server) addFree(ctx context.Context, u *store.User, title, author string) (string, int, error) {
	if !mayAddFree(u) {
		return "", http.StatusForbidden, errors.New("an admin has to switch on adding books for you")
	}
	if s.Store.Setting(store.KeyCalibreSrvURL) == "" {
		return "", http.StatusBadRequest, errors.New("adding books isn't set up yet: ask an admin")
	}
	if !u.IsAdmin() && s.Store.UploadsToday(u.ID) >= maxUploadsPerDay {
		return "", http.StatusTooManyRequests, errors.New("that's " + strconv.Itoa(maxUploadsPerDay) + " books today: try again tomorrow")
	}
	h, ok := s.findFree(ctx, title, author)
	if !ok {
		if o := s.freeOptions(); o.GutenbergDaily > 0 && s.usedToday("gutenberg") >= o.GutenbergDaily {
			return "", http.StatusTooManyRequests, errors.New("today's limit of books from Project Gutenberg is used up: try again tomorrow")
		}
		return "", http.StatusNotFound, errors.New("there is no free copy of that book")
	}
	fctx, cancel := context.WithTimeout(ctx, 4*time.Minute) // the public mirrors can be slow
	defer cancel()
	data, err := s.fetchFree(fctx, h)
	if err != nil {
		var slow interface{ Timeout() bool }
		if errors.As(err, &slow) && slow.Timeout() {
			return "", http.StatusBadGateway, errors.New("the free library is too slow right now and the book didn't arrive: try again later")
		}
		return "", http.StatusBadGateway, errors.New("the free library couldn't send it: " + err.Error())
	}
	return s.addEpub(ctx, u, h.Title, data, h.From)
}

// addEpub puts an EPUB in Calibre for u (named by title), checks it with Hardcover and tells NovelCheck to read Calibre again.
func (s *Server) addEpub(ctx context.Context, u *store.User, title string, data []byte, where string) (string, int, error) {
	name := sanitizeFilename(strings.TrimSpace(title)) + ".epub"
	cal := s.calibreClient()
	id, err := cal.AddBook(ctx, name, data)
	if errors.Is(err, calibresrv.ErrDuplicate) {
		return title, http.StatusConflict, errors.New("that book is already in the library")
	}
	if err != nil {
		return "", http.StatusBadGateway, errors.New("the library couldn't take it: " + err.Error())
	}
	s.Store.NoteUpload(strconv.Itoa(id), u.ID)
	s.checkUpload(ctx, cal, id) // the title and author as Hardcover has them, where it is sure
	s.syncSoon(nil)             // NovelCheck reads Calibre again so the book shows up
	s.Store.NotifyRoutine("free-book", "Added “"+title+"” ("+where+") to the library for "+u.Username+".", "#/library")
	return title, http.StatusOK, nil
}

// handleFree: GET /api/free?title=&author= says whether a free copy exists.
func (s *Server) handleFree(w http.ResponseWriter, r *http.Request) {
	if !mayAddFree(auth.UserFrom(r)) { // someone who cannot add it is not offered it
		writeJSON(w, http.StatusOK, map[string]any{"free": false, "can_add": false})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second) // catalogs set to search by themselves are asked too
	defer cancel()
	h, ok := s.findFree(ctx, r.URL.Query().Get("title"), r.URL.Query().Get("author"))
	writeJSON(w, http.StatusOK, map[string]any{"free": ok, "from": h.From, "can_add": true, "looked_in": 1 + len(s.autoCatalogs())})
}

// handleFreeBrowse: GET /api/free/browse?q=&topic=&page= lists free books to look through (anyone signed in may look; adding needs
// mayAddFree, which the page's `can_add` says).
func (s *Server) handleFreeBrowse(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	p, err := s.freeClient().List(ctx, q.Get("q"), q.Get("topic"), page)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "the free library isn't answering: try again in a minute")
		return
	}
	items := p.Items[:0]
	for _, it := range p.Items {
		if !s.inCalibre(it.Title, it.Author) { // already in the library: nothing to add, so not offered
			items = append(items, it)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "more": p.More, "can_add": mayAddFree(auth.UserFrom(r))})
}

// inCalibre says whether the Calibre library already has this book (an audiobook or paper copy alone doesn't count:
// the free e-book can still be added).
func (s *Server) inCalibre(title, author string) bool {
	id := s.Store.MatchBook(title, author)
	if id == 0 {
		return false
	}
	copies, _ := s.Store.BookCopies(id)
	for _, c := range copies {
		if c.Source == "calibre" {
			return true
		}
	}
	return false
}

// handleFreeCover: GET /api/free/cover/{id} is the cover of a free book (Gutenberg's own picture, passed on; kept a week by the browser).
func (s *Server) handleFreeCover(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		http.NotFound(w, r)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	data, err := s.freeClient().Cover(ctx, int(id))
	if err != nil || len(data) == 0 {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "private, max-age=604800")
	_, _ = w.Write(data)
}

// handleFreeAdd: POST /api/free/add {"title", "author"}.
func (s *Server) handleFreeAdd(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title  string `json:"title"`
		Author string `json:"author"`
	}
	if !readJSON(w, r, &body, 2<<10) {
		return
	}
	u := auth.UserFrom(r)
	title, status, err := s.addFree(r.Context(), u, body.Title, body.Author)
	if err != nil {
		writeErr(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"title": title, "book_id": s.waitForLibraryBook(r.Context(), title, body.Title, body.Author)})
}

// handlePluginFreeAdd: POST /kosync/plugin/free-add {"title", "author"}, the same for the e-reader.
func (s *Server) handlePluginFreeAdd(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	var body struct {
		Title  string `json:"title"`
		Author string `json:"author"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<10)).Decode(&body); err != nil {
		kosyncJSON(w, http.StatusBadRequest, map[string]string{"message": "which book?"})
		return
	}
	title, status, err := s.addFree(r.Context(), u, body.Title, body.Author)
	if err != nil {
		kosyncJSON(w, status, map[string]string{"message": err.Error()})
		return
	}
	kosyncJSON(w, http.StatusOK, map[string]any{"title": title, "book_id": s.waitForLibraryBook(r.Context(), title, body.Title, body.Author)})
}

// handlePluginFree: GET /kosync/plugin/free?title=&author= says whether a free copy exists.
func (s *Server) handlePluginFree(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	if !mayAddFree(u) {
		kosyncJSON(w, http.StatusOK, map[string]any{"free": false, "can_add": false})
		return
	}
	h, ok := s.findFree(ctx, r.URL.Query().Get("title"), r.URL.Query().Get("author"))
	kosyncJSON(w, http.StatusOK, map[string]any{"free": ok, "from": h.From, "can_add": true})
}

// handlePluginFreeSearch: GET /kosync/plugin/free-search?q= lists free books for the e-reader's Free books menu (the most
// downloaded classics when q is empty). Adding one goes through free-add by title and author.
func (s *Server) handlePluginFreeSearch(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	topic := ""
	if q == "" {
		topic = "Classics"
	}
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	p, err := s.freeClient().List(ctx, q, topic, 1)
	if err != nil {
		kosyncJSON(w, http.StatusBadGateway, map[string]string{"message": "The free library isn't answering: try again in a minute."})
		return
	}
	kosyncJSON(w, http.StatusOK, map[string]any{"books": p.Items, "can_add": mayAddFree(u)})
}

// waitForLibraryBook is the id of the book just added once NovelCheck has read Calibre again and shows it as owned (up to 12 seconds),
// or 0: so an e-reader can go straight on to "Add to Nightstand".
func (s *Server) waitForLibraryBook(ctx context.Context, titles ...string) int64 {
	author := titles[len(titles)-1]
	for i := 0; i < 12; i++ {
		for _, t := range titles[:len(titles)-1] {
			if id := s.Store.MatchBook(t, author); id > 0 && s.Store.Owned(id) {
				return id
			}
		}
		select {
		case <-ctx.Done():
			return 0
		case <-time.After(time.Second):
		}
	}
	return 0
}
