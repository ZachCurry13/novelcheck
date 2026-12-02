package store_test

import (
	"testing"
	"time"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
)

func TestFailingModels(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	for i := 0; i < 6; i++ {
		_ = st.RecordRun("flaky", i%2 == 0, time.Second, "unusable answer")
		_ = st.RecordRun("fine", true, 2*time.Second, "")
	}
	_ = st.RecordRun("rare", false, time.Second, "error") // too few tries to judge
	bad := st.FailingModels()
	if len(bad) != 1 || bad[0].Model != "flaky" || bad[0].Failed != 3 || bad[0].LastWhy != "unusable answer" {
		t.Fatalf("failing = %+v", bad)
	}
}
