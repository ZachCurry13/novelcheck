package api_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/api"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// One Kindle with KOReader's plugin and the Kindle app, and an Xteink beside it: each is told the newest place in a book and
// whether that is its own, and which books it has.
func TestWhatAReaderIsTold(t *testing.T) {
	lib := t.TempDir()
	srv, st := setupWith(t, func(s *api.Server) { s.Cfg.CalibreDir = lib })
	_ = st.SetSetting(store.KeyModuleKOReader, "true")
	admin := login(t, srv, "admin", "adminpass1")
	_, me := admin.do("GET", "/api/me/kosync", nil, false)
	u, _ := st.UserByName("admin")
	send := func(method, path string, body any) map[string]any {
		t.Helper()
		raw, _ := json.Marshal(body)
		req, _ := http.NewRequest(method, srv.URL+"/kosync"+path, strings.NewReader(string(raw)))
		req.Header.Set("x-auth-user", "admin")
		req.Header.Set("x-auth-key", me["code"].(string))
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		if res.StatusCode != 200 && res.StatusCode != 202 {
			t.Fatalf("%s %s: %d %v", method, path, res.StatusCode, out)
		}
		return out
	}
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	ids := map[string]int64{}
	for _, title := range []string{"The Iron Quay", "Winter at Fallow House", "Low Water", "The Quiet Harbor", "Night Ferry"} {
		file := filepath.Join(lib, title+".epub")
		_ = os.WriteFile(file, []byte(title), 0o644)
		id, _ := st.UpsertBook(title, "Mara Ellison", "", "")
		_ = st.AddCopy(cal, id, file, "epub", title)
		_ = st.Enqueue(u.ID, id)
		ids[title] = id
	}
	const plugin, app, xteink = "Sam Paperwhite", "Sam Paperwhite (Amazon reader)", "Sam's Xteink"
	today, now := time.Now().Format("2006-01-02"), time.Now().Unix()
	quay, winter, water, quiet, ferry := "The Iron Quay", "Winter at Fallow House", "Low Water", "The Quiet Harbor", "Night Ferry"
	book := func(title, format string, more map[string]any) map[string]any {
		b := map[string]any{"filename": title + "." + format, "title": title, "author": "Mara Ellison", "format": format, "size": 1}
		for k, v := range more {
			b[k] = v
		}
		return b
	}
	send("POST", "/plugin/device", map[string]any{"device": plugin, "plugin_version": "1.83.0", "signs_as": "KindlePaperWhite5",
		"books": []any{book(quay, "epub", map[string]any{"md5": "aa11"})}})
	send("POST", "/plugin/device", map[string]any{"device": app, "plugin_version": "app 1.36.0", "books": []any{
		book(water, "azw3", map[string]any{"percent": 0.3, "opened_at": now - 7200, "md5": "bb22"}), book(quiet, "cloud", nil)}})
	send("POST", "/plugin/device", map[string]any{"device": xteink, "plugin_version": "xteink 1.3.0", "books": []any{
		book(winter, "epub", map[string]any{"percent": 0.12, "opened_on": today, "md5": "cc33"})}})
	send("PUT", "/syncs/progress", map[string]any{"document": "aa11", "progress": "/body/DocFragment[3]/body/p[1]/text().0", "percentage": 0.46,
		"device": "KindlePaperWhite5", "device_id": "K1"})

	told := func(device string) map[string]string {
		t.Helper()
		out := map[string]string{}
		for _, b := range send("GET", "/plugin/up-next?after=1&device="+url.QueryEscape(device), nil)["books"].([]any) {
			b := b.(map[string]any)
			line := ""
			if p, ok := b["there"].(map[string]any); ok {
				line = fmt.Sprintf("%v%% on %v, here: %v", p["percent"], p["device"], p["here"] == true)
			}
			if b["on_device"] == true {
				line += " [has it]"
			}
			out[b["title"].(string)] = line
		}
		return out
	}
	onXteink := "12% on Sam's Xteink, here: false"
	for device, want := range map[string]map[string]string{
		plugin:       {quay: "46% on Sam Paperwhite, here: true [has it]", winter: onXteink, water: "30% on Kindle, here: true"},
		app:          {quay: "46% on Sam Paperwhite, here: true [has it]", winter: onXteink, water: "30% on Kindle, here: true [has it]"},
		xteink:       {quay: "46% on Sam Paperwhite, here: false", winter: " [has it]", water: "30% on Kindle, here: false"},
		"A new one":  {quay: "46% on Sam Paperwhite, here: false", winter: "", water: "30% on Kindle, here: false"},
		"Kindle app": {quiet: "", ferry: ""},
	} {
		got := told(device)
		for title, line := range want {
			if got[title] != line {
				t.Errorf("%s about %s: got %q, want %q", device, title, got[title], line)
			}
		}
		if got[quiet] != "" || got[ferry] != "" { // one is only in the Amazon account
			t.Errorf("%s: %q and %q are on no reader", device, got[quiet], got[ferry])
		}
	}
	info := send("GET", "/plugin/info/"+itoa(ids[quay])+"?device="+url.QueryEscape(app), nil)
	if there, _ := info["there"].(map[string]any); info["on_device"] != true || info["filename"] != quay+".epub" || there["here"] != true || there["at"].(float64) < float64(now) {
		t.Errorf("a book's page: %v", info)
	}
	_, _ = st.DB.Exec(`UPDATE books SET series = 'Tidewater', series_index = 2 WHERE id = ?`, ids[quay])
	_, _ = st.DB.Exec(`UPDATE queue_items SET status = 'reading' WHERE book_id = ?`, ids[quay])
	series := send("GET", "/plugin/series/"+itoa(ids[quay])+"?device="+url.QueryEscape(app), nil)["books"].([]any)
	if there, _ := series[0].(map[string]any)["there"].(map[string]any); there["percent"] != 46.0 {
		t.Errorf("a book being read in its series: %v", series)
	}

	// A second Kindle of that model: whose place it is can't be told from the name alone.
	send("POST", "/plugin/device", map[string]any{"device": "Second Kindle", "plugin_version": "1.83.0", "signs_as": "KindlePaperWhite5", "books": []any{}})
	if got := told(plugin)[quay]; got != "46% on KindlePaperWhite5, here: false [has it]" {
		t.Errorf("two of the same model: %q", got)
	}
}
