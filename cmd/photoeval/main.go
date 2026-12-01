// photoeval measures how often "Check a book" gets the right book. For each known book it fetches a real cover
// image from Open Library, has a vision model read it with the app's own cover prompt, and looks the reading up the
// way Check a book does. It also tries the typed-title lookup alone (no AI). Not part of the app: run by hand.
//
//	go run ./cmd/photoeval -url http://localhost:11434/v1 -model qwen3.5:4b -n 10
package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/zachcurry13/novelcheck/internal/enrich"
	"github.com/zachcurry13/novelcheck/internal/llm"
)

var books = [][2]string{
	{"The Odyssey", "Homer"}, {"Pride and Prejudice", "Jane Austen"}, {"Dracula", "Bram Stoker"}, {"Frankenstein", "Mary Shelley"},
	{"Fourth Wing", "Rebecca Yarros"}, {"Iron Flame", "Rebecca Yarros"}, {"Project Hail Mary", "Andy Weir"}, {"The Martian", "Andy Weir"},
	{"The Hunger Games", "Suzanne Collins"}, {"Harry Potter and the Sorcerer's Stone", "J. K. Rowling"}, {"Where the Crawdads Sing", "Delia Owens"},
	{"It Ends with Us", "Colleen Hoover"}, {"Verity", "Colleen Hoover"}, {"A Court of Thorns and Roses", "Sarah J. Maas"}, {"Atomic Habits", "James Clear"},
	{"Dune", "Frank Herbert"}, {"The Hobbit", "J. R. R. Tolkien"}, {"1984", "George Orwell"}, {"The Great Gatsby", "F. Scott Fitzgerald"},
	{"Gone Girl", "Gillian Flynn"}, {"The Girl on the Train", "Paula Hawkins"}, {"Educated", "Tara Westover"}, {"The Midnight Library", "Matt Haig"},
	{"Circe", "Madeline Miller"}, {"Beach Read", "Emily Henry"}, {"Happy Place", "Emily Henry"}, {"The Seven Husbands of Evelyn Hugo", "Taylor Jenkins Reid"},
	{"The Silent Patient", "Alex Michaelides"}, {"Never Split the Difference", "Chris Voss"}, {"The Fault in Our Stars", "John Green"},
	{"The Lightning Thief", "Rick Riordan"}, {"Divergent", "Veronica Roth"}, {"Twilight", "Stephenie Meyer"}, {"The Da Vinci Code", "Dan Brown"},
	{"Rebound", "Kwame Alexander"}, {"Rebecca", "Daphne du Maurier"}, {"Mexican Gothic", "Silvia Moreno-Garcia"}, {"The Handmaid's Tale", "Margaret Atwood"},
	{"Ready Player One", "Ernest Cline"}, {"The Alchemist", "Paulo Coelho"}, {"Lessons in Chemistry", "Bonnie Garmus"}, {"The Gunslinger", "Stephen King"},
	{"The Shining", "Stephen King"}, {"Mistborn", "Brandon Sanderson"}, {"Red Rising", "Pierce Brown"}, {"Anne of Green Gables", "L. M. Montgomery"},
	{"Little Women", "Louisa May Alcott"}, {"The Giver", "Lois Lowry"},
}

