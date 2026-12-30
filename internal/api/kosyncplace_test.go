package api_test

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/api"
	"github.com/zachcurry13/novelcheck/internal/kosync"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// tenChapters writes an EPUB with ten files of ten paragraphs each, one percent of the book apiece. note changes the file, not
// the text, the way Calibre does when it writes new details into a book.
func tenChapters(t *testing.T, file, note, tag string) string {
	return chaptersWith(t, file, note, tag, func(int) string { return "" })
}

// chaptersWith is tenChapters with something in front of a chapter's first paragraph.
func chaptersWith(t *testing.T, file, note, tag string, head func(chapter int) string) string {
	t.Helper()
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	put := func(name, body string) {
		w, _ := zw.CreateHeader(&zip.FileHeader{Name: name}) // stored, so that the note is in the bytes a fingerprint reads
		_, _ = w.Write([]byte(body))
	}
	items, spine := "", ""
	for i := range 10 {
		items += fmt.Sprintf(`<item id="c%d" href="c%d.xhtml" media-type="application/xhtml+xml"/>`, i, i)
		spine += fmt.Sprintf(`<itemref idref="c%d"/>`, i)
	}
	put("META-INF/container.xml", `<container><rootfiles><rootfile full-path="content.opf"/></rootfiles></container>`)
	put("content.opf", `<package><metadata><!--`+note+`--></metadata><manifest>`+items+`</manifest><spine>`+spine+`</spine></package>`)
	for i := range 10 {
		put(fmt.Sprintf("c%d.xhtml", i), `<html><body>`+head(i)+strings.Repeat("<"+tag+">"+strings.Repeat("harbor ", 20)+"</"+tag+">", 10)+`</body></html>`)
	}
	_ = zw.Close()
	_ = f.Close()
	doc, err := kosync.PartialMD5(file)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// A person reads a book on two readers that hold different files of it. Each reader is sent to the newest place, by the name
// that place has in its own file, and never to one that its file may not have.
func TestPlaceAcrossCopies(t *testing.T) {
	lib := t.TempDir()
	srv, st := setupWith(t, func(s *api.Server) { s.Cfg.CalibreDir = lib })
	admin := login(t, srv, "admin", "adminpass1")
	_, me := admin.do("GET", "/api/me/kosync", nil, false)
	u, _ := st.UserByName("admin")
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	file := filepath.Join(lib, "The Quiet Harbor.epub")
	here := tenChapters(t, file, "as it is in the library", "p")
	sent := tenChapters(t, filepath.Join(t.TempDir(), "a.epub"), "as Calibre sent it", "p")
	other := tenChapters(t, filepath.Join(t.TempDir(), "b.epub"), "another edition", "div")
	id, _ := st.UpsertBook("The Quiet Harbor", "Mara Ellison", "", "")
	_ = st.AddCopy(cal, id, file, "epub", "1")
	st.MarkFingerprint(store.SyncFile{BookID: id, Path: file}, here)

	const kobo, xteink = "lua-Spore", "ESP32 HTTP Client/1.0"
	call := func(method, path, agent string, body any) map[string]any {
		t.Helper()
		raw, _ := json.Marshal(body)
		req, _ := http.NewRequest(method, srv.URL+"/kosync/syncs/progress"+path, strings.NewReader(string(raw)))
		req.Header.Set("x-auth-user", "admin")
		req.Header.Set("x-auth-key", me["code"].(string))
		req.Header.Set("User-Agent", agent)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		out := map[string]any{}
		_ = json.NewDecoder(res.Body).Decode(&out)
		return out
	}
	at := time.Now().Unix() - 100000
	put := func(doc, progress string, pct float64, device string) { // a while after the one before
		t.Helper()
		at += 1000
		id := device
		if device == "GanCao" {
			id = "" // nobody has published what its sync sends
		}
		if err := st.SaveKosync(u.ID, store.KosyncProgress{Document: doc, Progress: progress, Percentage: pct, Device: device, DeviceID: id, Timestamp: at}); err != nil {
			t.Fatal(err)
		}
	}
	get := func(doc, agent, progress string, pct float64, device string) {
		t.Helper()
		if out := call("GET", "/"+doc, agent, nil); out["progress"] != progress || out["percentage"] != pct || out["device"] != device || out["document"] != doc {
			t.Fatalf("%v, want %s, %v, %s", out, progress, pct, device)
		}
	}

	// The Kindle's list names its file, so NovelCheck knows what it is. The person read on in NovelCheck.
	_, _ = st.SaveDeviceBooks(u.ID, "Paperwhite", []store.DeviceBook{
		{MD5: sent, Filename: "The Quiet Harbor (12).epub", Title: "The Quiet Harbor", Author: "Mara Ellison"},
		{MD5: other, Filename: "quiet-harbor.epub", Title: "The Quiet Harbor", Author: "Mara Ellison"}})
	put(sent, "/body/DocFragment[2]/body/p[1]/text().0", 0.1, "KindlePaperWhite5")
	put(here, "/body/DocFragment[5]/body/p[6]/text().12", 0.46, "NovelCheck reader")
	get(sent, kobo, "/body/DocFragment[5]/body/p[6]/text().12", 0.46, "NovelCheck reader")
	get(here, kobo, "/body/DocFragment[5]/body/p[6]/text().12", 0.46, "NovelCheck reader")
	if out := call("GET", "/00000000000000000000000000000000", kobo, nil); len(out) != 0 {
		t.Fatalf("a file nobody knows: %v", out)
	}
	// A copy that was never opened is sent there as well. One that isn't an EPUB isn't: its places have other names.
	fresh := tenChapters(t, filepath.Join(t.TempDir(), "c.epub"), "a copy on a second Kindle", "p")
	kindle := tenChapters(t, filepath.Join(t.TempDir(), "d.epub"), "taken for a Kindle file", "p")
	_, _ = st.SaveDeviceBooks(u.ID, "Kobo", []store.DeviceBook{{MD5: fresh, Filename: "The Quiet Harbor.kepub.epub", Title: "The Quiet Harbor", Author: "Mara Ellison"},
		{MD5: kindle, Filename: "The Quiet Harbor.azw3", Title: "The Quiet Harbor", Author: "Mara Ellison"}})
	get(fresh, kobo, "/body/DocFragment[5]/body/p[6]/text().12", 0.46, "NovelCheck reader")
	if out := call("GET", "/"+kindle, kobo, nil); len(out) != 0 {
		t.Fatalf("a Kindle file: %v", out)
	}
	// A copy with other paragraphs keeps its own place: nothing says where 46 percent is in it.
	put(other, "/body/DocFragment[2]/body/div[1]/text().0", 0.1, "KindlePaperWhite5")
	put(here, "/body/DocFragment[6]/body/p[1]/text().0", 0.5, "NovelCheck reader")
	get(other, kobo, "/body/DocFragment[2]/body/div[1]/text().0", 0.1, "KindlePaperWhite5")
	// Read to the end elsewhere: nobody wants to be taken there.
	put(sent, "/body/DocFragment[10]/body/p[10]/text().0", 0.99, "KindlePaperWhite5")
	get(here, kobo, "/body/DocFragment[6]/body/p[1]/text().0", 0.5, "NovelCheck reader")

	// The Xteink signs with its firmware's name and may name a place its own way: it gets that back, others get one they can open.
	put(here, "chapter 6, page 3", 0.55, "GanCao")
	get(here, xteink, "chapter 6, page 3", 0.55, "GanCao")
	get(here, kobo, "/body/DocFragment[6]/body/p[6]/text().0", 0.55, "Xteink")
	get(sent, kobo, "/body/DocFragment[6]/body/p[6]/text().0", 0.55, "Xteink")
	// Its app says how far it is, in whole percents, and what it is called.
	st.SaveDeviceInfo(u.ID, "Sam's Xteink", "xteink 1.2.0")
	list := func(pct float64) {
		_, _ = st.SaveDeviceBooks(u.ID, "Sam's Xteink", []store.DeviceBook{{MD5: here, Filename: "The Quiet Harbor.epub", Title: "The Quiet Harbor", Author: "Mara Ellison", Percent: pct, OpenedOn: time.Now().Format("2006-01-02")}})
	}
	get(here, kobo, "/body/DocFragment[6]/body/p[6]/text().0", 0.55, "Sam's Xteink")
	list(0.5) // sent later, but read before
	get(here, kobo, "/body/DocFragment[6]/body/p[6]/text().0", 0.55, "Sam's Xteink")
	list(0.62)
	get(here, kobo, "/body/DocFragment[7]/body/p[3]/text().0", 0.62, "Sam's Xteink")
	get(here, xteink, "chapter 6, page 3", 0.55, "GanCao") // the reader knows its own place best

	// Calibre writes the book anew: the file has another fingerprint, and readers with the old one are still in the same book.
	again := tenChapters(t, file, "with a new title inside", "p")
	_ = st.AddCalibreCopy(cal, id, file, "epub", "1", "2026-12-28 10:00:00")
	if n := srvIndex(st, lib); n != 1 || st.DocBook(again) != id || st.DocBook(here) != id {
		t.Fatalf("%d files, new %d, old %d", n, st.DocBook(again), st.DocBook(here))
	}
	if n := srvIndex(st, lib); n != 0 {
		t.Fatalf("%d files once more", n)
	}
	// The plugin on the Kindle has said what its KOReader signs with. A place keeps that name for KOReader, not the Kindle's own.
	st.SaveDeviceInfo(u.ID, "Paperwhite", "1.83.0")
	st.SaveDeviceSign(u.ID, "Paperwhite", "KindlePaperWhite5")
	put(again, "/body/DocFragment[8]/body/p[1]/text().0", 0.7, "KindlePaperWhite5")
	get(sent, kobo, "/body/DocFragment[8]/body/p[1]/text().0", 0.7, "KindlePaperWhite5")

	// An Xteink got the book before Calibre wrote it anew. Its app lists no fingerprints, and its sync writes a number at every
	// step. Having only opened the book there, at its start, takes nobody back to it.
	before := tenChapters(t, filepath.Join(t.TempDir(), "e.epub"), "as it was before", "p")
	st.SetDocBook(before, id)
	get(before, xteink, "/body/DocFragment[8]/body/p[1]/text()[1].0", 0.7, "KindlePaperWhite5")
	put(before, "/body/DocFragment[1]/body/p[1]/text()[1].0", 0.004, "GanCao")
	get(before, xteink, "/body/DocFragment[8]/body/p[1]/text()[1].0", 0.7, "KindlePaperWhite5")
	if out := call("GET", "/"+before, xteink, nil); out["timestamp"].(float64) <= float64(at) {
		t.Fatalf("older than the start it takes over from: %v", out)
	}
	get(sent, kobo, "/body/DocFragment[8]/body/p[1]/text().0", 0.7, "KindlePaperWhite5")
	if p := st.ReadingProgress(u.ID)[id]; p.Percent < 0.6 { // the list of its app said 62 percent
		t.Fatalf("the book is shown at %v", p)
	}
	// Calibre put the author right and so moved the file. Its fingerprints also stand for where it was, and nothing is there now.
	for _, doc := range []string{again, sent} {
		st.MarkFingerprint(store.SyncFile{BookID: id, Path: filepath.Join(lib, "M. Ellison", doc+".epub")}, doc)
	}
	put(before, "/body/DocFragment[9]/body/p[1]/text()[1].0", 0.8, "GanCao")
	for _, doc := range []string{again, sent} { // the one is the file as it is, the other as it was
		if out := call("GET", "/"+doc, kobo, nil); out["percentage"] != 0.8 {
			t.Errorf("after the move: %v", out)
		}
	}
	// The server's report tries them all, and says of the one that keeps its own place why. Of a second book only a copy from
	// elsewhere was opened: the library's own file is tried as well, as a reader may get that next.
	low := filepath.Join(lib, "Low Water.epub")
	second, _ := st.UpsertBook("Low Water", "Mara Ellison", "", "")
	_ = st.AddCopy(cal, second, low, "epub", "2")
	st.MarkFingerprint(store.SyncFile{BookID: second, Path: low}, tenChapters(t, low, "the second book", "p"))
	elsewhere := tenChapters(t, filepath.Join(t.TempDir(), "f.epub"), "the second book, from elsewhere", "p")
	st.SetDocBook(elsewhere, second)
	put(elsewhere, "/body/DocFragment[3]/body/p[1]/text().0", 0.2, "KindlePaperWhite5")
	res, err := admin.http.Get(srv.URL + "/api/admin/diagnostics?logs=1")
	if err != nil {
		t.Fatal(err)
	}
	report, _ := io.ReadAll(res.Body)
	res.Body.Close()
	_, tried, _ := strings.Cut(string(report), "files that would not open at the newest place ")
	tried = regexp.MustCompile(`, last read 20\d\d(-\d\d){2} \d\d(:\d\d){2}`).ReplaceAllString(tried, ", last read then")
	if want := fmt.Sprintf("(1 of 7 tried) ==\nadmin · #%d The Quiet Harbor · Paperwhite, last read then: its own place: it may be another edition; elsewhere 80.0%% on Sam's Xteink\n", id); !strings.HasPrefix(tried, want) {
		t.Errorf("in the report: %.300s\nwant %s", tried, want)
	}
	put(before, "/body/DocFragment[1]/body/p[4]/text()[1].0", 0.03, "GanCao") // read again from the start
	get(before, xteink, "/body/DocFragment[1]/body/p[4]/text()[1].0", 0.03, "GanCao")
}

// srvIndex runs the fingerprint index over a library.
func srvIndex(st *store.Store, lib string) int {
	s := &api.Server{Store: st}
	s.Cfg.CalibreDir = lib
	return s.IndexFingerprintsOnce(50)
}
