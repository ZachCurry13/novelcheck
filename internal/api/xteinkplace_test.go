package api_test

import (
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/store"
	xteinkapp "github.com/zachcurry13/novelcheck/xteink-app"
)

// Someone who is further in a book on their Kindle is told so on the Xteink, whose app can't turn to a page.
func TestXteinkFurtherElsewhere(t *testing.T) {
	x := newXteink(t)
	u, _ := x.st.UserByName("admin")
	at := time.Now().Unix() - 86400
	for i, p := range []struct {
		title, device string
		percent       float64
	}{{"The Quiet Harbor", "Sam's Kindle", 0.71}, {"The Quiet Harbor", "GanCao", 0.8}, {"The Lantern Keeper", "Sam's Kindle", 0.584}, {"A Paper Moon", "Sam's Kindle", 0.99}} {
		doc := "0123456789abcdef0123456789abcde" + string(rune('0'+i))
		x.st.SetDocBook(doc, x.ids[p.title])
		if err := x.st.SaveKosync(u.ID, store.KosyncProgress{Document: doc, Percentage: p.percent, Device: p.device, DeviceID: p.device, Timestamp: at + int64(i)}); err != nil {
			t.Fatal(err)
		}
	}
	code, _ := x.st.KosyncCode(u.ID, false)
	x.source(xteinkapp.NewSignIn(x.srv.URL, "admin", code, "Sam's Xteink"))
	x.run("elsewhere.lua")
}
