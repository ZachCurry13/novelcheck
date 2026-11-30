package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/opdsclient"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// More places to find free books: OPDS catalogs an admin adds (Standard Ebooks, a library's, someone's Calibre-Web). They are searched
// from the Free books page next to Project Gutenberg. Passwords stay on the server; every address followed has to be on the
// catalog's own host (opdsclient).

var opdsOnce sync.Once
var opdsDefault *opdsclient.Client

func (s *Server) opds() *opdsclient.Client {
	if s.Opds != nil {
		return s.Opds
	}
	opdsOnce.Do(func() { opdsDefault = opdsclient.New() })
	return opdsDefault
}

// allCatalogs is every saved catalog (what the admin edits); catalogs is the ones switched on, lowest priority number first.
func (s *Server) allCatalogs() []opdsclient.Catalog {
	var out []opdsclient.Catalog
	_ = json.Unmarshal([]byte(s.Store.Setting(store.KeyFreeCatalogs)), &out)
	return out
}

func (s *Server) catalogs() []opdsclient.Catalog {
	on := []opdsclient.Catalog{}
	for _, c := range s.allCatalogs() {
		if !c.Off {
			on = append(on, c)
		}
	}
	sort.SliceStable(on, func(i, j int) bool { return on[i].Prio < on[j].Prio })
	return on
}

var catUsed sync.Map // "catalog id|day" -> books added from it today (a restart starts the count again: shortcut, fine for a courtesy limit)

func catDay(id string) string { return id + "|" + time.Now().Format("2006-01-02") }

// catFull says the catalog's daily limit of added books is used up.
func catFull(c opdsclient.Catalog) bool {
	n, _ := catUsed.Load(catDay(c.ID))
	used, _ := n.(int)
	return c.Daily > 0 && used >= c.Daily
}

func catCount(c opdsclient.Catalog) {
	n, _ := catUsed.Load(catDay(c.ID))
	used, _ := n.(int)
	catUsed.Store(catDay(c.ID), used+1)
}

func (s *Server) catalog(id string) (opdsclient.Catalog, bool) {
	for _, c := range s.catalogs() {
		if c.ID == id {
			return c, true
		}
	}
	return opdsclient.Catalog{}, false
}

// handleFreeCatalogs: GET /api/free/catalogs lists the names (anyone), GET /api/admin/free-catalogs the settings (admins, no passwords).
func (s *Server) handleFreeCatalogs(w http.ResponseWriter, r *http.Request) {
	admin := auth.UserFrom(r).IsAdmin() && strings.HasPrefix(r.URL.Path, "/api/admin/")
	out := []map[string]any{}
	list := s.catalogs()
	if admin {
		list = s.allCatalogs()
	}
	for _, c := range list {
		row := map[string]any{"id": c.ID, "name": c.Name}
		if admin {
			row["url"], row["user"], row["has_pass"], row["auto"] = c.URL, c.User, c.Pass != "", c.Auto
			row["off"], row["prio"], row["daily"] = c.Off, c.Prio, c.Daily
		}
		out = append(out, row)
	}
	writeJSON(w, http.StatusOK, map[string]any{"catalogs": out})
}

// handleSaveFreeCatalogs: PUT /api/admin/free-catalogs {"catalogs": [{id?, name, url, user, pass?}]} replaces the list; an empty pass
// keeps the saved one of the same id.
func (s *Server) handleSaveFreeCatalogs(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Catalogs []opdsclient.Catalog `json:"catalogs"`
	}
	if !readJSON(w, r, &body, 32<<10) {
		return
	}
	if len(body.Catalogs) > 10 {
		writeErr(w, http.StatusBadRequest, "ten catalogs at most")
		return
	}
	old := map[string]opdsclient.Catalog{}
	for _, c := range s.allCatalogs() {
		old[c.ID] = c
	}
	for i := range body.Catalogs {
		c := &body.Catalogs[i]
		c.Name, c.URL, c.User = strings.TrimSpace(c.Name), strings.TrimSpace(c.URL), strings.TrimSpace(c.User)
		if err := c.Validate(); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		if c.ID == "" {
			c.ID = auth.RandomToken(4)
		}
		if c.Daily < 0 {
			c.Daily = 0
		}
		if p, ok := old[c.ID]; ok && c.Pass == "" && c.User != "" {
			c.Pass = p.Pass
		}
	}
	b, _ := json.Marshal(body.Catalogs)
	if err := s.Store.SetSetting(store.KeyFreeCatalogs, string(b)); err != nil {
		writeStoreErr(w, err)
		return
	}
	s.handleFreeCatalogs(w, r)
}

