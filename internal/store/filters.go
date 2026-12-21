package store

import (
	"strconv"
	"strings"

	"github.com/zachcurry13/novelcheck/internal/seasons"
)

// BookFilter describes a dashboard search across all catalogs.
type BookFilter struct {
	Query          string   // matches title or author
	CatalogID      int64    // only books in this catalog
	Catalogs       []int64  // only books in any of these libraries (several ticked)
	OverlapWith    int64    // ...that are also in this catalog
	MultiCatalog   bool     // only books present in 2+ catalogs
	DeepOnly       bool     // only books rated by a Deep Scan (full text)
	Classification string   // "Closed Door" | "Open Door" | "No Spice" | "Pending"
	Flags          []string // books that HAVE all of these flags
	ExcludeFlags   []string // hide books with ANY of these flags (parent-approved books stay)
	AnyFlags       []string // books with ANY of these flags (used for the Calibre removal list)
	Status         string
	Age            string   // "" any | "unset" | "1".."5" = suitable up to that age group
	Spice          string   // "" any | "0".."5" exact peppers | "old" = rated before the pepper scale | "review" = the AI was unsure
	Medium         string   // "" all | "digital" (an e-book or audiobook copy) | "physical" (a paper copy: the shelf)
	Format         string   // "" any | "epub" etc. | "multi" (2+ formats) | "none" (no file) | "dupes" (2+ Calibre entries)
	Author         string   // part of an author's name
	Series         string   // part of a series name
	Field          int64    // one of the viewer's own fields: only books that have a value in it
	FieldValue     string   // ...and, when given, exactly this value (case ignored)
	Genre          string   // a category key (package genres)
	Narrator       string   // part of a narrator's name (audiobooks)
	MinHours       float64  // audiobooks at least this long (0 = any)
	MaxHours       float64  // ...and at most this long (0 = any)
	Kind           string   // "fiction", "nonfiction" or "unknown"
	MatchThemes    []string // sort a collection by how well its books match these (theme keys from the list)
	MatchAny       bool     // one of them is enough: sort by the best
	Collection     int64    // only books in this collection
	Event          int64    // only books an event lists (kids: rated ones)
	Events         []int64  // only books any of these events lists (a day's lists seen together)
	NotOwned       bool     // hide books the family has
	Owned          bool     // only books the family has (not ones merely looked up)
	Read           string   // "1": only books the viewer has read; "0": only the ones they haven't
	LibbyAudio     string   // "1": the audiobook is at one of the viewer's Libby libraries; "now": and available now
	Season         string   // a seasonal shelf's key (package seasons), matched by its words
	Sort           string   // "title" (default) | "author" | "recent" | "mild" (fewest peppers) | "long" / "short" (audiobook length) | "list" (the event's order)
	Limit, Offset  int
}

// flagColumns whitelists filterable flag names -> SQL predicates.
var flagColumns = map[string]string{
	"nudity":           "b.nudity = 1",
	"solo_acts":        "b.solo_acts = 1",
	"heavy_innuendo":   "b.heavy_innuendo = 1",
	"dark_occult":      "(b.dark_occult = 1 OR b.demonic_presence = 1)",
	"playful_fantasy":  "b.playful_fantasy = 1",
	"demonic_presence": "b.demonic_presence = 1",
	"open_door":        "b.classification = 'Open Door'",
}

// fileFormats are the formats the Format filter offers: e-book files, and
// "paper" for books on a shelf.
var fileFormats = map[string]bool{"epub": true, "azw3": true, "azw": true, "mobi": true, "kfx": true, "pdf": true, "paper": true, "audio": true}

var formatConds = map[string]string{
	"multi": "(SELECT COUNT(DISTINCT LOWER(fm.format)) FROM catalog_books fm WHERE fm.book_id = b.id AND fm.format NOT IN ('', 'list', 'paper')) > 1",
	"none":  "NOT EXISTS (SELECT 1 FROM catalog_books fn WHERE fn.book_id = b.id AND fn.format NOT IN ('', 'list', 'paper'))",
	"dupes": `(SELECT COUNT(DISTINCT dd.external_id) FROM catalog_books dd JOIN catalogs dk ON dk.id = dd.catalog_id
		AND dk.source = 'calibre' WHERE dd.book_id = b.id) > 1`,
}

var classifications = map[string]bool{"Closed Door": true, "Open Door": true, "No Spice": true}

// ValidClassification reports whether c is one of the three spice levels.
func ValidClassification(c string) bool { return classifications[c] }

