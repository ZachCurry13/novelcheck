package llm

import (
	"strings"
	"testing"
)

// What a file calls itself is only passed on when it has no title page: a small AI follows it, wrong as it may be.
func TestIdentifyUserLabel(t *testing.T) {
	for page, told := range map[string]bool{"LOW WATER\nMara Ellison": false, " \n": true} {
		if got := IdentifyUser("The Far Shore", "Tomas Reed", "", page, "All rights reserved.", "The boat came in."); strings.Contains(got, "The Far Shore") != told {
			t.Errorf("title page %q: %s", page, got)
		}
	}
}
