package api_test

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// Once a parent has read a book that the AI rated, they are asked whether the level was right: on Home for a month, on the Accuracy
// page whenever it was, and by the reader the book was finished on. An answer or a skip ends it everywhere. Nobody is asked about a
// level that a person gave, and a child isn't asked at all.
func TestWasTheLevelRight(t *testing.T) {
	srv, st := setup(t)
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	admin := login(t, srv, "admin", "adminpass1")
	admin.do("POST", "/api/admin/users", map[string]any{"username": "kid", "password": "kidpass12"}, true)
	kid := login(t, srv, "kid", "kidpass12")
	parent, _ := st.UserByName("admin")
	child, _ := st.UserByName("kid")
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	ids := map[string]int64{}
	add := func(title string, level int, model string, daysAgo int) {
		id, _ := st.UpsertBook(title, "Mara Ellison", "", "")
		_ = st.AddCopy(cal, id, "/c/"+title+".epub", "epub", title)
		if level >= 0 {
			_ = st.SaveAnalysis(id, store.Analysis{SpiceLevel: &level, Model: model})
		}
		for _, u := range []int64{parent.ID, child.ID} {
			if daysAgo >= 0 {
				_ = st.Enqueue(u, id)
				_, _ = st.DB.Exec(`UPDATE queue_items SET status = 'finished', updated_at = datetime('now', ?) WHERE book_id = ? AND user_id = ?`, fmt.Sprintf("-%d days", daysAgo), id, u)
			}
		}
		ids[title] = id
	}
	add("Low Water", 2, "test-model", 1)
	add("The Far Shore", 0, "deep: test-model", 3)
	add("Salt Letters", 1, "test-model", 90)
	add("Night Ferry", 3, "manual: admin", 2)
	add("Spring Tide", -1, "", 2)             // not rated yet
	add("The Iron Quay", 1, "test-model", -1) // not read by the parent, only by the child
	_ = st.Enqueue(child.ID, ids["The Iron Quay"])
	st.DB.MustExec(`UPDATE queue_items SET status = 'finished' WHERE book_id = ?`, ids["The Iron Quay"])
	st.DB.MustExec(`UPDATE books SET approved = 1`) // for the child as well
	asked := func(who *client, path, field string) string {
		t.Helper()
		_, out := who.do("GET", path, nil, false)
		list, _ := out[field].([]any)
		var got []string
		for _, x := range list {
			b := x.(map[string]any)
			got = append(got, fmt.Sprintf("%v %v", b["title"], b["level"]))
		}
		return strings.Join(got, ", ")
	}
	want := func(when, home, page string) {
		t.Helper()
		if got := asked(admin, "/api/home", "ask_levels"); got != home {
			t.Errorf("%s, Home: %q, want %q", when, got, home)
		}
		if got := asked(admin, "/api/admin/accuracy", "ask"); got != page {
			t.Errorf("%s, Accuracy: %q, want %q", when, got, page)
		}
		if got := asked(kid, "/api/home", "ask_levels"); got != "" {
			t.Errorf("%s: a child is asked about %q", when, got)
		}
		if n := len(st.LevelsToAsk(child, "", 9)); n != 0 {
			t.Errorf("%s: %d books to ask a child about", when, n)
		}
	}
	want("three books read", "Low Water 2, The Far Shore 0", "Low Water 2, The Far Shore 0, Salt Letters 1")
	for title, ask := range map[string]bool{"Low Water": true, "Salt Letters": true, "Night Ferry": false, "Spring Tide": false} {
		if _, out := admin.do("GET", "/api/books/"+itoa(ids[title]), nil, false); out["ask_level"] != ask {
			t.Errorf("at the end of %s: %v", title, out["ask_level"])
		}
	}

	// A reader asks at the end of the book, and sends the answer.
	device := func(who *client, name, path string, body any) (int, map[string]any) {
		t.Helper()
		_, ks := who.do("GET", "/api/me/kosync", nil, false)
		sum := md5.Sum([]byte(ks["code"].(string)))
		raw, _ := json.Marshal(body)
		req, _ := http.NewRequest("POST", srv.URL+"/kosync/plugin/"+path, strings.NewReader(string(raw)))
		req.Header.Set("x-auth-user", name)
		req.Header.Set("x-auth-key", hex.EncodeToString(sum[:]))
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		out := map[string]any{}
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out
	}
	done := map[string]any{"title": "Low Water", "author": "Mara Ellison", "device": "Test Kindle"}
	_, out := device(admin, "admin", "finish", done)
	if q, _ := out["ask_level"].(map[string]any); q["id"] != float64(ids["Low Water"]) || q["level"] != 2.0 {
		t.Fatalf("the reader is told to ask: %v", out)
	}
	if _, out := device(kid, "kid", "finish", done); out["title"] != "Low Water" || out["ask_level"] != nil {
		t.Errorf("a child's reader: %v", out)
	}
	for _, bad := range []map[string]any{{"id": ids["Low Water"]}, {"id": ids["Low Water"], "level": 6}, {"id": 999, "level": 2}} {
		if code, out := device(admin, "admin", "level", bad); code != 400 && code != 404 || out["message"] == nil {
			t.Errorf("%v: %d %v", bad, code, out)
		}
	}
	if code, _ := device(kid, "kid", "level", map[string]any{"id": ids["Low Water"], "level": 0}); code != 403 {
		t.Errorf("a child gives no levels: %d", code)
	}
	if code, out := device(admin, "admin", "level", map[string]any{"id": ids["Low Water"], "level": 2}); code != 200 {
		t.Fatalf("it was right: %d %v", code, out)
	}
	if rows := st.Accuracy(); len(rows) == 0 || rows[0].N != 1 || rows[0].Exact != 1 {
		t.Errorf("a yes counts for the AI: %+v", rows)
	}
	if _, out := device(admin, "admin", "finish", done); out["ask_level"] != nil {
		t.Errorf("answered already: %v", out)
	}
	want("one answered on the reader", "The Far Shore 0", "The Far Shore 0, Salt Letters 1")
	admin.do("POST", "/api/home/snooze", map[string]any{"id": "levels"}, true)
	want("not now", "", "The Far Shore 0, Salt Letters 1")
	if res, _ := admin.do("POST", "/api/books/"+itoa(ids["The Far Shore"])+"/disagree", map[string]any{"skip": true}, true); res.StatusCode != 200 {
		t.Errorf("skip: %d", res.StatusCode)
	}
	want("one skipped", "", "Salt Letters 1")
	if b, _ := st.BookByID(ids["Low Water"], nil); b.AnalysisModel != "test-model" {
		t.Errorf("an answer doesn't change the book: %+v", b)
	}
	if n := len(st.LevelsToAsk(parent, time.Now().Format(time.DateOnly), 9)); n != 0 {
		t.Errorf("read today: %d", n)
	}
}
