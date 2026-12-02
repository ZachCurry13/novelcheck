package ollama

import (
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// LibraryURL is Ollama's public model list, newest first. It is a web page, not a promised interface, so
// reading it can break; Library then returns an error and the rest of NovelCheck is unaffected.
var LibraryURL = "https://ollama.com/library?sort=newest"

// LibModel is a model listed in Ollama's library.
type LibModel struct {
	Name    string    `json:"name"`
	Note    string    `json:"note"`
	Caps    []string  `json:"caps"`     // vision, tools, thinking...
	Sizes   []string  `json:"sizes"`    // such as "7b"
	EstGB   []float64 `json:"est_gb"`   // a rough memory size for each, from the parameter count (about 0.62 GB per billion)
	Updated string    `json:"released"` // as the page shows it
}

var (
	libNote = regexp.MustCompile(`(?s)<p class="max-w-lg[^>]*>(.*?)</p>`)
	libCap  = regexp.MustCompile(`bg-indigo-50[^>]*>\s*([a-z]+)\s*<`)
	libSize = regexp.MustCompile(`bg-\[#ddf4ff\][^>]*>\s*([0-9a-z.]+)\s*<`)
	libDate = regexp.MustCompile(`title="([A-Z][a-z]{2} \d{1,2}, \d{4})[^"]*"`)
)

// EstGB guesses a model's memory size from a size tag such as "7b", "270m" or "e4b" (0 when unreadable).
func EstGB(tag string) float64 {
	t := strings.TrimPrefix(strings.ToLower(tag), "e")
	mult := 1.0
	switch {
	case strings.HasSuffix(t, "m"):
		mult = 0.001
	case !strings.HasSuffix(t, "b"):
		return 0
	}
	n, err := strconv.ParseFloat(t[:len(t)-1], 64)
	if err != nil || n <= 0 {
		return 0
	}
	return float64(int(n*mult*0.62*10+0.5)) / 10
}

// ParseLibrary reads the library page.
func ParseLibrary(page string) []LibModel {
	var out []LibModel
	for _, chunk := range strings.Split(page, `<a href="/library/`)[1:] {
		name, _, _ := strings.Cut(chunk, `"`)
		if name == "" || strings.ContainsAny(name, "/ ") {
			continue
		}
		m := LibModel{Name: name}
		if g := libNote.FindStringSubmatch(chunk); g != nil {
			m.Note = html.UnescapeString(strings.TrimSpace(g[1]))
		}
		for _, g := range libCap.FindAllStringSubmatch(chunk, -1) {
			m.Caps = append(m.Caps, g[1])
		}
		for _, g := range libSize.FindAllStringSubmatch(chunk, -1) {
			m.Sizes = append(m.Sizes, g[1])
			m.EstGB = append(m.EstGB, EstGB(g[1]))
		}
		if g := libDate.FindStringSubmatch(chunk); g != nil {
			m.Updated = g[1]
		}
		out = append(out, m)
	}
	return out
}

// Library fetches the newest models from Ollama's library (the first page, about 30).
func Library(ctx context.Context) ([]LibModel, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, LibraryURL, nil)
	if err != nil {
		return nil, err
	}
	res, err := registryClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the model library answered %s", res.Status)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	list := ParseLibrary(string(body))
	if len(list) == 0 {
		return nil, fmt.Errorf("the model library page has changed shape; NovelCheck can't read it")
	}
	if len(list) > 30 {
		list = list[:30]
	}
	return list, nil
}
