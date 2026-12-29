package api

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/calibresrv"
	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/deepread"
	"github.com/zachcurry13/novelcheck/internal/epub"
	"github.com/zachcurry13/novelcheck/internal/store"
	"github.com/zachcurry13/novelcheck/internal/titles"
)

// wordsOf makes a text that is different for every seed.
func wordsOf(seed uint64) string {
	r, words := rand.New(rand.NewPCG(seed, 7)), strings.Fields("harbor lantern quiet water stone keeper morning letter salt window ember road winter glass orchard bell")
	out := make([]string, 4000)
	for i := range out {
		out[i] = words[r.IntN(len(words))]
	}
	return strings.Join(out, " ")
}

func bookFile(title, author, text string) []byte {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for name, body := range map[string]string{
		"META-INF/container.xml": `<container><rootfiles><rootfile full-path="b.opf"/></rootfiles></container>`,
		"b.opf": `<package xmlns:dc="x"><metadata><dc:title>` + title + `</dc:title><dc:creator>` + author + `</dc:creator></metadata>
			<manifest><item id="a" href="a.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="a"/></spine></package>`,
		"a.xhtml": `<html><body><p>` + text + `</p></body></html>`,
	} {
		f, _ := z.Create(name)
		_, _ = f.Write([]byte(body))
	}
	_ = z.Close()
	return buf.Bytes()
}

// shelfCalibre refuses a file as Calibre does: when any book has the title inside it, whoever wrote either.
type shelfCalibre struct {
	books []map[string]any // the book with number n is at n-1
	sent  []string
}

func (c *shelfCalibre) add(title, author string) int {
	c.books = append(c.books, map[string]any{"title": title, "authors": author, "series": "", "series_index": 1.0})
	return len(c.books)
}

func (c *shelfCalibre) serve(t *testing.T) *calibresrv.Client {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		parts := strings.Split(r.URL.Path, "/")
		answer := map[string]any{}
		switch {
		case parts[2] == "add-book":
			c.sent = append(c.sent, parts[4]+" "+parts[5])
			tmp := filepath.Join(t.TempDir(), "x.epub")
			_ = os.WriteFile(tmp, raw, 0o600)
			title, author, _ := epub.Meta(tmp)
			if title == "" {
				title, author = strings.TrimSuffix(parts[5], filepath.Ext(parts[5])), "Unknown"
			}
			has := slices.ContainsFunc(c.books, func(b map[string]any) bool { return strings.EqualFold(b["title"].(string), title) })
			answer["title"], answer["authors"] = title, []string{author}
			if has && parts[4] == "n" {
				answer["duplicates"] = []map[string]any{{"title": title, "authors": []string{author}}}
			} else {
				answer["book_id"] = c.add(title, author)
			}
		case parts[3] == "list":
			data := map[string]map[string]any{}
			for i, b := range c.books {
				for k, v := range b {
					if data[k] == nil {
						data[k] = map[string]any{}
					}
					data[k][strconv.Itoa(i+1)] = v
				}
			}
			answer["result"] = map[string]any{"data": data}
		case parts[3] == "set_metadata":
			var args []json.RawMessage
			var id int
			var fields [][]any
			_ = json.Unmarshal(raw, &args)
			_, _ = json.Unmarshal(args[1], &id), json.Unmarshal(args[2], &fields)
			for _, f := range fields {
				if f[0] == "series_index" && c.books[id-1]["series"] == "" {
					continue // as calibre does it: a number needs its series first
				}
				c.books[id-1][f[0].(string)] = f[1]
			}
			answer["result"] = map[string]any{"ok": true}
		}
		_ = json.NewEncoder(w).Encode(answer)
	}))
	t.Cleanup(srv.Close)
	return &calibresrv.Client{URL: srv.URL, Library: "Books"}
}

