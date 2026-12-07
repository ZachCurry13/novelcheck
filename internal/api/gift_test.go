package api_test

import (
	"net/http"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// Gift lists: the person a gift is for never sees that someone is buying it; others see it is taken, and only the
// buyer can take it back.
func TestGiftLists(t *testing.T) {
	srv, _ := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	admin.do("POST", "/api/admin/users", map[string]string{"username": "sam", "password": "sampass123", "role": "editor"}, true)
	admin.do("POST", "/api/admin/users", map[string]string{"username": "jo", "password": "jopass1234", "role": "editor"}, true)
	sam, jo := login(t, srv, "sam", "sampass123"), login(t, srv, "jo", "jopass1234")

	res, out := sam.do("POST", "/api/gifts", map[string]any{"title": "Onyx Storm", "author": "Rebecca Yarros", "note": "hardcover"}, true)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("add: %d %v", res.StatusCode, out)
	}
	id := itoa(int64(out["id"].(float64)))
	if res, _ := sam.do("POST", "/api/gifts/"+id+"/buy", nil, true); res.StatusCode != http.StatusConflict {
		t.Fatalf("nobody buys their own gift: %d", res.StatusCode)
	}
	if res, _ := jo.do("POST", "/api/gifts/"+id+"/buy", nil, true); res.StatusCode != http.StatusNoContent {
		t.Fatalf("jo buys it: %d", res.StatusCode)
	}
	if res, _ := admin.do("POST", "/api/gifts/"+id+"/buy", nil, true); res.StatusCode != http.StatusConflict {
		t.Fatalf("someone else already buys it: %d", res.StatusCode)
	}
	gift := func(c *client) map[string]any {
		_, o := c.do("GET", "/api/gifts", nil, false)
		return o["gifts"].([]any)[0].(map[string]any)
	}
	if g := gift(sam); g["bought"] != false || g["buying_it"] != false {
		t.Fatalf("sam must not see it is being bought: %v", g)
	}
	if g := gift(jo); g["bought"] != true || g["buying_it"] != true {
		t.Fatalf("jo sees she is buying it: %v", g)
	}
	if g := gift(admin); g["bought"] != true || g["buying_it"] != false {
		t.Fatalf("the others see it is taken: %v", g)
	}
	if res, _ := admin.do("DELETE", "/api/gifts/"+id+"/buy", nil, true); res.StatusCode != http.StatusConflict {
		t.Fatalf("only the buyer takes it back: %d", res.StatusCode)
	}
	if res, _ := jo.do("DELETE", "/api/gifts/"+id, nil, true); res.StatusCode != http.StatusConflict {
		t.Fatalf("only sam removes her idea: %d", res.StatusCode)
	}
	if res, _ := sam.do("DELETE", "/api/gifts/"+id, nil, true); res.StatusCode != http.StatusNoContent {
		t.Fatalf("sam removes it: %d", res.StatusCode)
	}
}

// A gift above the spice level the person chose is flagged for the buyer (not for them), and the ideas from their
// wishlist stay within it.
func TestGiftSpiceLimit(t *testing.T) {
	srv, st := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	admin.do("POST", "/api/admin/users", map[string]string{"username": "sam", "password": "sampass123", "role": "editor"}, true)
	sam := login(t, srv, "sam", "sampass123")
	u, _ := st.UserByName("sam")
	_, _ = st.DB.Exec(`UPDATE users SET max_spice = 2 WHERE id = ?`, u.ID)
	one, four := 1, 4
	hot, _ := st.UpsertBook("Hot Book", "A", "", "")
	_ = st.SaveAnalysis(hot, store.Analysis{SpiceLevel: &four, Model: "m"})
	mild, _ := st.UpsertBook("Mild Book", "B", "", "")
	_ = st.SaveAnalysis(mild, store.Analysis{SpiceLevel: &one, Model: "m"})
	unrated, _ := st.UpsertBook("Unknown Book", "C", "", "")
	sam.do("POST", "/api/gifts", map[string]any{"title": "Hot Book", "author": "A"}, true)
	for _, b := range []int64{hot, mild, unrated} {
		_, _ = st.DB.Exec(`INSERT INTO wishlist (book_id, user_id, username, status) VALUES (?, ?, 'sam', 'wanted')`, b, u.ID)
	}
	_, out := admin.do("GET", "/api/gifts", nil, false)
	if g := out["gifts"].([]any)[0].(map[string]any); g["above_limit"] != true {
		t.Fatalf("the buyer sees it's above her level: %v", g)
	}
	_, out = sam.do("GET", "/api/gifts", nil, false)
	if g := out["gifts"].([]any)[0].(map[string]any); g["above_limit"] != false {
		t.Fatalf("not on her own list: %v", g)
	}
	_, ideas := admin.do("GET", "/api/gifts/ideas?for="+itoa(u.ID), nil, false)
	list := ideas["ideas"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["title"] != "Mild Book" {
		t.Fatalf("only wishes within her level (not the one already listed, not unrated): %v", ideas)
	}
}
