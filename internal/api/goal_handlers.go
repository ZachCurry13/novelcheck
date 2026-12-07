package api

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"time"

	"github.com/zachcurry13/novelcheck/internal/auth"
	"github.com/zachcurry13/novelcheck/internal/push"
	"github.com/zachcurry13/novelcheck/internal/readlog"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// The daily reading goal (Home): minutes a day, a streak of days the goal was met, and an optional evening reminder
// on the person's phones when the goal isn't met yet. Reading counts from KOReader's statistics (once they have
// synced), NovelCheck's reader and, when chosen, Audiobookshelf listening.

var clockRe = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

func goalLoc(tz string) *time.Location {
	if tz != "" && len(tz) <= 64 {
		if loc, err := time.LoadLocation(tz); err == nil {
			return loc
		}
	}
	return time.UTC
}

// goalDays is the person's reading per day for the last 120 days in their time zone, listening added when it counts.
func (s *Server) goalDays(ctx context.Context, u *store.User, g store.ReadingGoal, now time.Time) map[string]int64 {
	loc := goalLoc(g.TZ)
	from := now.In(loc).AddDate(0, 0, -120)
	days := s.Store.ReadingByDay(u.ID, from, loc)
	if g.Listening {
		for _, a := range s.listenedBetween(ctx, u, from.Unix(), now.Unix()+1) {
			days[time.Unix(a.StartedAt, 0).In(loc).Format("2006-01-02")] += a.Seconds
		}
	}
	return days
}

func (s *Server) handleGoal(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r)
	if r.Method == http.MethodPut {
		var g store.ReadingGoal
		if !readJSON(w, r, &g, 1<<10) {
			return
		}
		if g.Minutes < 0 || g.Minutes > 1440 || (g.RemindAt != "" && !clockRe.MatchString(g.RemindAt)) || len(g.TZ) > 64 {
			writeErr(w, http.StatusBadRequest, "a goal is 1 to 1440 minutes, and a reminder a time like 20:30")
			return
		}
		if _, err := time.LoadLocation(g.TZ); err != nil {
			g.TZ = ""
		}
		g.UserID = u.ID
		if err := s.Store.SaveGoal(g); err != nil {
			writeStoreErr(w, err)
			return
		}
	}
	g := s.Store.Goal(u.ID)
	now := time.Now()
	loc := goalLoc(g.TZ)
	days := s.goalDays(r.Context(), u, g, now)
	today := now.In(loc)
	week := []map[string]any{}
	for i := 6; i >= 0; i-- {
		d := today.AddDate(0, 0, -i).Format("2006-01-02")
		week = append(week, map[string]any{"day": d, "seconds": days[d]})
	}
	writeJSON(w, http.StatusOK, map[string]any{"goal": g, "today_seconds": days[today.Format("2006-01-02")],
		"streak": readlog.Streak(days, today, int64(g.Minutes)*60), "week": week})
}

// GoalReminderLoop checks every ten minutes for reminders that are due.
func (s *Server) GoalReminderLoop(ctx context.Context) {
	t := time.NewTicker(10 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			if s.Push != nil {
				s.remindGoals(ctx, now, s.Push.ToUser)
			}
		}
	}
}

// remindGoals sends each due reminder once a day: after the person's reminder time, while today's goal isn't met.
func (s *Server) remindGoals(ctx context.Context, now time.Time, send func(int64, push.Message)) int {
	sent := 0
	for _, g := range s.Store.GoalsWithReminders() {
		local := now.In(goalLoc(g.TZ))
		day := local.Format("2006-01-02")
		if g.Minutes <= 0 || g.LastReminded == day || local.Format("15:04") < g.RemindAt {
			continue
		}
		u, err := s.Store.UserByID(g.UserID)
		if err != nil {
			continue
		}
		read := s.goalDays(ctx, u, g, now)[day]
		s.Store.NoteReminded(g.UserID, day)
		if read >= int64(g.Minutes)*60 {
			continue
		}
		body := fmt.Sprintf("%d of %d minutes so far today.", read/60, g.Minutes)
		if read == 0 {
			body = fmt.Sprintf("Your goal is %d minutes today. A few pages before bed?", g.Minutes)
		}
		send(g.UserID, push.Message{Title: "📖 Time to read", Body: body, URL: "/#/home", Tag: "goal-" + day, Kind: "reading"})
		sent++
		log.Printf("reading goal: reminded user %d", g.UserID)
	}
	return sent
}
