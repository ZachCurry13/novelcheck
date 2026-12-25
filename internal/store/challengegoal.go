package store

import "time"

// GoalProgress is one family member's part of a family goal.
type GoalProgress struct {
	UserID int64   `db:"user_id" json:"user_id"`
	Name   string  `db:"name" json:"name"`
	Amount float64 `db:"amount" json:"amount"` // books, or hours
}

// FamilyGoal is how far each family member (not friends' accounts) got toward a goal between its days: books
// finished, or hours read (KOReader's timed reading, NovelCheck's reader and an Xteink's days; the newest import counts hours by the
// device's own time zone only roughly, at the day's edges).
func (s *Store) FamilyGoal(c *Challenge) ([]GoalProgress, error) {
	out := []GoalProgress{}
	var err error
	if c.Unit == "hours" {
		from, _ := time.Parse("2006-01-02", c.Starts)
		to, _ := time.Parse("2006-01-02", c.Ends)
		lo, hi := from.Unix(), to.AddDate(0, 0, 1).Unix()
		err = s.DB.Select(&out, `SELECT u.id AS user_id, u.username AS name, (
				COALESCE((SELECT SUM(seconds) FROM reading_hours h WHERE h.user_id = u.id AND h.hour >= ? AND h.hour < ?), 0) +
				COALESCE((SELECT SUM(seconds) FROM reading_sessions r WHERE r.user_id = u.id AND r.source IN ('app', 'xteink') AND r.started_at >= ? AND r.started_at < ?), 0)
			) / 3600.0 AS amount FROM users u WHERE u.role != ? ORDER BY amount DESC, u.username`, lo, hi, lo, hi, RoleFriend)
	} else {
		err = s.DB.Select(&out, `SELECT u.id AS user_id, u.username AS name, (SELECT COUNT(DISTINCT book_id) FROM (
				SELECT book_id, date(updated_at) AS d FROM queue_items WHERE user_id = u.id AND status = 'finished'
				UNION SELECT book_id, finished AS d FROM imported_reads WHERE user_id = u.id AND finished != '') WHERE d >= ? AND d <= ?
			) AS amount FROM users u WHERE u.role != ? ORDER BY amount DESC, u.username`, c.Starts, c.Ends, RoleFriend)
	}
	return out, err
}
