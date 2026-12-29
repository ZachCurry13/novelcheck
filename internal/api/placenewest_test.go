package api_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/api"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// twoReaders is a server with one book that a Kindle with KOReader and an Xteink hold too. step is one sync: "x 0.194" is the
// Xteink saying where it is, "x? 0.194" the place it must be given when it asks ("x?1" by the other address it knows), "k" the Kindle, "k'" the Kindle with another
// name for that page, and "k*" the page at 0.3 after its letters were made larger. An hour passes after each.
func twoReaders(t *testing.T) (st *store.Store, me *store.User, book int64, doc string, step func(string)) {
	t.Helper()
	lib := t.TempDir()
	srv, st := setupWith(t, func(s *api.Server) { s.Cfg.CalibreDir = lib })
	_, code := login(t, srv, "admin", "adminpass1").do("GET", "/api/me/kosync", nil, false)
	me, _ = st.UserByName("admin")
	cal, _ := st.EnsureCatalog(store.CalibreCatalogName, "calibre")
	file := filepath.Join(lib, "The Quiet Harbor.epub")
	doc = tenChapters(t, file, "the one file", "p")
	book, _ = st.UpsertBook("The Quiet Harbor", "Mara Ellison", "", "")
	_ = st.AddCopy(cal, book, file, "epub", "1")
	st.MarkFingerprint(store.SyncFile{BookID: book, Path: file}, doc)
	return st, me, book, doc, func(what string) {
		t.Helper()
		var who string
		var pct float64
		_, _ = fmt.Sscanf(what, "%s %f", &who, &pct)
		method, path, body, agent := "GET", "/syncs/progress/"+doc, "", "lua-Spore"
		p := map[string]any{"document": doc, "progress": placeAt(pct), "percentage": pct, "device": "KindlePaperWhite5", "device_id": "K1"}
		if who[0] == 'x' {
			agent, p["device"], p["device_id"] = "ESP32 HTTP Client/1.0", "GanCao", ""
		}
		switch who[1:] {
		case "'":
			p["progress"] = placeAt(pct) + "0"
		case "*":
			p["progress"] = placeAt(0.3)
		}
		if !strings.Contains(who, "?") {
			raw, _ := json.Marshal(p)
			method, path, body = "PUT", "/syncs/progress", string(raw)
		} else if who == "x?1" {
			path = "/api/v1/progress/" + doc
		}
		req, _ := http.NewRequest(method, srv.URL+"/kosync"+path, strings.NewReader(body))
		req.Header.Set("x-auth-user", "admin")
		req.Header.Set("x-auth-key", code["code"].(string))
		req.Header.Set("User-Agent", agent)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		out := map[string]any{}
		_ = json.NewDecoder(res.Body).Decode(&out)
		if list, _ := out["devices"].([]any); len(list) > 0 {
			out = list[0].(map[string]any)
		}
		if method == "GET" && out["percentage"] != pct {
			t.Fatalf("%q: given %v", what, out)
		}
		for _, q := range []string{"kosync_progress SET updated_at = updated_at", "reader_places SET at = at", "place_asks SET at = at", "reading_marks SET at = at"} {
			if _, err := st.DB.Exec(`UPDATE ` + q + ` - 3600`); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// placeAt is KOReader's name for a place in a file of tenChapters.
func placeAt(pct float64) string {
	at := int(pct*1000 + 0.5)
	return fmt.Sprintf("/body/DocFragment[%d]/body/p[%d]/text().%d", at/100+1, at/10%10+1, at%10*14)
}

// KOReader sends what it saved while offline, and what it said before, without saying that it is old. Such a place never takes
// the other reader back; somebody who reads on there, or goes back on purpose, does.
func TestOldPlaceNeverWins(t *testing.T) {
	for name, steps := range map[string]string{
		"an old place comes in before the question": "k 0.158, x? 0.158, x 0.158, x 0.194, k 0.162, k? 0.194, x? 0.194, k 0.194, k 0.21, x? 0.21",
		"the same place again":                      "k 0.162, x? 0.162, x 0.194, k 0.162, k 0.162, x? 0.194",
		"a few pages at the old place":              "k 0.162, x? 0.162, x 0.194, k? 0.194, k 0.162, k 0.17, x? 0.194, k 0.178, x? 0.194",
		"read on there after all":                   "k 0.162, x? 0.162, x 0.194, k? 0.194, k 0.17, k 0.183, x? 0.183, x 0.183, x 0.19, k? 0.19",
		"a longer read offline, before that":        "k 0.1, x 0.194, k 0.15, k 0.17, x? 0.194, k? 0.194, k 0.172, x? 0.194",
		"back on purpose, at the newest place":      "x 0.194, x 0.12, k? 0.12",
		"back on purpose, after following":          "x 0.194, k? 0.194, k 0.192, k 0.12, x? 0.12",
		"a new copy that was only opened":           "x 0.194, k 0.001, x? 0.194, k? 0.194, k 0.001, x? 0.194, k 0.193, k 0.15, x? 0.15",
		"a look at the map":                         "x 0.194, k 0.1, k? 0.194, k 0.004, x? 0.194, k? 0.194",
		"told of an older one only":                 "x 0.194, k? 0.194, x 0.4, k 0.25, x? 0.4",
		"told by the other address":                 "k 0.3, x?1 0.3, x 0.12, x 0.15, k? 0.15",
		"a page back":                               "x 0.194, k? 0.194, k 0.192, x? 0.192",
		"a little behind, before the question":      "x 0.194, k 0.19, x? 0.194",
		"told, and the same sent twice there":       "x 0.3, k? 0.3, x 0.3, k 0.298, k 0.2, x? 0.2",
		"an old place further on":                   "k 0.3, x? 0.3, x 0.12, x 0.15, k 0.3, k* 0.304, k' 0.304, x? 0.15",
		"only the other one was told":               "x 0.1, k 0.3, k? 0.3, x 0.12, x 0.15, k? 0.3",
		"finished there, an old place from here":    "k 0.1, x 0.99, k 0.15, x? 0.99",
		"finished there, read again here":           "x 0.3, k 0.1, x 0.99, k? 0.99, k 0.005, k? 0.005, k 0.03, x? 0.03",
	} {
		t.Run(name, func(t *testing.T) {
			st, me, book, doc, step := twoReaders(t)
			for _, one := range strings.Split(steps, ", ") {
				step(one)
			}
			// NovelCheck shows the place the last one was given, also when KOReader's statistics say the book was opened just now.
			_, _ = st.SaveKOReaderBooks(me.ID, []store.KOReaderBook{{Title: "The Quiet Harbor", MD5: doc, Percent: 0.025, LastOpen: time.Now().Unix()}})
			var want float64
			_, _ = fmt.Sscanf(steps[strings.LastIndex(steps, " ")+1:], "%f", &want)
			if got := st.ReadingProgress(me.ID)[book].Percent; got != want {
				t.Errorf("shown at %v, want %v", got, want)
			}
		})
	}
}

// What the readers said before NovelCheck remembered each of them: the first old place after the update doesn't win either, nor
// does it count as reading.
func TestOldPlaceAfterTheUpdate(t *testing.T) {
	st, me, book, doc, step := twoReaders(t)
	_ = st.SaveKosync(me.ID, store.KosyncProgress{Document: doc, Progress: placeAt(0.194), Percentage: 0.194, Device: "GanCao", Timestamp: time.Now().Unix() - 7200})
	step("k 0.162")
	step("x? 0.194")
	if marks, _ := st.ReadingMarks(me.ID, 0, time.Now().Unix()); len(marks) != 0 {
		t.Errorf("an old place as reading: %+v", marks)
	}
	if at, device := st.LastKosync(me.ID); device != "KindlePaperWhite5" || at == 0 { // Profile: the sync works
		t.Errorf("last heard from %q at %d", device, at)
	}
	step("k? 0.194")
	step("k 0.2")
	if marks, _ := st.ReadingMarks(me.ID, 0, time.Now().Unix()); len(marks) != 1 || marks[0].BookID != book {
		t.Errorf("reading: %+v", marks)
	}
}

// Another copy of the book on the Kindle keeps its place without passing it on, and NovelCheck's own reader follows the same rule.
func TestOldPlaceInAnotherCopy(t *testing.T) {
	st, me, book, doc, step := twoReaders(t)
	step("x 0.194")
	other := store.KosyncProgress{Document: "0123456789abcdef0123456789abcdef", Progress: placeAt(0.1), Percentage: 0.1, Device: "KindlePaperWhite5", DeviceID: "K1", Timestamp: time.Now().Unix()}
	st.SetDocBook(other.Document, book)
	if n, taken, err := st.TakePlace(me.ID, book, other, false); err != nil || taken || n.Percentage != 0.194 {
		t.Fatalf("a second copy: %v %v %v", n, taken, err)
	}
	if p, ok := st.Kosync(me.ID, other.Document); !ok || p.Percentage != 0.1 {
		t.Fatalf("its own place: %v", p)
	}
	third := other
	third.DeviceID, third.Progress, third.Percentage = "K2", placeAt(0.05), 0.05
	if _, taken, err := st.TakePlace(me.ID, book, third, false); err != nil || taken {
		t.Fatalf("a third reader with that copy: %v %v", taken, err)
	}
	if p, _ := st.Kosync(me.ID, other.Document); p.Percentage != 0.1 || p.DeviceID != "K1" {
		t.Errorf("one reader's place under another one's name: %+v", p)
	}
	step("x? 0.194")
	web := store.KosyncProgress{Document: doc, Progress: placeAt(0.25), Percentage: 0.25, Device: "NovelCheck reader", DeviceID: store.ReaderDeviceID, Timestamp: time.Now().Unix() - 90000}
	if _, taken, _ := st.TakePlace(me.ID, book, web, false); taken {
		t.Error("read offline the day before")
	}
	web.Progress, web.Percentage, web.Timestamp = placeAt(0.171), 0.171, time.Now().Unix()
	if _, taken, _ := st.TakePlace(me.ID, book, web, false); !taken {
		t.Error("read on in NovelCheck's reader")
	}
	step("x? 0.171")
}
