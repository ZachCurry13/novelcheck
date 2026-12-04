package analyzer

import (
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
)

func TestVisionOrderTriesCloudFirst(t *testing.T) {
	ais := []store.AIConfig{
		{Name: "home", BaseURL: "http://192.168.1.20:11434"},
		{Name: "cloud", BaseURL: "https://generativelanguage.googleapis.com/v1beta/openai"},
		{Name: "also home", BaseURL: "http://127.0.0.1:11434"},
	}
	got := visionOrder(ais)
	if len(got) != 3 || got[0].Name != "cloud" || got[1].Name != "home" || got[2].Name != "also home" {
		t.Fatalf("order: %+v", got)
	}
}

// A cover photo goes to the local photo model first (the default), or to the online AI first when the owner asked for speed.
func TestCoverAttemptsOnlineFirstSetting(t *testing.T) {
	d, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	st := store.New(d)
	_ = st.SetSetting(store.KeyLLMBaseURL, "https://api.example.com/v1")
	_ = st.SetSetting(store.KeyLLMModel, "gemini-flash")
	_ = st.SetSetting(store.KeyBackupEnabled, "true")
	_ = st.SetSetting(store.KeyBackupBaseURL, "http://127.0.0.1:11434/v1")
	_ = st.SetSetting(store.KeyBackupModel, "llama3.2")
	_ = st.SetSetting(store.KeyVisionModel, "gemma3:4b")
	w := New(st)

	first := func() string {
		a := w.coverAttempts()
		return a[0].Name + ":" + a[0].Models[0]
	}
	if got := first(); got != "backup:gemma3:4b" {
		t.Fatalf("local photo model first by default, got %s", got)
	}
	_ = st.SetSetting(store.KeyPhotoOnline, "true")
	if got := first(); got != "main:gemini-flash" {
		t.Fatalf("online AI first when asked, got %s", got)
	}
	n := 0
	for _, a := range w.coverAttempts() {
		if a.Name == "backup" && a.Models[0] == "gemma3:4b" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("the local photo model is still the backup (once), found %d", n)
	}
}
