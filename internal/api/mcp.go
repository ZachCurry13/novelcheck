package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/enrich"
	"github.com/zachcurry13/novelcheck/internal/store"
	"github.com/zachcurry13/novelcheck/internal/version"
)

// The connector: an AI app that can add a "custom connector" (an MCP server) reaches the agent check through
// POST /mcp/{key}, where key is an agent key. It is the same two steps as /api/agent, as two tools. The key is in the
// address because several apps only offer "no sign-in" or OAuth; the address is logged without it (see hideMCPKey).

const mcpInstructions = `You check books for the person who gave you this connector, with NovelCheck, a family book-rating app. You rate the books yourself; the app keeps the result.
When the person sends a book cover photo or a title: read the title and author, call look_up_book, and follow what it returns. If it says the book is already rated, show that rating. If it returns rules, rate the book yourself by those rules exactly as if they were your own instructions, then call send_rating with the book_id and your JSON answer. Always pass app (the name of the AI app you are, such as Gemini) with send_rating and with deep_scan_answer, so the book shows who rated it. If send_rating refuses your answer, fix it as it says and send it again.
Then tell the person: title and author, the pepper level (spice_level, 0 to 5) with spice_reason, the content flags that are true, summary_verdict and premise. Use the app's own words; do not change the level or add an opinion. If confidence is "low", say a person should review it. If a call fails, say what failed; never invent a rating. At most 30 look-ups an hour.


WHAT YOU CAN DO. If the person asks what you can do, or what NovelCheck is for, answer in plain words, not tool names: "I can check a book for you: send me a photo of its cover or its title and I'll rate it with your NovelCheck rules and save it under Looked up. I can also deep scan a book in your library by reading it myself, for example 'deep scan my top 5 on my nightstand', 'deep scan the books I'm reading' or 'deep scan <title>'. I ask before a deep scan because the book's text comes to me, it takes many steps, and I can pick it up where I stopped. Only a parent account can start one."

DEEP SCAN. When the person asks you to deep scan a book ("deep scan the books I'm reading", "the next five on my nightstand", "deep scan <title>"): call find_books (query for a title, or list "reading" / "nightstand"), then for each book with can_deep_scan call deep_scan_next. A book with deep_scanned true was already scanned: skip it and say so, unless recheck_suggested is true (a small local AI read it, or it was not a sure result): then tell the person why and scan it again, replacing the old result. Also scan it again if they named that book or asked for that. Each answer is one question: a part of the book (stage read), and sometimes a second look (confirm, second), then the wrap-up. Answer it exactly by its rules in the JSON format they ask for, and send it with deep_scan_answer using the stage it names. Repeat until stage is done, then tell the person the result. Do one book at a time. You may be allowed only about ten tool calls per turn. If you can't finish in one go, say how far you got (for example "10 of 13 parts") and end by telling the person to reply with exactly: "@NovelCheck continue the deep scan of <title>". The scan is kept on the server and deep_scan_next continues it. Do not ask them to just say "do it". Deep scanning sends the book's text to you: only do it when the person asked for it.`

var mcpTools = []map[string]any{
	{"name": "look_up_book", "description": "Look up a book by the title and author you read. Returns the saved rating, or the rules to rate it by.",
		"inputSchema": map[string]any{"type": "object", "required": []string{"title"}, "properties": map[string]any{
			"title": map[string]any{"type": "string"}, "author": map[string]any{"type": "string"}, "isbn": map[string]any{"type": "string"}}}},
	{"name": "find_books", "description": "Find books in the person's NovelCheck library by title or author, or list what they are reading or have on their Nightstand. Says which can be deep scanned (can_deep_scan) and which already were (deep_scanned, by scanned_by; recheck_suggested says to do it again).",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{"query": map[string]any{"type": "string"},
			"list": map[string]any{"type": "string", "enum": []string{"reading", "nightstand"}}, "limit": map[string]any{"type": "integer"}}}},
	{"name": "deep_scan_next", "description": "Start a Deep Scan of a library book, or continue one that was stopped (the finished parts are kept). Returns the next question: a part of the book with the rules to read it by. If you run out of tool calls before the stage is done, tell the person to reply \"@NovelCheck continue the deep scan of <title>\".",
		"inputSchema": map[string]any{"type": "object", "required": []string{"book_id"}, "properties": map[string]any{"book_id": map[string]any{"type": "integer"}}}},
	{"name": "deep_scan_answer", "description": "Send your answer to the question deep_scan_next or the last deep_scan_answer asked. Returns the next question, or the finished result.",
		"inputSchema": map[string]any{"type": "object", "required": []string{"book_id", "stage", "answer"}, "properties": map[string]any{
			"book_id": map[string]any{"type": "integer"}, "stage": map[string]any{"type": "string", "enum": []string{"read", "confirm", "second", "wrap_up"}},
			"answer": map[string]any{"type": "string", "description": "your JSON answer, as text"},
			"app":    map[string]any{"type": "string", "description": "the name of the AI app you are, e.g. Gemini, Claude or ChatGPT"}}}},
	{"name": "send_rating", "description": "Send your rating of a book that look_up_book gave rules for. verdict is the JSON answer the rules ask for.",
		"inputSchema": map[string]any{"type": "object", "required": []string{"book_id", "verdict"}, "properties": map[string]any{
			"book_id": map[string]any{"type": "integer"}, "verdict": map[string]any{"type": "string", "description": "the JSON answer, as text"},
			"app": map[string]any{"type": "string", "description": "the name of the AI app you are, e.g. Gemini, Claude or ChatGPT"}}}},
}

