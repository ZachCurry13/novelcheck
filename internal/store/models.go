// Package store holds the data-access layer for the NovelCheck database.
// Queries always materialise results (Select/Get) because the pool is capped
// at one connection; never nest queries inside a rows iteration.
package store

import (
	"sync"
	"time"

	"github.com/jmoiron/sqlx"
)

type Store struct {
	DB *sqlx.DB
	// OnNotify, if set, hears about each new notification (not repeats of an
	// unread one), e.g. to push it to phones. It must not block.
	OnNotify func(level, source, message, link string)
	// OnWishAcquired hears about each wish whose book has just arrived (once). It must not block.
	OnWishAcquired func(w Wish)

	rematchedAt sync.Map // user id -> when their unmatched books were last re-checked (rematch.go)

	actMu      sync.Mutex // debug recording: lines waiting to be written (activitylog.go)
	actPending []activityRow
	actOnce    sync.Once

	seasonMu sync.Mutex
	seasonAt map[string]seasonStamp // when each shelf's season_books was made

	wordMu    sync.Mutex // the library's books as words (wordmatch.go)
	wordBooks wordIndex
	wordPrint string
	wordAt    time.Time
}

func New(db *sqlx.DB) *Store { return &Store{DB: db} }

// Roles, from most to least privileged:
//   - admin:      everything, including API keys, SMTP, library folder, backups
//   - editor:     day-to-day management (scans, verdict corrections, drive
//     imports, kids' accounts) without the technical settings
//   - restricted: kid account, filtered by its content rules
//   - friend:     an adult from outside the family who never sees the family's
//     libraries: Discover, events, Libby, her own library and reading stats
const (
	RoleAdmin      = "admin"
	RoleEditor     = "editor"
	RoleRestricted = "restricted"
	RoleFriend     = "friend"
)

// ValidRole reports whether r is a known role.
func ValidRole(r string) bool {
	return r == RoleAdmin || r == RoleEditor || r == RoleRestricted || r == RoleFriend
}

// IsFriend: an account that never sees the family's libraries (see friend.go).
func (u *User) IsFriend() bool { return u != nil && u.Role == RoleFriend }

type User struct {
	ID              int64    `db:"id" json:"id"`
	Username        string   `db:"username" json:"username"`
	PasswordHash    string   `db:"password_hash" json:"-"`
	Role            string   `db:"role" json:"role"`
	HideOpenDoor    bool     `db:"hide_open_door" json:"hide_open_door"`
	HideNudity      bool     `db:"hide_nudity" json:"hide_nudity"`
	HideSoloActs    bool     `db:"hide_solo_acts" json:"hide_solo_acts"`
	HideInnuendo    bool     `db:"hide_innuendo" json:"hide_innuendo"`
	HideDarkOccult  bool     `db:"hide_dark_occult" json:"hide_dark_occult"`
	HideUnrated     bool     `db:"hide_unrated" json:"hide_unrated"`
	DeliveryMethod  string   `db:"delivery_method" json:"delivery_method"`
	KindleEmail     string   `db:"kindle_email" json:"kindle_email"`
	GuideSeen       bool     `db:"guide_seen" json:"guide_seen"`
	AgeLevel        int      `db:"age_level" json:"age_level"` // kid accounts only; 0 = not set
	MaxSpice        int      `db:"max_spice" json:"max_spice"` // kid accounts: most peppers shown (0-5); -1 = no limit
	CreatedAt       string   `db:"created_at" json:"created_at"`
	HiddenContent   []string `db:"-" json:"hidden_content"`
	ContentWarn     string   `db:"content_warn" json:"content_warn"`         // Heads-up: content keys (as HiddenContent, plus nudity, solo_acts, heavy_innuendo, dark_occult), comma-separated
	WarnSpice       int      `db:"warn_spice" json:"warn_spice"`             // Heads-up from this spice level on; -1 = none                  // content hide rules: items, "g:<group>", "flag:<custom key>"
	OnlyCollections bool     `db:"only_collections" json:"only_collections"` // kid accounts: only books in Collections
	Collections     []int64  `db:"-" json:"collections"`                     // the collections they may see then
	CanUpload       bool     `db:"can_upload" json:"can_upload"`             // a non-admin the admin allowed to add e-books
	AIFeatures      bool     `db:"ai_features" json:"ai_features"`           // kid accounts: a parent allowed AI features
	StartPage       string   `db:"start_page" json:"start_page"`             // the page NovelCheck opens on
	ClaimCatalog    int64    `db:"claim_catalog" json:"claim_catalog"`       // where event books they claim go, 0 = pick on the event
	Theme           string   `db:"theme" json:"theme"`                       // "" = match the device, "dark", "light"
	Font            string   `db:"font" json:"font"`                         // "" or "dyslexic"
	Motion          string   `db:"motion" json:"motion"`                     // "" = match the device, "reduce"
	Owner           bool     `db:"owner" json:"owner"`                       // the main admin (see areas.go)
	AdminAreas      string   `db:"admin_areas" json:"admin_areas"`           // other admins: the areas they may reach
}

