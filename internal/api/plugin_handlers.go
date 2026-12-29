package api

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"math"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zachcurry13/novelcheck/internal/store"
	"github.com/zachcurry13/novelcheck/internal/version"
	kindleplugin "github.com/zachcurry13/novelcheck/kindle-plugin"
)

// The KOReader plugin (kindle-plugin/novelcheck.koplugin) talks to NovelCheck
// in JSON with KOReader's progress-sync sign-in (x-auth-user and x-auth-key,
// the MD5 of the sync code). It lists the reader's Nightstand and downloads
// books from it, with kids' rules applied as everywhere else.

type pluginBook struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Format string `json:"format,omitempty"`
	Size   int64  `json:"size"`
	Level  *int   `json:"level"`
	Status string `json:"status"`        // queued | reading
	URL    string `json:"url,omitempty"` // left out without a file: in Lua an empty text counts as there
	// What the readers show beside a book.
	Series   string            `json:"series,omitempty"` // "The Lost Files #1"
	Short    string            `json:"short,omitempty"`  // the title without the series in front, to show; a reader finds its file by the title
	Stars    float64           `json:"stars,omitempty"`  // Hardcover readers' average
	Genres   []string          `json:"genres,omitempty"`
	There    *placeThere       `json:"there,omitempty"` // where the person is in it
	After    *nextBook         `json:"after,omitempty"` // what to read after a book being read, when the list was asked for with ?after=1
	Own      *store.DeviceName `json:"own,omitempty"`   // what the reader that asks calls it, when that is something else
	OnDevice bool              `json:"on_device"`       // that reader has it
	Filename string            `json:"filename,omitempty"`
}

// placeThere is how far someone is in a book, for the reader that asks (store.ProgressFor): the Xteink app can't turn to a page
// and says it instead, the Kindle app knows no place of its own.
type placeThere struct {
	Percent int    `json:"percent"`
	Device  string `json:"device"`
	Day     string `json:"day"`            // when that was, "2026-12-25"
	At      int64  `json:"at"`             // the same in Unix seconds, for a reader that knows when it was read there
	Here    bool   `json:"here,omitempty"` // on the Kindle that asks
}

// placeThere is nil when that isn't known, or when the book is over there.
func (s *Server) placeThere(places map[int64]store.Progress, id int64) *placeThere {
	p := places[id]
	percent := int(math.Round(p.Percent * 100))
	if percent < 1 || s.Store.AtEnd(id, p.Percent) {
		return nil
	}
	return &placeThere{percent, p.Device, time.Unix(p.At, 0).Format("2006-01-02"), p.At, p.Here}
}

// handlePluginUpNext: GET /kosync/plugin/up-next.
func (s *Server) handlePluginUpNext(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	items, _ := s.Store.ListQueue(u.ID, false)
	device := strings.TrimSpace(r.URL.Query().Get("device"))
	places, own, here := s.Store.ProgressFor(u.ID, device), s.Store.OwnTitles(u.ID, device), s.Store.OnDevice(u.ID, device)
	books := []pluginBook{}
	for _, it := range items {
		b, err := s.Store.BookByID(it.BookID, u)
		if err != nil {
			continue
		}
		pb, ok := s.pluginBookFor(b)
		if !ok {
			continue // nothing to download
		}
		pb.Status, pb.There = it.Status, s.placeThere(places, b.ID)
		if it.Status == "reading" && r.URL.Query().Has("after") {
			pb.After = s.nextInSeries(u, b, device)
		}
		pb.on(own, here)
		books = append(books, pb)
	}
	kosyncJSON(w, http.StatusOK, map[string]any{"user": u.Username, "books": books})
}

// handlePluginBook: GET /kosync/plugin/book/{id}/{name}.
func (s *Server) handlePluginBook(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	id, ok := pathID(r, "id")
	if !ok {
		http.NotFound(w, r)
		return
	}
	_ = chi.URLParam(r, "name") // only for a readable file name in the address
	if s.serveBook(w, r, u, id) {
		s.downloaded(u, id, r)
	}
}

