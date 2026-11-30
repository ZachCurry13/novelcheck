package api_test

import (
	"strconv"
	"testing"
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
