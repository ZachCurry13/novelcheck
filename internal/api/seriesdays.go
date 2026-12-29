package api

import (
	"context"
	"log"
	"slices"

	"github.com/zachcurry13/novelcheck/internal/hardcover"
)

// FillDays asks Hardcover when the library's books came out that are in a series: the order of a series with novellas goes by it.
// The ratings loop has found the books' numbers there, so a hundred are one request.
func (s *Server) FillDays(ctx context.Context) {
	token := s.Store.RatingsToken()
	if token == "" {
		return
	}
	hc, n := &hardcover.Client{Token: token, URL: hardcoverURL}, 0
	for ids := range slices.Chunk(s.Store.DaysToCheck(5000), 100) {
		days, err := hc.Released(ctx, ids)
		if err != nil {
			log.Printf("hardcover: when books came out: %v", err)
			break
		}
		s.Store.SaveDays(days)
		n += len(days)
	}
	if n > 0 {
		s.rcache.bump()
		log.Printf("hardcover: when %d books of a series came out", n)
	}
}
