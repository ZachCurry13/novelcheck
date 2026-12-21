package store

import (
	"strings"
	"unicode"
)

// A Deep Scan read by a helper (an AI app through the connector) is a deep_reads row with source "agent" and status
// "reading", so the server's own AI never takes it; its finished parts are kept in deep_progress like any scan's.

// AgentScanStale is how long an agent scan may sit without an answer before it is cancelled (the helper gave up).
const AgentScanStale = "-6 hours"

// OpenDeepRead is the book's Deep Scan that is requested, queued or reading, or nil. A helper's scan nobody answered
// for AgentScanStale is cancelled first, so it can't block the book for ever.
func (s *Store) OpenDeepRead(bookID int64) *DeepRead {
	_, _ = s.DB.Exec(`UPDATE deep_reads SET status = 'cancelled', error = 'the helper stopped answering'
		WHERE book_id = ? AND source = 'agent' AND status = 'reading' AND updated_at < datetime('now', ?)`, bookID, AgentScanStale)
	var d DeepRead
	if err := s.DB.Get(&d, `SELECT `+deepCols+` FROM deep_reads d JOIN books b ON b.id = d.book_id
		WHERE d.book_id = ? AND d.status IN ('requested', 'queued', 'reading') ORDER BY d.id DESC LIMIT 1`, bookID); err != nil {
		return nil
	}
	return &d
}

// StartAgentDeepRead records a scan a helper reads, already reading (so the server's AI never picks it up).
func (s *Store) StartAgentDeepRead(bookID int64, by string, words, parts, estTokens int) (int64, error) {
	res, err := s.DB.Exec(`INSERT INTO deep_reads (book_id, status, source, requested_by, approved_by, words, parts_total, est_tokens, model, position)
		VALUES (?, 'reading', 'agent', ?, ?, ?, ?, ?, 'agent', (SELECT COALESCE(MAX(position), 0) + 1 FROM deep_reads))`,
		bookID, by, by, words, parts, estTokens)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return 0, ErrDeepReadOpen
		}
		return 0, err
	}
	return res.LastInsertId()
}

// TakeOverDeepRead hands a queued (approved, not yet started) scan to a helper.
func (s *Store) TakeOverDeepRead(id int64) bool {
	res, err := s.DB.Exec(`UPDATE deep_reads SET status = 'reading', source = 'agent', model = 'agent', updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND status = 'queued'`, id)
	n, _ := res.RowsAffected()
	return err == nil && n > 0
}

// TouchDeepRead notes that the helper is still working on it.
func (s *Store) TouchDeepRead(id int64, done, total int) {
	_, _ = s.DB.Exec(`UPDATE deep_reads SET parts_done = ?, parts_total = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND status = 'reading'`, done, total, id)
}

// AgentLabel is how a rating made by an AI app is credited: "Gemini (AI app)", or "AI app" when it gave no name. The name
// is text from outside, so only letters, digits, spaces and . + - are kept, at most 24 characters.
func AgentLabel(app string) string {
	var b []rune
	for _, c := range strings.TrimSpace(app) {
		if len(b) < 24 && (c == ' ' || c == '.' || c == '+' || c == '-' || unicode.IsLetter(c) || unicode.IsDigit(c)) {
			b = append(b, c)
		}
	}
	if name := strings.TrimSpace(string(b)); name != "" {
		return name + " (AI app)"
	}
	return "AI app"
}
