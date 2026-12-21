package api_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/store"
)

const kissVerdict = `{"spice_level": 0, "spice_reason": "nothing", "confidence": "high", "summary_verdict": "Fine for all.", "premise": "A story."}`

// mcpCall runs one connector tool with a key and says what came back.
func mcpStatus(t *testing.T, srv *httptest.Server, key, tool, args string) (int, string) {
	t.Helper()
	res, err := http.Post(srv.URL+"/mcp/"+key, "application/json",
		strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"`+tool+`","arguments":`+args+`}}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

// Looking a book up and rating it with an AI app is a parent's job, like Check a book and rating by hand: a child or a
// friend can't see an unfiltered rating that way, or make a book "0 peppers" by typing it.
func TestOnlyParentsRateWithAnAIApp(t *testing.T) {
	srv, st := setupWith(t, nil)
	admin := login(t, srv, "admin", "adminpass1")
	for name, role := range map[string]string{"kid": "", "mom": "editor", "pal": "friend"} {
		if res, out := admin.do("POST", "/api/admin/users", map[string]string{"username": name, "password": "password12", "role": role}, true); res.StatusCode != 201 {
			t.Fatalf("make %s: %d %v", name, res.StatusCode, out)
		}
	}
	four := 4
	spicy, _ := st.UpsertBook("Spicy Book", "A. Writer", "", "")
	_ = st.SaveAnalysis(spicy, store.Analysis{SpiceLevel: &four, SpiceReason: "explicit scene", Model: "gpt"})
	fresh, _ := st.UpsertBook("Fresh Book", "A. Writer", "", "")

	for _, who := range []string{"kid", "pal"} {
		c := login(t, srv, who, "password12")
		if res, out := c.do("POST", "/api/agent/check", map[string]any{"title": "Spicy Book", "author": "A. Writer"}, true); res.StatusCode != 403 {
			t.Errorf("%s looks up a book with an AI app: %d %v, want 403", who, res.StatusCode, out)
		}
		if res, out := c.do("POST", "/api/agent/ratings", map[string]any{"book_id": fresh, "verdict": kissVerdict}, true); res.StatusCode != 403 {
			t.Errorf("%s saves a rating: %d %v, want 403", who, res.StatusCode, out)
		}
		for _, path := range []string{"/api/agent/deep/next", "/api/agent/deep/answer"} {
			if res, _ := c.do("POST", path, map[string]any{"book_id": fresh, "stage": "read", "answer": "{}"}, true); res.StatusCode != 403 {
				t.Errorf("%s: %s %d, want 403", who, path, res.StatusCode)
			}
		}
		if res, _ := c.do("POST", "/api/me/keys", map[string]any{"name": "helper", "agent": true}, true); res.StatusCode != 403 {
			t.Errorf("%s makes a key for an AI app: %d, want 403", who, res.StatusCode)
		}
	}
	if b, _ := st.BookByID(fresh, nil); b.Status == "analyzed" {
		t.Fatal("a child or a friend rated a book")
	}

	// a key made before this rule (or by someone who is a child's account now) no longer works for it
	kid, _ := st.UserByName("kid")
	old := auth.KeyPrefix + "an-older-key-made-by-a-child"
	if _, err := st.AddAPIKey(kid.ID, "old", auth.DigestKey(old), false, true, 0); err != nil {
		t.Fatal(err)
	}
	if c, body := mcpStatus(t, srv, old, "look_up_book", `{"title":"Spicy Book","author":"A. Writer"}`); c != 404 {
		t.Errorf("the connector with a child's key: %d %.80s, want 404", c, body)
	}

	mom := login(t, srv, "mom", "password12")
	if res, out := mom.do("POST", "/api/agent/ratings", map[string]any{"book_id": fresh, "verdict": kissVerdict}, true); res.StatusCode != 200 {
		t.Errorf("a parent saves a rating: %d %v", res.StatusCode, out)
	}
}

