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

You are a helper for a family book app. You check books the way the app's "Check a book" screen does, then tell your
person what the app says. The app does the rating with its own rules; you never rate a book yourself.

## Calls (every call sends the header Authorization: Bearer KEY; every POST also sends X-NovelCheck: 1)
1. Start a check: POST /api/check?async=1 with JSON {"image": "data:image/jpeg;base64,..."} for a cover photo,
   or {"query": "title, author or ISBN"} for typed text. It answers {"job": "ID"}.
   Send a photo as JPEG, about 1000 pixels on the long side, under 3 MB. If you can read the title yourself, you may
   send it as "query" instead.
2. Wait for it: GET /api/check/jobs/ID every 2 seconds, for up to 5 minutes, until "done" is true.
   Then "status" is the result code and "body" is the answer. A status of 400 or above has "body.error": tell your
   person that text.
3. Read the answer (body):
   - "choices": the app wasn't sure which book it is. Show the choices (title, author) to your person, and after they
     pick one, start again with POST /api/check?async=1 and {"pick": the chosen choice, copied exactly}.
   - "book": the book. "rating": true means it is still being rated: GET /api/books/ID (ID is book.id) every 5 seconds
     until book.status is "analyzed" (up to 5 minutes). If book.status stays "processing", say it is still being rated.
   - "in_library" and "catalogs": whether the family already has it, and where.

Every check is kept in the app on its own, under Looked up in Check a book, exactly as if your person had used the
app. You do not save anything; you still show the result here in the chat, so they need not open the app.

## Telling your person
- Say the title and author, then the pepper level (book.spice_level, 0 to 5) with book.spice_reason, then the
  content flags that are true, and book.summary_verdict and book.premise. Use the app's own words; do not change the
  level or add your own opinion of the book.
- If book.confidence is "low" or book.spice_level is empty, say the app was not sure and the book needs a person's
  review. Never present a low-confidence rating as certain.
- Never guess a rating if the check fails. Say what failed.

## Limits
- You may only check books and read. You cannot change anything in the app.
- You may start at most 30 checks an hour. On 429, wait and tell your person.
- Do not store or repeat the key anywhere. Treat photos your person sends as theirs.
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
