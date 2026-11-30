package api

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/zachcurry13/novelcheck/internal/freebooks"
	"github.com/zachcurry13/novelcheck/internal/opdsclient"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// freeHit is a free copy found for a book: in Project Gutenberg (Gut) or in one of the catalogs an admin set to search by itself (Cat, Href).
type freeHit struct {
	Title, Author, From string
	Gut                 freebooks.Match
	Cat                 *opdsclient.Catalog
	Href                string
}

type catAnswer struct {
	hit freeHit
	ok  bool
	at  time.Time
}

var catCache sync.Map // "catalog id|title|author" -> catAnswer, kept six hours like Gutenberg's answers

// findFree looks for a free copy: Project Gutenberg first, then each catalog set to search by itself. A catalog that does not answer is
// skipped (and remembered as "nothing" for the six hours, which is also the cost of a catalog being down).
func (s *Server) findFree(ctx context.Context, title, author string) (freeHit, bool) {
	if o := s.freeOptions(); o.GutenbergDaily == 0 || s.usedToday("gutenberg") < o.GutenbergDaily {
		if m, ok := s.freeMatch(ctx, title, author); ok {
			return freeHit{Title: m.Title, Author: m.Author, From: "free, public domain", Gut: m}, true
		}
	}
	for _, c := range s.catalogs() {
		if !c.Auto || s.catFull(c) || ctx.Err() != nil {
			continue
		}
		key := strings.ToLower(fmt.Sprintf("%s|%s|%s", c.ID, title, author))
		if v, ok := catCache.Load(key); ok && time.Since(v.(catAnswer).at) < 6*time.Hour {
			if a := v.(catAnswer); a.ok {
				return a.hit, true
			}
			continue
		}
		sctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		items, err := s.opds().Search(sctx, c, strings.TrimSpace(title+" "+author))
		cancel()
		if err != nil {
			continue
		}
		a := catAnswer{at: time.Now()}
		for _, it := range items {
			if freebooks.Agree(it.Title, it.Author, title, author) {
				cc := c
				a.hit, a.ok = freeHit{Title: it.Title, Author: it.Author, From: "from " + c.Name, Cat: &cc, Href: it.Href}, true
				break
			}
		}
		catCache.Store(key, a)
		if a.ok {
			return a.hit, true
		}
	}
	return freeHit{}, false
}

// fetchFree downloads the found copy's EPUB.
func (s *Server) fetchFree(ctx context.Context, h freeHit) ([]byte, error) {
	if h.Cat != nil {
		data, err := s.opds().Fetch(ctx, *h.Cat, h.Href)
		if err == nil {
			s.catCount(*h.Cat)
		}
		return data, err
	}
	data, err := s.freeClient().Fetch(ctx, h.Gut)
	if err == nil {
		s.noteUsed("gutenberg")
	}
	return data, err
}

// FreeWishLoop adds the free copy of every open e-book wish that has one (Gutenberg or an automatic catalog), for the person who
// wished for it, a few at a time. A wish with no free copy is looked at again a day later. The arrival notice comes from the usual
// "your book is here" once Calibre shows it.
func (s *Server) FreeWishLoop(ctx context.Context) {
	tried := map[int64]time.Time{}
	t := time.NewTicker(30 * time.Minute)
	defer t.Stop()
	for first := time.After(5 * time.Minute); ; {
		select {
		case <-ctx.Done():
			return
		case <-first:
		case <-t.C:
		}
		first = nil
		s.freeWishPass(ctx, tried)
	}
}

func (s *Server) freeWishPass(ctx context.Context, tried map[int64]time.Time) {
	o := s.freeOptions()
	if !o.AutoWishes || s.Store.Setting(store.KeyCalibreSrvURL) == "" {
		return
	}
	added := 0
	for _, w := range s.Store.OpenEbookWishes() {
		if added >= o.PerPass || ctx.Err() != nil {
			return
		}
		if at, ok := tried[w.ID]; ok && time.Since(at) < 24*time.Hour {
			continue
		}
		tried[w.ID] = time.Now()
		u, err := s.Store.UserByID(w.UserID)
		if err != nil || u.Role == store.RoleFriend {
			continue
		}
		fctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
		if h, ok := s.findFree(fctx, w.Title, w.Author); ok {
			if data, err := s.fetchFree(fctx, h); err == nil {
				if _, _, err := s.addEpub(fctx, u, h.Title, data, h.From+", for the wishlist"); err == nil {
					added++
				}
			}
		}
		cancel()
	}
}

// autoCatalogs are the catalogs that are searched by themselves.
func (s *Server) autoCatalogs() []opdsclient.Catalog {
	out := []opdsclient.Catalog{}
	for _, c := range s.catalogs() {
		if c.Auto {
			out = append(out, c)
		}
	}
	return out
}
