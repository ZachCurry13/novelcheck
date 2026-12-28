package api

import (
	"encoding/json"
	"log"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/delivery"
	"github.com/zachcurry13/novelcheck/internal/store"
)

func (s *Server) handleListQueue(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r)
	var items []store.QueueItem
	var err error
	if r.URL.Query().Get("hidden") == "1" {
		items, err = s.Store.HiddenQueue(u.ID)
	} else {
		items, err = s.Store.ListQueue(u.ID, r.URL.Query().Get("all") == "1")
	}
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	if items == nil {
		items = []store.QueueItem{}
	}
	if u.IsFriend() { // "owned" is her own library, and nothing is delivered from the family's files
		ids := make([]int64, len(items))
		for i := range items {
			ids[i] = items[i].BookID
		}
		mine := s.Store.FriendOwns(u, ids)
		for i := range items {
			items[i].Owned = mine[items[i].BookID]
		}
		writeJSON(w, http.StatusOK, items)
		return
	}
	progress := s.Store.ReadingProgress(u.ID)
	for i := range items {
		if p, ok := progress[items[i].BookID]; ok {
			items[i].Progress = &p
		}
		items[i].File = "none"
		if items[i].Owned && items[i].Status != "finished" {
			_, items[i].File = s.fileFor(items[i].BookID, u.DeliveryMethod == "email")
		}
		if _, err := s.Store.BookByID(items[i].BookID, u); err != nil { // rated over their limits since: no page of it opens and no reader gets it
			items[i].File = "limits"
		}
	}
	writeJSON(w, http.StatusOK, items)
}

// fileFor is the file Start Reading would deliver and what kind it is:
// "send" (one the reader's delivery takes; email takes only EPUB and PDF),
// "other" (only formats Amazon no longer takes by email) or "none".
func (s *Server) fileFor(bookID int64, email bool) (store.BookCopy, string) {
	copies, err := s.Store.BookCopies(bookID)
	if err != nil {
		return store.BookCopy{}, "none"
	}
	if best, ok := delivery.BestFile(copies, email); ok && s.insideCalibre(best.Path) {
		return best, "send"
	}
	if best, ok := delivery.BestFile(copies, false); ok && email && s.insideCalibre(best.Path) {
		return best, "other"
	}
	return store.BookCopy{}, "none"
}

func (s *Server) handleEnqueue(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r)
	var body struct {
		BookID int64 `json:"book_id"`
	}
	if !readJSON(w, r, &body, 1<<10) {
		return
	}
	// Visibility check: restricted users can't queue titles they can't see.
	if _, err := s.Store.BookByID(body.BookID, u); err != nil {
		writeStoreErr(w, err)
		return
	}
	if err := s.Store.Enqueue(u.ID, body.BookID); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]bool{"ok": true})
}

// handleReorderQueue persists a SortableJS drag-and-drop ordering.
func (s *Server) handleReorderQueue(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDs []int64 `json:"ids"`
	}
	if !readJSON(w, r, &body, 256<<10) {
		return
	}
	if err := s.Store.ReorderQueue(auth.UserFrom(r).ID, body.IDs); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleDequeue(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := s.Store.RemoveFromQueue(auth.UserFrom(r).ID, id); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// handleHideQueueItem hides a book from your Nightstand, or brings it back
// ({"hidden": false}). Hidden books stay in the library and are not added
// again by the e-reader.
func (s *Server) handleHideQueueItem(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	body := struct {
		Hidden *bool `json:"hidden"`
	}{}
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&body)
	hidden := body.Hidden == nil || *body.Hidden
	if err := s.Store.SetQueueHidden(auth.UserFrom(r).ID, id, hidden); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// handleStartReading delivers the book per the user's preference and moves
// it from Queued to Currently Reading.
func (s *Server) handleStartReading(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r)
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	item, err := s.Store.QueueItem(u.ID, id)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	b, err := s.Store.BookByID(item.BookID, u)
	if err != nil {
		writeStoreErr(w, err) // profile rules changed since it was queued
		return
	}
	if u.IsFriend() { // she reads her own copy: nothing is sent, and the family isn't told
		if err := s.Store.SetQueueStatus(u.ID, id, "reading", "Marked as reading"); err != nil {
			writeStoreErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "reading", "delivery_note": "Marked as reading"})
		return
	}
	note := "📕 Paper book: marked as reading"
	if !s.Store.PaperOnly(item.BookID) { // a printed book has nothing to send
		if note, err = s.deliver(u, item.BookID); err != nil {
			writeErr(w, http.StatusBadGateway, "delivery failed: "+err.Error())
			return
		}
	}
	if err := s.Store.SetQueueStatus(u.ID, id, "reading", note); err != nil {
		writeStoreErr(w, err)
		return
	}
	s.Store.NotifyRoutine("reading", u.Username+" started reading “"+b.Title+"”: "+note, "")
	s.pushReading(u, b.Title, note)
	writeJSON(w, http.StatusOK, map[string]string{"status": "reading", "delivery_note": note})
}

