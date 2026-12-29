package api_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/api"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Calibre has only the year a novel came out, so a novella of that fall stands behind it. Hardcover knows the day, and the list is
// right for the person who has just looked at it.
func TestDaysFromHardcoverOrderASeries(t *testing.T) {
	asked := 0
	hc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(raw), "release_date") {
			io.WriteString(w, `{"data": {"me": [{"id": 7, "username": "reader7"}]}}`)
			return
		}
		if asked++; !strings.Contains(string(raw), "_in: [11,12,13]") {
			t.Errorf("asked: %s", raw)
		}
		io.WriteString(w, `{"data": {"books": [{"id": 12, "release_date": "2012-11-20"}, {"id": 13, "release_date": null}]}}`)
	}))
	defer hc.Close()
	api.SetHardcoverURL(hc.URL)
	t.Cleanup(func() { api.SetHardcoverURL("") })
	var server *api.Server
	srv, st := setupWith(t, func(s *api.Server) { server = s })
	admin := login(t, srv, "admin", "adminpass1")
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	for i, b := range []struct{ title, series, day string }{{"The Glass Harbor", "Tidewater", "2010-01-01"}, {"The Iron Quay", "Tidewater", "2012-01-01"},
		{"Salt Letters", "Tidewater: The Lost Logs", "2012-10-16"}} {
		id, _ := st.UpsertBook(b.title, "Mara Ellison", "", "")
		_ = st.AddCopy(cal, id, "/c/"+b.title+".epub", "epub", b.title)
		_, _ = st.DB.Exec(`UPDATE books SET series = ?, series_index = ?, published = ?, hc_id = ? WHERE id = ?`, b.series, i%2+1, b.day, 11+i, id)
	}
	list := func() string {
		_, out := admin.do("GET", "/api/series/one?name=Tidewater", nil, false)
		raw, _ := json.Marshal(out["books"])
		var books []struct{ Title string }
		_ = json.Unmarshal(raw, &books)
		var got []string
		for _, b := range books {
			got = append(got, b.Title)
		}
		return strings.Join(got, ", ")
	}
	server.FillDays(context.Background())
	if got := list(); asked != 0 || got != "The Glass Harbor, The Iron Quay, Salt Letters" {
		t.Fatalf("nobody connected Hardcover yet: asked %d times, %s", asked, got)
	}
	admin.do("PUT", "/api/me/hardcover", map[string]string{"token": "good-token"}, true)
	server.FillDays(context.Background())
	if got := list(); asked != 1 || got != "The Glass Harbor, Salt Letters, The Iron Quay" {
		t.Fatalf("asked %d times, %s", asked, got)
	}
}