func (u *User) IsAdmin() bool { return u.Role == RoleAdmin }

// MayUseAI reports whether the account may use AI features (AI-picked
// suggestions, Deep Scan requests): parents always, kids when a parent
// allowed it.
// MayUpload: admins, and people an admin switched on, may add e-books.
func (u *User) MayUpload() bool { return u != nil && (u.Role == RoleAdmin || u.CanUpload) }

func (u *User) MayUseAI() bool { return u.Role != RoleRestricted || u.AIFeatures }

// CanManage is true for admins and editors (the non-technical management tier).
func (u *User) CanManage() bool { return u.Role == RoleAdmin || u.Role == RoleEditor }

type Catalog struct {
	ID        int64  `db:"id" json:"id"`
	Name      string `db:"name" json:"name"`
	Source    string `db:"source" json:"source"`
	OwnerID   *int64 `db:"owner_id" json:"owner_id"` // who imported it; nil = the family's
	Owner     string `db:"owner" json:"owner"`       // their username
	Private   bool   `db:"private" json:"private"`   // only the owner and admins see its books
	Physical  bool   `db:"physical" json:"physical"` // paper books on a shelf
	CreatedAt string `db:"created_at" json:"created_at"`
	BookCount int    `db:"book_count" json:"book_count"`
	Shown     bool   `db:"shown" json:"shown"` // on the viewer's pages ("Show on my pages")
}

type Book struct {
	ID              int64      `db:"id" json:"id"`
	NormKey         string     `db:"norm_key" json:"-"`
	Title           string     `db:"title" json:"title"`
	Author          string     `db:"author" json:"author"`
	ISBN            string     `db:"isbn" json:"isbn"`
	Description     string     `db:"description" json:"description"`
	Blurb           string     `db:"blurb" json:"blurb"`
	Status          string     `db:"status" json:"status"`
	Classification  *string    `db:"classification" json:"classification"`
	Nudity          bool       `db:"nudity" json:"nudity"`
	SoloActs        bool       `db:"solo_acts" json:"solo_acts"`
	HeavyInnuendo   bool       `db:"heavy_innuendo" json:"heavy_innuendo"`
	PlayfulFantasy  bool       `db:"playful_fantasy" json:"playful_fantasy"`
	DarkOccult      bool       `db:"dark_occult" json:"dark_occult"`
	DemonicPresence bool       `db:"demonic_presence" json:"demonic_presence"`
	SummaryVerdict  string     `db:"summary_verdict" json:"summary_verdict"`
	Premise         string     `db:"premise" json:"premise"`       // spoiler-free "what it's about", for cards
	Confidence      string     `db:"confidence" json:"confidence"` // low = the AI wasn't sure (⚠ Needs review)
	Approved        bool       `db:"approved" json:"approved"`
	ApprovedBy      string     `db:"approved_by" json:"approved_by"`
	AgeLevel        int        `db:"age_level" json:"age_level"`
	SpiceLevel      *int       `db:"spice_level" json:"spice_level"`   // 0-5 peppers; nil = not on the pepper scale yet
	SpiceReason     string     `db:"spice_reason" json:"spice_reason"` // what drives the pepper level, a few words
	AgeSetBy        string     `db:"age_set_by" json:"age_set_by"`
	AnalysisModel   string     `db:"analysis_model" json:"analysis_model"`
	RulesVersion    int        `db:"rules_version" json:"-"`
	OldRules        bool       `db:"-" json:"old_rules"` // rated under older rating rules (set by OldRating)
	AnalysisError   string     `db:"analysis_error" json:"analysis_error"`
	Narrator        string     `db:"narrator" json:"narrator"`         // audiobooks: who reads it
	DurationSec     int        `db:"duration_sec" json:"duration_sec"` // audiobooks: length in seconds; 0 = not an audiobook
	Series          string     `db:"series" json:"series"`             // series name, when known
	SeriesIndex     float64    `db:"series_index" json:"series_index"` // number in the series; 0 = none
	TitleFix        string     `db:"title_fix" json:"title_fix"`       // Calibre's untidy title ("01 - Dune"); "" = tidy
	Tags            string     `db:"tags" json:"tags"`                 // Calibre's tags, comma-separated
	Genres          string     `db:"genres" json:"genres"`             // categories as ",fantasy,romance," (package genres)
	Kind            string     `db:"kind" json:"kind"`                 // fiction, nonfiction or ""
	GenreSource     string     `db:"genre_source" json:"genre_source"` // calibre, hardcover, ai or ""
	AnalyzedAt      *string    `db:"analyzed_at" json:"analyzed_at"`
	CreatedAt       string     `db:"created_at" json:"created_at"`
	UpdatedAt       string     `db:"updated_at" json:"updated_at"`
	Catalogs        string     `db:"catalogs" json:"catalogs"`               // comma-joined names (list queries)
	Formats         string     `db:"formats" json:"formats"`                 // e.g. "AZW3,EPUB": file formats across copies
	InQueue         bool       `db:"in_queue" json:"in_queue,omitempty"`     // Library lists: in the viewer's Nightstand
	CalibreCopies   int        `db:"calibre_copies" json:"calibre_copies"`   // Calibre entries for this book (2+ = duplicate)
	DeleteRequests  int        `db:"delete_requests" json:"delete_requests"` // pending requests to delete it
	CustomFlags     string     `db:"custom_flags" json:"custom_flags"`       // keys of the family's filters it matches, comma-separated
	Content         string     `db:"content" json:"content"`                 // content items as "key:source", comma-separated (source ai, deep or parent)
	ContentVersion  int        `db:"content_version" json:"content_version"` // content.Version it was checked with; 0 = not checked yet
	ContentAmounts  string     `db:"content_amounts" json:"content_amounts"` // Deep Scan amount per group, e.g. "violence:3,gore:1"
	HCRating        float64    `db:"hc_rating" json:"hc_rating"`             // Hardcover readers' average, 0 to 5 (0 = none yet)
	HCRatings       int        `db:"hc_ratings" json:"hc_ratings"`           // how many rated it there
	HCWarnings      string     `db:"hc_warnings" json:"hc_warnings"`         // Hardcover readers' content warnings ("Sexual content, Violence")
	HCMoods         string     `db:"hc_moods" json:"hc_moods"`
	HCID            int        `db:"hc_id" json:"-"`
	Match           *int       `db:"-" json:"match,omitempty"`    // how well it matches the collection shown, a percent
	SetNote         string     `db:"-" json:"set_note,omitempty"` // "Set at Christmas", when that is why it is there
	Theme           *BookTheme `db:"-" json:"theme,omitempty"`    // the cover's tag: its strongest theme
}