func (s *Server) deliver(u *store.User, bookID int64) (string, error) {
	switch u.DeliveryMethod {
	case "koreader":
		if !s.Store.SettingBool(store.KeyModuleKOReader) {
			return "Marked as reading (KOReader sync is turned off)", nil
		}
		if _, kind := s.fileFor(bookID, false); kind != "send" {
			return "Marked as reading (the library has no file of it for KOReader)", nil
		}
		return "Ready in your KOReader catalog (Nightstand)", nil
	case "email":
		if !s.Store.SettingBool(store.KeyModuleKindle) {
			return "Marked as reading (Send-to-Kindle is turned off)", nil
		}
		// A book with nothing Amazon takes is just marked as reading: the
		// reader may have it already (a paper copy, a Kindle purchase).
		best, kind := s.fileFor(bookID, true)
		switch kind {
		case "other":
			return "Marked as reading. Nothing was sent: the library only has it as " + strings.ToUpper(best.Format) +
				", which Amazon doesn't take by email. An admin can convert it to EPUB (Admin → Calibre Library → Formats).", nil
		case "none":
			return "Marked as reading. Nothing was sent: the library has no EPUB or PDF of it.", nil
		}
		cfg := delivery.SMTPConfig{
			Host:     s.Store.Setting(store.KeySMTPHost),
			Port:     s.Store.Setting(store.KeySMTPPort),
			Username: s.Store.Setting(store.KeySMTPUser),
			Password: s.Store.Setting(store.KeySMTPPassword),
			From:     s.Store.Setting(store.KeySMTPFrom),
		}
		if err := delivery.SendFile(cfg, u.KindleEmail, best.Path); err != nil {
			log.Printf("send-to-kindle for user %d failed: %v", u.ID, err)
			s.Store.Notify("warning", "delivery", "Send-to-Kindle failed: "+err.Error(), "#/admin")
			return "", err
		}
		return "Emailed " + filepath.Base(best.Path) + " to " + u.KindleEmail, nil
	default:
		return "Marked as reading (no delivery method set)", nil
	}
}

func (s *Server) handleFinishReading(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r)
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	it, err := s.Store.QueueItem(u.ID, id)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	if err := s.Store.SetQueueStatus(u.ID, id, "finished", ""); err != nil {
		writeStoreErr(w, err)
		return
	}
	out := map[string]any{"status": "finished"}
	if b, err := s.Store.BookByID(it.BookID, u); err == nil {
		if next := s.nextInSeries(u, b, ""); next != nil {
			out["next"], out["series"] = next, b.Series
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// handlePauseReading: POST /api/queue/{id}/pause puts a book being read back at the top of the Nightstand.
func (s *Server) handlePauseReading(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r)
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	if _, err := s.Store.QueueItem(u.ID, id); err != nil {
		writeStoreErr(w, err)
		return
	}
	if err := s.Store.PauseQueueItem(u.ID, id); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "queued"})
}
