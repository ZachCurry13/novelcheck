package store

import (
	"errors"
	"strings"
	"time"
)

// APIKey is what a person sees about a key (never the key itself).
type APIKey struct {
	ID       int64  `db:"id" json:"id"`
	Name     string `db:"name" json:"name"`
	Created  int64  `db:"created_at" json:"created_at"`
	LastUsed int64  `db:"last_used" json:"last_used"`
	Diag     bool   `db:"diagnostics" json:"diagnostics"`
	Agent    bool   `db:"agent" json:"agent"`
	Expires  int64  `db:"expires_at" json:"expires_at"` // 0 = never
}

const maxAPIKeys = 10

func (s *Store) APIKeys(userID int64) []APIKey {
	out := []APIKey{}
	_ = s.DB.Select(&out, `SELECT id, name, created_at, last_used, diagnostics, agent, expires_at FROM api_keys WHERE user_id = ? ORDER BY id`, userID)
	return out
}

// AddAPIKey keeps the digest of a new key (the caller made the key and shows it once).
func (s *Store) AddAPIKey(userID int64, name, digest string, diag, agent bool, expires int64) (APIKey, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 60 {
		return APIKey{}, errors.New("a key needs a name of 1 to 60 characters, like \"home dashboard\"")
	}
	if len(s.APIKeys(userID)) >= maxAPIKeys {
		return APIKey{}, errors.New("that is the most keys one person can have (10)")
	}
	now := time.Now().Unix()
	res, err := s.DB.Exec(`INSERT INTO api_keys (user_id, name, digest, created_at, diagnostics, agent, expires_at) VALUES (?, ?, ?, ?, ?, ?, ?)`, userID, name, digest, now, diag, agent, expires)
	if err != nil {
		return APIKey{}, err
	}
	id, _ := res.LastInsertId()
	return APIKey{ID: id, Name: name, Created: now, Diag: diag, Agent: agent, Expires: expires}, nil
}

func (s *Store) DeleteAPIKey(userID, id int64) bool {
	res, err := s.DB.Exec(`DELETE FROM api_keys WHERE id = ? AND user_id = ?`, id, userID)
	n, _ := res.RowsAffected()
	return err == nil && n > 0
}

// UserByAPIKey is the person a key (by its digest) belongs to, what extra it may do (diagnostics: an admin's key only),
// and notes that it was used.
func (s *Store) UserByAPIKey(digest string) (u *User, diag, agent bool, err error) {
	var id, uid int64
	if err = s.DB.QueryRow(`SELECT id, user_id, diagnostics, agent FROM api_keys WHERE digest = ? AND (expires_at = 0 OR expires_at > ?)`, digest, time.Now().Unix()).Scan(&id, &uid, &diag, &agent); err != nil {
		return nil, false, false, err
	}
	_, _ = s.DB.Exec(`UPDATE api_keys SET last_used = ? WHERE id = ?`, time.Now().Unix(), id)
	u, err = s.UserByID(uid)
	return u, diag && u != nil && u.Role == RoleAdmin, agent, err
}
