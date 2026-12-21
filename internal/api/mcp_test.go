package api_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// The connector (/mcp/{key}) does the agent check as two tools, for AI apps that add a connector by address.
func TestMCPConnector(t *testing.T) {
	srv, _ := setupWith(t, nil)
	admin := login(t, srv, "admin", "adminpass1")
	_, plain := admin.do("POST", "/api/me/keys", map[string]any{"name": "plain"}, true)
	_, agent := admin.do("POST", "/api/me/keys", map[string]any{"name": "helper", "agent": true}, true)
	rpc := func(key, body string) (int, map[string]any) {
		res, err := http.Post(srv.URL+"/mcp/"+key, "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out
	}
	if c, _ := rpc(plain["key"].(string), `{"jsonrpc":"2.0","id":1,"method":"initialize"}`); c != 404 {
		t.Errorf("a key that isn't an agent key: %d, want 404", c)
	}
	if c, _ := rpc("ncak_nonsense", `{"jsonrpc":"2.0","id":1,"method":"initialize"}`); c != 404 {
		t.Errorf("an unknown key: %d, want 404", c)
	}
	ak := agent["key"].(string)
	c, out := rpc(ak, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`)
	res, _ := out["result"].(map[string]any)
	if c != 200 || res["protocolVersion"] != "2025-06-18" || !strings.Contains(res["instructions"].(string), "look_up_book") || !strings.Contains(res["instructions"].(string), "WHAT YOU CAN DO") {
		t.Fatalf("initialize: %d %v", c, out)
	}
	if c, _ := rpc(ak, `{"jsonrpc":"2.0","method":"notifications/initialized"}`); c != 202 {
		t.Errorf("a notification: %d, want 202", c)
	}
	_, out = rpc(ak, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	if tools, _ := out["result"].(map[string]any)["tools"].([]any); len(tools) != 5 {
		t.Fatalf("tools: %v", out)
	}
	call := func(name, args string) (map[string]any, bool) {
		_, out := rpc(ak, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"`+name+`","arguments":`+args+`}}`)
		r, _ := out["result"].(map[string]any)
		var body map[string]any
		_ = json.Unmarshal([]byte(r["content"].([]any)[0].(map[string]any)["text"].(string)), &body)
		return body, r["isError"] == true
	}
	body, bad := call("look_up_book", `{"title":"Fresh Book","author":"A. Writer"}`)
	id, _ := body["book_id"].(float64)
	if bad || body["rated"] != false || id == 0 || !strings.Contains(body["rules"].(string), "spice") {
		t.Fatalf("look up: %v", body)
	}
	if _, bad := call("send_rating", `{"book_id":`+itoa(int64(id))+`,"verdict":"nonsense"}`); !bad {
		t.Error("an unusable rating must come back as an error the AI can read")
	}
	verdict, _ := json.Marshal(`{"spice_level": 1, "spice_reason": "a brief kiss", "confidence": "high", "summary_verdict": "Sweet.", "premise": "Two rivals."}`)
	body, bad = call("send_rating", `{"book_id":`+itoa(int64(id))+`,"app":"Gemini <b>x</b>","verdict":`+string(verdict)+`}`)
	if bad || body["rated"] != true {
		t.Fatalf("send rating: %v", body)
	}
	if got := body["book"].(map[string]any)["analysis_model"]; got != "Gemini bxb (AI app)" {
		t.Errorf("a rating by an AI app is credited to it by name, cleaned: %v", got)
	}
	body, _ = call("find_books", `{"query":"Fresh"}`)
	books, _ := body["books"].([]any)
	if len(books) != 1 || books[0].(map[string]any)["can_deep_scan"] != false {
		t.Fatalf("find books: %v", body)
	}
	if body, bad := call("deep_scan_next", `{"book_id":`+itoa(int64(id))+`}`); !bad || !strings.Contains(body["error"].(string), "EPUB") {
		t.Errorf("a book with no EPUB can't be deep scanned, and says why: %v", body)
	}
	if body, _ := call("look_up_book", `{"title":"Fresh Book","author":"A. Writer"}`); body["rated"] != true {
		t.Errorf("a rated book comes back as it is: %v", body)
	}
}
