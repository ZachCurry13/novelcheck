package store_test

import (
	"fmt"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/db"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// addLikeShelf does what the paper-shelf handler does after a book is read: match it to a book we know, else make it, then put it on the shelf.
func addLikeShelf(t *testing.T, st *store.Store, shelf int64, title, author, isbn string) (int64, bool) {
	t.Helper()
	id := st.MatchBook(title, author)
	if id == 0 {
		var err error
		if id, err = st.UpsertBook(title, author, isbn, ""); err != nil {
			t.Fatal(err)
		}
	}
	added, err := st.AddToShelf(shelf, id)
	if err != nil {
		t.Fatal(err)
	}
	return id, added
}

// Two people adding the same paper book, read in different ways, must end up with one book on the shelf.
func TestShelfTakesTheSameBookOnce(t *testing.T) {
	conn, err := db.OpenDSN(fmt.Sprintf("file:%s?mode=memory&cache=shared&_pragma=foreign_keys(1)", t.Name()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	st := store.New(conn)
	shelf, err := st.CreateShelf("Living Room Shelf")
	if err != nil {
		t.Fatal(err)
	}
	other, err := st.CreateShelf("Bedroom Shelf")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ name, t1, a1, t2, a2 string }{
		{"same reading", "Fourth Wing", "Rebecca Yarros", "Fourth Wing", "Rebecca Yarros"},
		{"case and punctuation", "It Ends with Us", "Colleen Hoover", "it ends with us!", "colleen hoover"},
		{"initials spaced differently", "Harry Potter and the Chamber of Secrets", "J. K. Rowling", "Harry Potter and the Chamber of Secrets", "J.K. Rowling"},
		{"author written last name first", "Gone Girl", "Gillian Flynn", "Gone Girl", "Flynn, Gillian"},
		{"subtitle added", "The Fulfillment of All Desire", "Ralph Martin", "The Fulfillment of All Desire: A Guidebook to God", "Ralph Martin"},
		{"photo read no author", "Dune", "Frank Herbert", "Dune", ""},
		{"first read had no author", "Circe", "", "Circe", "Madeline Miller"},
		{"series in the title", "Iron Flame", "Rebecca Yarros", "Iron Flame (The Empyrean #2)", "Rebecca Yarros"},
		{"leading The", "The Hobbit", "J. R. R. Tolkien", "Hobbit", "J. R. R. Tolkien"},
	}
	for _, c := range cases {
		id1, add1 := addLikeShelf(t, st, shelf, c.t1, c.a1, "")
		id2, add2 := addLikeShelf(t, st, shelf, c.t2, c.a2, "")
		if id1 == id2 && !add1 || id1 == id2 && add2 {
			t.Errorf("%s: same book id %d but added %v then %v", c.name, id1, add1, add2)
		}
		if id1 != id2 {
			t.Errorf("%s: TWO BOOKS (%q by %q, then %q by %q)", c.name, c.t1, c.a1, c.t2, c.a2)
		}
	}
	// The same book on another shelf is the same book, one copy per shelf.
	id1, _ := addLikeShelf(t, st, shelf, "Verity", "Colleen Hoover", "")
	id2, added := addLikeShelf(t, st, other, "Verity", "Colleen Hoover", "")
	if id1 != id2 || !added {
		t.Errorf("second shelf: ids %d %d, added %v", id1, id2, added)
	}
	// The same barcode under a different title is the same book.
	first, _ := addLikeShelf(t, st, shelf, "Where the Crawdads Sing", "Delia Owens", "9780735219090")
	if got := st.BookByISBN("9780735219090"); got != first {
		t.Errorf("BookByISBN = %d, want %d", got, first)
	}
	if st.BookByISBN("") != 0 || st.BookByISBN("9780000000002") != 0 {
		t.Errorf("an empty or unknown ISBN must match nothing")
	}
}
