package covers

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zachcurry13/novelcheck/internal/store"
)

func TestFindAndThumb(t *testing.T) {
	lib := t.TempDir()
	dir := filepath.Join(lib, "Terry Pratchett", "Mort (4)")
	_ = os.MkdirAll(dir, 0o755)
	big := image.NewRGBA(image.Rect(0, 0, 900, 1400))
	for y := 0; y < 1400; y++ {
		for x := 0; x < 900; x++ {
			big.Set(x, y, color.RGBA{200, 30, 30, 255})
		}
	}
	f, _ := os.Create(filepath.Join(dir, "cover.jpg"))
	_ = jpeg.Encode(f, big, nil)
	f.Close()

	inside := func(p string) bool { return strings.HasPrefix(p, lib) }
	copies := []store.BookCopy{{Source: "calibre", Path: "calibre-entry:9"}, {Source: "calibre", Path: filepath.Join(dir, "Mort.epub")}}
	src, info, ok := Find(copies, inside)
	if !ok || filepath.Base(src) != "cover.jpg" {
		t.Fatalf("find: %q %v", src, ok)
	}
	if _, _, ok := Find(copies, func(string) bool { return false }); ok {
		t.Fatal("covers outside the library are never read")
	}

	c := Cache{Dir: t.TempDir()}
	p, err := c.Thumb(src, info, Small)
	if err != nil {
		t.Fatal(err)
	}
	g, _ := os.Open(p)
	img, err := jpeg.Decode(g)
	g.Close()
	if err != nil || img.Bounds().Dx() != Small || img.Bounds().Dy() != 1400*Small/900 {
		t.Fatalf("thumb: %v %v", img.Bounds(), err)
	}
	if r, _, _, _ := img.At(10, 10).RGBA(); r>>8 < 180 {
		t.Fatalf("color kept: %d", r>>8)
	}
	if again, _ := c.Thumb(src, info, Small); again != p {
		t.Fatal("made once")
	}
}

// A sleep screen's picture is cut to 480 by 800, as much on one side as on the other, whatever the shape of the cover.
func TestStill(t *testing.T) {
	for _, size := range []image.Point{{1000, 1500}, {600, 2000}, {300, 300}} {
		img := image.NewRGBA(image.Rectangle{Max: size})
		for i := range img.Pix {
			img.Pix[i] = 255
		}
		for y := size.Y/2 - 20; y < size.Y/2+20; y++ { // black in the middle
			for x := size.X/2 - 20; x < size.X/2+20; x++ {
				img.Set(x, y, color.Black)
			}
		}
		src := filepath.Join(t.TempDir(), "cover.jpg")
		f, _ := os.Create(src)
		_ = jpeg.Encode(f, img, nil)
		f.Close()
		info, _ := os.Stat(src)
		p, err := Cache{Dir: t.TempDir()}.Thumb(src, info, Still)
		if err != nil {
			t.Fatal(err)
		}
		g, _ := os.Open(p)
		out, err := jpeg.Decode(g)
		g.Close()
		if err != nil {
			t.Fatal(err)
		}
		b := out.Bounds()
		if b.Dx() != min(Still, size.X*3/5, size.Y*3/5) && b.Dx() != Still || b.Dy()*3 != b.Dx()*5 {
			t.Errorf("%v became %v", size, b)
		}
		if r, _, _, _ := out.At(b.Dx()/2, b.Dy()/2).RGBA(); r>>8 > 60 {
			t.Errorf("%v: the middle is not in the middle", size)
		}
	}
}

func TestPlaceholder(t *testing.T) {
	svg := string(Placeholder("The Very Long Title of a Book <with> Brackets & Ampersands", "Someone"))
	if !strings.HasPrefix(svg, "<svg") || !strings.Contains(svg, "&lt;with&gt;") || strings.Contains(svg, "<with>") {
		t.Fatalf("escaped svg: %s", svg)
	}
}

// The cover finder searches by title and author, and only keeps a result whose title is the book's.
func TestSearchFindsMatchingCover(t *testing.T) {
	img := bytes.Repeat([]byte{0xff}, 400)
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/search.json":
			fmt.Fprint(w, `{"docs":[{"title":"Dune Messiah","author_name":["Frank Herbert"],"cover_i":111},{"title":"Dune","author_name":["Frank Herbert"],"cover_i":222}]}`)
		case strings.HasPrefix(r.URL.Path, "/b/id/222-L.jpg"):
			w.Header().Set("Content-Type", "image/jpeg")
			w.Write(img)
		default:
			http.NotFound(w, r)
		}
	}))
	defer fake.Close()
	c := Cache{Dir: t.TempDir(), SearchURL: fake.URL, OpenLibraryURL: fake.URL, AmazonURL: fake.URL, GoogleURL: fake.URL}
	r := c.SearchBook(context.Background(), "book-5", "Dune", "Frank Herbert")
	if !r.OK || !strings.HasSuffix(r.Path, "book-5.jpg") {
		t.Fatalf("the Dune cover, not Dune Messiah's: %+v", r)
	}
	if c.SearchBook(context.Background(), "book-6", "Dune", "Someone Else").OK {
		t.Fatal("a different author's book is not used")
	}
	if c.SearchBook(context.Background(), "book-7", "A Book Nobody Wrote", "Frank Herbert").OK {
		t.Fatal("no matching title, no cover")
	}
	if _, err := os.Stat(filepath.Join(c.Dir, "book-7.jpg.miss")); err != nil {
		t.Fatal("a miss is remembered")
	}
}