// Whether a file's book is in the library is read from its text. The titles are only names: a series of novellas can all have the
// same one inside, and one book can have two.
func TestAFileIsJudgedByItsText(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	dir, shelf := t.TempDir(), &shelfCalibre{}
	st, cal := store.New(d), shelf.serve(t)
	s := &Server{Store: st, Deep: deepread.New(st, dir)}
	cat, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	have := func(title, author string, text uint64) int64 {
		n := strconv.Itoa(shelf.add(title, author))
		id, err := st.UpsertCalibreBook(cat, store.CalibreEntry{ExtID: n, Title: title, Authors: author})
		file := filepath.Join(dir, n+".epub")
		if err != nil || os.WriteFile(file, bookFile(title, author, wordsOf(text)), 0o600) != nil || st.AddCopy(cat, id, file, "epub", n) != nil {
			t.Fatal(title, err)
		}
		return id
	}
	logs, keeper := have("The Lost Logs", "Mara Ellison", 1), have("The Keeper", "Mara Ellison", 2)
	have("Night Ferry", "Tomas Reed", 3)
	gaps, _ := st.EnsureCatalog(store.LookedUpCatalog, "custom") // the series page's "not in your libraries"
	low, _ := st.UpsertBook("Low Water", "Mara Ellison", "", "")
	_ = st.AddCopy(gaps, low, "lookup:Low Water", "list", "")
	st.DB.MustExec(`UPDATE books SET series = 'Harbor Lights: The Lost Logs', series_index = 10 WHERE id = ?`, low)

	for _, c := range []struct {
		name, title, author string
		text                uint64
		anyway              bool
		here                int64  // the library's book it is taken for
		sure                bool   //
		as                  string // what the new book is called in Calibre
	}{
		{name: "Harbor_Lights_The_Lost_Logs_12_The_Keeper_-_Mara_Ellison.epub", title: "Lost logs 12", author: "Mara Ellison", text: 2, here: keeper, sure: true},
		{name: "Harbor_Lights_The_Lost_Logs_10_Low_Water_-_Mara_Ellison.epub", title: "The Lost Logs", author: "Mara Ellison", text: 4, as: "Low Water, Harbor Lights: The Lost Logs 10"},
		{name: "Harbor_Lights_The_Lost_Logs_14_Spring_Tide_-_Mara_Ellison.epub", title: "The Lost Logs # 14", author: "Mara Ellison", text: 7, as: "Spring Tide, Harbor Lights: The Lost Logs 14"},
		{name: "night.epub", title: "Night Ferry", author: "Mara Ellison", text: 5, as: "Night Ferry,  1"},
		{name: "scan.epub", title: "The Lost Logs", author: "Mara Ellison", text: 6, here: logs},
		{name: "scan.epub", title: "The Lost Logs", author: "Mara Ellison", text: 6, anyway: true, as: "The Lost Logs,  1"},
		{name: "The Keeper.pdf", here: keeper},
		{name: "The Far Shore.pdf", as: "The Far Shore,  1"},
	} {
		data := []byte("%PDF")
		if c.title != "" {
			data = bookFile(c.title, c.author, wordsOf(c.text))
		}
		before := len(shelf.books)
		id, err := s.addFile(context.Background(), cal, c.name, data, c.anyway)
		var here *hereAlready
		if errors.As(err, &here) {
			if here.ID != c.here || here.Sure != c.sure || len(shelf.books) != before {
				t.Errorf("%s (%s) is taken for book %d, sure %v: %v", c.name, c.title, here.ID, here.Sure, err)
			}
			continue
		}
		if err != nil || c.here != 0 {
			t.Errorf("%s (%s) was added as %d: %v", c.name, c.title, id, err)
			continue
		}
		out := s.checkUpload(context.Background(), cal, id, c.name)
		b := shelf.books[id-1]
		if got := fmt.Sprintf("%v, %v %v", b["title"], b["series"], b["series_index"]); got != c.as || out["title"] != b["title"] {
			t.Errorf("%s (%s) is %q in Calibre, the page says %v", c.name, c.title, got, out["title"])
		}
	}
	if strings.Contains(strings.Join(shelf.sent, "\n"), "The_Keeper") {
		t.Errorf("a book whose text the library has needn't be sent at all: %q", shelf.sent)
	}
}

func TestReadings(t *testing.T) {
	for _, c := range []struct {
		name, title, author string
		want                []titles.Guess
		inName              string
	}{
		{"Mara Ellison - Low Water.epub", "lw_final", "Mara Ellison", []titles.Guess{{Title: "lw_final", Author: "Mara Ellison"}, {Title: "Low Water", Author: "Mara Ellison"}}, "Low Water"},
		{"Mara Ellison - Low Water.epub", "Low Water", "Mara Ellison", []titles.Guess{{Title: "Low Water", Author: "Mara Ellison"}}, ""},
		{"Mara Ellison - Low Water.epub", "", "Unknown", []titles.Guess{{Title: "Mara Ellison", Author: "Low Water"}, {Title: "Low Water", Author: "Mara Ellison"}}, ""},
		{"Tomas Reed - Night Ferry.epub", "Low Water", "Mara Ellison", []titles.Guess{{Title: "Low Water", Author: "Mara Ellison"}}, ""},
		{"scan.epub", "Low Water", "", []titles.Guess{{Title: "Low Water"}}, ""},
	} {
		if got := readings(c.name, c.title, c.author); !slices.Equal(got, c.want) || titleInName(c.name, c.title, c.author) != c.inName {
			t.Errorf("%s, %q by %q: %+v and %q", c.name, c.title, c.author, got, titleInName(c.name, c.title, c.author))
		}
	}
}
