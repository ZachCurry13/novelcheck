package calibresrv

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Details is what calibre has for a book, for comparing with another source.
type Details struct {
	Title       string
	Authors     []string
	Series      string
	SeriesIndex float64
	Tags        []string
	Comments    string
	Identifiers map[string]string
	Cover       string // the cover file's path as calibre reports it ("" = the book has no cover)
}

// text reads a calibre value that may be a string, a number or null.
func text(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return strings.TrimSpace(s)
	}
	var f float64
	if json.Unmarshal(raw, &f) == nil {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	return ""
}

// list reads a calibre value that may be a list or one string split at sep.
func list(raw json.RawMessage, sep string) []string {
	var l []string
	if json.Unmarshal(raw, &l) == nil {
		return l
	}
	var s string
	if json.Unmarshal(raw, &s) == nil && strings.TrimSpace(s) != "" {
		var out []string
		for _, p := range strings.Split(s, sep) {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
		return out
	}
	return nil
}

// Details returns calibre's title, authors, series, tags, comments and identifiers for each of ids (ids calibre
// doesn't have are absent), in one request.
func (c *Client) Details(ctx context.Context, ids []int) (map[int]Details, error) {
	if len(ids) == 0 {
		return map[int]Details{}, nil
	}
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = "id:" + strconv.Itoa(id)
	}
	fields := []string{"title", "authors", "series", "series_index", "tags", "comments", "identifiers", "cover"}
	raw, err := c.cmd(ctx, "list", []any{fields, "id", true, strings.Join(parts, " or "), -1})
	if err != nil {
		return nil, err
	}
	var res struct {
		Data map[string]map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return nil, errors.New("unexpected answer from calibre's book list")
	}
	out := map[int]Details{}
	for k, v := range res.Data["title"] {
		id, err := strconv.Atoi(k)
		if err != nil {
			continue
		}
		d := Details{Title: text(v), Authors: list(res.Data["authors"][k], "&"), Series: text(res.Data["series"][k]),
			Tags: list(res.Data["tags"][k], ","), Comments: text(res.Data["comments"][k]), Cover: text(res.Data["cover"][k]), Identifiers: map[string]string{}}
		d.SeriesIndex, _ = strconv.ParseFloat(text(res.Data["series_index"][k]), 64)
		var idm map[string]string
		if json.Unmarshal(res.Data["identifiers"][k], &idm) == nil {
			d.Identifiers = idm
		} else if s := text(res.Data["identifiers"][k]); s != "" { // "isbn:123,amazon:B00X"
			for _, p := range strings.Split(s, ",") {
				if kv := strings.SplitN(strings.TrimSpace(p), ":", 2); len(kv) == 2 {
					d.Identifiers[kv[0]] = kv[1]
				}
			}
		}
		out[id] = d
	}
	return out, nil
}

// SetFields changes fields of one book the way SetMetadata does ([field, value] pairs, calibre's own field
// names: title, authors (a list), series, series_index, tags (a list), comments, identifiers (a map)).
func (c *Client) SetFields(ctx context.Context, id int, fields [][]any) (found bool, err error) {
	raw, err := c.cmd(ctx, "set_metadata", []any{"fields", id, fields})
	if err != nil {
		return false, err
	}
	return len(raw) > 0 && string(raw) != "null", nil
}

// Duplicate is calibre refusing a file because it has a book with the title inside it. That is all it compares: the two can be
// different books, by different writers.
type Duplicate struct {
	Title   string
	Authors []string // the file's own
}

func (d *Duplicate) Error() string {
	return "calibre already has a book called “" + d.Title + "”, so this one was not added"
}

// AddBook uploads a book file to calibre (like Add books in calibre) and returns the new book's number, or a *Duplicate; twice adds
// it although calibre has a book with that title.
func (c *Client) AddBook(ctx context.Context, filename string, data []byte, twice bool) (int, error) {
	lib := c.Library
	if lib == "" {
		_, def, err := c.Libraries(ctx)
		if err != nil {
			return 0, err
		}
		lib = def
	}
	path := "/cdb/add-book/0/" + map[bool]string{true: "y", false: "n"}[twice] + "/" + url.PathEscape(filename) + "/" + url.PathEscape(lib)
	raw, err := c.doType(ctx, http.MethodPost, path, data, "application/octet-stream")
	if err != nil {
		return 0, err
	}
	var out struct {
		BookID     int             `json:"book_id"`
		Title      string          `json:"title"`
		Authors    []string        `json:"authors"`
		Duplicates json.RawMessage `json:"duplicates"`
	}
	if json.Unmarshal(raw, &out) == nil && out.BookID == 0 && len(out.Duplicates) > 0 && string(out.Duplicates) != "null" {
		return 0, &Duplicate{Title: out.Title, Authors: out.Authors}
	}
	if json.Unmarshal(raw, &out) != nil || out.BookID == 0 {
		return 0, errors.New("calibre didn't say which book it made (it may have refused a duplicate)")
	}
	return out.BookID, nil
}

// SetCover gives a book a cover image (JPEG or PNG bytes), like dropping a picture on the book in calibre.
func (c *Client) SetCover(ctx context.Context, id int, image []byte) error {
	lib := c.Library
	if lib == "" {
		_, def, err := c.Libraries(ctx)
		if err != nil {
			return err
		}
		lib = def
	}
	_, err := c.doType(ctx, http.MethodPost, "/cdb/set-cover/"+strconv.Itoa(id)+"/"+url.PathEscape(lib), image, "application/octet-stream")
	return err
}
