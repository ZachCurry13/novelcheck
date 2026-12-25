package api

import (
	"context"
	"encoding/json"
	"log"
	"maps"
	"net/http"
	"strconv"
	"time"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// Highlights ("clippings") and bookmarks an Xteink keeps in step (readersync.go). Highlights also show on the book's page
// and go on to Readwise, as KOReader's do. One deleted on the reader stays in NovelCheck, like one deleted in KOReader.

// syncBlank is every field a reader may expect back, for the ones an item was sent without.
var syncBlank = map[string]map[string]any{
	store.ReaderClippings: {"spine": 0, "start_page": 0, "end_page": 0, "pages": 1, "start_word": 0, "end_word": 0, "words": 0,
		"para": nil, "chapter": "", "text": "", "note": nil, "color": nil, "created_at": 0, "layout_signature": 0,
		"start_offset": nil, "end_offset": nil},
	store.ReaderBookmarks: {"xpath": "", "percentage": 0, "summary": "", "si": nil, "pc": nil, "pp": nil, "name": ""},
}

// handleSyncItems: GET …/api/v1/clippings|bookmarks/{document}?cursor=&limit= (older readers: ?since=).
func (s *Server) handleSyncItems(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := s.kosyncUser(w, r)
		if u == nil {
			return
		}
		doc := syncDocument(w, r)
		if doc == "" {
			return
		}
		q := r.URL.Query()
		limit, _ := strconv.Atoi(q.Get("limit"))
		if limit < 1 || limit > 100 {
			limit = 50
		}
		byTime := !q.Has("cursor")
		after, _ := strconv.ParseInt(q.Get("cursor"), 10, 64)
		if byTime {
			after, _ = strconv.ParseInt(q.Get("since"), 10, 64)
		}
		list, more, err := s.Store.ReaderItems(u.ID, kind, doc, after, byTime, limit)
		if err != nil {
			setDetail(w, err)
			syncError(w, http.StatusInternalServerError, 2000, "could not read")
			return
		}
		cursor, until := int64(0), time.Now().Unix()
		if !byTime {
			cursor = after
		}
		items := make([]map[string]any, 0, len(list))
		for _, it := range list {
			one := maps.Clone(syncBlank[kind])
			_ = json.Unmarshal([]byte(it.Body), &one)
			if q.Get("format") == "reader" { // a reader with little memory asks for highlights without these
				delete(one, "note")
				delete(one, "color")
			}
			one["id"], one["revision"], one["updated_at"], one["deleted"] = it.ID, it.Revision, it.UpdatedAt, 0
			if it.Deleted {
				one["deleted"] = 1
			}
			items = append(items, one)
			cursor = it.Revision
			if more {
				until = it.UpdatedAt
			}
		}
		kosyncJSON(w, http.StatusOK, map[string]any{"document": doc, "sync_version": 2, "cursor": cursor, "until": until, "more": more, "items": items})
	}
}

// handleSyncItemsPut: PUT …/api/v1/clippings|bookmarks/{document} {"items": [up to 50]}; {"id", "deleted": 1} deletes one.
func (s *Server) handleSyncItemsPut(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := s.kosyncUser(w, r)
		if u == nil {
			return
		}
		doc := syncDocument(w, r)
		if doc == "" {
			return
		}
		var body struct {
			Items []map[string]json.RawMessage `json:"items"`
		}
		if !readSync(w, r, &body, 1<<20) {
			return
		}
		list := []store.ReaderItem{}
		ok := len(body.Items) > 0 && len(body.Items) <= 50
		for _, o := range body.Items {
			it, good := syncItem(kind, o)
			ok = ok && good
			list = append(list, it)
		}
		if !ok {
			syncError(w, http.StatusForbidden, 2003, "Invalid request")
			return
		}
		if err := s.Store.SaveReaderItems(u.ID, kind, doc, list); err != nil {
			setDetail(w, err)
			syncError(w, http.StatusInternalServerError, 2000, "could not save")
			return
		}
		if kind == store.ReaderClippings {
			s.keepSyncedHighlights(u.ID, s.kosyncBook(u.ID, doc), list)
		}
		kosyncJSON(w, http.StatusOK, map[string]any{"until": time.Now().Unix(), "accepted": len(list)})
	}
}

// syncItem reads and checks one item.
func syncItem(kind string, o map[string]json.RawMessage) (it store.ReaderItem, ok bool) {
	if json.Unmarshal(o["id"], &it.ID) != nil || !syncID.MatchString(it.ID) {
		return it, false
	}
	gone := string(o["deleted"])
	it.Deleted = gone == "1" || gone == "true"
	for _, k := range []string{"id", "deleted", "revision", "updated_at"} {
		delete(o, k)
	}
	if string(o["created_at"]) == "0" {
		delete(o, "created_at") // older firmware doesn't know when: keep a time stored before
	}
	var text string
	_ = json.Unmarshal(o["text"], &text)
	if kind == store.ReaderClippings && !it.Deleted && text == "" {
		return it, false
	}
	b, err := json.Marshal(o)
	it.Body = string(b)
	return it, err == nil && len(b) <= 16<<10
}

// keepSyncedHighlights puts a book's highlights on its page in NovelCheck.
func (s *Server) keepSyncedHighlights(userID, bookID int64, list []store.ReaderItem) {
	if bookID == 0 {
		return // a book NovelCheck doesn't know: the reader's own copy is still kept
	}
	var notes []store.Highlight
	for _, it := range list {
		var c struct {
			Text, Note, Chapter string
			At                  int64 `json:"created_at"`
		}
		if it.Deleted || json.Unmarshal([]byte(it.Body), &c) != nil {
			continue
		}
		h := store.Highlight{Text: c.Text, Note: c.Note, Chapter: c.Chapter, Device: "Xteink"}
		if c.At > 0 {
			h.TakenAt = time.Unix(c.At, 0).Format("2006-01-02 15:04:05")
		}
		notes = append(notes, h)
	}
	added, err := s.Store.SaveHighlights(userID, bookID, notes)
	if err != nil {
		log.Printf("reader highlights for user %d: %v", userID, err)
	}
	s.readwiseSoon(userID, added)
}

// readwiseSoon sends new highlights on to Readwise by itself; a failure leaves them waiting.
func (s *Server) readwiseSoon(userID int64, added int) {
	if added == 0 || s.Store.ReadwiseToken(userID) == "" {
		return
	}
	go func() {
		if err := s.pushReadwise(context.Background(), userID); err != nil {
			log.Printf("readwise for user %d: %v", userID, err)
		}
	}()
}