// visibilityClause enforces a user's profile content rules at the SQL level so
// hidden titles can never be listed, searched, fetched or queued. Books a
// parent marked "OK" (approved) are exempt, e.g. Harry Potter's fantasy magic.
func visibilityClause(u *User) (string, []any) { return visibility(u, false) }

// visibility is visibilityClause; listed is for the lists everyone shares
// (Discover, events) and a book's page, which a friend sees whole.
func visibility(u *User, listed bool) (string, []any) { return visibilityFor(u, listed, false) }

// visibilityFor is visibility; shelf is for a book on the person's own Nightstand: it opens even when its library is
// switched off for their pages (the Nightstand lists it). Content rules and "Remove from my library" still apply.
func visibilityFor(u *User, listed, shelf bool) (string, []any) {
	if u == nil {
		return "", nil
	}
	var parts []string
	if u.HideUnrated {
		// A parent picking an age group counts as rating the book.
		parts = append(parts, "(b.status = 'analyzed' OR b.age_level > 0)")
	}
	if u.HideOpenDoor {
		parts = append(parts, "COALESCE(b.classification, '') != 'Open Door'")
	}
	if u.HideNudity {
		parts = append(parts, "b.nudity = 0")
	}
	if u.HideSoloActs {
		parts = append(parts, "b.solo_acts = 0")
	}
	if u.HideInnuendo {
		parts = append(parts, "b.heavy_innuendo = 0")
	}
	if u.HideDarkOccult {
		parts = append(parts, "b.dark_occult = 0 AND b.demonic_presence = 0")
	}
	if u.MaxSpice >= 0 {
		// Unrated books are governed by HideUnrated, so they pass here.
		parts = append(parts, "COALESCE("+effectiveSpice+", 0) <= "+strconv.Itoa(u.MaxSpice))
	}
	cconds, args := contentRuleConds(u)
	parts = append(parts, cconds...)
	clause := ""
	if len(parts) > 0 {
		clause = " AND (b.approved = 1 OR (" + strings.Join(parts, " AND ") + "))"
	}
	// An age group set on the book always applies to kids of a younger group,
	// even if a parent marked the book OK for its content.
	if u.Role == RoleRestricted && u.AgeLevel > 0 {
		clause += " AND (b.age_level = 0 OR b.age_level <= ?)"
		args = append(args, u.AgeLevel)
	}
	// A kid limited to collections sees only the books in theirs, even ones
	// a parent marked OK.
	if u.Role == RoleRestricted && u.OnlyCollections {
		clause += " AND EXISTS (SELECT 1 FROM collection_books kb JOIN user_collections kc ON kc.collection_id = kb.collection_id WHERE kb.book_id = b.id AND kc.user_id = ?)"
		args = append(args, u.ID)
	}
	if !shelf {
		// A friend sees her own library and the shared lists, never the family's (friend.go).
		if u.Role == RoleFriend {
			fc, fa := friendClause(u, listed)
			clause += fc
			args = append(args, fa...)
		}
		// Libraries: a book only in libraries the viewer can't see (someone else's private one) or turned off
		// ("Show on my pages") is left out. (A split box set's book is where the box set is.)
		clause += ` AND (NOT EXISTS (SELECT 1 FROM catalog_books pn WHERE pn.book_id = b.id OR pn.book_id IN (SELECT pm.box_id FROM box_members pm WHERE pm.book_id = b.id))
		OR EXISTS (SELECT 1 FROM catalog_books pv JOIN catalogs pc ON pc.id = pv.catalog_id
			WHERE (pv.book_id = b.id OR pv.book_id IN (SELECT pm.box_id FROM box_members pm WHERE pm.book_id = b.id)) AND (? OR pc.private = 0 OR pc.owner_id = ?)
			AND ` + shownCond + `))`
		args = append(args, u.Role == RoleAdmin, u.ID, u.ID, u.Role == RoleAdmin, u.ID)
	}
	// A book this person removed from their own view of the library ("Remove from my library").
	clause += " AND NOT EXISTS (SELECT 1 FROM hidden_books hh WHERE hh.book_id = b.id AND hh.user_id = ?)"
	args = append(args, u.ID)
	// A book this person asked to have deleted is gone from their pages at once, whatever the admin decides.
	if u.Role != RoleAdmin {
		clause += " AND NOT EXISTS (SELECT 1 FROM delete_requests hd WHERE hd.book_id = b.id AND hd.user_id = ?)"
		args = append(args, u.ID)
	}
	return clause, args
}

