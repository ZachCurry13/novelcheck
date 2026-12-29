package api

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/calibre"
	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/safe"
	"github.com/zachcurry13/novelcheck/internal/store"
	"github.com/zachcurry13/novelcheck/internal/titles"
)

// POST /api/books/{id}/confirm/save writes what a person ticked (confirmbook.go) into the Calibre entry that was read, takes it over
// here, and looks the book up again when they want that. It answers with the book as it is now; with apart, the entry gets a page of
// its own when the library has been read again.
func (s *Server) handleConfirmSave(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	var body struct {
		CalibreID int          `json:"calibre_id"`
		Changes   []bookChange `json:"changes"`
		Again     bool         `json:"again"`
	}
	if !readJSON(w, r, &body, 64<<10) {
		return
	}
	b, err := s.Store.BookByID(id, nil)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	apart := false
	if len(body.Changes) > 0 {
		var code int
		if id, apart, code, err = s.saveConfirmed(r.Context(), b, body.CalibreID, body.Changes); err != nil {
			writeErr(w, code, err.Error())
			return
		}
	}
	now, err := s.Store.BookByID(id, nil)
	if err == nil && body.Again && id == b.ID { // joined with a book of the library, that one's look-ups are right
		if err = s.Store.LookAgain(id, apart); err == nil && now.NormKey != b.NormKey {
			err = s.Store.ForgetRating(id)
		}
		if err == nil {
			s.lookUpAgain(id)
			now, err = s.Store.BookByID(id, nil)
		}
	}
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"book": now, "apart": apart})
}

// saveConfirmed writes the changes into Calibre, then here. code is the answer's status when it could not.
func (s *Server) saveConfirmed(ctx context.Context, b *store.Book, calibreID int, changes []bookChange) (id int64, apart bool, code int, err error) {
	if !slices.Contains(s.Store.CalibreIDs(b.ID), calibreID) {
		return 0, false, http.StatusConflict, errors.New("that Calibre entry isn't this book's any more: look again")
	}
	if s.Store.Setting(store.KeyCalibreSrvURL) == "" {
		return 0, false, http.StatusBadRequest, errors.New("set up the calibre Content server connection first (Admin → E-readers & Delivery → Calibre Library)")
	}
	if !s.titleMu.TryLock() {
		return 0, false, http.StatusConflict, errors.New("a title is already being saved in Calibre; wait for it to finish")
	}
	defer s.titleMu.Unlock()
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Minute) // not stopped by leaving the page
	defer cancel()
	cal := s.calibreClient()
	have, err := cal.Details(ctx, []int{calibreID})
	if err != nil {
		return 0, false, http.StatusBadGateway, err
	}
	d, found := have[calibreID]
	if !found || !sameCalibreTitle(d.Title, b.Title) && !sameCalibreTitle(d.Title, b.TitleFix) {
		return 0, false, http.StatusConflict, fmt.Errorf("nothing was changed: calibre's book #%d is “%s” there, not “%s”. Read the library again (Library cleanup), then look once more", calibreID, d.Title, b.Title)
	}
	now := *b
	fields := [][]any{}
	for _, c := range changes {
		to := strings.TrimSpace(c.To)
		wrong := len(to) > 300
		switch c.Field {
		case "title":
			if wrong = wrong || to == ""; !wrong {
				now.Title = titles.Clean(to)
				fields = append(fields, []any{"title", to})
			}
		case "author":
			if wrong = wrong || to == ""; !wrong {
				now.Author = to
				fields = append(fields, []any{"authors", strings.Split(to, " & ")})
			}
		case "series":
			if wrong = wrong || c.Number < 0 || c.Number > 9999; !wrong {
				now.Series, now.SeriesIndex = to, c.Number
				if fields = append(fields, []any{"series", to}); to != "" { // the number goes last: calibre sets it on the series just given
					fields = append(fields, []any{"series_index", c.Number})
				}
			}
		case "isbn":
			isbns := epub.ISBNsIn("ISBN " + to)
			if wrong = len(isbns) != 1; !wrong {
				now.ISBN = isbns[0]
				ids := maps.Clone(d.Identifiers)
				if ids == nil {
					ids = map[string]string{}
				}
				ids["isbn"] = isbns[0]
				fields = append(fields, []any{"identifiers", ids})
			}
		case "description":
			if wrong = len(to) > 20000; !wrong {
				now.Description = calibre.StripHTML(to)
				fields = append(fields, []any{"comments", to})
			}
		default:
			wrong = true
		}
		if wrong {
			return 0, false, http.StatusBadRequest, fmt.Errorf("the new %s doesn't look right", c.Field)
		}
	}
	unchanged := !s.Store.ChangedInCalibre(b.ID)
	if found, err := cal.SetFields(ctx, calibreID, fields); err != nil {
		return 0, false, http.StatusBadGateway, err
	} else if !found {
		return 0, false, http.StatusConflict, fmt.Errorf("nothing was changed: calibre has no book #%d any more", calibreID)
	}
	s.noteConfirmed(b, calibreID, changes)
	if id, apart, err = s.Store.CorrectBook(b, now); err != nil {
		return 0, false, http.StatusInternalServerError, err
	}
	if !apart {
		s.Store.SaveIdentity(id, now.Title, now.Author, now.ISBN)
		s.Store.MarkName(id, 2)
	}
	var ours []int64 // rated already, and only we changed it: its rating isn't out of date
	if unchanged && !apart {
		ours = []int64{id}
	}
	s.syncSoon(ours) // calibre moved its files
	return id, apart, 0, nil
}

// lookUpAgain finds a book's description, and what Hardcover's readers say of it, by the name it has now, and has it rated again.
func (s *Server) lookUpAgain(id int64) {
	safe.Go("looking a book up again", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		b, err := s.Store.BookByID(id, nil)
		if err != nil {
			return
		}
		if token := s.Store.RatingsToken(); token != "" {
			s.fillRatings(ctx, token, []store.RatingToCheck{{ID: id, Title: b.Title, Author: b.Author, ISBN: b.ISBN}})
		}
		s.Covers.Drop(s.coverName(id)) // one that was found for the other name
		s.Covers.Forget(s.coverName(id))
		if b, err = s.Store.BookByID(id, nil); err != nil {
			return
		}
		s.coverNow(ctx, b)
		if b.Blurb == "" {
			blurb, _ := s.Worker.Enricher().Blurb(ctx, b.Title, b.Author, b.ISBN, b.Description)
			_ = s.Store.SetBlurb(id, blurb)
		}
		if !store.KeepsRating(b) {
			s.Worker.Enqueue(true, id)
		}
		s.rcache.bump()
	})
}

// noteConfirmed writes what changed in the cleanup log, with what was there before.
func (s *Server) noteConfirmed(b *store.Book, calibreID int, changes []bookChange) {
	var said []string
	for _, c := range changes {
		to := c.To
		if c.Field == "series" && to != "" {
			to += " #" + num(c.Number)
		}
		said = append(said, fmt.Sprintf("%s “%s” → “%s”", c.Field, firstChars(c.Now, 80), firstChars(to, 80)))
	}
	s.cleanupNote("Confirmed from the first pages", fmt.Sprintf("“%s” by %s (Calibre #%d): %s.", b.Title, b.Author, calibreID, strings.Join(said, "; ")))
}
