package api

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/safe"
	"github.com/zachcurry13/novelcheck/internal/store"
	"github.com/zachcurry13/novelcheck/internal/version"
	kindleapp "github.com/zachcurry13/novelcheck/kindle-app"
	kindleplugin "github.com/zachcurry13/novelcheck/kindle-plugin"
)

// The Kindle app (kindle-app/, for a jailbroken Kindle without KOReader) uses the plugin's endpoints, plus these:
// a book as AZW3 or MOBI, which Amazon's own reader opens (Calibre converts an EPUB first), and covers.

// kindleFormats are what Amazon's reader opens from a file, best first (never KFX: a bad one crashes it).
var kindleFormats = []string{"azw3", "mobi", "azw"}

// kindleFile is a copy of the book Amazon's reader opens, on this server's disk: a Calibre copy in one of
// kindleFormats, or the file Calibre wrote beside the EPUB when it converted it (NovelCheck sees it at the next sync).
func (s *Server) kindleFile(copies []store.BookCopy) (path, format string) {
	copies = store.Originals(copies)
	for _, f := range kindleFormats {
		for _, c := range copies {
			if c.Source != "calibre" || c.Path == "" || !s.insideCalibre(c.Path) {
				continue
			}
			p := c.Path
			if !strings.EqualFold(c.Format, f) {
				p = strings.TrimSuffix(p, filepath.Ext(p)) + "." + f // Calibre names every format of a book alike
			}
			if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() {
				return p, f
			}
		}
	}
	return "", ""
}

// kindleJobs are the conversions to AZW3 running or failed, by NovelCheck book id ("" while running).
var (
	kindleJobsMu sync.Mutex
	kindleJobs   = map[int64]string{}
)

// handlePluginKindleBook: GET /kosync/plugin/kindle/{id}. The book as AZW3/MOBI, or 202 while Calibre makes one.
func (s *Server) handlePluginKindleBook(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	id, ok := pathID(r, "id")
	b, err := s.Store.BookByID(id, u) // kids' rules apply
	if !ok || err != nil {
		kosyncJSON(w, http.StatusNotFound, map[string]string{"message": "No such book."})
		return
	}
	copies, _ := s.Store.BookCopies(id)
	if p, f := s.kindleFile(copies); p != "" {
		if r.URL.Query().Get("check") != "" { // the app asks first, then has the Kindle download it
			kosyncJSON(w, http.StatusOK, map[string]string{"file": fileName(b.Title, f)})
			return
		}
		file, err := os.Open(p)
		if err != nil {
			kosyncJSON(w, http.StatusNotFound, map[string]string{"message": "The file can't be read."})
			return
		}
		defer file.Close()
		st, _ := file.Stat()
		w.Header().Set("Content-Type", bookTypes[f])
		w.Header().Set("Content-Disposition", `attachment; filename="`+fileName(b.Title, f)+`"`)
		http.ServeContent(w, r, filepath.Base(p), st.ModTime(), file)
		s.downloaded(u, id, r)
		return
	}
	kindleJobsMu.Lock()
	why, known := kindleJobs[id]
	kindleJobsMu.Unlock()
	switch {
	case known && why == "":
		kosyncJSON(w, http.StatusAccepted, map[string]string{"message": "Getting it ready for Kindle…"})
	case known && r.URL.Query().Get("again") == "":
		kosyncJSON(w, http.StatusConflict, map[string]string{"message": "Calibre couldn't convert it: " + why})
	default:
		src, calibreID := s.convertSource(copies)
		if src == "" || s.Store.Setting(store.KeyCalibreSrvURL) == "" {
			kosyncJSON(w, http.StatusConflict, map[string]string{"message": "There's no Kindle copy of this book, and NovelCheck can't make one."})
			return
		}
		kindleJobsMu.Lock()
		kindleJobs[id] = ""
		kindleJobsMu.Unlock()
		safe.Go("convert for the Kindle app", func() { s.convertForKindle(id, calibreID, src) })
		kosyncJSON(w, http.StatusAccepted, map[string]string{"message": "Getting it ready for Kindle…"})
	}
}

// convertSource is the Calibre format to convert from (EPUB first) and its Calibre id.
func (s *Server) convertSource(copies []store.BookCopy) (format string, calibreID int) {
	copies = store.Originals(copies)
	for _, want := range []string{"epub", ""} {
		for _, c := range copies {
			id, err := strconv.Atoi(c.ExternalID)
			if c.Source != "calibre" || err != nil || c.Format == "" || (want != "" && !strings.EqualFold(c.Format, want)) {
				continue
			}
			if want == "" && !store.Convertible[strings.ToLower(c.Format)] {
				continue
			}
			return strings.ToLower(c.Format), id
		}
	}
	return "", 0
}

