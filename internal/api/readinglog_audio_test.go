package api

import (
	"testing"

	"github.com/zachcurry13/novelcheck/internal/audiobookshelf"
)

// Listening sessions become sittings: only the day's, only real listening, only audiobooks the person may see.
func TestAudioSessions(t *testing.T) {
	const day = 1_800_000_000
	list := []audiobookshelf.Session{
		{ItemID: "li_1", Title: "Project Hail Mary", Listened: 3120, StartTime: 3600, CurrentTime: 7200, Duration: 36000, StartedAt: (day + 100) * 1000, UpdatedAt: (day + 3400) * 1000},
		{ItemID: "li_1", Listened: 10, StartedAt: (day + 5000) * 1000, UpdatedAt: (day + 5010) * 1000},                 // a few seconds: not listening
		{ItemID: "li_2", Listened: 900, StartedAt: (day - 90000) * 1000, UpdatedAt: (day - 89000) * 1000},              // yesterday
		{ItemID: "li_3", Listened: 900, Duration: 100, StartedAt: (day + 6000) * 1000, UpdatedAt: (day + 7000) * 1000}, // a book this person may not see
	}
	got := audioSessions(list, day, day+86400, map[string]int64{"li_1": 7, "li_3": 9}, func(id int64) bool { return id != 9 })
	if len(got) != 1 {
		t.Fatalf("one sitting: %+v", got)
	}
	g := got[0]
	if *g.BookID != 7 || g.Seconds != 3120 || g.FromPct != 0.1 || g.ToPct != 0.2 || g.Source != "audio" || g.StartedAt != day+100 {
		t.Fatalf("sitting: %+v", g)
	}
}
