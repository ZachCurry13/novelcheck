package api_test

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/api"
)

// A parent (editor) sees only their own wishes and cannot approve; only an admin sees everyone's and decides.
func TestEditorSeesOnlyOwnWishes(t *testing.T) {
	srv, st := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	admin.do("POST", "/api/admin/users", map[string]any{"username": "mom", "password": "mompass1234", "role": "editor"}, true)
	mom := login(t, srv, "mom", "mompass1234")
	id, _ := st.UpsertBook("Wished", "Someone", "", "")
	if res, _ := admin.do("POST", "/api/books/"+strconv.FormatInt(id, 10)+"/wish", map[string]any{}, true); res.StatusCode != 200 {
		t.Fatalf("wish: %d", res.StatusCode)
	}
	_, l := mom.do("GET", "/api/wishlist", nil, false)
	if l["manager"] == true || len(l["items"].([]any)) != 0 {
		t.Fatalf("an editor sees someone else's wish: %v", l)
	}
	if res, _ := mom.do("POST", "/api/wishlist/1/approve", nil, true); res.StatusCode != 403 {
		t.Fatalf("an editor decided a wish: %d", res.StatusCode)
	}
	_, l = admin.do("GET", "/api/wishlist", nil, false)
	if l["manager"] != true || len(l["items"].([]any)) != 1 {
		t.Fatalf("the admin sees everyone's: %v", l)
	}
}

// The Free books page lists books for anyone signed in, says whether they may add, and passes covers on.
func TestFreeBrowse(t *testing.T) {
	gut := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/cache/") {
			_, _ = w.Write([]byte("jpegbytes"))
			return
		}
		_, _ = w.Write([]byte(`{"results":[{"id":84,"title":"Frankenstein","authors":[{"name":"Shelley, Mary"}],"formats":{"application/epub+zip":"u"}}]}`))
	}))
	defer gut.Close()
	srv, _ := setupWith(t, func(s *api.Server) { s.Free.Base = gut.URL; s.Free.CoverBase = gut.URL })
	admin := login(t, srv, "admin", "adminpass1")
	_, d := admin.do("GET", "/api/free/browse?topic=Classics", nil, false)
	items, _ := d["items"].([]any)
	if len(items) != 1 || d["can_add"] != true || items[0].(map[string]any)["author"] != "Mary Shelley" {
		t.Fatalf("browse: %v", d)
	}
	if res, err := admin.http.Get(srv.URL + "/api/free/cover/84"); err != nil || res.StatusCode != 200 || res.Header.Get("Content-Type") != "image/jpeg" {
		t.Fatalf("cover: %v %v", err, res)
	}
}
