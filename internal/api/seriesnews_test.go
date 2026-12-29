package api

import (
	"context"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/hardcover"
	"github.com/zachcurry13/novelcheck/internal/push"
	"github.com/zachcurry13/novelcheck/internal/store"
)

func TestSeriesNews(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	u, _ := st.CreateUser("reader", "x", "admin")
	book, _ := st.UpsertBook("Fourth Wing (The Empyrean #1)", "Rebecca Yarros", "", "")
	_ = st.Enqueue(u.ID, book)
	_, _ = st.DB.Exec(`UPDATE queue_items SET status = 'finished' WHERE book_id = ?`, book)
	_, _ = st.AddSeriesBooks("The Empyrean", "Rebecca Yarros", []store.SeriesFill{{Position: 2, Title: "Iron Flame"}}) // known, which isn't having it
	looked := 0
	lookup := func(_ context.Context, name, author string) ([]hardcover.SeriesEntry, error) {
		looked++
		if name != "The Empyrean" || author != "Rebecca Yarros" {
			t.Errorf("looked up %q by %q", name, author)
		}
		return []hardcover.SeriesEntry{{Position: 1, Title: "Fourth Wing", Year: 2023}, {Position: 1.5, Title: "A novella", Year: 2024},
			{Position: 2, Title: "Iron Flame", Author: "Rebecca Yarros", Year: 2023}, {Position: 3, Title: "Onyx Storm", Year: 2025}}, nil
	}
	s := &Server{Store: st}
	var got []push.Message
	send := func(_ int64, m push.Message) { got = append(got, m) }
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	if n := s.seriesNews(context.Background(), now, lookup, send); n != 1 || got[0].Title != "📚 Iron Flame" || got[0].URL != "/#/series?name=The+Empyrean" {
		t.Fatalf("the next whole-numbered book, not in the library: %d %+v", n, got)
	}
	if n := s.seriesNews(context.Background(), now.Add(48*time.Hour), lookup, send); n != 0 || looked != 1 {
		t.Fatalf("a series is looked up once a week and each book is told once: %d sent, %d lookups", n, looked)
	}
	if _, ok := seriesNext([]hardcover.SeriesEntry{{Position: 2, Title: "Soon", Year: 2027}}, 1, 2026); ok {
		t.Fatal("a book not out by this year isn't news yet")
	}
}
