package store

import (
	"strings"
	"unicode"
)

// A Deep Scan read by an AI app (through the connector or with an agent key) is a deep_reads row with source "agent" and
// status "reading", so the server's own AI never takes it; its finished parts are kept in deep_progress like any scan's.

// An AI app stops when it runs out of steps, and the person continues it later. An unfinished scan is kept for a week;
// after a few hours without an answer it no longer stands in the way when someone starts the server's own scan.
const (
	AgentScanKept = "-7 days"
	AgentScanIdle = "-6 hours"
)

// DropAgentScans ends scans an AI app left without an answer for longer than idle: of one book, or of every book (0).
func (s *Store) DropAgentScans(bookID int64, idle string) {
	_, _ = s.DB.Exec(`UPDATE deep_reads SET status = 'cancelled', error = 'the AI app stopped answering', updated_at = CURRENT_TIMESTAMP
		WHERE source = 'agent' AND status = 'reading' AND (? = 0 OR book_id = ?) AND updated_at < datetime('now', ?)`, bookID, bookID, idle)
}

// OpenDeepRead is the book's Deep Scan that is requested, queued or reading, or nil.
func (s *Store) OpenDeepRead(bookID int64) *DeepRead {
	var d DeepRead
	if err := s.DB.Get(&d, `SELECT `+deepCols+` FROM deep_reads d JOIN books b ON b.id = d.book_id
		WHERE d.book_id = ? AND d.status IN ('requested', 'queued', 'reading') ORDER BY d.id DESC LIMIT 1`, bookID); err != nil {
		return nil
	}
	return &d
}

// StartAgentDeepRead records a scan an AI app reads, already reading (so the server's AI never picks it up).
func (s *Store) StartAgentDeepRead(bookID int64, by string, words, parts, estTokens int) (int64, error) {
	res, err := s.DB.Exec(`INSERT INTO deep_reads (book_id, status, source, requested_by, approved_by, words, parts_total, est_tokens, model, position)
		VALUES (?, 'reading', 'agent', ?, ?, ?, ?, ?, ?, (SELECT COALESCE(MAX(position), 0) + 1 FROM deep_reads))`,
		bookID, by, by, words, parts, estTokens, AgentLabel("")) // its own name comes with its answers
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return 0, ErrDeepReadOpen
		}
		return 0, err
	}
	return res.LastInsertId()
}

// TakeOverDeepRead hands a queued (approved, not running) scan to an AI app. What the server's own AI had read of it is
// forgotten: the result is credited to the app, so the app reads all of it.
func (s *Store) TakeOverDeepRead(id int64) bool {
	res, err := s.DB.Exec(`UPDATE deep_reads SET status = 'reading', source = 'agent', model = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND status = 'queued'`, AgentLabel(""), id)
	if err != nil {
		return false
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return false
	}
	s.ClearDeepProgress(id)
	return true
}

// ClaimDeepRead marks a queued scan as being read by the server's own AI. False: it was stopped, or an AI app took it,
// since it was picked from the queue.
func (s *Store) ClaimDeepRead(id int64) bool {
	res, err := s.DB.Exec(`UPDATE deep_reads SET status = 'reading', updated_at = CURRENT_TIMESTAMP WHERE id = ? AND status = 'queued'`, id)
	if err != nil {
		return false
	}
	n, _ := res.RowsAffected()
	return n > 0
}

// TouchDeepRead notes that the AI app is still working on it.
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
