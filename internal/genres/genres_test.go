package genres

import (
	"reflect"
	"testing"
)

func TestFromTags(t *testing.T) {
	cases := []struct {
		tags []string
		keys []string
		kind string
	}{
		{[]string{"Fiction", "Fantasy", "Romance"}, []string{"fantasy", "romance"}, "fiction"},
		{[]string{"Nonfiction", "History", "Biography"}, []string{"biography", "history"}, "nonfiction"},
		{[]string{"Science Fiction", "Alternate History"}, []string{"scifi"}, "fiction"},
		{[]string{"True Crime"}, []string{"truecrime"}, "nonfiction"},
		{[]string{"Young Adult", "Dystopian"}, []string{"scifi", "ya"}, "fiction"},
		{[]string{"Christian Fiction"}, []string{"religion"}, "fiction"},
		{[]string{"Poetry", "Universe"}, []string{"poetry"}, ""},
		{[]string{"Fiction / Mystery & Detective / Cozy"}, []string{"mystery"}, "fiction"},
		{[]string{"Cooking", "Baking"}, []string{"cooking"}, "nonfiction"},
		{[]string{"Dragons", "Magic"}, []string{"fantasy"}, "fiction"},
		{[]string{"Epub", "Calibre", "To read"}, nil, ""},
		{nil, nil, ""},
	}
	for _, c := range cases {
		keys, kind := FromTags(c.tags)
		if !reflect.DeepEqual(keys, c.keys) || kind != c.kind {
			t.Errorf("FromTags(%q) = %v %q, want %v %q", c.tags, keys, kind, c.keys, c.kind)
		}
	}
}

// A site's tags come most used first: the categories keep that order, and the odd ones from a reader or two at the end don't count.
func TestFromReaders(t *testing.T) {
	tags := []string{"Fiction", "science-fiction", "Fantasy", "Classics", "Space Opera", "Adult", "Adventure", "Young Adult", "Romance", "Cookbooks", "Nonfiction"}
	if keys, kind := FromReaders(tags); !reflect.DeepEqual(keys, []string{"scifi", "fantasy", "classics", "adventure", "ya"}) || kind != "fiction" {
		t.Errorf("readers' genres: %q %q", keys, kind)
	}
	for tag, want := range map[string]string{"Self Help": "selfhelp", "Sci Fi": "scifi", "Women’s Fiction": "literary", "Chick-Lit": "literary",
		"young-adult": "ya", "Rom Com": "romance", "True-Crime": "truecrime", "Post Apocalyptic": "scifi"} {
		if keys, _ := FromReaders([]string{tag}); !reflect.DeepEqual(keys, []string{want}) {
			t.Errorf("%q is %q, want %q", tag, keys, want)
		}
	}
	if keys, _ := FromReaders([]string{"Romantasy"}); !reflect.DeepEqual(keys, []string{"fantasy", "romance"}) {
		t.Errorf("romantasy: %q", keys)
	}
	if got := Merge([]string{"a", "b", "c", "d"}, []string{"b", "e", "f", "g"}); !reflect.DeepEqual(got, []string{"a", "b", "c", "d", "e", "f"}) {
		t.Errorf("merged: %q", got)
	}
}

func TestJoinSplit(t *testing.T) {
	if Join(nil) != "" || Join([]string{"a", "b"}) != ",a,b," || !reflect.DeepEqual(Split(",a,b,"), []string{"a", "b"}) || Split("") != nil {
		t.Fatal("join/split")
	}
	if !Valid("fantasy") || Valid("nope") || Label("ya") != "Young Adult" {
		t.Fatal("lookups")
	}
}
