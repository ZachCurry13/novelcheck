package api

import (
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/store"
	"github.com/zachcurry13/novelcheck/internal/titles"
)

// Backups without the library's books: a book on an e-reader that the library has in the same format isn't copied. The backup
// keeps a note of it (backup_books), and a restore gives the library's file.

// libraryFile is the library's own file of a book with this extension (".epub"), when u may see the book.
func (s *Server) libraryFile(u *store.User, bookID int64, extension string) (string, bool) {
	if _, err := s.Store.BookByID(bookID, u); err != nil {
		return "", false
	}
	copies, _ := s.Store.OwnCopies(bookID)
	for _, c := range copies {
		if c.Source == "calibre" && strings.EqualFold("."+c.Format, extension) && s.insideCalibre(c.Path) {
			return c.Path, true
		}
	}
	return "", false
}

// readerBackup is every file of an e-reader's backup, by where it was on it. A noted book is the library's file.
func (s *Server) readerBackup(u *store.User, device string) []diskFile {
	var out []diskFile
	library := map[string]bool{}
	for _, b := range s.Store.BackupBooks(u.ID, device) {
		if p, ok := s.libraryFile(u, b.BookID, ext(b.Path)); ok {
			if fi, err := os.Stat(p); err == nil {
				out, library[b.Path] = append(out, diskFile{p, b.Path, fi.Size()}), true
			}
		}
	}
	for _, f := range walkFiles(s.kindleDir(u.ID, device)) {
		if !library[f.rel] {
			out = append(out, f)
		}
	}
	return out
}

// readerBackupFile is where one file of an e-reader's backup is, "" when it has none at rel.
func (s *Server) readerBackupFile(u *store.User, device, rel string) string {
	for _, b := range s.Store.BackupBooks(u.ID, device) {
		if b.Path == rel {
			if p, ok := s.libraryFile(u, b.BookID, ext(rel)); ok {
				return p
			}
		}
	}
	root := s.kindleDir(u.ID, device)
	p := filepath.Join(root, filepath.FromSlash(rel))
	if fi, err := os.Lstat(p); rel == "" || err != nil || !fi.Mode().IsRegular() || !strings.HasPrefix(p, root+string(filepath.Separator)) {
		return ""
	}
	return p
}

// inLibrary is the library book that a file on u's e-reader is, 0 when the library hasn't got it in this format.
func (s *Server) inLibrary(u *store.User, device, rel string) int64 {
	if !kindleExts[ext(rel)] {
		return 0
	}
	id, _ := s.readerBook(u, device, path.Base(rel))
	if _, ok := s.libraryFile(u, id, ext(rel)); !ok {
		return 0
	}
	return id
}

// readerBook is the book that a file on u's e-reader is (0: not known). ignored: they set it aside.
func (s *Server) readerBook(u *store.User, device, name string) (id int64, ignored bool) {
	id, ignored, how, author := s.Store.ReaderFileBook(u.ID, device, name)
	if how != "choice" && how != "fingerprint" && s.otherWriter(id, author, name) {
		id = 0
	}
	return id, ignored
}

// otherWriter says whether a file that was matched to a book is by someone else, going by its own author, else by its name. The
// matching takes the only book with that title, whoever wrote it; a backup must not leave out another writer's book.
func (s *Server) otherWriter(id int64, author, filename string) bool {
	if author != "" {
		return s.otherAuthor(id, author)
	}
	other := false
	for _, g := range titles.FromFilename(filename) {
		if g.Author == "" {
			continue
		}
		if !s.otherAuthor(id, g.Author) {
			return false
		}
		other = true
	}
	return other
}
