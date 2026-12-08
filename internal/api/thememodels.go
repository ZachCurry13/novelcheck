package api

import (
	"slices"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/store"
)

// themeModels tries Llama models last for themes: llama3.1:8b put 6 to 13 themes on every test book, many not there
// (war in Treasure Island), where qwen2.5:7b kept to what the book is about (measured with cmd/smarteval).
// shortcut: goes by the model's name; measure a model on the test books before moving it either way.
func themeModels(ais []store.AIConfig) []store.AIConfig {
	llama := func(m string) int {
		if strings.Contains(strings.ToLower(m), "llama") {
			return 1
		}
		return 0
	}
	out := slices.Clone(ais)
	for i := range out {
		out[i].Models = slices.Clone(out[i].Models)
		slices.SortStableFunc(out[i].Models, func(a, b string) int { return llama(a) - llama(b) })
	}
	return out
}
