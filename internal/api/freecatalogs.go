package api

import (
	"context"
	"encoding/json"
	"net/http"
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

func (s *Server) catalogs() []opdsclient.Catalog {
	var out []opdsclient.Catalog
	_ = json.Unmarshal([]byte(s.Store.Setting(store.KeyFreeCatalogs)), &out)
	return out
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
	for _, c := range s.catalogs() {
		row := map[string]any{"id": c.ID, "name": c.Name}
		if admin {
			row["url"], row["user"], row["has_pass"], row["auto"] = c.URL, c.User, c.Pass != "", c.Auto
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
	for _, c := range s.catalogs() {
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
	writeJSON(w, http.StatusOK, map[string]string{"title": title})
}
