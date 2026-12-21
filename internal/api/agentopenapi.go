package api

import "net/http"

// handleAgentOpenAPI: GET /api/agent/openapi.json: the agent calls as an OpenAPI description, to paste into a ChatGPT
// custom GPT's Actions (authentication there: an API key sent as a Bearer token). The page puts its own address in
// "servers" before copying, so no address is kept here.
func (s *Server) handleAgentOpenAPI(w http.ResponseWriter, r *http.Request) {
	str := map[string]any{"type": "string"}
	num := map[string]any{"type": "integer"}
	desc := func(kind, text string) map[string]any { return map[string]any{"type": kind, "description": text} }
	body := func(required []string, props map[string]any) map[string]any {
		return map[string]any{"required": true, "content": map[string]any{"application/json": map[string]any{
			"schema": map[string]any{"type": "object", "required": required, "properties": props}}}}
	}
	op := func(id, summary string, extra map[string]any) map[string]any {
		o := map[string]any{"operationId": id, "summary": summary, "responses": map[string]any{"200": map[string]any{"description": "The answer"}}}
		for k, v := range extra {
			o[k] = v
		}
		return o
	}
	spec := map[string]any{
		"openapi": "3.1.0",
		"info":    map[string]any{"title": "NovelCheck helper", "version": "1", "description": "Check and rate books, and deep scan books, for a family book app. Read getGuide first and follow it."},
		"servers": []any{map[string]any{"url": "https://YOUR-SERVER"}},
		"paths": map[string]any{
			"/api/agent/guide": map[string]any{"get": op("getGuide", "Read the instructions for checking and deep scanning books (plain text). Do this first, every time.", nil)},
			"/api/agent/check": map[string]any{"post": op("lookUpBook", "Look up a book by title and author. Returns its saved rating, or the rules to rate it by.",
				map[string]any{"requestBody": body([]string{"title"}, map[string]any{"title": str, "author": str, "isbn": str})})},
			"/api/agent/ratings": map[string]any{"post": op("sendRating", "Send your rating of a book that lookUpBook gave rules for. verdict is the JSON answer the rules ask for.",
				map[string]any{"requestBody": body([]string{"book_id", "verdict"}, map[string]any{"book_id": num, "app": str, "verdict": map[string]any{"type": "object", "additionalProperties": true}})})},
			"/api/agent/books": map[string]any{"get": op("findBooks", "Find library books by title or author (q), or list what the person is reading or has on their Nightstand (list).",
				map[string]any{"parameters": []any{
					map[string]any{"name": "q", "in": "query", "schema": str},
					map[string]any{"name": "list", "in": "query", "schema": map[string]any{"type": "string", "enum": []string{"reading", "nightstand"}}}}})},
			"/api/agent/deep/next": map[string]any{"post": op("deepScanNext", "Start a Deep Scan of a library book, or continue it. Returns the next question.",
				map[string]any{"requestBody": body([]string{"book_id"}, map[string]any{"book_id": num})})},
			"/api/agent/deep/answer": map[string]any{"post": op("deepScanAnswer", "Send your answer to the last Deep Scan question. Returns the next question, or the finished result.",
				map[string]any{"requestBody": body([]string{"book_id", "stage", "answer"}, map[string]any{"book_id": num, "app": str,
					"stage":  map[string]any{"type": "string", "enum": []string{"read", "confirm", "second", "wrap_up"}},
					"part":   desc("integer", "the part number the question gave"),
					"answer": desc("string", "your JSON answer, as text; for two parts, one JSON list of two answers")})})},
		},
	}
	writeJSON(w, http.StatusOK, spec)
}