// handleCatalogSearch: GET /api/free/catalog?id=&q= searches one catalog.
func (s *Server) handleCatalogSearch(w http.ResponseWriter, r *http.Request) {
	cat, ok := s.catalog(r.URL.Query().Get("id"))
	if !ok || strings.TrimSpace(r.URL.Query().Get("q")) == "" {
		writeErr(w, http.StatusBadRequest, "type something to search for")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	items, err := s.opds().Search(ctx, cat, r.URL.Query().Get("q"))
	if err != nil {
		writeErr(w, http.StatusBadGateway, cat.Name+": "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "more": false, "can_add": mayAddFree(auth.UserFrom(r))})
}

// handleCatalogAdd: POST /api/free/catalog/add {"id", "href", "title"} adds an EPUB from a catalog to the library.
func (s *Server) handleCatalogAdd(w http.ResponseWriter, r *http.Request) {
	var body struct{ ID, Href, Title string }
	if !readJSON(w, r, &body, 4<<10) {
		return
	}
	u := auth.UserFrom(r)
	cat, ok := s.catalog(body.ID)
	if !ok || strings.TrimSpace(body.Title) == "" {
		writeErr(w, http.StatusBadRequest, "which book?")
		return
	}
	if !mayAddFree(u) || s.Store.Setting(store.KeyCalibreSrvURL) == "" {
		writeErr(w, http.StatusForbidden, "an admin has to switch on adding books for you")
		return
	}
	if !u.IsAdmin() && s.Store.UploadsToday(u.ID) >= maxUploadsPerDay {
		writeErr(w, http.StatusTooManyRequests, "that's "+strconv.Itoa(maxUploadsPerDay)+" books today: try again tomorrow")
		return
	}
	if catFull(cat) {
		writeErr(w, http.StatusTooManyRequests, cat.Name+"'s daily limit of books is used up: try again tomorrow")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	data, err := s.opds().Fetch(ctx, cat, body.Href)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	title, status, err := s.addEpub(ctx, u, body.Title, data, "from "+cat.Name)
	if err != nil {
		writeErr(w, status, err.Error())
		return
	}
	catCount(cat)
	writeJSON(w, http.StatusOK, map[string]string{"title": title})
}

// handleTestFreeCatalog: POST /api/admin/free-catalogs/test {"id"} says whether the saved catalog answers and has a search.
func (s *Server) handleTestFreeCatalog(w http.ResponseWriter, r *http.Request) {
	var body struct{ ID string }
	if !readJSON(w, r, &body, 1<<10) {
		return
	}
	for _, c := range s.allCatalogs() {
		if c.ID == body.ID {
			ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
			defer cancel()
			if err := s.opds().Probe(ctx, c); err != nil {
				writeJSON(w, http.StatusOK, map[string]any{"ok": false, "message": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "It answers and has a search."})
			return
		}
	}
	writeErr(w, http.StatusNotFound, "save the catalog first")
}

// handleLibriVox: GET /api/free/librivox?q= lists LibriVox's free public-domain audiobooks whose title starts with the words (LibriVox's
// own search asks for the start of a title). They are listened to or downloaded on LibriVox's own page: NovelCheck does not import them.
func (s *Server) handleLibriVox(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeErr(w, http.StatusBadRequest, "type the start of a title")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://librivox.org/api/feed/audiobooks?format=json&limit=24&title="+url.QueryEscape("^"+q), nil)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "that search can't be made")
		return
	}
	req.Header.Set("User-Agent", "NovelCheck")
	res, err := s.freeClient().HTTP.Do(req)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "LibriVox isn't answering: try again in a minute")
		return
	}
	defer res.Body.Close()
	var out struct {
		Books []struct {
			Title    string `json:"title"`
			Time     string `json:"totaltime"`
			URL      string `json:"url_librivox"`
			Language string `json:"language"`
			Authors  []struct {
				First string `json:"first_name"`
				Last  string `json:"last_name"`
			} `json:"authors"`
		} `json:"books"`
	}
	_ = json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(&out) // no match: LibriVox answers an error object, which leaves the list empty
	items := []map[string]string{}
	for _, b := range out.Books {
		if !strings.HasPrefix(b.URL, "https://librivox.org/") {
			continue
		}
		names := []string{}
		for _, a := range b.Authors {
			names = append(names, strings.TrimSpace(a.First+" "+a.Last))
		}
		items = append(items, map[string]string{"title": b.Title, "author": strings.Join(names, " & "), "time": b.Time, "url": b.URL, "language": b.Language})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
