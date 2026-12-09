package store

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

// FieldDef is one of a person's own fields. FieldValue is its value on one book ("" when not set).
type FieldDef struct {
	ID   int64  `db:"id" json:"id"`
	Name string `db:"name" json:"name"`
	Kind string `db:"kind" json:"kind"` // text | date | number | yesno
}

type FieldValue struct {
	FieldDef
	Value string `json:"value"`
}

const (
	MaxFields     = 20
	maxFieldValue = 200
)

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}(-\d{2})?$`)

// CleanFieldValue checks a value against the field's kind and gives it in the form that is kept: a number as a
// plain number, a yes/no as "yes" or "no", a date as 2026-12 or 2026-12-25. "" is allowed: it clears the value.
func CleanFieldValue(kind, v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", nil
	}
	if len(v) > maxFieldValue {
		return "", errors.New("that value is too long (200 characters at most)")
	}
	switch kind {
	case "number":
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return "", errors.New("that field takes a number")
		}
		return strconv.FormatFloat(f, 'f', -1, 64), nil
	case "yesno":
		switch strings.ToLower(v) {
		case "yes", "true", "1":
			return "yes", nil
		case "no", "false", "0":
			return "no", nil
		}
		return "", errors.New("that field takes yes or no")
	case "date":
		if !dateRe.MatchString(v) {
			return "", errors.New("that field takes a date like 2026-12 or 2026-12-25")
		}
	}
	return v, nil
}

func (s *Store) Fields(userID int64) []FieldDef {
	out := []FieldDef{}
	_ = s.DB.Select(&out, `SELECT id, name, kind FROM field_defs WHERE user_id = ? ORDER BY id`, userID)
	return out
}

func (s *Store) AddField(userID int64, name, kind string) (FieldDef, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 40 {
		return FieldDef{}, errors.New("a field needs a name of 1 to 40 characters")
	}
	if kind != "text" && kind != "date" && kind != "number" && kind != "yesno" {
		return FieldDef{}, errors.New("the kind must be text, date, number or yesno")
	}
	if len(s.Fields(userID)) >= MaxFields {
		return FieldDef{}, errors.New("that is the most fields one person can have (20)")
	}
	res, err := s.DB.Exec(`INSERT INTO field_defs (user_id, name, kind) VALUES (?, ?, ?)`, userID, name, kind)
	if err != nil {
		return FieldDef{}, errors.New("you already have a field with that name")
	}
	id, _ := res.LastInsertId()
	return FieldDef{ID: id, Name: name, Kind: kind}, nil
}

// DeleteField removes a field and every value in it (the person's own only).
func (s *Store) DeleteField(userID, id int64) bool {
	res, err := s.DB.Exec(`DELETE FROM field_defs WHERE id = ? AND user_id = ?`, id, userID)
	n, _ := res.RowsAffected()
	return err == nil && n > 0
}

// BookFields lists every one of the person's fields with its value on this book.
func (s *Store) BookFields(userID, bookID int64) []FieldValue {
	out := []FieldValue{}
	rows, err := s.DB.Queryx(`SELECT d.id, d.name, d.kind, COALESCE(v.value, '') FROM field_defs d
		LEFT JOIN field_values v ON v.field_id = d.id AND v.book_id = ? AND v.user_id = d.user_id
		WHERE d.user_id = ? ORDER BY d.id`, bookID, userID)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var f FieldValue
		if rows.Scan(&f.ID, &f.Name, &f.Kind, &f.Value) == nil {
			out = append(out, f)
		}
	}
	return out
}

// SetFieldValue keeps (or, for "", clears) a value. It reports false when the field isn't this person's.
func (s *Store) SetFieldValue(userID, bookID, fieldID int64, value string) (string, error) {
	var kind string
	if err := s.DB.Get(&kind, `SELECT kind FROM field_defs WHERE id = ? AND user_id = ?`, fieldID, userID); err != nil {
		return "", errors.New("no such field")
	}
	v, err := CleanFieldValue(kind, value)
	if err != nil {
		return "", err
	}
	if v == "" {
		_, err = s.DB.Exec(`DELETE FROM field_values WHERE user_id = ? AND book_id = ? AND field_id = ?`, userID, bookID, fieldID)
		return "", err
	}
	_, err = s.DB.Exec(`INSERT INTO field_values (user_id, book_id, field_id, value) VALUES (?, ?, ?, ?)
		ON CONFLICT(user_id, book_id, field_id) DO UPDATE SET value = excluded.value`, userID, bookID, fieldID, v)
	return v, err
}