// handlePluginDevice: POST /kosync/plugin/device {"device", "books": [...]}.
// The plugin reports what's on the e-reader: file names (never folders),
// formats, sizes and KOReader's file fingerprints.
func (s *Server) handlePluginDevice(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	var body struct {
		Device  string         `json:"device"`
		Plugin  string         `json:"plugin_version"`
		SignsAs string         `json:"signs_as"` // the name KOReader's own sync signs places with
		Books   deviceBookList `json:"books"`
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2<<20))
	if err == nil {
		err = json.Unmarshal(cleanJSONStrings(raw), &body)
	}
	if err != nil {
		setDetail(w, err) // the bug log then says why (a file name with a raw control character, a body cut short, too large)
		kosyncJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}
	device := strings.TrimSpace(body.Device)
	if device == "" || len(device) > 60 || len(body.Books) > 3000 {
		kosyncJSON(w, http.StatusBadRequest, map[string]string{"message": "a device name (up to 60 characters) and up to 3000 books"})
		return
	}
	for i := range body.Books {
		cleanDeviceBook(&body.Books[i])
	}
	s.Store.SaveDeviceInfo(u.ID, device, strings.TrimSpace(body.Plugin))
	if sign := strings.TrimSpace(body.SignsAs); sign != "" && len(sign) <= 60 {
		s.Store.SaveDeviceSign(u.ID, device, sign)
	}
	s.Store.AutoLink(u.ID, device) // the plugin and the app on one Kindle, when their names say so
	var probe struct {
		Books json.RawMessage `json:"books"`
	}
	_ = json.Unmarshal(raw, &probe)
	if t := bytes.TrimSpace(probe.Books); len(t) > 0 && t[0] == '{' {
		// "books": {} is how KOReader writes an empty table: the Kindle may have nothing or may not have been able to read its books. Either
		// way its list is left as it was (an empty list would look like every book had left), and the report counts as received.
		kosyncJSON(w, http.StatusOK, map[string]any{"books": 0, "matched": 0, "added": 0, "left": []store.LeftBook{}})
		return
	}
	if strings.HasPrefix(body.Plugin, "app ") { // the Kindle app: Amazon store books join the person's store library
		s.addStoreBooks(u, body.Books)
	}
	before := s.Store.DownloadedIDs(u.ID, device)
	matched, err := s.Store.SaveDeviceBooks(u.ID, device, body.Books)
	if err != nil {
		log.Printf("plugin device report for user %d: %v", u.ID, err)
		setDetail(w, err)
		kosyncJSON(w, http.StatusInternalServerError, map[string]string{"message": "could not save"})
		return
	}
	added := s.autoAddFromDevice(u, device)
	left := []store.LeftBook{}
	if len(body.Books) < 500 || strings.HasPrefix(body.Plugin, "app ") { // the plugin lists 500 books at most: a cut list isn't books leaving
		if l := s.Store.NoteLeft(u.ID, device, before, s.Store.DownloadedIDs(u.ID, device)); l != nil {
			left = l
		}
	}
	kosyncJSON(w, http.StatusOK, map[string]any{"books": len(body.Books), "matched": matched, "added": added, "left": left, "backup_last": s.lastKindleBackup(u.ID, device),
		"ends": s.Store.DeviceStoryEnds(u.ID, device)})
}

// cleanDeviceBook tidies what an e-reader says about one book.
func cleanDeviceBook(b *store.DeviceBook) {
	b.MD5, b.Format = strings.ToLower(strings.TrimSpace(b.MD5)), strings.ToLower(b.Format)
	b.Author = store.StripJunkToken(b.Author)                             // an identifier Amazon puts after an author
	b.Filename = filepath.Base(strings.ReplaceAll(b.Filename, "\\", "/")) // never a folder
	if len(b.Title) > 300 {
		b.Title = b.Title[:300]
	}
}

// handlePluginVersion tells the plugin which version this NovelCheck has and
// which files make it up, with their sums, so the plugin can update itself.
func (s *Server) handlePluginVersion(w http.ResponseWriter, r *http.Request) {
	if s.kosyncUser(w, r) == nil {
		return
	}
	kosyncJSON(w, http.StatusOK, map[string]any{"version": kindleplugin.Version(), "files": kindleplugin.UpdatableFiles(), "sha256": kindleplugin.Sums(), "server": version.Version, "home": s.homeAddress()})
}

// handlePluginFile sends one of the plugin's Lua files.
func (s *Server) handlePluginFile(w http.ResponseWriter, r *http.Request) {
	if s.kosyncUser(w, r) == nil {
		return
	}
	data, ok := kindleplugin.File(chi.URLParam(r, "name"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

// cleanJSONStrings turns a raw control character inside a JSON string (a tab or line break in a file name or a title, which an
// e-reader may leave unescaped) into a space, because Go's decoder refuses the whole report for it. Outside strings nothing changes.
func cleanJSONStrings(b []byte) []byte {
	in, esc := false, false
	for i, c := range b {
		switch {
		case esc:
			esc = false
		case in && c == '\\':
			esc = true
		case c == '"':
			in = !in
		case in && c < 0x20:
			b[i] = ' '
		}
	}
	return b
}

// deviceBookList is the books an e-reader reports. KOReader's JSON writes an empty Lua table as {} rather than [], so a Kindle with
// nothing to report sent "books": {} and the whole report was refused as "bad request" (one Kindle, three times): an object is
// read as no books.
type deviceBookList []store.DeviceBook

func (l *deviceBookList) UnmarshalJSON(b []byte) error {
	if t := bytes.TrimSpace(b); len(t) > 0 && t[0] == '{' {
		*l = nil
		return nil
	}
	var v []store.DeviceBook
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*l = v
	return nil
}
