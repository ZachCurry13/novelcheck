package store

import "testing"

func TestAgentLabel(t *testing.T) {
	for in, want := range map[string]string{"Gemini": "Gemini (AI app)", "": "AI app", "  ": "AI app", "<script>": "script (AI app)",
		"ChatGPT 5.1+": "ChatGPT 5.1+ (AI app)", "A very long name that goes on and on": "A very long name that go (AI app)"} {
		if got := AgentLabel(in); got != want {
			t.Errorf("AgentLabel(%q) = %q, want %q", in, got, want)
		}
	}
}
