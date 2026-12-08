package api

import (
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// Books are read by the Deep Scan machine alone when there is one, never by the server's small backup model.
func TestBooksAreReadByTheDeepScanMachine(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	for k, v := range map[string]string{store.KeyLLMBaseURL: "https://api.example.com/v1", store.KeyLLMModel: "cloud",
		store.KeyBackupEnabled: "true", store.KeyBackupBaseURL: "http://127.0.0.1:11434/v1", store.KeyBackupModel: "small:3b"} {
		_ = st.SetSetting(k, v)
	}
	s := &Server{Store: st}
	if got := s.localAIs(); len(got) != 1 || got[0].Models[0] != "small:3b" {
		t.Fatalf("without a Deep Scan machine, the local AI (never the online one): %+v", got)
	}
	_ = st.SetSetting(store.KeyDeepEnabled, "true")
	_ = st.SetSetting(store.KeyDeepBaseURL, "http://192.168.1.50:11434/v1")
	_ = st.SetSetting(store.KeyDeepModels, "big:8b")
	if got := s.localAIs(); len(got) != 1 || got[0].Models[0] != "big:8b" {
		t.Fatalf("only the Deep Scan machine: %+v", got)
	}
}
