package api

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/kosync"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// KOReader progress sync (KOReader: Tools → Progress sync → Custom sync
// server, then the NovelCheck address followed by /kosync). KOReader signs
// in with the NovelCheck name and the sync code from Profile, sent as
// x-auth-user and x-auth-key (the code's MD5). No session or CSRF header:
// the code is the key, like the KOReader catalog's address.

func kosyncJSON(w http.ResponseWriter, status int, v any) {
	if m, ok := v.(map[string]string); ok && recordable(status) {
		if id := errorID(w); id != "" {
			m["error_id"] = id // the plugin logs it, so a Kindle error can be found in the bug report
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// kosyncUser is the reader signing in, or nil (and 401 sent).
func (s *Server) kosyncUser(w http.ResponseWriter, r *http.Request) *store.User {
	if !s.Store.SettingBool(store.KeyModuleKOReader) {
		kosyncJSON(w, http.StatusUnauthorized, map[string]string{"message": "KOReader is turned off in NovelCheck (Admin → System → Features)"})
		return nil
	}
	if s.codeGuesses.blocked(remoteHost(r)) {
		kosyncJSON(w, http.StatusTooManyRequests, map[string]string{"message": "Too many wrong sync codes; try again in a few minutes"})
		return nil
	}
	u, ok := s.Store.KosyncUser(r.Header.Get("x-auth-user"), r.Header.Get("x-auth-key"))
	if !ok {
		s.codeGuesses.fail(remoteHost(r))
		kosyncJSON(w, http.StatusUnauthorized, map[string]string{"message": "Unauthorized: use your NovelCheck name and the sync code from Settings → KOReader setup"})
		return nil
	}
	return u
}

// handleKosyncCreate: KOReader's "Register" signs in, since accounts are
// NovelCheck's own; a wrong name or code is refused.
func (s *Server) handleKosyncCreate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil {
		kosyncJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}
	if s.codeGuesses.blocked(remoteHost(r)) {
		kosyncJSON(w, http.StatusTooManyRequests, map[string]string{"message": "Too many wrong sync codes; try again in a few minutes"})
		return
	}
	if _, ok := s.Store.KosyncUser(body.Username, body.Password); !ok {
		s.codeGuesses.fail(remoteHost(r))
		kosyncJSON(w, http.StatusPaymentRequired, map[string]string{"message": "Use your NovelCheck name and the sync code from Settings → KOReader"})
		return
	}
	kosyncJSON(w, http.StatusCreated, map[string]string{"username": body.Username})
}

func (s *Server) handleKosyncAuth(w http.ResponseWriter, r *http.Request) {
	if s.kosyncUser(w, r) != nil {
		kosyncJSON(w, http.StatusOK, map[string]string{"authorized": "OK"})
	}
}

// handleKosyncPut keeps the reader's place and moves the book along in
// their Nightstand when NovelCheck knows which book it is.
func (s *Server) handleKosyncPut(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	var p store.KosyncProgress
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&p); err != nil || strings.TrimSpace(p.Document) == "" {
		kosyncJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}
	p.Document = strings.ToLower(strings.TrimSpace(p.Document))
	p.Timestamp = time.Now().Unix()
	if err := s.Store.SaveKosync(u.ID, p); err != nil {
		kosyncJSON(w, http.StatusInternalServerError, map[string]string{"message": "could not save"})
		return
	}
	book := s.kosyncBook(u.ID, p.Document)
	if book == 0 && p.Metadata != nil && strings.TrimSpace(p.Metadata.Title) != "" {
		// A book NovelCheck never sent to this reader (so no fingerprint is known): the title and author
		// KOReader sends say which library book it is. Remember the fingerprint so the next sync finds it at once.
		if id := s.Store.MatchBook(p.Metadata.Title, p.Metadata.Authors); id > 0 && s.Store.Owned(id) {
			book = id
			s.Store.SetDocBook(p.Document, id)
		}
	}
	if book > 0 && p.Percentage > 0 {
		_, _ = s.Store.SyncReading(u.ID, book, p.Percentage >= store.FinishedAt)
		s.Store.AddReadingMark(u.ID, store.ReadingMark{BookID: book, Device: p.Device, Pct: min(p.Percentage, 1), At: p.Timestamp}) // the reading log's estimates
	}
	kosyncJSON(w, http.StatusOK, map[string]any{"document": p.Document, "timestamp": p.Timestamp})
}

func (s *Server) handleKosyncGet(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	if p, ok := s.Store.Kosync(u.ID, strings.ToLower(chi.URLParam(r, "document"))); ok {
		kosyncJSON(w, http.StatusOK, p)
		return
	}
	kosyncJSON(w, http.StatusOK, map[string]any{})
}

// kosyncBook finds the book a fingerprint belongs to: known already, or one
// of the files of the reader's Nightstand books (worked out now, at most 40).
func (s *Server) kosyncBook(userID int64, document string) int64 {
	if id := s.Store.DocBook(document); id > 0 {
		return id
	}
	for _, f := range s.Store.SyncFiles(userID, 40) {
		if !s.insideCalibre(f.Path) {
			continue
		}
		if sum, err := kosync.PartialMD5(f.Path); err == nil {
			s.Store.SetDocBook(sum, f.BookID)
			if sum == document {
				return f.BookID
			}
		}
	}
	return 0
}

// rememberFingerprint notes the fingerprint of a file NovelCheck sends to
// an e-reader, so KOReader's progress finds its book at once.
func (s *Server) rememberFingerprint(bookID int64, path string, names ...string) {
	if sum, err := kosync.PartialMD5(path); err == nil {
		s.Store.SetDocBook(sum, bookID)
	}
	// Readers set to match books by file name (CrossPoint's default, KOReader's "filename" option) send the MD5 of the
	// file's name instead. Remember the names this book was handed out under.
	// shortcut: two books with the same title and format get the same name; the newest download wins, which is the
	// book this reader just took. Fine for a family library; key by user if it ever mixes them up.
	for _, n := range names {
		if n = strings.TrimSpace(n); n != "" {
			sum := md5.Sum([]byte(n))
			s.Store.SetDocBook(hex.EncodeToString(sum[:]), bookID)
		}
	}
}

// handleMyKosync returns the reader's sync code ({"renew": true} makes a new one).
func (s *Server) handleMyKosync(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r)
	code, err := s.Store.KosyncCode(u.ID, r.Method == http.MethodPost)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"username": u.Username, "code": code, "path": "/kosync", "dav": "/dav/"})
}

// handleUserKosync is a kid's (or, for admins, anyone's) sync code, for a
// parent setting up their e-reader.
func (s *Server) handleUserKosync(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	target, err := s.Store.UserByID(id)
	if err != nil || target == nil {
		writeErr(w, http.StatusNotFound, "no such user")
		return
	}
	if !canManageUser(auth.UserFrom(r), target) {
		writeErr(w, http.StatusForbidden, "you can set up kids' devices; the main admin manages the other parents")
		return
	}
	code, err := s.Store.KosyncCode(target.ID, r.Method == http.MethodPost)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"username": target.Username, "code": code, "path": "/kosync", "dav": "/dav/"})
}
