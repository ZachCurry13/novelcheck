package api

import (
	"archive/zip"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// The admin's way to get the copied Kindle books back out as they are (protected ones too): a list of what a Kindle
// holds, one file at a time, or the whole Kindle as one ZIP. Nothing is converted or unlocked. The books the library has
// come from there (backupbooks.go).

// kindleCopy is the person and the e-reader of a backup, nil when the names do not point at one.
func (s *Server) kindleCopy(r *http.Request) (u *store.User, device string) {
	user, device := r.URL.Query().Get("user"), r.URL.Query().Get("device")
	id, err := strconv.ParseInt(user, 10, 64)
	if err != nil || device == "" || device != store.BackupFolder(device) {
		return nil, ""
	}
	if fi, err := os.Stat(s.kindleDir(id, device)); err != nil || !fi.IsDir() {
		return nil, ""
	}
	if u, err = s.Store.UserByID(id); err != nil {
		u = &store.User{ID: id} // the account is gone, its copies are not
	}
	return u, device
}

// handleKindleFiles: GET /api/admin/kindle-backup/files?user=&device= lists every file, with the books that come from the library.
func (s *Server) handleKindleFiles(w http.ResponseWriter, r *http.Request) {
	u, device := s.kindleCopy(r)
	if u == nil {
		writeErr(w, http.StatusNotFound, "no such Kindle copy")
		return
	}
	type file struct {
		Path    string `json:"path"`
		Size    int64  `json:"size"`
		Locked  bool   `json:"locked"`
		Library bool   `json:"library"`
	}
	out := []file{}
	for _, f := range s.readerBackup(u, device) {
		if len(out) == 20000 {
			break
		}
		out = append(out, file{Path: f.rel, Size: f.size, Locked: kindleLocked(f.full), Library: s.insideCalibre(f.full)})
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Path) < strings.ToLower(out[j].Path) })
	writeJSON(w, http.StatusOK, map[string]any{"files": out})
}

// handleKindleFile: GET /api/admin/kindle-backup/file?user=&device=&path= sends one file as it was on the Kindle.
func (s *Server) handleKindleFile(w http.ResponseWriter, r *http.Request) {
	full, rel := "", kindleRel(r.URL.Query().Get("path"))
	if u, device := s.kindleCopy(r); u != nil {
		full = s.readerBackupFile(u, device, rel)
	}
	if full == "" {
		writeErr(w, http.StatusNotFound, "no such file")
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="`+strings.ReplaceAll(path.Base(rel), `"`, "")+`"`)
	http.ServeFile(w, r, full)
}

// kindleZipParts are the pieces of a Kindle copy that can be downloaded on their own: apps, plugins, settings and
// reading data (everything that is not a book), every book, only the locked (DRM) books, or all of it.
var kindleZipParts = map[string]string{"all": "backup", "apps": "apps and settings", "books": "books", "drm": "DRM books"}

// inKindlePart says whether the file at rel (p on disk) belongs in that part.
func inKindlePart(part, rel, p string) bool {
	book := kindleExts[ext(rel)] && !strings.HasPrefix(strings.ToLower(filepath.ToSlash(rel)), "koreader/") && !strings.HasPrefix(strings.ToLower(filepath.ToSlash(rel)), "extensions/")
	switch part {
	case "apps":
		return !book
	case "books":
		return book
	case "drm":
		return book && kindleLocked(p)
	}
	return true
}

// handleKindleZip: GET /api/admin/kindle-backup/zip?user=&device=&part= streams the copy, or one part of it
// (kindleZipParts), as a ZIP (stored, not squeezed: e-books are compressed already, and it starts at once).
func (s *Server) handleKindleZip(w http.ResponseWriter, r *http.Request) {
	u, device := s.kindleCopy(r)
	if u == nil {
		writeErr(w, http.StatusNotFound, "no such Kindle copy")
		return
	}
	part := r.URL.Query().Get("part")
	if part == "" {
		part = "all"
	}
	label, ok := kindleZipParts[part]
	if !ok {
		writeErr(w, http.StatusBadRequest, "part is all, apps, books or drm")
		return
	}
	name := strings.ReplaceAll(device, `"`, "")
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+` `+label+`.zip"`)
	zw := zip.NewWriter(w)
	defer zw.Close()
	for _, f := range s.readerBackup(u, device) {
		if !inKindlePart(part, f.rel, f.full) {
			continue
		}
		if r.Context().Err() != nil || addToZip(zw, f) != nil {
			return
		}
	}
}

// addToZip writes one file into a ZIP; one that can't be read is left out.
func addToZip(zw *zip.Writer, f diskFile) error {
	src, err := os.Open(f.full)
	if err != nil {
		return nil
	}
	defer src.Close()
	fi, err := src.Stat()
	if err != nil {
		return nil
	}
	h, _ := zip.FileInfoHeader(fi)
	h.Name, h.Method = f.rel, zip.Store
	dst, err := zw.CreateHeader(h)
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, src)
	return err
}
