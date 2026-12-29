package api_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// What the e-readers and the page get of a series with novellas: the list in the order to read it, the book to read next, and
// where a story ends in its file.
func TestSeriesForReaders(t *testing.T) {
	srv, st := setup(t)
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	admin := login(t, srv, "admin", "adminpass1")
	_, me := admin.do("GET", "/api/me/kosync", nil, false)
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	ids := map[string]int64{}
	for _, b := range []struct {
		title, series, day string
		n                  float64
	}{{"The Glass Harbor", "Tidewater", "2010-08-03", 1}, {"The Iron Quay", "Tidewater", "2011-08-23", 2}, {"Salt Letters", "Tidewater: The Lost Logs", "2011-07-26", 1},
		{"The Lost Logs: The Pilot", "Tidewater: The Lost Logs", "2015-04-21", 3}, {"Alone", "", "", 0}} {
		id, _ := st.UpsertBook(b.title, "Mara Ellison", "", "")
		_ = st.AddCopy(cal, id, "/c/"+b.title+".epub", "epub", b.title)
		_, _ = st.DB.Exec(`UPDATE books SET series = ?, series_index = ?, published = ? WHERE id = ?`, b.series, b.n, b.day, id)
		ids[b.title] = id
	}
	send := func(method, path string, body any) (int, map[string]any) {
		t.Helper()
		raw, _ := json.Marshal(body)
		req, _ := http.NewRequest(method, srv.URL+"/kosync/plugin"+path, strings.NewReader(string(raw)))
		req.Header.Set("x-auth-user", "admin")
		req.Header.Set("x-auth-key", me["code"].(string))
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out
	}
	finish := func(title string, open bool) any {
		t.Helper()
		code, out := send("POST", "/finish", map[string]any{"title": title, "author": "Mara Ellison", "device": "Reader", "open": open})
		if code != 200 {
			t.Fatalf("finish: %d %v", code, out)
		}
		return out["next"]
	}

	st.SaveStoryEnd(store.StoryEndToFind{BookID: ids["Salt Letters"]}, 0.84)
	st.SaveStoryEnd(store.StoryEndToFind{BookID: ids["The Glass Harbor"]}, 1)
	_, report := send("POST", "/device", map[string]any{"device": "Reader", "plugin_version": "1", "books": []map[string]any{
		{"filename": "salt.epub", "title": "Salt Letters", "author": "Mara Ellison", "format": "epub", "size": 1},
		{"filename": "glass.epub", "title": "The Glass Harbor", "author": "Mara Ellison", "format": "epub", "size": 1}}})
	if ends := report["ends"].(map[string]any); len(ends) != 1 || ends["salt.epub"] != 0.84 {
		t.Fatalf("where the stories end: %v", ends)
	}
	// Someone reads the novellas: the first is on this reader, which only an app that can open it is told.
	_ = st.Enqueue(1, ids["Salt Letters"])
	if next := finish("The Glass Harbor", false); next != nil {
		t.Fatalf("an app that can only download: %v", next)
	}
	if next, _ := finish("The Glass Harbor", true).(map[string]any); next["title"] != "Salt Letters" || next["filename"] != "salt.epub" || next["place"] != "The Lost Logs #1" ||
		next["n"] != 2.0 || next["of"] != 5.0 { // with the one the family doesn't have
		t.Fatalf("the next one: %v", next)
	}
	code, list := send("GET", "/series/"+itoa(ids["The Iron Quay"])+"?device=Reader", nil)
	books, _ := list["books"].([]any)
	if code != 200 || list["name"] != "Tidewater" || len(books) != 4 || int64(list["next"].(float64)) != ids["Salt Letters"] {
		t.Fatalf("the series: %d %v", code, list)
	}
	for i, want := range []struct {
		title, place, mine string
		here               bool
		order              string
		also, short        any
	}{{"The Glass Harbor", "Tidewater #1", "finished", true, "1", nil, nil}, {"Salt Letters", "The Lost Logs #1", "queued", true, "1.1", "The Lost Logs #1", nil},
		{"The Iron Quay", "Tidewater #2", "", false, "2", nil, nil}, {"The Lost Logs: The Pilot", "The Lost Logs #3", "", false, "2.2", "The Lost Logs #3", "The Pilot"}} {
		if b := books[i].(map[string]any); b["title"] != want.title || b["place"] != want.place || b["mine"] != want.mine || b["on_device"] != want.here ||
			b["order"] != want.order || b["also"] != want.also || b["short"] != want.short {
			t.Errorf("%d: %v", i, b)
		}
	}
	if gaps, _ := list["gaps"].([]any); len(gaps) != 1 || gaps[0].(map[string]any)["place"] != "The Lost Logs #2" || gaps[0].(map[string]any)["order"] != "2.1" ||
		gaps[0].(map[string]any)["at"] != 4.0 {
		t.Errorf("the missing one: %v", list["gaps"])
	}
	if code, _ := send("GET", "/series/"+itoa(ids["Alone"]), nil); code != 404 {
		t.Errorf("a book without a series: %d", code)
	}

	// The Finished button on the Nightstand names the next one too.
	queue, _ := st.ListQueue(1, true)
	for _, q := range queue {
		if q.BookID == ids["Salt Letters"] {
			_, out := admin.do("POST", "/api/queue/"+itoa(q.ID)+"/finish", nil, true)
			if next, _ := out["next"].(map[string]any); next["title"] != "The Iron Quay" || out["series"] != "Tidewater: The Lost Logs" {
				t.Errorf("the page's answer: %v", out)
			}
		}
	}
}
