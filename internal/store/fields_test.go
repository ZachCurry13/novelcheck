package store_test

import (
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
)

func TestCleanFieldValue(t *testing.T) {
	for _, c := range []struct {
		kind, in, want string
		bad            bool
	}{
		{"number", " 4.50 ", "4.5", false}, {"number", "four", "", true},
		{"yesno", "TRUE", "yes", false}, {"yesno", "maybe", "", true},
		{"date", "2026-12", "2026-12", false}, {"date", "Dec 2026", "", true},
		{"text", "  Grandma ", "Grandma", false}, {"text", "", "", false},
	} {
		got, err := store.CleanFieldValue(c.kind, c.in)
		if (err != nil) != c.bad || got != c.want {
			t.Errorf("%s %q: got %q, %v", c.kind, c.in, got, err)
		}
	}
}
