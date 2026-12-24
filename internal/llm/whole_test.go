package llm

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Ollama reads only the end of a request that is too long for it and answers as if nothing was wrong. Whoever asks for the
// whole text to be read gets an error that says so; everyone else gets the answer, as before.
func TestWholeNoticesACutText(t *testing.T) {
	counted := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, `{"choices":[{"message":{"content":"{}"}}],"usage":{"prompt_tokens":%d,"completion_tokens":5}}`, counted)
	}))
	defer srv.Close()
	text := strings.Repeat("The snow fell on the quiet wood. ", 300) // 2,100 words and 300 signs: no AI counts much less
	for _, c := range []struct {
		counted    int
		whole, cut bool
	}{
		{2400, true, false},
		{2050, true, true},
		{2050, false, false}, // it wasn't asked for
		{0, true, false},     // a server that doesn't count
	} {
		counted = c.counted
		ctx := context.Background()
		if c.whole {
			ctx = Whole(ctx)
		}
		_, _, err := (&Client{BaseURL: srv.URL}).Complete(ctx, "m", "Make notes.", text)
		if TooLong(err) != c.cut || !c.cut && err != nil {
			t.Errorf("%+v: %v", c, err)
		}
	}
	if err := readWhole(Whole(context.Background()), "https://api.example.com/v1", Usage{PromptTokens: 10}, text); err != nil {
		t.Errorf("a cloud AI refuses what is too long, and may count its own way: %v", err)
	}
}

func TestFewestTokens(t *testing.T) {
	for text, want := range map[string]int{
		"":                       0,
		"Mira saw the door.":     5, // a sign at the end is one more
		`"Go!" she said, twice.`: 7, // Go !" she said , twice .
		"see http://www.example.com/2012/05/ab-c7.html": 11, // see http www example com 2012 05 ab c 7 html
		"cafe\u0301s": 1, // an accent of its own is part of the word
		"हिन्दी शब्द": 2,
	} {
		if n := fewestTokens(text); n != want {
			t.Errorf("%q: %d, want %d", text, n, want)
		}
	}
}
