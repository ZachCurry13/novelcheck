package api

import (
	"cmp"
	"context"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/calibresrv"
	"github.com/zachcurry13/novelcheck/internal/hardcover"
	"github.com/zachcurry13/novelcheck/internal/titles"
)

// checkUpload asks Hardcover about a Calibre book that was just added from a file called name, and saves what is sure. The answer's
// status is "matched" (checked, and fixed where needed), "named" (what the file calls itself is only its place in a series, or no
// title at all, so the title comes from its name), "unsure" (with a guess for a person to confirm) or "unchecked" (Hardcover isn't
// connected or didn't answer: the book is in with the file's own details).
func (s *Server) checkUpload(ctx context.Context, cal *calibresrv.Client, id int, name string) map[string]any {
	out := map[string]any{"calibre_id": id, "status": "unchecked"}
	defer s.syncSoon(nil) // NovelCheck reads Calibre again so the book shows up
	det, err := cal.Details(ctx, []int{id})
	d, ok := det[id]
	if err != nil || !ok {
		return out
	}
	author := firstWriter(d.Authors)
	inName := titleInName(name, d.Title, author)
	info, sure, err := s.askHardcover(ctx, readings(name, d.Title, author), d.Identifiers["isbn"])
	_, series, number := titles.SeriesInName(name)
	spelled, only := s.Store.SeriesSpelled(series), titles.OnlyPlace(d.Title, series, number)
	placed := only || series != "" && sameWriter(s.Store.SeriesAuthor(spelled), author) // the file says so as well, or the library has that series
	named := inName != "" && (only || looksOff(d.Title) && (placed || series == ""))
	switch {
	case sure:
		out["status"] = "matched"
	case named:
		out["status"] = "named"
	case err == nil && s.Store.RatingsToken() != "":
		out["status"] = "unsure"
		if inName != "" {
			out["guess"] = map[string]string{"title": inName, "author": strings.Join(d.Authors, " & "), "from": "name"}
		} else if len(info.Authors) > 0 {
			out["guess"] = map[string]string{"title": info.Title, "author": strings.Join(info.Authors, " & ")}
		}
	}
	if !sure {
		info = hardcover.BookInfo{}
		if named {
			info.Title = inName
		} else if inName != "" && s.Store.Owned(s.Store.MatchBook(d.Title, author)) {
			info.Title = inName // the library has another book with the title inside this file: they must not become one
		}
	}
	if placed && info.Series == "" {
		info.Series, info.Position = spelled, number
	}
	fixed := s.applyUploadMatch(ctx, cal, id, d, info)
	out["title"], out["authors"], out["fixed"] = d.Title, d.Authors, fixed
	if len(fixed) > 0 && fixed[0] == "title" {
		out["title"] = info.Title
	}
	return out
}

// askHardcover finds a file's book by its ISBN, else by what the file may be called. sure: Hardcover has it under that very title
// and author; otherwise it is Hardcover's best guess.
func (s *Server) askHardcover(ctx context.Context, called []titles.Guess, isbn string) (info hardcover.BookInfo, sure bool, err error) {
	hc := &hardcover.Client{Token: s.Store.RatingsToken(), URL: hardcoverURL}
	if hc.Token == "" || len(called) == 0 {
		return info, false, nil
	}
	if isbn != "" {
		found, _ := hc.InfoByISBN(ctx, []string{isbn})
		for _, info = range found {
			for _, g := range called {
				who := g.Author // a file with no author is judged against the author Hardcover names
				if who == "" && len(info.Authors) > 0 {
					who = info.Authors[0]
				}
				if info.Title == g.Title || hcTrueTitle(g.Title, who, info) != "" {
					return info, true, nil
				}
			}
		}
	}
	for _, g := range called {
		if b, ok, err := hc.InfoByTitle(ctx, g.Title, g.Author); err != nil || ok {
			return b, ok, err
		}
	}
	if info.Title == "" {
		info, _, err = hc.BestGuess(ctx, called[0].Title, called[0].Author)
	}
	return info, false, err
}

// applyUploadMatch saves what Hardcover surely knows about the book in Calibre; it returns what changed. A place in a series that the
// library has for the book already, such as a gap on the series page, wins over the file's.
func (s *Server) applyUploadMatch(ctx context.Context, cal *calibresrv.Client, id int, d calibresrv.Details, info hardcover.BookInfo) []string {
	var fields [][]any
	var said []string
	if info.Title != "" && info.Title != d.Title {
		fields, said = append(fields, []any{"title", info.Title}), append(said, "title")
	}
	author := firstWriter(d.Authors)
	if author == "" && len(info.Authors) > 0 {
		author = info.Authors[0]
		fields, said = append(fields, []any{"authors", info.Authors}), append(said, "author")
	}
	series, number := d.Series, d.SeriesIndex
	if series == "" {
		series, number = info.Series, info.Position
	}
	if b, err := s.Store.BookByID(s.Store.MatchBook(cmp.Or(info.Title, d.Title), author), nil); err == nil && b.Series != "" && b.SeriesIndex > 0 && !s.otherAuthor(b.ID, author) {
		series, number = b.Series, b.SeriesIndex
	}
	if series != d.Series || series != "" && number > 0 && number != d.SeriesIndex {
		fields, said = append(fields, []any{"series", series}), append(said, "series")
		if number > 0 {
			fields = append(fields, []any{"series_index", number})
		}
	}
	if isbn := firstNonEmpty(info.ISBN13, info.ISBN10); isbn != "" && d.Identifiers["isbn"] == "" {
		ids := map[string]string{"isbn": isbn}
		for k, v := range d.Identifiers {
			ids[k] = v
		}
		fields, said = append(fields, []any{"identifiers", ids}), append(said, "ISBN")
	}
	if len(fields) > 0 {
		if found, err := cal.SetFields(ctx, id, fields); err != nil || !found {
			return nil
		}
	}
	if d.Cover == "" && info.Image != "" { // a book with no cover gets Hardcover's
		if img, err := fetchCover(ctx, info.Image); err == nil && cal.SetCover(ctx, id, img) == nil {
			said = append(said, "cover")
		}
	}
	return said
}
