package api_test

import (
	"net/http"
	"testing"
	"time"

)

func TestReadingChallenges(t *testing.T) {
	srv, st := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	admin.do("POST", "/api/admin/users", map[string]string{"username": "sam", "password": "sampass123", "role": "editor"}, true)
	sam := login(t, srv, "sam", "sampass123")
	u, _ := st.UserByName("admin")
	year := time.Now().Format("2006")
	golden, _ := st.UpsertBook("Golden Son (Red Rising #2)", "Pierce Brown", "", "") // the title names its series
	hobbit, _ := st.UpsertBook("The Hobbit", "J. R. R. Tolkien", "", "")
	_ = st.Enqueue(u.ID, golden)
	_, _ = st.DB.Exec(`UPDATE queue_items SET status = 'finished', updated_at = CURRENT_TIMESTAMP WHERE user_id = ? AND book_id = ?`, u.ID, golden)

	res, out := admin.do("POST", "/api/challenges", map[string]any{"name": year + " board", "kind": "board", "starts": year + "-01-01",
		"ends": year + "-12-31", "squares": []string{"A book that is part of a series", "A book that made you happy", "A book with a map", " "}}, true)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create: %d %v", res.StatusCode, out)
	}
	id := itoa(int64(out["id"].(float64)))
	_, board := admin.do("GET", "/api/challenges/"+id, nil, false)
	sq := board["challenge"].(map[string]any)["squares"].([]any)
	if len(sq) != 3 || sq[0].(map[string]any)["rule"] != "series" || sq[1].(map[string]any)["rule"] != "pick" || sq[2].(map[string]any)["rule"] != "theme" {
		t.Fatalf("squares and guessed rules: %v", sq)
	}

	_, square := admin.do("GET", "/api/challenges/"+id+"/squares/0", nil, false)
	fin, _ := square["finished"].([]any)
	if len(fin) != 1 || fin[0].(map[string]any)["id"].(float64) != float64(golden) {
		t.Fatalf("a finished book in a series fits the series square: %v", square)
	}
	if res, _ := admin.do("PUT", "/api/challenges/"+id+"/marks/0", map[string]any{"book_id": golden}, true); res.StatusCode != http.StatusNoContent {
		t.Fatalf("fill a square: %d", res.StatusCode)
	}
	if _, list := admin.do("GET", "/api/challenges", nil, false); list["challenges"].([]any)[0].(map[string]any)["filled"].(float64) != 1 {
		t.Fatalf("one square filled: %v", list)
	}
	if _, list := sam.do("GET", "/api/challenges", nil, false); list["challenges"].([]any)[0].(map[string]any)["filled"].(float64) != 0 {
		t.Fatalf("each person has their own board: %v", list)
	}
	if res, _ := sam.do("PUT", "/api/challenges/"+id+"/squares/1", map[string]any{"rule": "nonsense"}, true); res.StatusCode != http.StatusBadRequest {
		t.Fatalf("an unknown rule is refused: %d", res.StatusCode)
	}
	if res, _ := sam.do("PUT", "/api/challenges/"+id+"/squares/2/picks", map[string]any{"picks": []map[string]any{{"id": hobbit, "reason": "Thror's map"}}}, true); res.StatusCode != http.StatusNoContent {
		t.Fatalf("a parent saves the AI's finds: %d", res.StatusCode)
	}
	_, theme := sam.do("GET", "/api/challenges/"+id+"/squares/2", nil, false)
	if lib, _ := theme["library"].([]any); len(lib) != 1 || lib[0].(map[string]any)["why"] != "Thror's map" {
		t.Fatalf("the AI's finds show on the square: %v", theme)
	}

	// A family goal counts everyone's finished books in its days.
	res, out = sam.do("POST", "/api/challenges", map[string]any{"name": "Books together", "kind": "goal", "goal": 30, "unit": "books",
		"starts": year + "-01-01", "ends": year + "-12-31"}, true)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("goal: %d %v", res.StatusCode, out)
	}
	gid := itoa(int64(out["id"].(float64)))
	_, goal := sam.do("GET", "/api/challenges/"+gid, nil, false)
	fam := goal["family"].([]any)
	if fam[0].(map[string]any)["name"] != "admin" || fam[0].(map[string]any)["amount"].(float64) != 1 {
		t.Fatalf("family progress: %v", fam)
	}
	admin.do("POST", "/api/admin/users", map[string]string{"username": "kid", "password": "kidpass123"}, true)
	kid := login(t, srv, "kid", "kidpass123")
	if res, _ := kid.do("DELETE", "/api/challenges/"+gid, nil, true); res.StatusCode != http.StatusForbidden {
		t.Fatalf("only its maker or a parent removes it: %d", res.StatusCode)
	}
	if res, _ := sam.do("DELETE", "/api/challenges/"+gid, nil, true); res.StatusCode != http.StatusNoContent {
		t.Fatalf("its maker removes it: %d", res.StatusCode)
	}
	if res, _ := admin.do("POST", "/api/challenges/read-photo", map[string]any{"image": "data:image/png;base64,iVBORw0KGgo="}, true); res.StatusCode != http.StatusConflict {
		t.Fatalf("no local AI that sees: type the squares: %d", res.StatusCode)
	}
}
