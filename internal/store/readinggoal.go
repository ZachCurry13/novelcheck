package store

import "time"

// ReadingGoal is a person's daily goal (Minutes 0: none).
type ReadingGoal struct {
	UserID       int64  `db:"user_id" json:"-"`
	Minutes      int    `db:"minutes" json:"minutes"`
	RemindAt     string `db:"remind_at" json:"remind_at"`
	Listening    bool   `db:"listening" json:"listening"`
	TZ           string `db:"tz" json:"tz"`
	LastReminded string `db:"last_reminded" json:"-"`
}

// Goal is someone's daily goal (Minutes 0 when they set none).
func (s *Store) Goal(userID int64) ReadingGoal {
	g := ReadingGoal{UserID: userID}
	_ = s.DB.Get(&g, `SELECT user_id, minutes, remind_at, listening, tz, last_reminded FROM reading_goals WHERE user_id = ?`, userID)
	return g
}

// SaveGoal sets someone's daily goal (minutes 0 removes it).
func (s *Store) SaveGoal(g ReadingGoal) error {
	if g.Minutes <= 0 {
		_, err := s.DB.Exec(`DELETE FROM reading_goals WHERE user_id = ?`, g.UserID)
		return err
	}
	_, err := s.DB.Exec(`INSERT INTO reading_goals (user_id, minutes, remind_at, listening, tz) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (user_id) DO UPDATE SET minutes = excluded.minutes, remind_at = excluded.remind_at, listening = excluded.listening, tz = excluded.tz`,
		g.UserID, g.Minutes, g.RemindAt, g.Listening, g.TZ)
	return err
}

// GoalsWithReminders lists the goals that have a reminder time.
func (s *Store) GoalsWithReminders() []ReadingGoal {
	var out []ReadingGoal
	_ = s.DB.Select(&out, `SELECT user_id, minutes, remind_at, listening, tz, last_reminded FROM reading_goals WHERE remind_at != ''`)
	return out
}

// NoteReminded remembers the day (YYYY-MM-DD, the person's own) a reminder went out.
func (s *Store) NoteReminded(userID int64, day string) {
	_, _ = s.DB.Exec(`UPDATE reading_goals SET last_reminded = ? WHERE user_id = ?`, day, userID)
}

// ReadingByDay is someone's measured reading time per day (YYYY-MM-DD in loc) since from: KOReader's timed reading
// (by the hour it happened in), NovelCheck's reader and an Xteink's days.
func (s *Store) ReadingByDay(userID int64, from time.Time, loc *time.Location) map[string]int64 {
	var rows []struct {
		At   int64 `db:"at"`
		Secs int64 `db:"secs"`
	}
	_ = s.DB.Select(&rows, `SELECT hour AS at, seconds AS secs FROM reading_hours WHERE user_id = ? AND hour >= ?
		UNION ALL SELECT started_at AS at, seconds AS secs FROM reading_sessions WHERE user_id = ? AND source IN ('app', 'xteink') AND started_at >= ?`,
		userID, from.Unix(), userID, from.Unix())
	out := map[string]int64{}
	for _, r := range rows {
		out[time.Unix(r.At, 0).In(loc).Format("2006-01-02")] += r.Secs
	}
	return out
}
