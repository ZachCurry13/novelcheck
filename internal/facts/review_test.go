package facts

import (
	"slices"
	"strings"
	"testing"
)

func TestVoteTwoOfThree(t *testing.T) {
	shares := map[string]float64{"winter": 0.9, "magic": 0.6, "sea": 0.3, "war": 0.1}
	won := Vote(shares, []string{"winter", "war", "family"}, []string{"sea", "war", "family", "space"})
	if !slices.Equal(slices.Sorted(slices.Values(won)), []string{"family", "sea", "war", "winter"}) {
		t.Fatalf("won %v", won)
	}
	if shares["winter"] != 0.9 || shares["family"] != About || shares["war"] != About || Level("magic", shares["magic"]) == "about" || shares["space"] != 0 {
		t.Fatalf("shares %v", shares)
	}
}

func TestReviewUser(t *testing.T) {
	if got := ReviewUser([]string{"War stories"}, nil, nil); !strings.HasPrefix(got, "Library subjects: War stories\n\nThemes:\n") {
		t.Fatalf("subjects alone: %q", got[:80])
	}
	got := ReviewUser(nil, []string{"A ship sinks."}, map[string]float64{"winter": 0.2, "sea": 0.8, "war": 0.01})
	if !strings.Contains(got, "- A ship sinks.") || !strings.Contains(got, "Themes seen in passages: sea 80%, winter 20%\n") {
		t.Fatalf("with notes: %s", got)
	}
}
