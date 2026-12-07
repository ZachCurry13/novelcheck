package api

import (
	"fmt"
	"strings"
	"time"

	"github.com/zachcurry13/novelcheck/internal/push"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// weekExtra is the rest of a weekly summary: the books finished that week and, with a daily goal, the days it was met.
func (s *Server) weekExtra(uid int64, p summaryPeriod, loc *time.Location) string {
	out := ""
	if names := s.finishedTitles(uid, p); names != "" {
		out += ", " + names
	}
	if g := s.Store.Goal(uid); g.Minutes > 0 {
		days := s.Store.ReadingByDay(uid, p.from, goalLoc(g.TZ))
		met := 0
		for d := p.from; d.Before(p.to); d = d.AddDate(0, 0, 1) {
			if days[d.Format("2006-01-02")] >= int64(g.Minutes)*60 {
				met++
			}
		}
		out += fmt.Sprintf(", goal met %d of 7 days", met)
	}
	return out
}

// finishedTitles is "finished Morning Star and Circe" for the books finished in a period ("" for none).
func (s *Server) finishedTitles(uid int64, p summaryPeriod) string {
	ids := s.Store.FinishedBetween(uid, p.from.Format("2006-01-02"), p.to.AddDate(0, 0, -1).Format("2006-01-02"))
	var names []string
	for _, id := range ids {
		if b, err := s.Store.BookByID(id, nil); err == nil {
			names = append(names, b.Title)
		}
	}
	switch {
	case len(names) == 0:
		return ""
	case len(names) <= 2:
		return "finished " + strings.Join(names, " and ")
	default:
		return fmt.Sprintf("finished %s and %d more", names[0], len(names)-1)
	}
}

// sendKidWeeks tells each parent with weekly summaries on how each kid's week of reading went (kids who read).
func (s *Server) sendKidWeeks(p summaryPeriod, loc *time.Location, send func(int64, push.Message)) int {
	kids, _ := s.Store.ListUsersByRole(store.RoleRestricted)
	if len(kids) == 0 {
		return 0
	}
	var parents []store.User
	for _, role := range []string{store.RoleAdmin, store.RoleEditor} {
		list, _ := s.Store.ListUsersByRole(role)
		parents = append(parents, list...)
	}
	sent := 0
	for _, parent := range parents {
		if !s.Store.SummaryPrefsOf(parent.ID).Week {
			continue
		}
		if subs, _ := s.Store.UserPushSubs(parent.ID); len(subs) == 0 {
			continue
		}
		for _, kid := range kids {
			key := fmt.Sprintf("kw:%d:%s", kid.ID, p.key)
			if s.Store.SummarySent(parent.ID, key) {
				continue
			}
			s.Store.MarkSummarySent(parent.ID, key)
			seconds, _, days := s.Store.ReadingBetween(kid.ID, p.from, p.to, loc)
			done := s.finishedTitles(kid.ID, p)
			if seconds < 60 && done == "" {
				continue
			}
			body := fmt.Sprintf("%s over %s", hoursAndMinutes(seconds), plural(days, "day"))
			if done != "" {
				body += ", " + done
			}
			send(parent.ID, push.Message{Title: kid.Username + "'s week in reading", Body: body + ".", URL: "/#/readers", Tag: "kid-week-" + kid.Username, Kind: "reading"})
			sent++
		}
	}
	return sent
}