// convertForKindle has Calibre add an AZW3 to the book; a failure is kept so the app can say why.
func (s *Server) convertForKindle(id int64, calibreID int, from string) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	why := "it took longer than 20 minutes"
	c := s.calibreClient()
	if job, err := c.StartConversionTo(ctx, calibreID, from, "AZW3", nil); err != nil {
		why = err.Error()
	} else {
		for ctx.Err() == nil {
			st, err := c.ConversionStatus(ctx, job)
			if err != nil {
				why = err.Error()
				break
			}
			if !st.Running {
				why = ""
				if !st.OK {
					why = lastLine(st.Trace, st.Log, st.Msg)
				}
				break
			}
			time.Sleep(2 * time.Second)
		}
	}
	kindleJobsMu.Lock()
	defer kindleJobsMu.Unlock()
	if why == "" {
		delete(kindleJobs, id) // the AZW3 is beside the EPUB now
	} else {
		kindleJobs[id] = why
	}
}

// handleKindleAppVersion: GET /kosync/plugin/kindle-app, the app's newest version and files, so it can offer to update.
func (s *Server) handleKindleAppVersion(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	// noted for the bug link: when the app last asked, and (apps from 1.5.1) which version it runs and as whom
	q := r.URL.Query()
	_ = s.Store.SetSetting("app_seen_"+strconv.FormatInt(u.ID, 10), time.Now().UTC().Format("2006-01-02 15:04:05")+" UTC · "+
		clipText(q.Get("device"), 60)+" · app "+clipText(q.Get("v"), 20))
	kosyncJSON(w, http.StatusOK, map[string]any{"version": kindleapp.Version, "files": kindleapp.Files(), "server": version.Version, "home": s.homeAddress()})
}

// handleKindleAppFile: GET /kosync/plugin/kindle-app/{name}, one of the app's files.
func (s *Server) handleKindleAppFile(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	name := chi.URLParam(r, "name")
	// The two per-account files, for the plugin's "Install the Kindle app" (the app's own update never asks for them).
	if name == "config.js" || name == "NovelCheck.sh" {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/octet-stream")
		if name == "NovelCheck.sh" {
			_, _ = w.Write(kindleapp.Launcher())
			return
		}
		code, err := s.Store.KosyncCode(u.ID, false)
		if err != nil {
			writeStoreErr(w, err)
			return
		}
		base := s.baseURL(r)
		if q := r.URL.Query().Get("server"); strings.HasPrefix(q, "http://") || strings.HasPrefix(q, "https://") {
			base = q // the address the Kindle's plugin uses, not the home address it may have just reached
		}
		_, _ = w.Write(kindleapp.Config(base, u.Username, code, r.URL.Query().Get("name")))
		return
	}
	data, ok := kindleapp.File(name)
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	_, _ = w.Write(data)
}

// handlePluginCover: GET /kosync/plugin/cover/{id}, the web app's cover for the plugin's sign-in.
func (s *Server) handlePluginCover(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	s.handleCover(w, r.WithContext(auth.WithUser(r.Context(), u)))
}

// kosyncCORS lets the Kindle app (a page opened from the Kindle's own files) call the plugin's endpoints.
// Safe for any origin: these take no cookies, only the sync key in headers, which another page doesn't have.
func kosyncCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != "" {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", "*")
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT")
			h.Set("Access-Control-Allow-Headers", "Content-Type, Accept, x-auth-user, x-auth-key")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// handlePluginConfig: GET /kosync/plugin/config.lua[?server=], the plugin's own sign-in file for the person asking, so the
// Kindle app can put the KOReader plugin on the Kindle already connected (the plugin needs the sync code itself, to set up
// KOReader's progress sync; the key the app holds is only its MD5, which already grants the same access).
func (s *Server) handlePluginConfig(w http.ResponseWriter, r *http.Request) {
	u := s.kosyncUser(w, r)
	if u == nil {
		return
	}
	code, err := s.Store.KosyncCode(u.ID, false)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	base := s.baseURL(r)
	if q := r.URL.Query().Get("server"); strings.HasPrefix(q, "http://") || strings.HasPrefix(q, "https://") {
		base = q
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write(kindleplugin.Config(strings.TrimRight(base, "/"), u.Username, code))
}