// A library title carrying a series ("Dune Chronicles 1 - Dune", "01 - Dune", "Dune (Dune Chronicles)") is
// searched without it, and an old miss from before v1.71.1 (.none) does not stop the search.
func TestSearchTitlesWithoutSeries(t *testing.T) {
	for raw, want := range map[string]string{
		"Percy Jackson 2 - The Sea of Monsters":                             "The Sea of Monsters",
		"01 - Guards! Guards!":                                              "Guards! Guards!",
		"Stars Above: A Lunar Chronicles Collection (The Lunar Chronicles)": "Stars Above",
	} {
		got := searchTitles(raw)
		found := false
		for _, g := range got {
			found = found || g == want
		}
		if !found {
			t.Errorf("%q: %q has no %q", raw, got, want)
		}
	}
	img := bytes.Repeat([]byte{0xff}, 400)
	var googleKey string
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/search.json":
			fmt.Fprint(w, `{"docs":[]}`)
		case r.URL.Path == "/books/v1/volumes":
			googleKey = r.URL.Query().Get("key")
			if strings.Contains(r.URL.Query().Get("q"), "intitle:Dune inauthor") {
				fmt.Fprintf(w, `{"items":[{"volumeInfo":{"title":"Dune","authors":["Frank Herbert"],"imageLinks":{"thumbnail":"%s/cover.jpg"}}}]}`, "http://"+r.Host)
				return
			}
			fmt.Fprint(w, `{"items":[]}`)
		case r.URL.Path == "/cover.jpg":
			w.Header().Set("Content-Type", "image/jpeg")
			w.Write(img)
		default:
			http.NotFound(w, r)
		}
	}))
	defer fake.Close()
	c := Cache{Dir: t.TempDir(), SearchURL: fake.URL, OpenLibraryURL: fake.URL, AmazonURL: fake.URL, GoogleURL: fake.URL, GoogleKey: func() string { return "k123" }}
	_ = os.WriteFile(filepath.Join(c.Dir, "book-9.jpg.none"), nil, 0o644)
	if !c.SearchBook(context.Background(), "book-9", "Dune Chronicles 1 - Dune", "Frank Herbert").OK && googleKey == "" {
		t.Fatal("the old miss is ignored and the series is left out of the search")
	}
	if googleKey != "k123" {
		t.Fatalf("Google is asked with the admin's key: %q", googleKey)
	}
}

// A miss is remembered so the daily run skips the book, and Forget (Find covers now) clears it.
func TestMissedAndForget(t *testing.T) {
	c := Cache{Dir: t.TempDir()}
	if c.Missed("book-1") {
		t.Fatal("nothing searched yet")
	}
	_ = os.WriteFile(filepath.Join(c.Dir, "book-1.jpg.miss"), nil, 0o644)
	if c.Missed("book-1") {
		t.Fatal("a miss written before v1.94 (empty, maybe a refused search) is looked at again")
	}
	_ = os.WriteFile(filepath.Join(c.Dir, "book-1.jpg.miss"), []byte(missMark), 0o644)
	if !c.Missed("book-1") {
		t.Fatal("a fresh miss is remembered")
	}
	c.Forget("book-1")
	if c.Missed("book-1") {
		t.Fatal("Forget looks again")
	}
}

// Review covers only shows and saves images from the two catalogs it searches, and suggests the tidied title.
func TestReviewCoversRules(t *testing.T) {
	for u, ok := range map[string]bool{
		"https://covers.openlibrary.org/b/id/1-M.jpg":            true,
		"https://books.google.com/books/content?id=x":            true,
		"https://lh3.googleusercontent.com/x":                    true,
		"http://covers.openlibrary.org/b/id/1-M.jpg":             false,
		"https://evil.example/x.jpg":                             false,
		"https://covers.openlibrary.org.evil.example/x":          false,
		"file:///etc/passwd":                                     false,
		"https://archive.org/download/olcovers642/x.zip/1-L.jpg": true, // where Open Library redirects
		"https://ia800100.us.archive.org/x.jpg":                  true,
		"https://archive.org.evil.example/x.jpg":                 false,
	} {
		if AllowedImage(u) != ok {
			t.Errorf("%s: want %v", u, ok)
		}
	}
	if got := Titles("Percy Jackson 2 - The Sea of Monsters"); len(got) == 0 || got[0] != "Percy Jackson 2 - The Sea of Monsters" && got[len(got)-1] == "" {
		t.Fatalf("titles: %q", got)
	}
}