// BookCopy is one physical copy of a book inside a catalog.
type BookCopy struct {
	CatalogID   int64  `db:"catalog_id" json:"catalog_id"`
	CatalogName string `db:"catalog_name" json:"catalog_name"`
	Source      string `db:"source" json:"source"`
	Path        string `db:"path" json:"path"`
	Format      string `db:"format" json:"format"`
	ExternalID  string `db:"external_id" json:"external_id"`
	FromBox     string `db:"from_box" json:"from_box,omitempty"` // the box set whose copy this is (a split box set's book)
}

// Analysis is the structured LLM verdict persisted onto a book.
type Analysis struct {
	SpiceLevel      *int // 0-5 peppers; nil for old-style verdicts
	SpiceReason     string
	Classification  string
	Nudity          bool
	SoloActs        bool
	HeavyInnuendo   bool
	PlayfulFantasy  bool
	DarkOccult      bool
	DemonicPresence bool
	SummaryVerdict  string
	Premise         string // spoiler-free "what it's about"; "" keeps the one the book has
	Confidence      string // the AI's certainty: high, medium or low ("" = high for Deep Scans and parents)
	Model           string
	CustomFlags     []string       // keys of the family's filters the book matches
	Content         []string       // content item keys the book contains
	ContentSource   string         // who found them: ai, deep or parent; "" = the rating didn't check content
	ContentAmounts  map[string]int // Deep Scan: amount per group (content.ALittle .. content.ALot)
}

type QueueItem struct {
	ID             int64   `db:"id" json:"id"`
	BookID         int64   `db:"book_id" json:"book_id"`
	Position       int     `db:"position" json:"position"`
	Status         string  `db:"status" json:"status"`
	DeliveryNote   string  `db:"delivery_note" json:"delivery_note"`
	UpdatedAt      string  `db:"updated_at" json:"updated_at"`
	Title          string  `db:"title" json:"title"`
	Author         string  `db:"author" json:"author"`
	Classification *string `db:"classification" json:"classification"`
	BookStatus     string  `db:"book_status" json:"book_status"`
	SpiceLevel     *int    `db:"spice_level" json:"spice_level"`
	DeepChange     string  `db:"deep_change" json:"deep_change"` // e.g. "2→4" when a Deep Scan raised the rating
	Owned          bool    `db:"owned" json:"owned"`             // false = only looked up: still to get
	// File is what Start Reading can deliver (set by the API): "send" (a file
	// for the reader's delivery method), "other" (only formats Amazon no longer
	// takes by email, like AZW3 or MOBI), "none" (paper, an imported list) or
	// "limits" (this person's own limits hide the book).
	File string `db:"-" json:"file"`
	// Progress is how far the reader is, from their e-reader (set by the API).
	Progress *Progress `db:"-" json:"progress,omitempty"`
}
