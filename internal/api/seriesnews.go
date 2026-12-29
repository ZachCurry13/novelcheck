package api

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"time"

	"github.com/zachcurry13/novelcheck/internal/hardcover"
	"github.com/zachcurry13/novelcheck/internal/push"
)

// Series news: once a day, for each person, the series they finished a book of are looked up at Hardcover (each
// series at most once a week, a few per run so Hardcover isn't flooded). When the next book after the one they read
// isn't in the library, they hear about it once, with a link to the series page where it can be wished for.

const seriesPerRun = 6

// seriesNext finds the book after position idx in a Hardcover series list (ok false: none, or not out by this year).
func seriesNext(entries []hardcover.SeriesEntry, idx float64, year int) (hardcover.SeriesEntry, bool) {
	for _, e := range entries {
		if e.Position > idx && e.Position == float64(int(e.Position)) { // whole numbers: novellas (2.5) don't count as "the next book"
			return e, e.Year > 0 && e.Year <= year
		}
	}
	return hardcover.SeriesEntry{}, false
}

// seriesNews checks the due series for everyone with a Hardcover token in the family and sends what is new.
func (s *Server) seriesNews(ctx context.Context, now time.Time, lookup func(ctx context.Context, name, author string) ([]hardcover.SeriesEntry, error), send func(int64, push.Message)) int {
	sent, looked := 0, 0
	cache := map[string][]hardcover.SeriesEntry{}
	for _, uid := range s.Store.SeriesReaders() {
		for _, sr := range s.Store.SeriesFinished(uid, 30) {
			entries, seen := cache[sr.Series]
			if !seen {
				if looked >= seriesPerRun || !s.Store.SeriesDue(sr.Series, now) {
					continue
				}
				looked++
				var err error
				if entries, err = lookup(ctx, sr.Series, s.Store.SeriesAuthor(sr.Series)); err != nil {
					log.Printf("series news: %s: %v", sr.Series, err)
					continue
				}
				cache[sr.Series] = entries
				s.Store.ReleasedInSeries(sr.Series, seriesFills(entries))
			}
			next, ok := seriesNext(entries, sr.Index, now.Year())
			if !ok || s.Store.Owned(s.Store.MatchBook(next.Title, next.Author)) || s.Store.SeriesAlerted(uid, sr.Series, next.Title) {
				continue
			}
			send(uid, push.Message{Title: "📚 " + next.Title,
				Body: fmt.Sprintf("Book %g of %s, after the one you read. It isn't in the library yet.", next.Position, sr.Series),
				URL:  "/#/series?name=" + url.QueryEscape(sr.Series), Tag: "series-" + sr.Series, Kind: "new_books"})
			sent++
		}
	}
	return sent
}

// SeriesNewsLoop runs the check once a day (the first an hour after start).
func (s *Server) SeriesNewsLoop(ctx context.Context) {
	wait := time.Hour
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		wait = 24 * time.Hour
		if s.Push == nil {
			continue
		}
		token := ""
		for _, id := range s.Store.HardcoverUsers() { // a public series list: anyone's token will do
			if token = s.Store.HardcoverToken(id); token != "" {
				break
			}
		}
		if token == "" {
			continue
		}
		c := &hardcover.Client{Token: token, URL: hardcoverURL}
		cctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
		s.seriesNews(cctx, time.Now(), c.SeriesBooks, s.Push.ToUser)
		cancel()
	}
}