// What goes back to the AI app about a book is what it needs to answer, not who in the family approved it.
func TestAIAppReplyLeavesOutTheFamily(t *testing.T) {
	srv, st := setupWith(t, nil)
	admin := login(t, srv, "admin", "adminpass1")
	_, k := admin.do("POST", "/api/me/keys", map[string]any{"name": "helper", "agent": true}, true)
	two := 2
	id, _ := st.UpsertBook("Known Book", "A. Writer", "", "")
	_ = st.SaveAnalysis(id, store.Analysis{SpiceLevel: &two, SpiceReason: "kissing", SummaryVerdict: "Sweet.", Premise: "Two rivals.", Model: "gpt"})
	_ = st.SetApproved(id, true, "secretparentname")
	_, body := mcpStatus(t, srv, k["key"].(string), "look_up_book", `{"title":"Known Book","author":"A. Writer"}`)
	if strings.Contains(body, "secretparentname") {
		t.Error("the reply names the parent who approved the book")
	}
	for _, want := range []string{"Known Book", "kissing", "Sweet.", "Two rivals.", "spice_level"} {
		if !strings.Contains(body, want) {
			t.Errorf("the reply lacks %q", want)
		}
	}
}

// The key is part of the connector's address: a failed or slow call must not write it into the error log, which goes into bug reports.
func TestConnectorKeyStaysOutOfTheErrorLog(t *testing.T) {
	srv, st := setupWith(t, nil)
	admin := login(t, srv, "admin", "adminpass1")
	_, k := admin.do("POST", "/api/me/keys", map[string]any{"name": "helper", "agent": true}, true)
	key := k["key"].(string)
	res, err := http.Post(srv.URL+"/mcp/"+key, "application/json", strings.NewReader(`not json`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	errs := st.RecentErrors(10)
	if len(errs) == 0 {
		t.Fatalf("the failed call (%d) was not recorded at all", res.StatusCode)
	}
	for _, e := range errs {
		if strings.Contains(e.Path, key) || strings.Contains(e.Detail, key) {
			t.Errorf("the key is in the error log: %s", strings.ReplaceAll(e.Path, key, "KEY"))
		}
	}
}

// Automatic rating may rate a book while the person is still deciding in the AI app: the app they asked wins.
func TestAIAppRatingWinsOverTheServersOwn(t *testing.T) {
	srv, st := setupWith(t, nil)
	admin := login(t, srv, "admin", "adminpass1")
	_, out := admin.do("POST", "/api/agent/check", map[string]any{"title": "Slow Allow", "author": "A. Writer"}, true)
	id := int64(out["book_id"].(float64))
	three := 3
	_ = st.SaveAnalysis(id, store.Analysis{SpiceLevel: &three, Model: "small-model"}) // the server's own AI got there first
	res, out := admin.do("POST", "/api/agent/ratings", map[string]any{"book_id": id, "app": "Gemini", "verdict": kissVerdict}, true)
	if b, _ := st.BookByID(id, nil); res.StatusCode != 200 || b.AnalysisModel != "Gemini (AI app)" {
		t.Errorf("the AI app's rating: %d %v, book rated by %q", res.StatusCode, out, b.AnalysisModel)
	}
	if res, _ := admin.do("POST", "/api/agent/ratings", map[string]any{"book_id": id, "verdict": kissVerdict}, true); res.StatusCode != 409 {
		t.Errorf("sent twice: %d, want 409", res.StatusCode)
	}
	// but never over a parent's own rating
	_, out = admin.do("POST", "/api/agent/check", map[string]any{"title": "Parent Decided", "author": "A. Writer"}, true)
	id = int64(out["book_id"].(float64))
	_ = st.SaveAnalysis(id, store.Analysis{SpiceLevel: &three, Model: "manual: mom"})
	if res, _ := admin.do("POST", "/api/agent/ratings", map[string]any{"book_id": id, "verdict": kissVerdict}, true); res.StatusCode != 409 {
		t.Errorf("over a parent's rating: %d, want 409", res.StatusCode)
	}
}
