package audiobookshelf

import (
	"context"
	"net/url"
	"strconv"
)

// Session is one listening session Audiobookshelf recorded for the signed-in person.
type Session struct {
	ItemID      string  `json:"libraryItemId"`
	Title       string  `json:"displayTitle"`
	Author      string  `json:"displayAuthor"`
	Listened    float64 `json:"timeListening"` // seconds actually listened
	StartTime   float64 `json:"startTime"`     // place in the book when it began (seconds)
	CurrentTime float64 `json:"currentTime"`   // and when it ended
	Duration    float64 `json:"duration"`      // the book's length (seconds)
	StartedAt   int64   `json:"startedAt"`     // ms since 1970
	UpdatedAt   int64   `json:"updatedAt"`     // ms since 1970
}

// ListeningSessions is the signed-in person's newest listening sessions (Audiobookshelf's /api/me/listening-sessions,
// newest first, at most limit).
func (c *Client) ListeningSessions(ctx context.Context, limit int) ([]Session, error) {
	var out struct {
		Sessions []Session `json:"sessions"`
	}
	q := url.Values{"itemsPerPage": {strconv.Itoa(limit)}, "page": {"0"}}
	err := c.JSON(ctx, "GET", "/api/me/listening-sessions?"+q.Encode(), nil, &out)
	return out.Sessions, err
}
