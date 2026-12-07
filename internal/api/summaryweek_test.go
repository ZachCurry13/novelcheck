package api_test

import (
	"strings"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/api"
	"github.com/zachcurry13/novelcheck/internal/push"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// The weekly summary names the books finished that week, and a parent also hears how each kid's week went.
func TestWeeklySummaryBooksAndKids(t *testing.T) {
	var server *api.Server
	srv, st := setupWith(t, func(s *api.Server) { server = s })
	admin := login(t, srv, "admin", "adminpass1")
	admin.do("POST", "/api/admin/users", map[string]any{"username": "jo", "password": "jopass12345"}, true) // a kid's account
	u, _ := st.UserByName("admin")
	jo, _ := st.UserByName("jo")
	if jo.Role != store.RoleRestricted {
		t.Fatalf("a new account without a role is a kid's: %s", jo.Role)
	}
	at := time.Date(2026, 10, 28, 20, 0, 0, 0, time.UTC).Unix()
	for _, id := range []int64{u.ID, jo.ID} {
		_ = st.SaveReadingHours(id, []store.ReadingHour{{Title: "A", Hour: at, Seconds: 3600, Pages: 30}})
	}
	book, _ := st.UpsertBook("Morning Star", "Pierce Brown", "", "")
	_ = st.Enqueue(u.ID, book)
	_, _ = st.DB.Exec(`UPDATE queue_items SET status = 'finished', updated_at = '2026-10-29 12:00:00' WHERE user_id = ? AND book_id = ?`, u.ID, book)
	_ = st.SavePushSub(store.PushSub{UserID: u.ID, Endpoint: "https://push.example/a", P256dh: "k", Auth: "a", Scope: "all", Device: "Phone"})

	var got []push.Message
	server.SendSummaries(time.Date(2026, 11, 2, 10, 0, 0, 0, time.UTC), func(id int64, m push.Message) {
		if id == u.ID {
			got = append(got, m)
		}
	})
	var mine, kid string
	for _, m := range got {
		switch {
		case m.Title == "Your week in reading":
			mine = m.Body
		case strings.HasPrefix(m.Title, "jo's week"):
			kid = m.Body
		}
	}
	if mine != "1 h over 1 day, finished Morning Star. Tap to see your week." {
		t.Fatalf("own week: %q (all: %+v)", mine, got)
	}
	if kid != "1 h over 1 day." {
		t.Fatalf("the kid's week to the parent: %q", kid)
	}
}