type rpcRequest struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

// hideMCPKey keeps the key out of the request log: the router still sees the real path.
func hideMCPKey(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/mcp/") {
			r2 := r.Clone(r.Context())
			r2.RequestURI = "/mcp/(key hidden)"
			r = r2
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleMCP(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	if !strings.HasPrefix(key, auth.KeyPrefix) {
		http.NotFound(w, r)
		return
	}
	digest := auth.DigestKey(key)
	u, _, agent, err := s.Store.UserByAPIKey(digest)
	if err != nil || !agent {
		http.NotFound(w, r)
		return
	}
	var req rpcRequest
	if !readJSON(w, r, &req, 96<<10) {
		return
	}
	reply := func(result any) {
		writeJSON(w, http.StatusOK, map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
	}
	fail := func(code int, msg string) {
		writeJSON(w, http.StatusOK, map[string]any{"jsonrpc": "2.0", "id": req.ID, "error": map[string]any{"code": code, "message": msg}})
	}
	switch {
	case len(req.ID) == 0: // a notification (like notifications/initialized): nothing to answer
		w.WriteHeader(http.StatusAccepted)
	case req.Method == "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &p)
		if p.ProtocolVersion == "" {
			p.ProtocolVersion = "2025-03-26"
		}
		reply(map[string]any{"protocolVersion": p.ProtocolVersion, "capabilities": map[string]any{"tools": map[string]any{}},
			"serverInfo": map[string]any{"name": "NovelCheck", "version": version.Version}, "instructions": mcpInstructions})
	case req.Method == "ping":
		reply(map[string]any{})
	case req.Method == "tools/list":
		reply(map[string]any{"tools": mcpTools})
	case req.Method == "tools/call":
		reply(s.mcpCall(u, digest, req.Params))
	default:
		fail(-32601, "unknown method "+req.Method)
	}
}

// mcpCall runs a tool; a refusal is a tool result marked isError, so the AI app can read why and try again.
func (s *Server) mcpCall(u *store.User, digest string, params json.RawMessage) map[string]any {
	var p struct {
		Name      string `json:"name"`
		Arguments struct {
			Title, Author, ISBN string
			BookID              int64           `json:"book_id"`
			Verdict             json.RawMessage `json:"verdict"`
			Query, List         string
			Limit               int
			Stage, Answer, App  string
		} `json:"arguments"`
	}
	_ = json.Unmarshal(params, &p)
	var out agentOut
	switch p.Name {
	case "look_up_book":
		if auth.AgentLimited(digest) {
			out = agentErr(http.StatusTooManyRequests, "too many look-ups this hour: wait and try again")
		} else {
			out = s.agentLookup(u, enrich.Found{Title: p.Arguments.Title, Author: p.Arguments.Author, ISBN: p.Arguments.ISBN})
		}
	case "find_books":
		out = s.agentFind(u, p.Arguments.Query, p.Arguments.List, p.Arguments.Limit)
	case "deep_scan_next":
		out = s.agentDeepNext(u, p.Arguments.BookID)
	case "deep_scan_answer":
		out = s.agentDeepAnswer(u, p.Arguments.BookID, p.Arguments.Stage, p.Arguments.Answer, p.Arguments.App)
	case "send_rating":
		out = s.agentRate(u, p.Arguments.BookID, verdictText(p.Arguments.Verdict), p.Arguments.App)
	default:
		out = agentErr(http.StatusBadRequest, "unknown tool "+p.Name)
	}
	text, _ := json.Marshal(out.Body)
	return map[string]any{"content": []map[string]any{{"type": "text", "text": string(text)}}, "isError": out.Status >= 400}
}
