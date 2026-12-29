package api

import (
	"context"
	"errors"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/store"
	"github.com/zachcurry13/novelcheck/internal/titles"
)

// Books from an e-reader's backup that the library doesn't have go into Calibre by themselves, as EPUB when Calibre can make
// one. What can't, or could be a second copy, waits for an admin with the reason (Admin, E-readers & Delivery).

// KeyKindleToCalibre switches that off ("false").
const KeyKindleToCalibre = "kindle_add_to_calibre"

// addsBackedUp says whether the books u's e-readers back up go into Calibre by themselves.
func (s *Server) addsBackedUp(u *store.User) bool {
	return u.MayUpload() && s.Store.Setting(KeyKindleToCalibre) != "false" && s.Store.Setting(store.KeyCalibreSrvURL) != ""
}

func (s *Server) copyOf(k store.KindleUnknown) string {
	return filepath.Join(s.kindleDir(k.UserID, k.Device), filepath.FromSlash(k.Path))
}

// keptOut says why a file of a backup can't go into Calibre, "" when it can.
func (s *Server) keptOut(k store.KindleUnknown) string {
	file := s.copyOf(k)
	info, err := os.Stat(file)
	switch {
	case err != nil:
		return "the backup doesn't have it any more"
	case kindleLocked(file):
		return "it is protected: only the account it was bought with can open it"
	case !ebookExts[ext(file)]:
		return "Calibre can't take this kind of file"
	case info.Size() > maxEbookBytes:
		return "it is over 200 MB"
	}
	return ""
}

// addBackedUp adds the files that are marked for it, ten at a time so that they soon show up in NovelCheck. When Calibre can't be
// reached they stay marked for the next time.
func (s *Server) addBackedUp(ctx context.Context) {
	if s.syncPending() || !importMu.TryLock() { // the last ones added aren't in NovelCheck's list yet, and would go in twice
		return
	}
	defer importMu.Unlock()
	var added []string
	tried := map[string]bool{}
	for _, k := range s.Store.KindleUnknownsToAdd() {
		u, err := s.Store.UserByID(k.UserID)
		if key := strings.ToLower(k.Title); err != nil || tried[key] || !u.IsAdmin() && s.Store.UploadsToday(u.ID) >= maxUploadsPerDay {
			continue // the same book from another e-reader waits until the first is in the list; and there is another day
		} else {
			tried[key] = true
		}
		title, why, err := s.addFromBackup(ctx, k)
		switch {
		case why != "":
			s.Store.MarkKindleUnknown(k.ID, 0, why)
		case err == nil:
			s.Store.DropKindleUnknown(k.ID)
		}
		if title != "" {
			added = append(added, "“"+title+"”")
		}
		if err != nil || len(added) == 10 {
			break
		}
	}
	if len(added) > 0 {
		s.syncSoon(nil)
		s.Store.Notify("info", "import", "Added "+count(len(added), "book")+" from an e-reader's backup to the library: "+strings.Join(added, ", ")+".", "#/library")
	}
}

// addFromBackup adds one file and gives its title, or why it has to wait for an admin. Both are "" when the library has the book
// already. An error is Calibre not answering.
func (s *Server) addFromBackup(ctx context.Context, k store.KindleUnknown) (title, why string, err error) {
	if why := s.keptOut(k); why != "" {
		return "", why, nil
	}
	file := s.copyOf(k)
	if k.Adding == store.AddingItself { // nobody looked at it: it must not become a second copy, or bring back what was removed
		here, why := s.maybeInLibrary(file, k.Filename)
		if here || why != "" {
			return "", why, nil
		}
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return "", "it can't be read", nil
	}
	cal := s.calibreClient()
	id, err := s.addFile(ctx, cal, filepath.Base(file), data, k.Adding != store.AddingItself)
	var away *url.Error
	var here *hereAlready
	switch {
	case errors.As(err, &here) && here.Sure:
		return "", "", nil
	case errors.As(err, &away) && away.Timeout():
		return "", "Calibre took too long with it", err
	case errors.As(err, &away):
		return "", "", err
	case err != nil:
		return "", err.Error(), nil
	}
	s.Store.NoteUpload(strconv.Itoa(id), k.UserID)
	res := s.checkUpload(ctx, cal, id, filepath.Base(file)) // the title and author, where Hardcover is sure
	if title, _ = res["title"].(string); title == "" {
		title = k.Title
	}
	switch from := strings.ToUpper(strings.TrimPrefix(ext(file), ".")); from {
	case "MOBI", "AZW3", "FB2", "KEPUB":
		if why := s.convertOne(cal, id, from); why != "" {
			log.Printf("a book from a backup stays %s, as Calibre couldn't make an EPUB of it: %s", from, why)
		}
	}
	return title, "", nil
}

// maybeInLibrary says whether the library has a file's book, or why that is for an admin to say.
func (s *Server) maybeInLibrary(file, name string) (here bool, why string) {
	own, author, _ := epub.Meta(file)
	id := s.Store.MatchDeviceBook(store.MatchRef{Filename: name, Title: own, Authors: author})
	if id > 0 && s.Store.Owned(id) && !s.otherWriter(id, author, name) {
		return true, ""
	}
	called := []titles.Guess{{Title: own, Author: author}}
	if own == "" {
		called = titles.FromFilename(name)
		if named := slices.DeleteFunc(slices.Clone(called), func(g titles.Guess) bool { return g.Author == "" }); len(named) > 0 {
			called = named
		}
	}
	for _, g := range called {
		if b, err := s.Store.BookByID(s.Store.Resembling(g.Title, g.Author), nil); err == nil {
			if same, known := s.sameBook(file, b.ID); same {
				return true, ""
			} else if !known {
				return false, "it may be “" + b.Title + "” by " + b.Author + ", which the library has"
			}
		}
		if s.Store.RemovedTitle(g.Title) {
			return false, "a book with this title was removed from Calibre"
		}
	}
	return false, ""
}
