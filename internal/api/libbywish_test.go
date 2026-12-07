package api

import (
	"context"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/libby"
	"github.com/zachcurry13/novelcheck/internal/push"
	"github.com/zachcurry13/novelcheck/internal/store"
)

func TestLibbyWishAlerts(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	u, _ := st.CreateUser("reader", "x", "admin")
	_, _ = st.DB.Exec(`INSERT INTO user_libby (user_id, key, name, position) VALUES (?, 'lib1', 'Town Library', 0)`, u.ID)
	book, _ := st.UpsertBook("Fourth Wing", "Rebecca Yarros", "", "")
	_, _ = st.DB.Exec(`INSERT INTO wishlist (book_id, user_id, username, status, format) VALUES (?, ?, 'reader', 'wanted', 'audiobook')`, book, u.ID)
	media := ""
	check := func(_ context.Context, key, title, _, m string) (libby.Availability, error) {
		media = m
		return libby.Availability{Found: true, Available: title == "Fourth Wing"}, nil
	}
	s := &Server{Store: st}
	var got []push.Message
	send := func(_ int64, m push.Message) { got = append(got, m) }
	now := time.Now()
	if n := s.libbyWishes(context.Background(), u.ID, now, check, send); n != 1 || media != "audiobook" || got[0].Body != "As an audiobook at Town Library (on Libby), right now. It may be gone soon." {
		t.Fatalf("an audiobook wish ready to borrow: %d %q %+v", n, media, got)
	}
	if n := s.libbyWishes(context.Background(), u.ID, now.Add(3*24*time.Hour), check, send); n != 0 {
		t.Fatal("not again within two weeks")
	}
	if n := s.libbyWishes(context.Background(), u.ID, now.Add(15*24*time.Hour), check, send); n != 1 {
		t.Fatal("again after two weeks, if still waiting and still free")
	}
}
