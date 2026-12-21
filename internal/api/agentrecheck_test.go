package api

import "testing"

func TestRecheckSuggested(t *testing.T) {
	for _, c := range []struct {
		model, conf string
		want        bool
	}{
		{"deep: qwen2.5:7b", "", true}, {"deep: llama3.1:8b", "", true}, {"deep: qwen3:14b", "", true},
		{"deep: gpt-oss:20b", "", false}, {"deep: Gemini (AI app)", "", false}, {"deep: agent", "", false},
		{"deep: claude-sonnet", "", false}, {"deep: gpt-oss:20b", "low", true}, {"deep: llama3.1:70b", "medium", true},
	} {
		if got := recheckSuggested(c.model, c.conf); got != c.want {
			t.Errorf("recheckSuggested(%q, %q) = %v, want %v", c.model, c.conf, got, c.want)
		}
	}
}
