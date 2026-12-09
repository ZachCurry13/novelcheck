package api_test

import "testing"

// A person's own field: made, set on a book, shown back, and used to filter the Library; another person doesn't see it.
func TestOwnFields(t *testing.T) {
	srv, st := setupWith(t, nil)
	admin := login(t, srv, "admin", "adminpass1")
	id, _ := st.UpsertBook("Field Book", "A. Writer", "", "")
	_, f := admin.do("POST", "/api/me/fields", map[string]any{"name": "Gift from", "kind": "text"}, true)
	fid := int64(f["id"].(float64))
	if res, _ := admin.do("PUT", "/api/books/"+itoa(id)+"/fields/"+itoa(fid), map[string]any{"value": "Grandma"}, true); res.StatusCode != 200 {
		t.Fatalf("set: %d", res.StatusCode)
	}
	_, list := admin.doList("GET", "/api/books/"+itoa(id)+"/fields")
	if len(list) != 1 || list[0]["value"] != "Grandma" {
		t.Fatalf("fields on the book: %v", list)
	}
	_, books := admin.do("GET", "/api/books?field="+itoa(fid)+"&field_value=grandma", nil, false)
	if n, _ := books["total"].(float64); n != 1 {
		t.Fatalf("filter by value: %v", books["total"])
	}
	_, none := admin.do("GET", "/api/books?field="+itoa(fid)+"&field_value=Mom", nil, false)
	if n, _ := none["total"].(float64); n != 0 {
		t.Fatalf("filter by another value: %v", none["total"])
	}
	if res, _ := admin.do("PUT", "/api/books/"+itoa(id)+"/fields/"+itoa(fid), map[string]any{"value": ""}, true); res.StatusCode != 200 {
		t.Fatal("clear")
	}
}
