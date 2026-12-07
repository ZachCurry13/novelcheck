package api

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/push"
	"github.com/zachcurry13/novelcheck/internal/store"
)

func TestGoalReminder(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	u, _ := st.CreateUser("reader", "x", "admin")
	_ = st.SaveGoal(store.ReadingGoal{UserID: u.ID, Minutes: 20, RemindAt: "20:30", TZ: "UTC", Listening: true})
	day := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	_, _ = st.DB.Exec(`INSERT INTO reading_hours (user_id, hour, title, seconds, pages) VALUES (?, ?, 'Dune', 300, 6)`, u.ID, day.Add(9*time.Hour).Unix())
	s := &Server{Store: st}
	var got []push.Message
	send := func(_ int64, m push.Message) { got = append(got, m) }
	if s.remindGoals(context.Background(), day.Add(19*time.Hour), send) != 0 {
		t.Fatal("not before the reminder time")
	}
	if s.remindGoals(context.Background(), day.Add(21*time.Hour), send) != 1 || !strings.Contains(got[0].Body, "5 of 20 minutes") {
		t.Fatalf("after it, with the goal not met: %+v", got)
	}
	if s.remindGoals(context.Background(), day.Add(22*time.Hour), send) != 0 {
		t.Fatal("once a day")
	}
	_, _ = st.DB.Exec(`INSERT INTO reading_hours (user_id, hour, title, seconds, pages) VALUES (?, ?, 'Dune', 1500, 30)`, u.ID, day.Add(33*time.Hour).Unix())
	if s.remindGoals(context.Background(), day.Add(45*time.Hour), send) != 0 {
		t.Fatal("no reminder the next day when the goal is already met")
	}
}
