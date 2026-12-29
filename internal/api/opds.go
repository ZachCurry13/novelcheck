package api

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/xml"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zachcurry13/novelcheck/internal/delivery"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// KOReader (and other e-reader apps) read an OPDS 1.2 catalog. Each person's
// private address /opds/<token> lists their Nightstand with download links; the
// token stands in for signing in, which KOReader can't do.

type opdsLink struct {
	Rel  string `xml:"rel,attr"`
	Href string `xml:"href,attr"`
	Type string `xml:"type,attr"`
}

type opdsEntry struct {
	Title   string     `xml:"title"`
	ID      string     `xml:"id"`
	Updated string     `xml:"updated"`
	Author  string     `xml:"author>name"`
	Summary string     `xml:"summary"`
	Links   []opdsLink `xml:"link"`
}

type opdsFeed struct {
	XMLName xml.Name    `xml:"http://www.w3.org/2005/Atom feed"`
	ID      string      `xml:"id"`
	Title   string      `xml:"title"`
	Updated string      `xml:"updated"`
	Author  string      `xml:"author>name"`
	Links   []opdsLink  `xml:"link"`
	Entries []opdsEntry `xml:"entry"`
}

const opdsType = "application/atom+xml;profile=opds-catalog;kind=acquisition"

var bookTypes = map[string]string{"epub": "application/epub+zip", "pdf": "application/pdf",
	"mobi": "application/x-mobipocket-ebook", "azw3": "application/vnd.amazon.ebook", "azw": "application/vnd.amazon.ebook"}

// opdsUser checks who is asking and that KOReader delivery is switched on:
// the private token in the address, or, at the short address /opds, the
// NovelCheck name and sync code as KOReader's Username and Password.
func (s *Server) opdsUser(w http.ResponseWriter, r *http.Request) (*store.User, bool) {
	if !s.Store.SettingBool(store.KeyModuleKOReader) {
		http.NotFound(w, r)
		return nil, false
	}
	if token := chi.URLParam(r, "token"); token != "" {
		u, err := s.Store.UserByOPDSToken(token)
		if err != nil {
			http.NotFound(w, r)
			return nil, false
		}
		return u, true
	}
	if s.codeGuesses.blocked(remoteHost(r)) {
		http.Error(w, "Too many wrong sync codes; try again in a few minutes", http.StatusTooManyRequests)
		return nil, false
	}
	name, pass, ok := r.BasicAuth()
	sum := md5.Sum([]byte(pass))
	u, good := s.Store.KosyncUser(name, hex.EncodeToString(sum[:]))
	if !ok || !good {
		if ok && name != "" {
			s.codeGuesses.fail(remoteHost(r))
		}
		w.Header().Set("WWW-Authenticate", `Basic realm="NovelCheck"`)
		http.Error(w, "Use your NovelCheck username and the sync code from Kindle → Setup", http.StatusUnauthorized)
		return nil, false
	}
	return u, true
}

// baseURL is the address the e-reader used to reach us (http or https).
func (s *Server) baseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || (s.Cfg.TrustProxy && r.Header.Get("X-Forwarded-Proto") == "https") {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

func (s *Server) handleOPDSFeed(w http.ResponseWriter, r *http.Request) {
	u, ok := s.opdsUser(w, r)
	if !ok {
		return
	}
	self := s.opdsSelf(r)
	now := time.Now().UTC().Format(time.RFC3339)
	feed := opdsFeed{ID: "urn:novelcheck:up-next:" + u.Username, Title: "NovelCheck: Nightstand for " + u.Username,
		Updated: now, Author: "NovelCheck",
		Links: []opdsLink{{"self", self, opdsType}, {"start", self, opdsType}, {"search", self + "/search.xml", "application/opensearchdescription+xml"}}}
	items, _ := s.Store.ListQueue(u.ID, false)
	for _, it := range items {
		b, err := s.Store.BookByID(it.BookID, u) // kids' rules still apply
		if err != nil {
			continue
		}
		if e, ok := s.opdsBookEntry(b, self, now); ok {
			feed.Entries = append(feed.Entries, e)
		}
	}
	writeOPDS(w, feed)
}

// handleOPDSBook sends the book file to the e-reader.
func (s *Server) handleOPDSBook(w http.ResponseWriter, r *http.Request) {
	u, ok := s.opdsUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(r, "id")
	if !ok {
		http.NotFound(w, r)
		return
	}
	s.serveBook(w, r, u, id)
}

// serveBook sends a book's best file to a reader (the OPDS catalog and the
// KOReader plugin both use it) and says whether there was one; kids' rules still apply.
func (s *Server) serveBook(w http.ResponseWriter, r *http.Request, u *store.User, id int64) bool {
	b, err := s.Store.BookByID(id, u)
	if err != nil {
		http.NotFound(w, r)
		return false
	}
	copies, _ := s.Store.BookCopies(id)
	best, ok := delivery.BestFile(copies, false)
	if !ok || !s.insideCalibre(best.Path) {
		http.NotFound(w, r)
		return false
	}
	f, err := os.Open(best.Path)
	if err != nil {
		http.NotFound(w, r)
		return false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		http.NotFound(w, r)
		return false
	}
	format := strings.ToLower(best.Format)
	if mime := bookTypes[format]; mime != "" {
		w.Header().Set("Content-Type", mime)
	}
	name := fileName(b.Title, format)
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	if r.Method == http.MethodGet {
		go s.rememberFingerprint(id, best.Path, name, chi.URLParam(r, "name")) // KOReader's progress sync names the book by these
	}
	http.ServeContent(w, r, filepath.Base(best.Path), st.ModTime(), f)
	return true
}

// fileName makes a safe download name like "Pride-and-Prejudice.epub".
func fileName(title, format string) string {
	name := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			return r
		case r == ' ' || r == '-' || r == '_':
			return '-'
		}
		return -1
	}, title)
	if name = strings.Trim(name, "-"); name == "" {
		name = "book"
	}
	return name + "." + format
}
