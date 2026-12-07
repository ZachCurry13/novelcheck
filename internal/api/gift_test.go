package api_test

import (
	"net/http"
	"testing"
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
