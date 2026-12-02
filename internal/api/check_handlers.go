package api

import (
	"encoding/base64"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/analyzer"
	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/enrich"
	"github.com/zachcurry13/novelcheck/internal/llm"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// maxPhoto caps an uploaded cover photo (the app shrinks it to ~1024 px first).
const maxPhoto = 5 << 20

// handleCheck is Check a book: find the book from a photo or what was typed,
// show its rating if NovelCheck knows it, or start rating it right away. The
// app then polls GET /api/books/{id} until the rating is ready, which keeps
// each request short (Cloudflare Tunnel gives up after 100 seconds).
func (s *Server) handleCheck(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("async") == "1" { // run it on its own; see check_async.go
		s.startCheckJob(w, r)
		return
	}
	var body struct {
		Query string        `json:"query"` // title, author or ISBN as typed
		Image string        `json:"image"` // data:image/jpeg;base64,… of the cover
		Pick  *enrich.Found `json:"pick"`  // the book chosen from the choices offered
	}
	if !readJSON(w, r, &body, maxPhoto*4/3+4096) {
		return
	}
	ctx, trace := analyzer.WithTrace(llm.Quick(r.Context())) // a person is waiting: see llm.Quick
	r = r.WithContext(ctx)
	start := time.Now()
	look, ok := s.lookUp(w, r, body.Query, body.Image, body.Pick)
	if !ok {
		return
	}
	id := look.id
	f := look.best()
	if id == 0 {
		if better, ok := s.trueName(r.Context(), f.Title, f.Author, f.ISBN); ok { // typed as-is: save it by its true name
			f.Title, f.Author = better.Title, better.Author
			if f.ISBN == "" {
				f.ISBN = better.ISBN
			}
			id = s.Store.MatchBook(f.Title, f.Author)
		}
	}
	if id == 0 {
		var err error
		if id, err = s.saveLookup(f); err != nil {
			writeStoreErr(w, err)
			return
		}
	}
	b, err := s.Store.BookByID(id, nil)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	s.coverNow(r.Context(), b) // its cover is looked for now, with the result
	what := body.Query
	if body.Image != "" {
		what = "photo"
	}
	s.rateChecked(b, checkRun{At: start, User: auth.UserFrom(r).Username, What: what, Title: b.Title, Lookup: time.Since(start), Steps: trace.String()})
	if b.Status != "analyzed" && b.Status != "processing" {
		b.Status = "processing"
	}
	var catalogs []string
	copies, _ := s.Store.BookCopies(id)
	for _, c := range copies {
		if c.CatalogName != store.LookedUpCatalog && !contains(catalogs, c.CatalogName) {
			catalogs = append(catalogs, c.CatalogName)
		}
	}
	if u := auth.UserFrom(r); u.IsFriend() { // her check: nothing about the family's copies or wishes
		s.Store.NoteFriendCheck(u, id)
		store.HideFamily(u, b)
		writeJSON(w, http.StatusOK, map[string]any{"book": b, "rating": b.Status == "processing", "in_library": false,
			"catalogs": []string{}, "found": look.found, "source": look.source, "friend": true})
		return
	}
	if _, err := s.Store.BookByID(id, auth.UserFrom(r)); err != nil { // above this person's limit: the rating, but the library is not shown to them
		catalogs, copies = nil, nil
	}
	_, free := s.freeMatch(r.Context(), b.Title, b.Author) // a public-domain book can be added to the library with one tap
	writeJSON(w, http.StatusOK, map[string]any{"book": b, "rating": b.Status == "processing",
		"in_library": len(catalogs) > 0, "catalogs": catalogs, "found": look.found, "source": look.source,
		"my_wish": s.Store.MyWish(id, auth.UserFrom(r).ID), "free": free && len(catalogs) == 0 && mayAddFree(auth.UserFrom(r))})
}

// lookup is the book a photo or a typed title, author or ISBN points to.
type lookup struct {
	found     enrich.Found // what was read or typed, completed by Open Library
	canonical enrich.Found // for a photo: Open Library's own title and author
	source    string       // "photo" or "search"
	id        int64        // the book NovelCheck already has, or 0
}

// best is the title and author to save for a book NovelCheck doesn't have yet.
func (l lookup) best() enrich.Found {
	if l.canonical.Title != "" {
		return l.canonical
	}
	return l.found
}

// maxChoices is how many books are offered when a typed title isn't clear.
const maxChoices = 6

// lookUp finds the book a cover photo or a typed query means (Check a book
// and paper books). A typed title Open Library can't match for certain
// (every word typed in the title or author, and in only one result) gets
// {"choices": [...]} back to pick from, and comes again with pick. On
// failure, or with choices, it has already written the reply.
func (s *Server) lookUp(w http.ResponseWriter, r *http.Request, query, image string, pick *enrich.Found) (lookup, bool) {
	ctx := r.Context()
	ec := s.Worker.Enricher()
	var l lookup
	l.source = "search"
	switch query = strings.TrimSpace(query); {
	case pick != nil && strings.TrimSpace(pick.Title) != "":
		l.found = enrich.Found{Title: strings.TrimSpace(pick.Title), Author: strings.TrimSpace(pick.Author), ISBN: enrich.CleanISBN(pick.ISBN)}
	case image != "":
		img, mediaType, ok := decodePhoto(image)
		if !ok {
			writeErr(w, http.StatusBadRequest, "that photo couldn't be opened; please take it again")
			return l, false
		}
		f, sure, err := s.Worker.ReadCoverChecked(ctx, img, mediaType, func(f enrich.Found) bool { return s.realBook(ctx, f) })
		if err != nil {
			log.Printf("check a book: %v", err)
			msg := "Your AI couldn't read the cover. Type the title instead."
			if !errors.Is(err, analyzer.ErrCantSee) {
				msg = "Reading the photo failed: " + err.Error()
			}
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": msg, "detail": err.Error()})
			return l, false
		}
		l.found, l.source = f, "photo"
		l.canonical, _ = ec.FindTitle(ctx, f.Title, f.Author)
		if !sure { // no AI's reading could be confirmed: show the closest real books and let the person pick
			q := strings.TrimSpace(f.Title + " " + f.Author)
			if choices := ec.Search(ctx, q, maxChoices); len(choices) > 1 {
				writeJSON(w, http.StatusOK, map[string]any{"choices": choices, "query": q, "read": f})
				return l, false
			}
		}
	case enrich.CleanISBN(query) != "":
		f, ok := ec.Find(ctx, query)
		if !ok {
			writeErr(w, http.StatusNotFound, "no book found with that ISBN; try typing the title")
			return l, false
		}
		l.found = f
	case query != "":
		choices := ec.Search(ctx, query, maxChoices)
		switch {
		case len(choices) == 0:
			l.found = enrich.Found{Title: query} // not in Open Library: rate what was typed ("Title by Author" is the two)
			if t, a, ok := strings.Cut(query, " by "); ok && strings.TrimSpace(t) != "" && strings.TrimSpace(a) != "" {
				l.found = enrich.Found{Title: strings.TrimSpace(t), Author: strings.TrimSpace(a)}
			}
		case enrich.Sure(query, choices):
			l.found = choices[0].Found()
		default:
			writeJSON(w, http.StatusOK, map[string]any{"choices": choices, "query": query})
			return l, false
		}
	default:
		writeErr(w, http.StatusBadRequest, "type a title or take a photo of the cover")
		return l, false
	}
	l.id = s.Store.MatchBook(l.found.Title, l.found.Author)
	if l.id == 0 {
		l.id = s.Store.BookByISBN(enrich.CleanISBN(l.found.ISBN)) // the same barcode under another spelling of the title
	}
	if s.otherAuthor(l.id, l.found.Author) { // the same title by someone else is a different book
		l.id = 0
	}
	if l.id == 0 && l.canonical.Title != "" {
		id := s.Store.MatchBook(l.canonical.Title, l.canonical.Author)
		if !s.otherAuthor(id, l.canonical.Author) && !s.otherAuthor(id, l.found.Author) {
			l.id = id
		}
	}
	return l, true
}

// saveLookup adds a checked book to the "Looked up" list.
func (s *Server) saveLookup(f enrich.Found) (int64, error) {
	id, err := s.Store.UpsertBook(f.Title, f.Author, f.ISBN, "")
	if err != nil {
		return 0, err
	}
	cat, err := s.Store.EnsureCatalog(store.LookedUpCatalog, "custom")
	if err != nil {
		return 0, err
	}
	return id, s.Store.AddCopy(cat, id, "lookup:"+f.Title, "list", "")
}

// decodePhoto reads a data: URL of a JPEG, PNG or WebP photo.
func decodePhoto(dataURL string) ([]byte, string, bool) {
	head, data, ok := strings.Cut(dataURL, ",")
	mediaType := strings.TrimSuffix(strings.TrimPrefix(head, "data:"), ";base64")
	if !ok || !strings.HasSuffix(head, ";base64") ||
		(mediaType != "image/jpeg" && mediaType != "image/png" && mediaType != "image/webp") {
		return nil, "", false
	}
	img, err := base64.StdEncoding.DecodeString(data)
	if err != nil || len(img) == 0 || len(img) > maxPhoto {
		return nil, "", false
	}
	return img, mediaType, true
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
