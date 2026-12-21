package api_test

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/api"
	"github.com/zachcurry13/novelcheck/internal/deepread"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// mcpTool runs a connector tool and reads its answer; also is what came along with it (a note for the person).
func mcpTool(t *testing.T, srv *httptest.Server, key, tool, args string) (body map[string]any, also string, bad bool) {
	t.Helper()
	_, raw := mcpStatus(t, srv, key, tool, args)
	var out struct {
		Result struct {
			Content []struct{ Text string }
			IsError bool
		}
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil || len(out.Result.Content) == 0 {
		t.Fatalf("%s: %v %.200s", tool, err, raw)
	}
	_ = json.Unmarshal([]byte(out.Result.Content[0].Text), &body)
	if len(out.Result.Content) > 1 {
		also = out.Result.Content[1].Text
	}
	return body, also, out.Result.IsError
}

// A whole Deep Scan through the connector: found, read two parts at a time, wrapped up and saved under the app's name.
// Only an admin who may start Deep Scans can have an AI app do it.
func TestDeepScanThroughTheConnector(t *testing.T) {
	calibreDir := t.TempDir()
	srv, st := setupWith(t, func(s *api.Server) {
		s.Cfg.CalibreDir = calibreDir
		s.Deep = deepread.New(s.Store, calibreDir)
	})
	cat, _ := st.EnsureCatalog("Calibre Main", "calibre")
	id, _ := st.UpsertBook("Long Book", "A. Writer", "", "")
	path := filepath.Join(calibreDir, "Long Book", "book.epub")
	epubOf(t, path, strings.Repeat("They walked to the sea. ", 4000)) // 20,000 words: 3 parts
	_ = st.AddCopy(cat, id, path, "epub", "1")
	admin := login(t, srv, "admin", "adminpass1")
	_, k := admin.do("POST", "/api/me/keys", map[string]any{"name": "helper", "agent": true}, true)
	key, book := k["key"].(string), `{"book_id":`+itoa(id)

	admin.do("POST", "/api/admin/users", map[string]string{"username": "mom", "password": "password12", "role": "editor"}, true)
	_, mk := login(t, srv, "mom", "password12").do("POST", "/api/me/keys", map[string]any{"name": "helper", "agent": true}, true)
	momKey := mk["key"].(string)
	if body, _, _ := mcpTool(t, srv, momKey, "find_books", `{"query":"Long"}`); body["books"].([]any)[0].(map[string]any)["can_deep_scan"] != false || body["note"] == nil {
		t.Errorf("an editor is told they can't start one: %v", body)
	}
	if body, _, bad := mcpTool(t, srv, momKey, "deep_scan_next", book+`}`); !bad || !strings.Contains(body["error"].(string), "only an admin") {
		t.Errorf("an editor starts a scan: %v", body)
	}

	body, _, _ := mcpTool(t, srv, key, "find_books", `{"query":"Long"}`)
	if b := body["books"].([]any)[0].(map[string]any); b["can_deep_scan"] != true || b["deep_scanned"] != false || b["scanned_by"] != nil {
		t.Fatalf("find books: %v", body)
	}
	step, _, bad := mcpTool(t, srv, key, "deep_scan_next", book+`}`)
	if bad || step["stage"] != "read" || step["part"] != 1.0 || step["of"] != 3.0 {
		t.Fatalf("start: %v", step)
	}
	const dull = `{"romance": "none", "level": 0, "note": "", "digest": "They walk."}`
	two := book + `,"stage":"read","part":1,"app":"Gemini","answer":[` + dull + `,` + dull + `]}` // a list, not text holding one
	step, _, bad = mcpTool(t, srv, key, "deep_scan_answer", two)
	if bad || step["stage"] != "read" || step["part"] != 3.0 {
		t.Fatalf("after two parts: %v", step)
	}
	if step, _, _ = mcpTool(t, srv, key, "deep_scan_answer", two); step["part"] != 3.0 || !strings.Contains(step["next"].(string), "nothing was saved") {
		t.Fatalf("the same answer sent twice: %v", step)
	}
	text, _ := json.Marshal(dull)
	if step, _, bad = mcpTool(t, srv, key, "deep_scan_answer", book+`,"stage":"read","part":3,"app":"Gemini","answer":`+string(text)+`}`); bad || step["stage"] != "wrap_up" {
		t.Fatalf("after the last part: %v", step)
	}
	text, _ = json.Marshal(`{"spice_reason": "no romance", "summary_verdict": "Two friends walk."}`)
	if step, _, bad = mcpTool(t, srv, key, "deep_scan_answer", book+`,"stage":"wrap_up","app":"Gemini","answer":`+string(text)+`}`); bad || step["stage"] != "done" || step["level"] != 0.0 {
		t.Fatalf("the end: %v", step)
	}
	if b, _ := st.BookByID(id, nil); b.AnalysisModel != "deep: Gemini (AI app)" || b.SpiceLevel == nil || *b.SpiceLevel != 0 {
		t.Errorf("saved as: %q %v", b.AnalysisModel, b.SpiceLevel)
	}
	body, _, _ = mcpTool(t, srv, key, "find_books", `{"query":"Long"}`)
	if b := body["books"].([]any)[0].(map[string]any); b["deep_scanned"] != true || b["scanned_by"] != "Gemini (AI app)" || b["recheck_suggested"] != false {
		t.Errorf("find books afterward: %v", b)
	}
}

// An AI app that still has the list of tools from before the last change gets a note for the person (and so does the page
// with the keys); reading the list again, as when the connector is added anew, ends it.
func TestOldConnectorNote(t *testing.T) {
	srv, st := setupWith(t, nil)
	admin := login(t, srv, "admin", "adminpass1")
	_, k := admin.do("POST", "/api/me/keys", map[string]any{"name": "helper", "agent": true}, true)
	key := k["key"].(string)
	outdated := func() bool {
		_, list := admin.doList("GET", "/api/me/keys")
		return list[0]["outdated"] == true
	}
	if outdated() {
		t.Error("a key nobody used yet is not old")
	}
	if _, also, _ := mcpTool(t, srv, key, "look_up_book", `{"title":"Any Book"}`); !strings.Contains(also, "make a new address") || !outdated() {
		t.Errorf("a tool used without reading the list: %q", also)
	}
	res, err := srv.Client().Post(srv.URL+"/mcp/"+key, "application/json", strings.NewReader(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if _, also, _ := mcpTool(t, srv, key, "look_up_book", `{"title":"Any Book"}`); also != "" || outdated() {
		t.Errorf("after reading the list: %q", also)
	}
	st.DB.MustExec(`UPDATE api_keys SET connector = ?`, store.ConnectorVersion-1) // as after the next change to the tools
	if _, also, _ := mcpTool(t, srv, key, "find_books", `{"query":"Any"}`); also == "" || !outdated() {
		t.Error("the list read before a later change is old again")
	}
}
