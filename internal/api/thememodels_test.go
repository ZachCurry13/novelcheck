package api

import (
	"slices"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
)

func TestThemesTryLlamaLast(t *testing.T) {
	ais := []store.AIConfig{{Models: []string{"llama3.1:8b", "qwen2.5:7b"}}}
	if got := themeModels(ais)[0].Models; !slices.Equal(got, []string{"qwen2.5:7b", "llama3.1:8b"}) {
		t.Fatalf("themes: %v", got)
	}
	if ais[0].Models[0] != "llama3.1:8b" {
		t.Fatal("the Deep Scan's own order was changed")
	}
}
