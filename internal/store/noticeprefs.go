package store

// Phone notices each person can switch off (api/noticeprefs.go). A kind with no row in push_mutes is on.

// NoticeKinds lists the switches in the order Settings shows them. Managers only: events, problems.
var NoticeKinds = []string{"new_books", "new_audio", "reading", "answers", "kindle", "events", "problems"}

// NoticeOff says whether this person turned the kind off. An empty kind is never off.
func (s *Store) NoticeOff(userID int64, kind string) bool {
	if kind == "" {
		return false
	}
	var n int
	_ = s.DB.Get(&n, `SELECT COUNT(*) FROM push_mutes WHERE user_id = ? AND kind = ?`, userID, kind)
	return n > 0
}

// NoticeSwitches is every kind with whether it is on for this person.
func (s *Store) NoticeSwitches(userID int64) map[string]bool {
	var off []string
	_ = s.DB.Select(&off, `SELECT kind FROM push_mutes WHERE user_id = ?`, userID)
	on := make(map[string]bool, len(NoticeKinds))
	for _, k := range NoticeKinds {
		on[k] = true
	}
	for _, k := range off {
		if _, known := on[k]; known {
			on[k] = false
		}
	}
	return on
}

// SetNoticeSwitches saves the whole choice; kinds not named stay as they are, unknown kinds are ignored.
func (s *Store) SetNoticeSwitches(userID int64, on map[string]bool) error {
	for _, k := range NoticeKinds {
		v, ok := on[k]
		if !ok {
			continue
		}
		q := `DELETE FROM push_mutes WHERE user_id = ? AND kind = ?`
		if !v {
			q = `INSERT OR IGNORE INTO push_mutes (user_id, kind) VALUES (?, ?)`
		}
		if _, err := s.DB.Exec(q, userID, k); err != nil {
			return err
		}
	}
	return nil
}
