package api

import (
	"errors"
	"log"
	"time"

	"github.com/zachcurry13/novelcheck/internal/llm"
)

// smartTries is how many times the same part of a book is tried when the AI is there but no answer comes back (a router with
// attack protection cuts the connection because of a sentence in it, say). After that the book goes on without the part. A
// switched-off or busy AI never counts: the book waits for it. An answer that is no use isn't waited for (see partNotes).
const smartTries = 3

// stuck is the place the reading can't get past: the book, the part (one past the last is the final review) and how often
// it was tried there. off: the AI was out of reach the last time.
type stuck struct {
	id  int64
	at  int
	n   int
	off bool
}

// leave is the part of book id to go on without if it fails once more (-1: none).
func (k stuck) leave(id int64) int {
	if k.id == id && k.n >= smartTries-1 {
		return k.at
	}
	return -1
}

// failed notes what went wrong at part at of book id and says how long to wait before the next try.
func (k *stuck) failed(id int64, at int, err error) time.Duration {
	const wait = 5 * time.Minute
	if k.id != id || k.at != at { // it got further since the last time
		*k = stuck{id: id, at: at}
	}
	switch {
	case answered(err):
		k.n, k.off = k.n+1, false
	case k.off:
		return wait // still out of reach: said once, not every five minutes
	default:
		k.off = true // the tries stay counted: such a router also keeps the server away from the AI for a while afterward
	}
	log.Printf("smart library: book %d, part %d: %v", id, at+1, err)
	return wait
}

// answered: the AI was there, so asking again with the same text will hardly help.
func answered(err error) bool {
	var ae *llm.AskError
	return errors.As(err, &ae) && ae.Reached
}

// unusable: an answer came that is no use, or the AI could read only part of the text. Asking about less of it may help.
func unusable(err error) bool {
	var ae *llm.AskError
	return errors.As(err, &ae) && ae.Unusable
}
