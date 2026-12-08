package facts

import "testing"

func TestThemeSteps(t *testing.T) {
	if n := len(Sample(60)); n != ThemeSamples {
		t.Fatalf("a long book: %d passages", n)
	}
	if got := Sample(3); len(got) != 3 || !got[0] || !got[2] {
		t.Fatalf("a short book is looked at whole: %v", got)
	}
	if _, err := ParseAsk(`{"winter": true}`); err == nil {
		t.Fatal("an answer that skipped nearly every theme is no answer")
	}
	got, err := ParseCheck(`{"winter": "main", "magic": "Minor", "sea": "no", "space": "main"}`, []string{"winter", "magic", "sea"})
	if err != nil || len(got) != 2 || got[0] != "winter" || got[1] != "magic~" {
		t.Fatalf("kept %v %v (only what was asked, main or minor)", got, err)
	}
}
