package api_test

import (
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/api"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// The catalog can be searched (OpenSearch): any library book with a file, with its spice level, kids' rules applied.
func TestOPDSSearch(t *testing.T) {
	var lib string
	srv, st := setupWith(t, func(s *api.Server) { lib = s.Cfg.CalibreDir })
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	admin := login(t, srv, "admin", "adminpass1")
	cat, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	file := filepath.Join(lib, "Golden Son.epub")
	_ = os.WriteFile(file, []byte("epub"), 0o644)
	two, five := 2, 5
	gold, _ := st.UpsertBook("Golden Son", "Pierce Brown", "", "")
	_ = st.AddCopy(cat, gold, file, "epub", "1")
	_ = st.SaveAnalysis(gold, store.Analysis{SpiceLevel: &two, Model: "m", SummaryVerdict: "Mild."})
	nofile, _ := st.UpsertBook("Golden Fool", "Robin Hobb", "", "") // known, but no file to take
	_ = st.SaveAnalysis(nofile, store.Analysis{SpiceLevel: &two, Model: "m", SummaryVerdict: "x"})
	hot := filepath.Join(lib, "Golden Heat.epub")
	_ = os.WriteFile(hot, []byte("epub"), 0o644)
	heat, _ := st.UpsertBook("Golden Heat", "Someone", "", "")
	_ = st.AddCopy(cat, heat, hot, "epub", "2")
	_ = st.SaveAnalysis(heat, store.Analysis{SpiceLevel: &five, Model: "m", SummaryVerdict: "y"})

	_, my := admin.do("GET", "/api/me/opds", nil, false)
	base := srv.URL + my["path"].(string)
	res, err := http.Get(base + "/search.xml")
	if err != nil {
		t.Fatal(err)
	}
	desc, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 || !strings.Contains(string(desc), my["path"].(string)+"/search?q={searchTerms}") {
		t.Fatalf("search description: %d %s", res.StatusCode, desc)
	}
	code, f := getFeed(t, base+"/search?q="+url.QueryEscape("golden"))
	titles := []string{}
	for _, e := range f.Entries {
		titles = append(titles, e.Title)
	}
	if code != 200 || strings.Join(titles, ",") != "Golden Heat,Golden Son" {
		t.Fatalf("search: %d %v (a book without a file is left out)", code, titles)
	}
	if code, f := getFeed(t, base+"/search?q=g"); code != 200 || len(f.Entries) != 0 {
		t.Fatalf("one letter is too short: %d %d", code, len(f.Entries))
	}

	_, kid := admin.do("POST", "/api/admin/users", map[string]any{"username": "kid", "password": "kidpass12"}, true)
	_, kf := admin.do("GET", "/api/admin/users/"+itoa(int64(kid["id"].(float64)))+"/opds", nil, false)
	code, f = getFeed(t, srv.URL+kf["path"].(string)+"/search?q=golden")
	for _, e := range f.Entries {
		if e.Title == "Golden Heat" {
			t.Fatalf("a 5-pepper book must not show in a kid's search: %d %+v", code, f)
		}
	}
	if code, _ := getFeed(t, srv.URL+"/opds/"+strings.Repeat("0", 40)+"/search?q=golden"); code != 404 {
		t.Fatalf("unknown token: %d", code)
	}
}