// filterCond turns f (plus the viewer's content rules) into a WHERE clause.
func filterCond(f BookFilter, viewer *User) (string, []any) {
	where := []string{"1=1"}
	if f.CatalogID == 0 && len(f.Catalogs) == 0 && f.Event == 0 && len(f.Events) == 0 {
		where = append(where, "NOT "+discoverOnlyCond) // Discover books show on the Discover tab
	}
	where = append(where, "NOT "+splitBoxCond) // its books show instead
	var args []any
	if len(f.Events) > 1 {
		where = append(where, "EXISTS (SELECT 1 FROM event_books fe WHERE fe.book_id = b.id AND fe.event_id IN ("+idList(f.Events)+"))")
		if viewer != nil && viewer.Role == RoleRestricted {
			where = append(where, "(b.status = 'analyzed' OR b.age_level > 0)")
		}
	}
	if f.Event > 0 {
		where = append(where, "EXISTS (SELECT 1 FROM event_books fe WHERE fe.book_id = b.id AND fe.event_id = ?)")
		args = append(args, f.Event)
		if viewer != nil && viewer.Role == RoleRestricted {
			where = append(where, "(b.status = 'analyzed' OR b.age_level > 0)")
		}
	}
	if f.NotOwned {
		where = append(where, "NOT "+ownedCond)
	}
	if f.Owned {
		where = append(where, ownedCond)
	}
	if (f.Read == "1" || f.Read == "0") && viewer != nil {
		// read: finished on the Nightstand, or marked read in an import or on Hardcover (what Stats counts)
		cond := `(EXISTS (SELECT 1 FROM queue_items rq WHERE rq.book_id = b.id AND rq.user_id = ? AND rq.status = 'finished')
			OR EXISTS (SELECT 1 FROM imported_reads ri WHERE ri.book_id = b.id AND ri.user_id = ?)
			OR EXISTS (SELECT 1 FROM hardcover_books rh WHERE rh.book_id = b.id AND rh.user_id = ? AND rh.status = 3))`
		if f.Read == "0" {
			cond = "NOT " + cond
		}
		where = append(where, cond)
		args = append(args, viewer.ID, viewer.ID, viewer.ID)
	}
	if f.Field > 0 && viewer != nil {
		cond := "EXISTS (SELECT 1 FROM field_values fv WHERE fv.book_id = b.id AND fv.user_id = ? AND fv.field_id = ?"
		args = append(args, viewer.ID, f.Field)
		if f.FieldValue != "" {
			cond += " AND lower(fv.value) = lower(?)"
			args = append(args, f.FieldValue)
		}
		where = append(where, cond+")")
	}
	if f.LibbyAudio != "" && viewer != nil {
		cond := "EXISTS (SELECT 1 FROM libby_audio la WHERE la.book_id = b.id AND la.user_id = ? AND la.found = 1"
		if f.LibbyAudio == "now" {
			cond += " AND la.available = 1"
		}
		where = append(where, cond+")")
		args = append(args, viewer.ID)
	}
	// Search: every word must be somewhere in the title, author, series or tags
	// (so "reptile snicket" finds "The Reptile Room" by Lemony Snicket), and an
	// apostrophe doesn't matter ("nines legacy" finds "Nine's Legacy").
	for _, word := range strings.Fields(f.Query) {
		word = strings.Trim(word, ",.;:!?\"()[]")
		if word == "" {
			continue
		}
		plain := strings.NewReplacer("'", "", "\u2019", "").Replace(word)
		where = append(where, "(b.title LIKE ? OR REPLACE(REPLACE(b.title, '''', ''), '\u2019', '') LIKE ? OR b.author LIKE ? OR b.series LIKE ? OR b.tags LIKE ?)")
		args = append(args, "%"+word+"%", "%"+plain+"%", "%"+word+"%", "%"+word+"%", "%"+word+"%")
	}
	if f.CatalogID > 0 {
		where = append(where, "EXISTS (SELECT 1 FROM catalog_books x WHERE x.book_id = b.id AND x.catalog_id = ?)")
		args = append(args, f.CatalogID)
	}
	if len(f.Catalogs) > 1 {
		where = append(where, "EXISTS (SELECT 1 FROM catalog_books x WHERE x.book_id = b.id AND x.catalog_id IN ("+idList(f.Catalogs)+"))")
	}
	if f.Collection > 0 {
		where = append(where, "EXISTS (SELECT 1 FROM collection_books fc WHERE fc.book_id = b.id AND fc.collection_id = ?)")
		args = append(args, f.Collection)
	}
	if season, ok := seasons.Find(f.Season); ok { // matches kept in season_books (seasonReady)
		where = append(where, "EXISTS (SELECT 1 FROM season_books sn WHERE sn.book_id = b.id AND sn.season = ?)")
		args = append(args, season.Key)
		if season.MaxSpice >= 0 {
			where = append(where, "COALESCE(b.spice_level, 0) <= ?")
			args = append(args, season.MaxSpice)
		}
	}
	if f.OverlapWith > 0 {
		where = append(where, "EXISTS (SELECT 1 FROM catalog_books y WHERE y.book_id = b.id AND y.catalog_id = ?)")
		args = append(args, f.OverlapWith)
	}
	if f.DeepOnly {
		where = append(where, "b.analysis_model LIKE 'deep:%'")
	}
	if f.MultiCatalog {
		where = append(where, "(SELECT COUNT(DISTINCT z.catalog_id) FROM catalog_books z WHERE z.book_id = b.id) > 1")
	}
	switch {
	case f.Classification == "Pending":
		where = append(where, "b.classification IS NULL")
	case classifications[f.Classification]:
		where = append(where, "b.classification = ?")
		args = append(args, f.Classification)
	}
	for _, fl := range f.Flags {
		if p, a, ok := flagPredicate(fl); ok {
			where = append(where, p)
			args = append(args, a...)
		}
	}
	for _, fl := range f.ExcludeFlags {
		if p, a, ok := flagPredicate(fl); ok {
			where = append(where, "(b.approved = 1 OR NOT COALESCE("+p+", 0))")
			args = append(args, a...)
		}
	}
	var anyOf []string
	for _, fl := range f.AnyFlags {
		if p, a, ok := flagPredicate(fl); ok {
			anyOf = append(anyOf, p)
			args = append(args, a...)
		}
	}
	if len(anyOf) > 0 {
		where = append(where, "b.approved = 0 AND ("+strings.Join(anyOf, " OR ")+")")
	}
	switch {
	case f.Age == "unset":
		where = append(where, "b.age_level = 0")
	case len(f.Age) == 1 && f.Age >= "1" && f.Age <= "5":
		where = append(where, "b.age_level BETWEEN 1 AND ?")
		args = append(args, int(f.Age[0]-'0'))
	}
	switch {
	case f.Spice == "old":
		where = append(where, "b.status = 'analyzed' AND b.spice_level IS NULL")
	case f.Spice == "review": // the AI wasn't sure, and no parent looked yet
		where = append(where, "b.status = 'analyzed' AND b.confidence = 'low' AND b.approved = 0")
	case len(f.Spice) == 1 && f.Spice >= "0" && f.Spice <= "5":
		where = append(where, "b.spice_level = ?")
		args = append(args, int(f.Spice[0]-'0'))
	case strings.Contains(f.Spice, ","): // any of several levels: "0,1,2", "3,4"
		var levels []string
		for _, p := range strings.Split(f.Spice, ",") {
			if p = strings.TrimSpace(p); len(p) == 1 && p >= "0" && p <= "5" {
				levels = append(levels, p)
			}
		}
		if len(levels) > 0 {
			where = append(where, "b.spice_level IN ("+strings.Join(levels, ",")+")")
		}
	}
	switch f.Medium {
	case "digital":
		where = append(where, "EXISTS (SELECT 1 FROM catalog_books md WHERE md.book_id = b.id AND md.format NOT IN ('', 'list', 'paper'))")
	case "physical":
		where = append(where, "EXISTS (SELECT 1 FROM catalog_books mp WHERE mp.book_id = b.id AND mp.format = 'paper')")
	}
	if c, ok := formatConds[f.Format]; ok {
		where = append(where, c)
	} else if fileFormats[f.Format] {
		where = append(where, "EXISTS (SELECT 1 FROM catalog_books fx WHERE fx.book_id = b.id AND LOWER(fx.format) = ?)")
		args = append(args, f.Format)
	}
	if f.Status != "" {
		where = append(where, "b.status = ?")
		args = append(args, f.Status)
	}
	where, args = browseConds(f, where, args)
	vis, vargs := visibilityClause(viewer)
	return strings.Join(where, " AND ") + vis, append(args, vargs...)
}

