package api_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/api"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// backupReader is an e-reader that backs up to a throwaway server with a small library.
type backupReader struct {
	t     *testing.T
	base  string
	code  string
	admin *client
	st    *store.Store
	data  string // the server's data folder
	lib   string // the Calibre library
}

func newBackupReader(t *testing.T) *backupReader {
	b := &backupReader{t: t, data: t.TempDir(), lib: t.TempDir()}
	srv, st := setupWith(t, func(s *api.Server) { s.Cfg.DataDir, s.Cfg.CalibreDir = b.data, b.lib })
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	b.base, b.st, b.admin = srv.URL, st, login(t, srv, "admin", "adminpass1")
	_, me := b.admin.do("GET", "/api/me/kosync", nil, false)
	b.code = me["code"].(string)
	return b
}

// have puts a book with a file into the library.
func (b *backupReader) have(title, format, text string) int64 {
	b.t.Helper()
	file := filepath.Join(b.lib, title+"."+format)
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		b.t.Fatal(err)
	}
	cal, _ := b.st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	id, _ := b.st.UpsertBook(title, "Mara Ellison", "", "")
	_ = b.st.AddCopy(cal, id, file, format, title)
	return id
}

func (b *backupReader) call(method, path string, body []byte) (int, []byte) {
	b.t.Helper()
	req, _ := http.NewRequest(method, b.base+"/kosync/plugin/"+path, bytes.NewReader(body))
	req.Header.Set("x-auth-user", "admin")
	req.Header.Set("x-auth-key", b.code)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	return res.StatusCode, raw
}

// check asks what to send, with what else the e-reader says, and gives the answer and the names asked for.
func (b *backupReader) check(more map[string]any, files map[string]int) (out struct {
	Send    []string
	Have    int
	Library int
	Again   bool
}) {
	b.t.Helper()
	body := map[string]any{"device": "Reader", "mode": "backup"}
	for k, v := range more {
		body[k] = v
	}
	var list []map[string]any
	for p, size := range files {
		list = append(list, map[string]any{"path": "/mnt/us/" + p, "size": size, "mtime": 5})
	}
	if list != nil {
		body["files"] = list
	}
	raw, _ := json.Marshal(body)
	code, answer := b.call("POST", "kindle/check", raw)
	if code != 200 || json.Unmarshal(answer, &out) != nil {
		b.t.Fatalf("check: %d %s", code, answer)
	}
	slices.Sort(out.Send)
	return out
}

func (b *backupReader) send(path string, content []byte) {
	b.t.Helper()
	q := fmt.Sprintf("device=Reader&mode=backup&mtime=5&offset=0&total=%d&path=%s", len(content), url.QueryEscape("/mnt/us/"+path))
	if code, answer := b.call("PUT", "kindle/chunk?"+q, content); code != 200 {
		b.t.Fatalf("send %s: %d %s", path, code, answer)
	}
}

func (b *backupReader) restores() map[string]int {
	b.t.Helper()
	_, raw := b.call("GET", "restore?device=Reader", nil)
	var out struct {
		Files []struct {
			Path string
			Size int
		}
	}
	_ = json.Unmarshal(raw, &out)
	m := map[string]int{}
	for _, f := range out.Files {
		m[f.Path] = f.Size
	}
	return m
}

