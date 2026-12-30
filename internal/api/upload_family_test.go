package api_test

import (
	"encoding/json"

	"bytes"
	"github.com/zachcurry13/novelcheck/internal/api"
	"mime/multipart"
	"net/http"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
)

func uploadStatus(t *testing.T, c *client) int {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "x.epub")
	_, _ = fw.Write([]byte("PK"))
	_ = mw.Close()
	req, _ := http.NewRequest("POST", c.base+"/api/upload/ebook", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-NovelCheck", "1")
	res, err := c.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return res.StatusCode
}

// Only admins and people an admin switched on may add books; the rest are refused before anything is read.
func TestOnlyAllowedPeopleAddBooks(t *testing.T) {
	srv, st := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	admin.do("POST", "/api/admin/users", map[string]any{"username": "kid", "password": "kidpass12"}, true)
	kid := login(t, srv, "kid", "kidpass12")
	if got := uploadStatus(t, kid); got != http.StatusForbidden {
		t.Fatalf("a person not switched on got %d", got)
	}
	u, _ := st.UserByName("kid")
	admin.do("PUT", "/api/admin/users/"+itoa(u.ID), map[string]any{"role": u.Role, "can_upload": true}, true)
	if got := uploadStatus(t, kid); got != http.StatusBadRequest { // allowed, but Calibre isn't set up in the test
		t.Fatalf("an allowed person got %d", got)
	}
}

func uploadJSON(t *testing.T, c *client) map[string]any {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "cinder.epub")
	_, _ = fw.Write([]byte("PK"))
	_ = mw.Close()
	req, _ := http.NewRequest("POST", c.base+"/api/upload/ebook", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-NovelCheck", "1")
	res, err := c.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	if res.StatusCode != 200 {
		t.Fatalf("upload: %d %v", res.StatusCode, out)
	}
	return out
}

// A sure Hardcover match fixes the book in Calibre; a different book behind the ISBN is only offered as a guess.
func TestUploadIsCheckedWithHardcover(t *testing.T) {
	api.SetHardcoverURL(cleanupHardcover(t).URL)
	t.Cleanup(func() { api.SetHardcoverURL("") })
	cal := &fakeCalibreDetails{book: map[string]any{
		"title": "Cinder (The Lunar Chronicles Book 1)", "authors": "Unknown", "series": "", "series_index": 1.0,
		"tags": []string{}, "comments": "", "identifiers": map[string]string{"isbn": "9780312641894"}, "cover": "/c/cover.jpg",
	}}
	cs := cal.serve(t)
	srv, _ := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	admin.do("PUT", "/api/me/hardcover", map[string]string{"token": "good-token"}, true)
	admin.do("PUT", "/api/admin/calibre/server", map[string]string{"url": cs.URL}, true)

	r := uploadJSON(t, admin)
	if r["status"] != "matched" {
		t.Fatalf("a sure match: %v", r)
	}
	if cal.book["title"] != "Cinder" || cal.book["authors"] != "Marissa Meyer" || cal.book["series"] != "The Lunar Chronicles" {
		t.Fatalf("Calibre was not fixed: %v", cal.book)
	}

	// The file and its name have another series and number: Hardcover knows better.
	cal.book["title"], cal.book["series"] = "Moon Files 7", ""
	body, ct := multipartBody(nil, [][2]string{{"Moon_Files_7_Cinder_-_Marissa_Meyer.epub", "PK"}})
	if _, r = postForm(t, admin, "/api/upload/ebook", body, ct); r["status"] != "matched" || cal.book["title"] != "Cinder" || cal.book["series"] != "The Lunar Chronicles" || cal.book["series_index"] != 1.0 {
		t.Fatalf("the place in the file's name won over Hardcover's: %v, %v", r, cal.book)
	}

	cal.book["title"] = "Some Other Book"
	cal.book["authors"] = "Someone Else"
	r = uploadJSON(t, admin)
	g, _ := r["guess"].(map[string]any)
	if r["status"] != "unsure" || g["title"] != "Cinder" || cal.book["title"] != "Some Other Book" {
		t.Fatalf("a different book behind the ISBN must only be a guess: %v", r)
	}
}

// A file that only calls itself by its place in a series, or by a program's code, gets its title from its name. The place in a series
// that the name gives counts when the file says so too or the library has that series, spelled as it is there.
func TestUploadNamedByTheFilesName(t *testing.T) {
	cal := &fakeCalibreDetails{book: map[string]any{"authors": "Mara Ellison", "tags": []string{}, "comments": "", "identifiers": map[string]string{}}}
	cs := cal.serve(t)
	srv, st := setup(t)
	admin := login(t, srv, "admin", "adminpass1")
	admin.do("PUT", "/api/admin/calibre/server", map[string]string{"url": cs.URL}, true)
	cat, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	if _, err := st.UpsertCalibreBook(cat, store.CalibreEntry{ExtID: "9", Title: "Salt Letters", Authors: "Mara Ellison", Series: "Tidewater: The Lost Logs", SeriesIndex: 1}); err != nil {
		t.Fatal(err)
	}
	const logs, code = "Tidewater: The Lost Logs", "q27k4ab8s91mvvx3cd0pqrz5t6"
	for _, c := range []struct {
		name, inside         string
		status, title, serie string
		number               float64
	}{
		{"Tidewater_The_Lost_Logs_10_Low_Water_-_Mara_Ellison.epub", "The Lost Logs # 10", "named", "Low Water", logs, 10},
		{"Harbor_Lights_10_Low_Water_-_Mara_Ellison.epub", "Harbor Lights 10", "named", "Low Water", "Harbor Lights", 10},
		{"Tidewater_The_Lost_Logs_11_Night_Ferry_-_Mara_Ellison.epub", code, "named", "Night Ferry", logs, 11},
		{"Mara Ellison - Night Ferry.epub", code, "named", "Night Ferry", "", 1},
		{"Tidewater_The_Lost_Logs_12_Spring_Tide_-_Mara_Ellison.epub", "Spring Tide", "unchecked", "Spring Tide", logs, 12},
		{"Pier_51_Night_Ferry_-_Mara_Ellison.epub", code, "unchecked", code, "", 1}, // the title may well be "Pier 51 Night Ferry"
		{"Pier_51_Night_Ferry_-_Mara_Ellison.epub", "Night Ferry", "unchecked", "Night Ferry", "", 1},
	} {
		cal.book["title"], cal.book["series"], cal.book["series_index"] = c.inside, "", 1.0
		body, ct := multipartBody(nil, [][2]string{{c.name, "PK"}})
		code, out := postForm(t, admin, "/api/upload/ebook", body, ct)
		if code != 200 || out["status"] != c.status || out["title"] != c.title {
			t.Errorf("%s (%s): %d %v", c.name, c.inside, code, out)
		}
		if b := cal.book; b["title"] != c.title || b["series"] != c.serie || b["series_index"] != c.number {
			t.Errorf("%s (%s) in Calibre: %v", c.name, c.inside, b)
		}
	}
}