func squash(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

// titleOK: the main title (before a colon) of the truth is inside the answer, or the answer inside it.
func titleOK(got, want string) bool {
	g, w := squash(got), squash(strings.SplitN(want, ":", 2)[0])
	return g != "" && (strings.Contains(g, w) || strings.Contains(w, g))
}

func authorOK(got, want string) bool {
	f := strings.Fields(want)
	return strings.Contains(squash(got), squash(f[len(f)-1]))
}

func get(ctx context.Context, u string) ([]byte, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", u, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}

func cover(ctx context.Context, title, author string) ([]byte, error) {
	b, err := get(ctx, "https://openlibrary.org/search.json?limit=1&fields=cover_i&title="+url.QueryEscape(title)+"&author="+url.QueryEscape(author))
	if err != nil {
		return nil, err
	}
	var r struct {
		Docs []struct {
			CoverI int `json:"cover_i"`
		}
	}
	if json.Unmarshal(b, &r) != nil || len(r.Docs) == 0 || r.Docs[0].CoverI == 0 {
		return nil, fmt.Errorf("no cover")
	}
	return get(ctx, fmt.Sprintf("https://covers.openlibrary.org/b/id/%d-L.jpg", r.Docs[0].CoverI))
}

func main() {
	base := flag.String("url", "http://localhost:11434/v1", "OpenAI-compatible address of the vision model")
	model := flag.String("model", "qwen3.5:4b", "vision model")
	n := flag.Int("n", 10, "how many books")
	skip := flag.Int("skip", 0, "books to skip")
	raw := flag.Bool("raw", false, "print the model's raw answer")
	native := flag.Bool("native", false, "ask Ollama directly with thinking off (the app's own path is limited to 300 answer tokens, which a thinking model uses up)")
	flag.Parse()
	rd := llm.New("openai", *base, "", false).(llm.ImageReader)
	ec := enrich.New("")
	var read, authorRead, found, typedSure, typedRight, typedChoices, tried int
	for i := *skip; i < len(books) && i < *skip+*n; i++ {
		title, author := books[i][0], books[i][1]
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		img, err := cover(ctx, title, author)
		if err != nil || len(img) < 2000 {
			fmt.Printf("%-40s no cover image (%v)\n", title, err)
			cancel()
			continue
		}
		tried++
		// typed title alone (what someone types in Check a book)
		ch := ec.Search(ctx, title, 5)
		sure := enrich.Sure(title, ch)
		right := len(ch) > 0 && titleOK(ch[0].Title, title) && authorOK(ch[0].Author, author)
		typedChoices += map[bool]int{true: 1}[len(ch) > 0]
		typedSure += map[bool]int{true: 1}[sure]
		typedRight += map[bool]int{true: 1}[sure && right]
		start := time.Now()
		out, err := readCover(ctx, rd, *native, *model, img)
		var f enrich.Found
		if *raw {
			fmt.Printf("RAW %q\n", out)
		}
		if err == nil {
			if a, z := strings.Index(out, "{"), strings.LastIndex(out, "}"); a >= 0 && z > a {
				_ = json.Unmarshal([]byte(out[a:z+1]), &f)
			}
		}
		tOK, aOK := titleOK(f.Title, title), authorOK(f.Author, author)
		c, _ := ec.FindTitle(ctx, f.Title, f.Author)
		fOK := f.Title != "" && titleOK(c.Title, title) && authorOK(c.Author, author)
		read += map[bool]int{true: 1}[tOK]
		authorRead += map[bool]int{true: 1}[tOK && aOK]
		found += map[bool]int{true: 1}[fOK]
		fmt.Printf("%-38s typed: %-5s top=%q | photo read=%q by %q (%s) title:%v author:%v → lookup %q by %q right:%v | err=%v\n",
			title, map[bool]string{true: "sure", false: "unsure"}[sure], first(ch), f.Title, f.Author, time.Since(start).Round(time.Second), tOK, aOK, c.Title, c.Author, fOK, err)
		cancel()
	}
	fmt.Printf("\n%d books with a cover. PHOTO: title read right %d, title+author right %d, after lookup right %d.\nTYPED title only: Open Library answered %d, \"sure\" %d, sure and right %d.\n",
		tried, read, authorRead, found, typedChoices, typedSure, typedRight)
}

func first(ch []enrich.Choice) string {
	if len(ch) == 0 {
		return ""
	}
	return ch[0].Title + " / " + ch[0].Author
}

func readCover(ctx context.Context, rd llm.ImageReader, native bool, model string, img []byte) (string, error) {
	if !native {
		out, _, err := rd.ReadImage(ctx, model, llm.CoverPrompt, img, "image/jpeg")
		return out, err
	}
	body, _ := json.Marshal(map[string]any{"model": model, "stream": false, "think": false, "messages": []any{map[string]any{
		"role": "user", "content": llm.CoverPrompt, "images": []string{base64.StdEncoding.EncodeToString(img)}}}})
	req, _ := http.NewRequestWithContext(ctx, "POST", "http://localhost:11434/api/chat", bytes.NewReader(body))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var o struct{ Message struct{ Content string } }
	err = json.NewDecoder(resp.Body).Decode(&o)
	return o.Message.Content, err
}