// A backup leaves out the books the library has in the same format: they are noted, and a restore takes them from the library.
func TestBackupLeavesOutLibraryBooks(t *testing.T) {
	b := newBackupReader(t)
	b.have("The Glass Harbor", "epub", "the library's file")
	b.have("Salt Letters", "epub", "salt")
	files := map[string]int{"Books/Mara Ellison - The Glass Harbor.epub": 99, "Books/The Glass Harbor - Tomas Reed.epub": 70,
		"documents/Salt Letters.azw3": 50, "koreader/settings/reader.lua": 8}
	out := b.check(nil, files)
	if want := []string{"/mnt/us/Books/The Glass Harbor - Tomas Reed.epub", "/mnt/us/documents/Salt Letters.azw3", "/mnt/us/koreader/settings/reader.lua"}; !slices.Equal(out.Send, want) || out.Library != 1 {
		t.Fatalf("the library has one of them in the same format, and not the one by someone else: %+v", out)
	}
	b.send("koreader/settings/reader.lua", []byte("settings"))
	if got := b.restores(); len(got) != 2 || got["Books/Mara Ellison - The Glass Harbor.epub"] != len("the library's file") || got["koreader/settings/reader.lua"] != 8 {
		t.Fatalf("a restore has the library's file and the copy: %v", got)
	}
	from := "restore/file?device=Reader&path="
	if code, raw := b.call("GET", from+url.QueryEscape("Books/Mara Ellison - The Glass Harbor.epub"), nil); code != 200 || string(raw) != "the library's file" {
		t.Fatalf("restore: %d %q", code, raw)
	}
	_, kb := b.admin.do("GET", "/api/admin/kindle-backup", nil, false)
	if d := kb["devices"].([]any)[0].(map[string]any); d["files"] != 1.0 || d["library"] != 1.0 {
		t.Fatalf("the list of backups: %v", d)
	}
	res, err := b.admin.http.Get(b.base + "/api/admin/kindle-backup/zip?user=1&device=Reader&part=books")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw))); err != nil || len(z.File) != 1 || z.File[0].Name != "Books/Mara Ellison - The Glass Harbor.epub" {
		t.Fatalf("the ZIP has the library's book: %v %d bytes", err, len(raw))
	}

	// It counts as safe, so it may be deleted on the e-reader; a moved one keeps its note.
	b.call("POST", "device", []byte(`{"device":"Reader","books":[{"filename":"Mara Ellison - The Glass Harbor.epub","title":"The Glass Harbor","format":"epub","size":99}]}`))
	if res, out := b.admin.do("POST", "/api/admin/kindle-tasks", map[string]any{"device": "Reader", "kind": "delete_books",
		"filenames": []string{"Mara Ellison - The Glass Harbor.epub"}}, true); res.StatusCode != 200 {
		t.Fatalf("delete: %d %v", res.StatusCode, out)
	}
	b.call("POST", "kindle/moved", []byte(`{"device":"Reader","moves":[{"from":"/mnt/us/Books/Mara Ellison - The Glass Harbor.epub","to":"/mnt/us/Books/NovelCheck/harbor.epub"}]}`))
	if got := b.restores(); got["Books/NovelCheck/harbor.epub"] == 0 || len(got) != 2 {
		t.Fatalf("moved: %v", got)
	}

	// With its copies gone the server asks for the whole list.
	if out := b.check(map[string]any{"noted": 2}, nil); out.Again {
		t.Fatalf("nothing changed: %+v", out)
	}
	if err := os.RemoveAll(filepath.Join(b.data, "kindle-backup")); err != nil {
		t.Fatal(err)
	}
	if out := b.check(map[string]any{"noted": 2}, nil); !out.Again {
		t.Fatalf("the copies are gone: %+v", out)
	}
}

// A Calibre that takes books and makes EPUBs of them.
type fakeCalibreShelf struct {
	mu     sync.Mutex
	names  []string
	forced []string // added although it may have a book with that title
	made   []string
}

