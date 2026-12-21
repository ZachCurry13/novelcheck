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
	Outdated bool   `db:"outdated" json:"outdated"`     // the AI app using it has an older list of the connector's tools
}

const maxAPIKeys = 10

// ConnectorVersion goes up when the connector's tools change. An AI app may keep the list it read when the connector was
// added, so a key whose app still uses an older list gets a note to add the connector again (api_keys.connector).
const ConnectorVersion = 2

func (s *Store) APIKeys(userID int64) []APIKey {
	out := []APIKey{}
	_ = s.DB.Select(&out, `SELECT id, name, created_at, last_used, diagnostics, agent, expires_at, connector > 0 AND connector < ? AS outdated
		FROM api_keys WHERE user_id = ? ORDER BY id`, ConnectorVersion, userID)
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

// NoteConnector notes which list of tools the AI app with this key has: today's when it just read the list, else an older
// one (it called a tool without having read the list since it changed). It says whether that list is older than today's.
func (s *Store) NoteConnector(digest string, listed bool) (old bool) {
	v := 1
	if listed {
		v = ConnectorVersion
	}
	_, _ = s.DB.Exec(`UPDATE api_keys SET connector = ? WHERE digest = ? AND connector < ?`, v, digest, v)
	_ = s.DB.Get(&old, `SELECT connector < ? FROM api_keys WHERE digest = ?`, ConnectorVersion, digest)
	return old
}

// UserByAPIKey is the person a key (by its digest) belongs to, what extra it may do (diagnostics: an admin's key only;
// agent: a parent's, as an AI app's rating counts for the whole family), and notes that it was used.
func (s *Store) UserByAPIKey(digest string) (u *User, diag, agent bool, err error) {
	var id, uid int64
	if err = s.DB.QueryRow(`SELECT id, user_id, diagnostics, agent FROM api_keys WHERE digest = ? AND (expires_at = 0 OR expires_at > ?)`, digest, time.Now().Unix()).Scan(&id, &uid, &diag, &agent); err != nil {
		return nil, false, false, err
	}
	_, _ = s.DB.Exec(`UPDATE api_keys SET last_used = ? WHERE id = ?`, time.Now().Unix(), id)
	u, err = s.UserByID(uid)
	return u, diag && u != nil && u.Role == RoleAdmin, agent && u != nil && u.CanManage(), err
}
