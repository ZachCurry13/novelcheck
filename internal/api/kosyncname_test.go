package api_test

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/api"
	"github.com/zachcurry13/novelcheck/internal/store"
)

func md5hex(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

// CrossPoint (Xteink) matches books by file name by default: its progress names the book by the MD5 of the file's
// name. A book downloaded from the catalog is found by that name, so the Nightstand (and Hardcover) move along.
func TestKosyncFindsBookByDownloadedFileName(t *testing.T) {
	var lib string
	srv, st := setupWith(t, func(s *api.Server) { lib = s.Cfg.CalibreDir })
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	admin := login(t, srv, "admin", "adminpass1")
	_, c := admin.do("GET", "/api/me/kosync", nil, false)
	code := c["code"].(string)
	path := filepath.Join(lib, "Morning Star.epub")
	if err := os.WriteFile(path, []byte("an epub file"), 0o644); err != nil {
		t.Fatal(err)
	}
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	u, _ := st.UserByName("admin")
	book, _ := st.UpsertBook("Morning Star", "Pierce Brown", "", "")
	_ = st.AddCopy(cal, book, path, "epub", "7")
	_ = st.Enqueue(u.ID, book)

	req, _ := http.NewRequest("GET", srv.URL+"/opds/book/"+itoa(book)+"/morning-star.epub", nil)
	req.SetBasicAuth("admin", code)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, res.Body)
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("download: %d", res.StatusCode)
	}
	served := res.Header.Get("Content-Disposition")
	deadline := time.Now().Add(2 * time.Second) // the names are remembered in the background
	for st.DocBook(md5hex("Morning-Star.epub")) == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if st.DocBook(md5hex("Morning-Star.epub")) != book || st.DocBook(md5hex("morning-star.epub")) != book {
		t.Fatalf("both the served name (%s) and the address's name lead to the book", served)
	}

	body := `{"document":"` + md5hex("Morning-Star.epub") + `","progress":"40","percentage":0.4,"device":"Xteink","device_id":"x4"}`
	put, _ := http.NewRequest("PUT", srv.URL+"/kosync/syncs/progress", bytes.NewBufferString(body))
	put.Header.Set("x-auth-user", "admin")
	put.Header.Set("x-auth-key", md5hex(code))
	put.Header.Set("Content-Type", "application/json")
	res, err = http.DefaultClient.Do(put)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	var status string
	_ = st.DB.Get(&status, `SELECT status FROM queue_items WHERE user_id = ? AND book_id = ?`, u.ID, book)
	if res.StatusCode != 200 || status != "reading" {
		t.Fatalf("progress by file name moves the book to reading: %d %q", res.StatusCode, status)
	}
}