func (f *fakeCalibreShelf) serve(t *testing.T) string {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		raw, _ := io.ReadAll(r.Body)
		parts := strings.Split(r.URL.Path, "/")
		switch {
		case strings.HasPrefix(r.URL.Path, "/cdb/add-book/0/"):
			f.names = append(f.names, parts[5])
			if parts[4] == "y" {
				f.forced = append(f.forced, parts[5])
			}
			fmt.Fprintf(w, `{"book_id": %d}`, len(f.names))
		case r.URL.Path == "/ajax/library-info":
			io.WriteString(w, `{"library_map":{"books":"books"},"default_library":"books"}`)
		case r.URL.Path == "/cdb/cmd/list/0":
			titles := map[string]string{}
			for i, n := range f.names {
				titles[fmt.Sprint(i+1)] = strings.TrimSuffix(n, filepath.Ext(n))
			}
			b, _ := json.Marshal(map[string]any{"result": map[string]any{"data": map[string]any{"title": titles}}})
			w.Write(b)
		case strings.HasPrefix(r.URL.Path, "/conversion/start/"):
			f.made = append(f.made, f.names[parts[3][0]-'1']+" "+string(raw))
			io.WriteString(w, "7")
		case r.URL.Path == "/conversion/status/7":
			io.WriteString(w, `{"running":false,"ok":true}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func namedEpub(title, author string) []byte {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for name, text := range map[string]string{
		"META-INF/container.xml": `<container><rootfiles><rootfile full-path="b.opf"/></rootfiles></container>`,
		"b.opf":                  `<package xmlns:dc="x"><metadata><dc:title>` + title + `</dc:title><dc:creator>` + author + `</dc:creator></metadata></package>`,
	} {
		f, _ := z.Create(name)
		_, _ = f.Write([]byte(text))
	}
	_ = z.Close()
	return buf.Bytes()
}

// A backed-up book that the library doesn't have goes into Calibre, as EPUB; what could be a second copy, was there before, is
// protected or is no book waits or stays out.
func TestBackedUpBooksGoIntoCalibre(t *testing.T) {
	b := newBackupReader(t)
	b.have("The Glass Harbor", "epub", "x")
	before := b.have("Low Water", "epub", "x")
	shelf := &fakeCalibreShelf{}
	b.admin.do("PUT", "/api/admin/calibre/server", map[string]string{"url": shelf.serve(t)}, true)
	if out := b.check(nil, map[string]int{"documents/Low Water.epub": 9}); len(out.Send) != 0 {
		t.Fatalf("the library has it: %+v", out)
	}
	_ = b.st.LogCalibreRemovals("admin", "test", map[int]string{4: "Old Log"}, []int{4})
	_, _ = b.st.DB.Exec(`DELETE FROM books WHERE id = ?`, before)

	b.send("documents/Mara Ellison - The Iron Quay.mobi", fakeMobi(0))
	b.send("documents/scan-17.epub", namedEpub("The Glass Harbor", "Mara Ellison")) // the library has it, says the file itself
	b.send("documents/The Glass Harbor - Tomas Reed.epub", namedEpub("The Glass Harbor", "Tomas Reed"))
	b.send("documents/Low Water.epub", namedEpub("Low Water", "Mara Ellison"))
	b.send("documents/Old Log.epub", namedEpub("Old Log", "Mara Ellison"))
	b.send("documents/Locked.azw3", fakeMobi(2))
	b.send("documents/Manual.pdf", []byte("%PDF"))
	b.send("documents/The Far Shore.epub", namedEpub("The Far Shore", "Mara Ellison"))

	waiting := func() map[string]map[string]any {
		_, out := b.admin.do("GET", "/api/admin/kindle-unknown", nil, false)
		m := map[string]map[string]any{}
		for _, k := range out["books"].([]any) {
			k := k.(map[string]any)
			m[k["filename"].(string)] = k
		}
		return m
	}
	settled := func() (left map[string]map[string]any) {
		t.Helper()
		for range 200 {
			busy := false
			for _, k := range waiting() {
				busy = busy || k["adding"] != 0.0
			}
			if !busy {
				return waiting()
			}
			b.send("documents/The Far Shore.epub", namedEpub("The Far Shore", "Mara Ellison")) // each file that comes starts another look
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("still adding: %v", waiting())
		return nil
	}
	left := settled()
	for name, why := range map[string]string{"The Glass Harbor - Tomas Reed.epub": "“The Glass Harbor” by Mara Ellison", "Low Water.epub": "before", "Old Log.epub": "removed", "Locked.azw3": "protected"} {
		if got, _ := left[name]["why"].(string); left[name] == nil || !strings.Contains(got, why) {
			t.Errorf("%s: %v", name, left[name])
		}
	}
	if len(left) != 4 {
		t.Errorf("waiting: %v", left)
	}
	shelf.mu.Lock()
	names := slices.Compact(slices.Sorted(slices.Values(shelf.names)))
	if !slices.Equal(names, []string{"Mara Ellison - The Iron Quay.mobi", "The Far Shore.epub"}) || len(shelf.made) != 1 ||
		!strings.Contains(shelf.made[0], "Iron Quay.mobi") || !strings.Contains(shelf.made[0], `"output_fmt":"EPUB"`) {
		t.Errorf("Calibre got %v and made %v", shelf.names, shelf.made)
	}
	shelf.mu.Unlock()

	// A person can still choose one; what Calibre can't take only joins NovelCheck's own list. Switched off, nothing goes in.
	add := []any{left["Old Log.epub"]["id"], left["Locked.azw3"]["id"]}
	if _, out := b.admin.do("POST", "/api/admin/kindle-unknown", map[string]any{"add": add, "auto": false}, true); out["library"] != 1.0 || out["added"] != 1.0 {
		t.Fatalf("chosen: %v", out)
	}
	for i := 0; waiting()["Old Log.epub"] != nil; i++ {
		if i > 200 {
			t.Fatal("the chosen one never went in")
		}
		time.Sleep(20 * time.Millisecond)
	}
	shelf.mu.Lock()
	if !slices.Equal(shelf.forced, []string{"Old Log.epub"}) {
		t.Errorf("only what a person chose goes in whatever Calibre says: %q", shelf.forced)
	}
	shelf.mu.Unlock()
	b.send("documents/Night Ferry.epub", namedEpub("Night Ferry", "Mara Ellison"))
	if k := waiting()["Night Ferry.epub"]; k == nil || k["adding"] != 0.0 {
		t.Errorf("switched off: %v", k)
	}
}