// ListBooks returns books matching f that viewer is allowed to see, plus the
// total match count for pagination.
func (s *Store) ListBooks(f BookFilter, viewer *User) ([]Book, int, error) {
	if season, ok := seasons.Find(f.Season); ok {
		if err := s.seasonReady(season); err != nil {
			return nil, 0, err
		}
	}
	cond, args := filterCond(f, viewer)
	var total int
	if err := s.DB.Get(&total, `SELECT COUNT(*) FROM books b WHERE `+cond, args...); err != nil {
		return nil, 0, err
	}
	order := "sort_title(b.title), b.id"                               // "The Hobbit" under H
	if len(f.MatchThemes) > 0 && (f.Sort == "" || f.Sort == "title") { // a themed collection: best match first
		agg := "SUM"
		if f.MatchAny {
			agg = "MAX"
		}
		order = "COALESCE((SELECT " + agg + "(CASE WHEN bt.match < 0 THEN bt.share ELSE bt.match END) FROM book_themes bt WHERE bt.book_id = b.id AND bt.theme IN (?" +
			strings.Repeat(",?", len(f.MatchThemes)-1) + ")), -1) DESC, sort_title(b.title), b.id"
		for _, k := range f.MatchThemes {
			args = append(args, k)
		}
	}
	switch f.Sort {
	case "author":
		order = "sort_author(b.author), b.series COLLATE NOCASE, b.series_index, sort_title(b.title)" // by last name, series in order
	case "recent":
		order = "b.created_at DESC, b.id DESC"
	case "mild":
		order = "COALESCE(b.spice_level, 9), sort_title(b.title)"
	case "rating": // Hardcover readers' favorites first (ties: the one more people rated); unrated last
		order = "b.hc_rating = 0, b.hc_rating DESC, b.hc_ratings DESC, sort_title(b.title)"
	case "spicy": // most peppers first; books not rated yet last
		order = "COALESCE(b.spice_level, -1) DESC, sort_title(b.title)"
	case "long":
		order = "b.duration_sec DESC, sort_title(b.title)"
	case "short":
		order = "(b.duration_sec = 0), b.duration_sec, sort_title(b.title)"
	case "list":
		if f.Event > 0 {
			order = "(SELECT MIN(lo.position) FROM event_books lo WHERE lo.book_id = b.id AND lo.event_id = " + strconv.FormatInt(f.Event, 10) + "), b.id"
		} else if len(f.Events) > 1 { // list by list, each in its own order
			order = "(SELECT MIN(lo.event_id * 100000 + lo.position) FROM event_books lo WHERE lo.book_id = b.id AND lo.event_id IN (" + idList(f.Events) + ")), b.id"
		}
	}
	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 60
	}
	q := `SELECT ` + bookCols + derivedCols + `, COALESCE((SELECT GROUP_CONCAT(name, ', ') FROM (
			SELECT DISTINCT c.name FROM catalog_books cb JOIN catalogs c ON c.id = cb.catalog_id
			WHERE cb.book_id = b.id)), '') AS catalogs,
		EXISTS (SELECT 1 FROM queue_items qv WHERE qv.book_id = b.id AND qv.user_id = ` + strconv.FormatInt(viewerID(viewer), 10) + `) AS in_queue
		FROM books b WHERE ` + cond + ` ORDER BY ` + order + ` LIMIT ? OFFSET ?`
	var books []Book
	err := s.DB.Select(&books, q, append(args, limit, max(f.Offset, 0))...)
	return books, total, err
}

// CalibreMatch is a Calibre book that matches a removal filter.
type CalibreMatch struct {
	CalibreID string `db:"external_id" json:"calibre_id"`
	Title     string `db:"title" json:"title"`
	Author    string `db:"author" json:"author"`
}

// CalibreMatches lists Calibre books (by Calibre id) matching f, for the
// "remove from Calibre" helper. Parent-approved books are never included.
func (s *Store) CalibreMatches(f BookFilter) ([]CalibreMatch, error) {
	cond, args := filterCond(f, nil)
	var out []CalibreMatch
	err := s.DB.Select(&out, `SELECT cb.external_id, MIN(b.title) AS title, MIN(b.author) AS author
		FROM books b JOIN catalog_books cb ON cb.book_id = b.id
		JOIN catalogs c ON c.id = cb.catalog_id AND c.source = 'calibre'
		WHERE b.approved = 0 AND `+cond+`
		GROUP BY cb.external_id ORDER BY title COLLATE NOCASE`, args...)
	return out, err
}

// idList writes ids for an SQL IN list (numbers only, so nothing can be slipped in).
func idList(ids []int64) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.FormatInt(id, 10)
	}
	return strings.Join(parts, ",")
}
