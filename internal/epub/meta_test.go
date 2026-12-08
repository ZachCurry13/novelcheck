package epub

import "testing"

func TestMainTitleIsNotTheSubtitle(t *testing.T) {
	titles := []opfTitle{{ID: "sub", Text: "A Novel"}, {ID: "main", Text: " Emma "}}
	metas := []opfRefine{{Refines: "#sub", Property: "title-type", Value: "subtitle"}, {Refines: "#main", Property: "title-type", Value: "main"}}
	if got := mainTitle(titles, metas); got != "Emma" {
		t.Fatalf("marked main title: got %q", got)
	}
	if got := mainTitle(titles, nil); got != "A Novel" {
		t.Fatalf("nothing marked: the first title, got %q", got)
	}
}
