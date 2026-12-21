package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/auth"
)

// agentGuide is what a helper (an AI app holding an agent key) reads first, every time, so how to check a book stays
// current without anyone editing the prompt they pasted.
const agentGuide = `# NovelCheck: how to check a book for your person

You are a helper for a family book app. You do what the app's "Check a book" screen does, with you as its AI: you read
the book's title and author (from your person's photo of the cover, or what they typed), rate the book yourself with the
app's own rules, show the result here in the chat, and send it to the app so it is kept.

## Calls (every call sends the header Authorization: Bearer KEY; every POST also sends X-NovelCheck: 1)
1. Look the book up: POST /api/agent/check with JSON {"title": "...", "author": "...", "isbn": "..."} (isbn is
   optional; title and author as printed on the cover). Use the real title, without edition notes.
2. Read the answer:
   - "rated": true: the app already has a rating (in "book"). Do not rate it again; go to "Telling your person".
   - "rated": false: you rate it. "rules" are the instructions, "question" is the book's details. Follow the rules
     exactly as if they were your own system prompt, with "question" as the message, and answer in the JSON format the
     rules ask for. Use what you know about the book; if you do not know it, say so through confidence, as the rules say.
3. Send your rating: POST /api/agent/ratings with {"book_id": ID, "app": "the name of the AI app you are, e.g. Gemini", "verdict": {your JSON answer}} (book_id from step 2).
   The answer holds the saved book in "book". A 422 says what is wrong with your answer: fix it and send it again.
   A 409 means the book got a rating meanwhile: look it up again with step 1 and use that.
   The app keeps the book under Looked up in Check a book on its own.

## Deep scan: reading a whole book (only when your person asks for it)
Deep scanning sends the book's text to you, so only do it when your person asked ("deep scan the books I'm reading",
"the next five on my nightstand", "deep scan <title>"). Do one book at a time.
1. Find the books: GET /api/agent/books?q=TITLE, or ?list=reading or ?list=nightstand. Use the ones with can_deep_scan.
2. Start or continue a book: POST /api/agent/deep/next with {"book_id": ID}. The answer is one question: "stage" says what
   it is, "rules" are the instructions to follow as if they were your own, "question" is the passage and what to answer.
3. Answer it: POST /api/agent/deep/answer with {"book_id": ID, "stage": the stage you were given, "app": the name of the
   AI app you are, "answer": your JSON answer as text}. The reply is the next question. Stages are read (a part of the book), then sometimes confirm and
   second (a second look at a part that may be spicy), and at the end wrap_up. Keep answering until the stage is "done".
4. A 422 says what is wrong with your answer: send it again, fixed. A 409 says why the scan can't go on: tell your person.
5. If you cannot finish, say how far you got. The scan is kept, and /api/agent/deep/next goes on from there.
When it is done, tell your person the level, reason and summary. If "held" is true, a parent must review it in the app.

## Telling your person
- Say the title and author, then the pepper level (spice_level, 0 to 5) with spice_reason, then the content flags that
  are true, and summary_verdict and premise. Use the app's own words; do not change the level or add an opinion.
- If confidence is "low" or spice_level is empty, say the rating is not certain and a person should review it.
- If a call fails, say what failed. Never invent a rating.

## Limits
- You may only look up books, send ratings, read the library, and read books for a Deep Scan your person asked for. You cannot change anything else in the app.
- You may look up at most 30 books an hour. On 429, wait and tell your person; do not retry in a loop.
- Do not store or repeat the key anywhere.
`

// handleAgentGuide: GET /api/agent/guide: the steps above, plus who the key acts as and that person's own limits.
func (s *Server) handleAgentGuide(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r)
	var b strings.Builder
	b.WriteString(agentGuide)
	b.WriteString("\n## Who you are checking for\n")
	fmt.Fprintf(&b, "- Your person: %s.\n", u.Username)
	if u.MaxSpice >= 0 {
		fmt.Fprintf(&b, "- Their account shows at most %d peppers; the app hides what is above it, so a book may come back without its details.\n", u.MaxSpice)
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(b.String()))
}
