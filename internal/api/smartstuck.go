package api

import (
	"errors"
	"log"
	"time"

	"github.com/zachcurry13/novelcheck/internal/llm"
)

// smartGiveUp is how many times in a row the AI may answer badly for the same book before the smart library leaves it
// (a book's text can make a model loop or answer without its recap). The next book is read instead, and the book is
// noted under its error. A switched-off or busy AI never counts: the book waits for it.
const smartGiveUp = 3

// stuck counts the bad answers for the book being tried.
type stuck struct {
	id int64
	n  int
}

// smartFailed says what to do after book id failed with err: the wait before the next try. After smartGiveUp bad
// answers in a row for one book it is noted as unreadable, so NextToRead moves on.
func (s *Server) smartFailed(id int64, err error, k *stuck) time.Duration {
	log.Printf("smart library: book %d: %v", id, err)
	var ae *llm.AskError
	if !errors.As(err, &ae) || !ae.Reached {
		*k = stuck{}
		return 5 * time.Minute // most often the AI's computer is off: try again later
	}
	if k.id != id {
		*k = stuck{id: id}
	}
	if k.n++; k.n < smartGiveUp {
		return 5 * time.Minute
	}
	msg := err.Error()
	if r := []rune(msg); len(r) > 300 {
		msg = string(r[:300])
	}
	s.Store.FactsError(id, "the AI couldn't read it after 3 tries: "+msg)
	*k = stuck{}
	return time.Second
}
