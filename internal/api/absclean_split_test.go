package api

import "testing"

func TestSplitDashTitle(t *testing.T) {
	for in, want := range map[string][2]string{
		"A Wrinkle in Time - Madelein L'Engle - 1962": {"A Wrinkle in Time", "Madelein L'Engle"},
		"Flowers for Algernon - Daniel Keyes":         {"Flowers for Algernon", "Daniel Keyes"},
	} {
		if title, author, ok := splitDashTitle(in); !ok || title != want[0] || author != want[1] {
			t.Errorf("%q -> %q %q %v", in, title, author, ok)
		}
	}
	for _, in := range []string{"Prologue - Roont", "Just a Title", "A - B - C", "Mission - Impossible 2"} {
		if _, _, ok := splitDashTitle(in); ok {
			t.Errorf("%q should not be split", in)
		}
	}
}
