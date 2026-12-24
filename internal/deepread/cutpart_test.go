package deepread

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// A router with attack protection can cut the connection over a sentence in a part and then keep the Deep Scan machine out
// of reach for a while, which looks like the machine being switched off. The scan waits for the machine twice; the third
// time at the same part it ends with an error that names the part, instead of going back in line forever.
func TestScanEndsWhenOnePartKeepsCuttingTheConnection(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	calibreDir := t.TempDir()
	cat, _ := st.EnsureCatalog("Calibre Main", "calibre")
	id, _ := st.UpsertBook("Mixed Book", "Author", "", "")
	_ = st.AddCopy(cat, id, writeBook(t, calibreDir), "epub", "5")
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	_ = l.Close()
	_ = st.SetSettings(map[string]string{store.KeyDeepEnabled: "true", store.KeyDeepBaseURL: "http://" + addr + "/v1", store.KeyDeepModels: "big-model"})
	r := New(st, calibreDir)
	if n, _ := r.Queue([]int64{id}, "admin", "admin"); n != 1 {
		t.Fatal("not queued")
	}
	next, _ := st.NextDeepRead()
	for try := 1; try <= partTries; try++ {
		l, err := net.Listen("tcp", addr)
		if err != nil {
			t.Fatal(err)
		}
		go func() { // takes one question, cuts the connection and is gone
			c, err := l.Accept()
			if err != nil {
				return
			}
			_, _ = c.Read(make([]byte, 1024))
			_ = l.Close()
			_ = c.(*net.TCPConn).SetLinger(0)
			_ = c.Close()
		}()
		err = r.scan(context.Background(), next)
		_ = l.Close()
		if last := try == partTries; err == nil || errors.Is(err, errMachineAway) == last {
			t.Fatalf("try %d: %v", try, err)
		}
		_ = st.RequeueDeepRead(next.ID) // as Run does
	}
	if !strings.Contains(r.scan(context.Background(), next).Error(), errMachineAway.Error()) {
		t.Fatal("started again by hand, it waits for the machine as before")
	}
}
