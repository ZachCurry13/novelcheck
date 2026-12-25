package api_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
	xteinkapp "github.com/zachcurry13/novelcheck/xteink-app"
)

// coverSites answers for Google Books, on every host: six covers for any book, the first a PNG and the last no picture at all.
func coverSites(t *testing.T) {
	old := http.DefaultTransport
	http.DefaultTransport = roundTrip(func(r *http.Request) (*http.Response, error) {
		answer := func(kind string, body []byte) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {kind}}, Body: io.NopCloser(bytes.NewReader(body)), Request: r}, nil
		}
		switch {
		case r.URL.Path == "/books/v1/volumes":
			var items []any
			for n := 1; n <= 6; n++ {
				items = append(items, map[string]any{"volumeInfo": map[string]any{"title": "Any", "imageLinks": map[string]string{"thumbnail": "http://books.google.com/content?id=" + itoa(int64(n))}}})
			}
			b, _ := json.Marshal(map[string]any{"items": items})
			return answer("application/json", b)
		case r.URL.Host == "books.google.com":
			n := r.URL.Query().Get("id")
			pic := image.NewRGBA(image.Rect(0, 0, 400, 600))
			for i := 0; i < 400*600; i++ {
				pic.Set(i%400, i/400, color.RGBA{uint8(i / 400 / 3), uint8(40 * (n[0] - '0')), uint8(i % 200), 255})
			}
			var b bytes.Buffer
			switch n {
			case "1":
				_ = png.Encode(&b, pic)
				return answer("image/png", b.Bytes())
			case "6":
				return answer("image/webp", bytes.Repeat([]byte("RIFF"), 100))
			}
			_ = jpeg.Encode(&b, pic, nil)
			return answer("image/jpeg", b.Bytes())
		}
		return old.RoundTrip(r)
	})
	t.Cleanup(func() { http.DefaultTransport = old })
}

// Changing a cover on the reader, and "Wrong book?": what was read and sent from a book follows it to the right one.
func TestXteinkCoverAndWrongBook(t *testing.T) {
	coverSites(t)
	x := newXteink(t)
	u, _ := x.st.UserByName("admin")
	code, _ := x.st.KosyncCode(u.ID, false)
	x.source(xteinkapp.NewSignIn(x.srv.URL, "admin", code, "Sam's Xteink"))
	x.run("wrong.lua")

	elm, cedar := x.ids["The Elm Tree"], x.ids["The Cedar Tree"]
	if a, b := x.st.Highlights(u.ID, elm), x.st.Highlights(u.ID, cedar); len(a) != 0 || len(b) != 1 || b[0].Text != "Rain, all day." {
		t.Errorf("the passage: %+v and %+v", a, b)
	}
	var rows []struct {
		Book *int64 `db:"book_id"`
		Secs int64  `db:"secs"`
	}
	_ = x.st.DB.Select(&rows, `SELECT book_id, SUM(seconds) AS secs FROM reading_sessions WHERE user_id = ? AND source = ? GROUP BY book_id ORDER BY secs`, u.ID, store.XteinkSource)
	if len(rows) != 2 || rows[0].Secs != 900 || rows[0].Book == nil || *rows[0].Book != cedar || rows[1].Secs != 5400 {
		t.Errorf("reading time by book: %+v", rows)
	}
}

// A kid can't tie a file to a book that is hidden from them, and nothing is changed without a book to change.
func TestXteinkMatchIsChecked(t *testing.T) {
	x := newXteink(t)
	x.admin.do("POST", "/api/admin/users", map[string]any{"username": "kid", "password": "kidpass12", "role": "restricted"}, true)
	_, _ = x.st.DB.Exec(`UPDATE users SET max_spice = 1 WHERE username = 'kid'`)
	_, _ = x.st.DB.Exec(`UPDATE books SET approved = 1 WHERE id = ?`, x.ids["A Paper Moon"]) // the one book a parent said yes to
	kid, _ := x.st.UserByName("kid")
	code, _ := x.st.KosyncCode(kid.ID, false)
	_, _ = x.st.SaveDeviceBooks(kid.ID, "Kid's reader", []store.DeviceBook{{Filename: "Field Notes.txt", Title: "Field Notes", Format: "txt"}})
	key := xteinkapp.NewSignIn(x.srv.URL, "kid", code, "Kid's reader").Key
	send := func(body map[string]any) int {
		b, _ := json.Marshal(body)
		req, _ := http.NewRequest("POST", x.srv.URL+"/kosync/plugin/match", bytes.NewReader(b))
		req.Header.Set("x-auth-user", "kid")
		req.Header.Set("x-auth-key", key)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	for _, c := range []struct {
		body map[string]any
		want int
	}{
		{map[string]any{"device": "Kid's reader", "filename": "Field Notes.txt", "book_id": x.ids["The Lantern Keeper"]}, 404},
		{map[string]any{"device": "Kid's reader", "filename": "Field Notes.txt"}, 400},
		{map[string]any{"device": "Kid's reader", "book_id": x.ids["A Paper Moon"]}, 400},
		{map[string]any{"device": "Kid's reader", "filename": "Field Notes.txt", "book_id": x.ids["A Paper Moon"]}, 200},
	} {
		if got := send(c.body); got != c.want {
			t.Errorf("%v: %d, not %d", c.body, got, c.want)
		}
	}
	if l := x.st.KindleLibrary(kid.ID, "Kid's reader"); len(l) != 1 || l[0].BookID != x.ids["A Paper Moon"] || l[0].Own != "Field Notes" {
		t.Errorf("the kid's reader: %+v", l)
	}
}
