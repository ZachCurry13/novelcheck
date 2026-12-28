package api_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/jmoiron/sqlx"

	"github.com/zachcurry13/novelcheck/internal/api"
	"github.com/zachcurry13/novelcheck/internal/store"
)

func TestTidyTitlesInCalibre(t *testing.T) {
	var mu sync.Mutex
	calibre := map[string]string{"7": "01 - Guards! Guards!", "8": "02 - Mort"}
	var saved []string
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.URL.Path {
		case "/ajax/library-info":
			fmt.Fprint(w, `{"library_map":{"books":"books"},"default_library":"books"}`)
		case "/cdb/cmd/list/0":
			b, _ := json.Marshal(map[string]any{"result": map[string]any{"data": map[string]any{"title": calibre}}})
			w.Write(b)
		case "/cdb/cmd/set_metadata/0":
			var args []json.RawMessage
			_ = json.NewDecoder(r.Body).Decode(&args)
			saved = append(saved, string(args[1])+" "+string(args[2]))
			fmt.Fprint(w, `{"result":{"!_":2,"!v":{}}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer fake.Close()
	folder := ""
	srv, st := setupWith(t, func(s *api.Server) { folder = s.Syncer.Dir })
	admin := login(t, srv, "admin", "adminpass1")
	cat, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	ids := map[string]int64{}
	for ext, title := range calibre {
		id, _ := st.UpsertCalibreBook(cat, store.CalibreEntry{ExtID: ext, Title: title, Authors: "Terry Pratchett"})
		_ = st.AddCalibreCopy(cat, id, "/calibre/"+ext+".epub", "epub", ext, "")
		ids[ext] = id
	}

	_, out := admin.do("GET", "/api/admin/title-fixes", nil, false)
	if fixes := out["fixes"].([]any); len(fixes) != 2 || out["server"] != false {
		t.Fatalf("list: %v", out)
	}
	if res, _ := admin.do("POST", "/api/admin/title-fixes", map[string]any{"ids": []int64{ids["7"]}}, true); res.StatusCode != 400 {
		t.Fatalf("no Content server yet: %d", res.StatusCode)
	}
	if res, _ := admin.do("PUT", "/api/admin/calibre/server", map[string]string{"url": fake.URL}, true); res.StatusCode != 200 {
		t.Fatal("save server")
	}

	// One click: the tidy title goes to Calibre.
	if res, out := admin.do("POST", "/api/admin/title-fixes", map[string]any{"ids": []int64{ids["7"]}}, true); res.StatusCode != 200 || out["fixed"].(float64) != 1 {
		t.Fatalf("fix: %d %v", res.StatusCode, out)
	}
	if len(saved) != 1 || saved[0] != `7 [["title","Guards! Guards!"]]` || st.CountTitleFixes() != 1 {
		t.Fatalf("sent to calibre: %v", saved)
	}

	// Edited by hand, with a series.
	body := map[string]any{"title": "Mort", "series": "Discworld", "series_index": 4}
	res, out := admin.do("POST", fmt.Sprintf("/api/books/%d/calibre-title", ids["8"]), body, true)
	if book, _ := out["book"].(map[string]any); res.StatusCode != 200 || book["series"] != "Discworld" || book["title_fix"] != "" {
		t.Fatalf("save: %d %v", res.StatusCode, out)
	}
	if saved[1] != `8 [["title","Mort"],["series","Discworld"],["series_index",4]]` {
		t.Fatalf("with series: %v", saved)
	}

	// A different library behind the Content server: nothing is changed.
	mu.Lock()
	calibre["7"] = "Grandma's Cookbook"
	mu.Unlock()
	res, out = admin.do("POST", fmt.Sprintf("/api/books/%d/calibre-title", ids["7"]), map[string]any{"title": "Guards! Guards!"}, true)
	if res.StatusCode != 409 || !strings.Contains(out["error"].(string), "Nothing was changed") || len(saved) != 2 {
		t.Fatalf("wrong library: %d %v", res.StatusCode, out)
	}

	// A book the Content server does not have is reported by name, never "Saved" or "0 tidied" in silence.
	eric, _ := st.UpsertCalibreBook(cat, store.CalibreEntry{ExtID: "9", Title: "03 - Eric", Authors: "Terry Pratchett"})
	_ = st.AddCalibreCopy(cat, eric, "/calibre/9.epub", "epub", "9", "")
	res, out = admin.do("POST", "/api/admin/title-fixes", map[string]any{"ids": []int64{eric}}, true)
	skipped, _ := out["skipped"].([]any)
	if res.StatusCode != 200 || out["fixed"].(float64) != 0 || len(skipped) != 1 || !strings.Contains(skipped[0].(string), "Eric") || !strings.Contains(skipped[0].(string), "#9") {
		t.Fatalf("a book Calibre lacks is named: %d %v", res.StatusCode, out)
	}
	res, out = admin.do("POST", fmt.Sprintf("/api/books/%d/calibre-title", eric), map[string]any{"title": "Eric"}, true)
	if res.StatusCode != 409 || !strings.Contains(out["error"].(string), "nothing was saved") {
		t.Fatalf("a single save that saved nothing says so: %d %v", res.StatusCode, out)
	}

	// The Content server already has the tidy title while the library NovelCheck reads has the old one:
	// two different copies of the library. Say so, rather than "saved" over and over.
	mu.Lock()
	calibre["10"] = "Sourcery"
	mu.Unlock()
	src, _ := st.UpsertCalibreBook(cat, store.CalibreEntry{ExtID: "10", Title: "04 - Sourcery", Authors: "Terry Pratchett"})
	_ = st.AddCalibreCopy(cat, src, "/calibre/10.epub", "epub", "10", "")
	res, out = admin.do("POST", "/api/admin/title-fixes", map[string]any{"ids": []int64{src}}, true)
	skipped, _ = out["skipped"].([]any)
	if res.StatusCode != 200 || out["fixed"].(float64) != 0 || len(skipped) != 1 || !strings.Contains(skipped[0].(string), "already shows the tidy title") || !strings.Contains(skipped[0].(string), "same library") {
		t.Fatalf("a Content server that is ahead of NovelCheck's copy is explained: %d %v", res.StatusCode, out)
	}

	// The folder has the tidy title too, NovelCheck just hasn't read it again since: one library, and nothing to complain about.
	cdb, err := sqlx.Open("sqlite", filepath.Join(folder, "metadata.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cdb.Exec(`CREATE TABLE books (id INTEGER PRIMARY KEY, title TEXT); INSERT INTO books VALUES (10, 'Sourcery')`); err != nil {
		t.Fatal(err)
	}
	cdb.Close()
	before := st.CountTitleFixes()
	if res, out = admin.do("POST", "/api/admin/title-fixes", map[string]any{"ids": []int64{src}}, true); res.StatusCode != 200 || out["fixed"].(float64) != 1 || st.CountTitleFixes() != before-1 {
		t.Fatalf("a title changed in Calibre a moment ago: %d %v", res.StatusCode, out)
	}

	// Admins only; titles are required.
	if res, _ := admin.do("POST", fmt.Sprintf("/api/books/%d/calibre-title", ids["8"]), map[string]any{"title": " "}, true); res.StatusCode != 400 {
		t.Fatal("empty title")
	}
	_, _ = admin.do("POST", "/api/admin/users", map[string]any{"username": "ed", "password": "editorpass1", "role": "editor"}, true)
	editor := login(t, srv, "ed", "editorpass1")
	if res, _ := editor.do("GET", "/api/admin/title-fixes", nil, false); res.StatusCode != 403 {
		t.Fatalf("editors can't change Calibre: %d", res.StatusCode)
	}
}
