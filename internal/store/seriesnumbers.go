package store

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// The numbers of a series' list, for its books and for the ones nobody here has.

// SeriesGap is a number of a series that no book here has.
type SeriesGap struct {
	Series  string `json:"series"`
	N       int    `json:"n"`
	Place   string `json:"place"` // as a book's, like the next two
	Order   string `json:"order"`
	Missing string `json:"missing"`
	Before  int64  `json:"before"` // the book of the list it comes in front of
	At      int    `json:"at"`     // the how manieth of the list it is, the other gaps counted
}

// SeriesGaps are the whole numbers from 1 to the highest one the family has that no book of the series carries (books the
// family doesn't have), for each series in the list. It numbers the list on the way: they and the books have one order.
func SeriesGaps(books []SeriesBook) []SeriesGap {
	have := map[string]map[int]bool{}
	for _, b := range books {
		k := strings.Join(seriesKey(b.Series), " ")
		if have[k] == nil {
			have[k] = map[int]bool{0: true}
		}
		have[k][int(math.Floor(b.SeriesIndex))] = true
	}
	count := counter{between: map[string]bool{}}
	for i := len(books) - 1; i >= 0; i-- {
		if books[i].Side == "" && isWhole(books[i].SeriesIndex) { // the last novel
			for _, b := range books[:i] {
				count.between[b.Series] = true
			}
			break
		}
	}
	gaps := []SeriesGap{}
	for i := range books {
		b := &books[i]
		mine := have[strings.Join(seriesKey(b.Series), " ")]
		for n := 1; n < int(b.SeriesIndex) && len(gaps) < 50; n++ {
			if !mine[n] {
				mine[n] = true
				order, _ := count.next(b, float64(n))
				gaps = append(gaps, SeriesGap{b.Series, n, placeOf(b.Named, float64(n)), order, notHere, b.ID, i + len(gaps) + 1})
			}
		}
		b.Nth, b.Also = i+len(gaps)+1, ""
		var own bool
		if b.Order, own = count.next(b, b.SeriesIndex); !own {
			b.Also = b.Place
		}
	}
	return gaps
}

// counter numbers a list in its order. A novel has its own number, and what stands between two novels counts on from the first of
// them: 4, 4.1, 4.2, 5. A series that only begins after the last novel is a sequel, whose books are novels too: 6, 7. Where no
// other series belongs to it, a half has its own number as well.
type counter struct {
	novel, more int
	between     map[string]bool // the series that have a book in front of the last novel
}

// next is the number of a book, or of a gap in its series, and whether that is its own.
func (c *counter) next(b *SeriesBook, index float64) (number string, own bool) {
	switch {
	case b.Side == "" && index <= 0:
		return "–", true
	case b.Side == "" && (isWhole(index) || b.Named == ""):
		c.novel, c.more = int(index), 0
		return strconv.FormatFloat(index, 'f', -1, 64), true
	case b.Side != "" && !c.between[b.Series]:
		c.novel, c.more = c.novel+1, 0
		return strconv.Itoa(c.novel), false
	}
	c.more++
	return fmt.Sprintf("%d.%d", c.novel, c.more), false
}

func isWhole(index float64) bool { return index > 0 && index == math.Trunc(index) }

// sideOf is what a series is called beside the one it is named after: "The Lost Logs", or "" for that one itself.
func sideOf(first, series string) string {
	if slices.Equal(seriesKey(series), seriesKey(first)) {
		return ""
	}
	if n := len(first); len(series) > n && strings.EqualFold(series[:n], first) {
		return strings.TrimLeft(series[n:], " :,–—-")
	}
	return series
}

// placeOf is a book's place in its series: "Book 4" or "#4.5", and "The Lost Logs #2" where that has to be named.
func placeOf(named string, index float64) string {
	n := strconv.FormatFloat(index, 'f', -1, 64)
	switch {
	case index <= 0:
		return named
	case named != "":
		return named + " #" + n
	case isWhole(index):
		return "Book " + n
	}
	return "#" + n
}
