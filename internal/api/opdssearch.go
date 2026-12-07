package api

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zachcurry13/novelcheck/internal/delivery"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Search in the catalog (OpenSearch, which KOReader's and CrossPoint's catalog browsers use): any library book with a
// file, not only the Nightstand, each with its spice level in the summary.

const opdsSearchLimit = 30

// opdsBookEntry is a book as a catalog entry with its download link (false: no file a reader can take).
func (s *Server) opdsBookEntry(b *store.Book, self, now string) (opdsEntry, bool) {
	copies, _ := s.Store.BookCopies(b.ID)
	best, ok := delivery.BestFile(copies, false)
	if !ok || !s.insideCalibre(best.Path) {
		return opdsEntry{}, false
	}
	format := strings.ToLower(best.Format)
	mime := bookTypes[format]
	if mime == "" {
		mime = "application/octet-stream"
	}
	summary := b.SummaryVerdict
	if b.SpiceLevel != nil {
		summary = fmt.Sprintf("Spice level %d. %s", *b.SpiceLevel, summary)
	}
	href := fmt.Sprintf("%s/book/%d/%s", self, b.ID, fileName(b.Title, format))
	return opdsEntry{Title: b.Title, ID: fmt.Sprintf("urn:novelcheck:book:%d", b.ID), Updated: now, Author: b.Author,
		Summary: summary, Links: []opdsLink{{"http://opds-spec.org/acquisition", href, mime}}}, true
}

func writeOPDS(w http.ResponseWriter, feed opdsFeed) {
	w.Header().Set("Content-Type", opdsType+";charset=utf-8")
	_, _ = w.Write([]byte(xml.Header))
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	_ = enc.Encode(feed)
}

// opdsSelf is the catalog's own address as this reader uses it (with the token, or the short one).
func (s *Server) opdsSelf(r *http.Request) string {
	self := s.baseURL(r) + "/opds"
	if token := chi.URLParam(r, "token"); token != "" {
		self += "/" + token
	}
	return self
}

// handleOPDSSearchDesc: the OpenSearch description that tells a reader how to search.
func (s *Server) handleOPDSSearchDesc(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.opdsUser(w, r); !ok {
		return
	}
	w.Header().Set("Content-Type", "application/opensearchdescription+xml;charset=utf-8")
	_, _ = fmt.Fprintf(w, `%s<OpenSearchDescription xmlns="http://a9.com/-/spec/opensearch/1.1/">
  <ShortName>NovelCheck</ShortName>
  <Description>Search the family library by title or author</Description>
  <InputEncoding>UTF-8</InputEncoding>
  <Url type="%s" template="%s/search?q={searchTerms}"/>
</OpenSearchDescription>
`, xml.Header, opdsType, xmlEscape(s.opdsSelf(r)))
}

// handleOPDSSearch: GET /opds[/<token>]/search?q=: library books matching the words, kids' rules applied.
func (s *Server) handleOPDSSearch(w http.ResponseWriter, r *http.Request) {
	u, ok := s.opdsUser(w, r)
	if !ok {
		return
	}
	self := s.opdsSelf(r)
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	now := time.Now().UTC().Format(time.RFC3339)
	feed := opdsFeed{ID: "urn:novelcheck:search", Title: "NovelCheck: " + q, Updated: now, Author: "NovelCheck",
		Links: []opdsLink{{"start", self, opdsType}, {"search", self + "/search.xml", "application/opensearchdescription+xml"}}}
	if len([]rune(q)) >= 2 && len(q) <= 200 {
		books, _, _ := s.Store.ListBooks(store.BookFilter{Query: q, Limit: opdsSearchLimit, Sort: "title"}, u)
		for i := range books {
			if e, ok := s.opdsBookEntry(&books[i], self, now); ok {
				feed.Entries = append(feed.Entries, e)
			}
		}
	}
	writeOPDS(w, feed)
}

func xmlEscape(v string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(v))
	return b.String()
}
