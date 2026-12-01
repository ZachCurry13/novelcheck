package api

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zachcurry13/novelcheck/internal/push"
	"github.com/zachcurry13/novelcheck/internal/store"
)

// The wish feed: an RSS list of the books and audiobooks the family has asked for and not got yet, behind a secret link
// (like the bug link), so an admin can share it without a login. It shows only the title, the author and the format; never
// who asked, a cover, a rating or anything else. A wish leaves it as soon as the book is in a library.

var wishFeedLast atomic.Int64 // when the feed last looked for arrivals, so the open link cannot make the server do it over and over

func formatWord(f string) string {
	switch f {
	case "audio":
		return "audiobook"
	case "ebook":
		return "ebook"
	}
	return "book"
}

type rssGUID struct {
	Permalink string `xml:"isPermaLink,attr"`
	Value     string `xml:",chardata"`
}

type rssItem struct {
	Title string  `xml:"title"`
	GUID  rssGUID `xml:"guid"`
	Date  string  `xml:"pubDate,omitempty"`
}

// feedWants says whether a wish belongs in a feed of this type: "" is every wish, "ebook" the ebook wishes and "audiobook" the audiobook
// wishes; a wish for the book itself (no format chosen) belongs to both, since either would do.
func feedWants(kind, format string) bool {
	switch kind {
	case "ebook":
		return format == "ebook" || format == ""
	case "audiobook", "audio":
		return format == "audio" || format == ""
	}
	return true
}

// handleWishFeed: GET /feed/wishes/{token}[?type=ebook|audiobook]. Each title is plain "Title by Author" (or just "Title"), with no
// format in it, because a reader such as LazyLibrarian looks the title up and takes the format from the feed it was given; so the
// same book wished in two formats is one item in the combined feed (the lowest wish number is its guid, which stays the same).
func (s *Server) handleWishFeed(w http.ResponseWriter, r *http.Request) {
	if !s.Store.WishFeedOK(chi.URLParam(r, "token")) {
		http.NotFound(w, r)
		return
	}
	var wishes []store.Wish
	if now := time.Now().Unix(); now-wishFeedLast.Load() > 60 {
		wishFeedLast.Store(now)
		wishes, _ = s.Store.OpenWishes()
	} else {
		wishes, _ = s.Store.OpenWishesQuick()
	}
	kind := r.URL.Query().Get("type")
	var items []rssItem
	seen := map[string]bool{}
	for _, wi := range wishes {
		if !feedWants(kind, wi.Format) {
			continue
		}
		title := strings.TrimSpace(wi.Title)
		if a := strings.TrimSpace(wi.Author); a != "" {
			title += " by " + a
		}
		key := strings.ToLower(title)
		if seen[key] {
			continue
		}
		seen[key] = true
		it := rssItem{Title: title, GUID: rssGUID{Permalink: "false", Value: fmt.Sprintf("wish-%d", wi.ID)}}
		if t, err := time.Parse("2006-01-02 15:04:05", wi.CreatedAt); err == nil {
			it.Date = t.UTC().Format(time.RFC1123Z)
		}
		items = append(items, it)
	}
	feed := struct {
		XMLName xml.Name  `xml:"rss"`
		Version string    `xml:"version,attr"`
		Title   string    `xml:"channel>title"`
		Desc    string    `xml:"channel>description"`
		Items   []rssItem `xml:"channel>item"`
	}{Version: "2.0", Title: "Books Wanted", Desc: "Unfulfilled book and audiobook wishes from NovelCheck.", Items: items}
	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Robots-Tag", "noindex")
	_, _ = w.Write([]byte(xml.Header))
	_ = xml.NewEncoder(w).Encode(feed)
}

// handleAdminWishFeed: GET shows the link, POST turns it on or makes a new one (the old one stops working), DELETE turns it off.
func (s *Server) handleAdminWishFeed(w http.ResponseWriter, r *http.Request) {
	var err error
	switch r.Method {
	case http.MethodPost:
		_, err = s.Store.NewWishFeedToken()
	case http.MethodDelete:
		err = s.Store.ClearWishFeed()
	}
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	out := map[string]any{"enabled": false}
	if tok := s.Store.WishFeedToken(); tok != "" {
		out["enabled"], out["url"] = true, s.baseURL(r)+"/feed/wishes/"+tok
	}
	writeJSON(w, http.StatusOK, out)
}

// WishArrived is told once when a wished-for book arrives: the person who asked gets a phone notice, and the parents a bell
// notice (which goes to their phones too, with notifications on).
func (s *Server) WishArrived(wi store.Wish) {
	what := wi.Title
	if wi.Author != "" {
		what += " by " + wi.Author
	}
	word := formatWord(wi.Format)
	if s.Push != nil {
		s.Push.ToUser(wi.UserID, push.Message{Title: "📚 Your " + word + " is here", Body: what, URL: "/#/library", Tag: fmt.Sprintf("wish-%d", wi.ID), Kind: "answers"})
	}
	s.Store.Notify("info", "wishlist", fmt.Sprintf("“%s” (%s), asked for by %s, is in the library now.", what, word, wi.Username), "#/wishlist")
}

// WishLoop looks for arrivals every ten minutes, so people are told soon after a book is added.
func (s *Server) WishLoop(ctx context.Context) {
	t := time.NewTicker(10 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.Store.MarkAcquired()
		}
	}
}
