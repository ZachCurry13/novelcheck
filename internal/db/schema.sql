-- NovelCheck local cache schema. Every statement is idempotent.

CREATE TABLE IF NOT EXISTS users (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    username         TEXT NOT NULL UNIQUE COLLATE NOCASE,
    password_hash    TEXT NOT NULL,
    role             TEXT NOT NULL DEFAULT 'restricted' CHECK (role IN ('admin', 'editor', 'restricted', 'friend')),
    hide_open_door   INTEGER NOT NULL DEFAULT 0,
    hide_nudity      INTEGER NOT NULL DEFAULT 0,
    hide_solo_acts   INTEGER NOT NULL DEFAULT 0,
    hide_innuendo    INTEGER NOT NULL DEFAULT 0,
    hide_dark_occult INTEGER NOT NULL DEFAULT 0,
    hide_lgbtq       INTEGER NOT NULL DEFAULT 0,   -- retired in v1.19: now the user_hidden_content rule "lgbtq"
    hide_unrated     INTEGER NOT NULL DEFAULT 0,
    delivery_method  TEXT NOT NULL DEFAULT 'none' CHECK (delivery_method IN ('none', 'email', 'koreader')),
    kindle_email     TEXT NOT NULL DEFAULT '',
    guide_seen       INTEGER NOT NULL DEFAULT 0,
    age_level        INTEGER NOT NULL DEFAULT 0,   -- kid accounts: 1 young kids .. 5 adults; 0 = not set
    max_spice        INTEGER NOT NULL DEFAULT -1,  -- kid accounts: hide books above this many peppers (0-5); -1 = no limit
    only_collections INTEGER NOT NULL DEFAULT 0,   -- kid accounts: see only books in their collections (user_collections)
    can_upload       INTEGER NOT NULL DEFAULT 0,   -- a non-admin the admin allowed to add e-books (drag and drop)
    ai_features      INTEGER NOT NULL DEFAULT 0,   -- kid accounts: a parent allowed AI features (AI suggestions, Deep Scan requests)
    start_page       TEXT NOT NULL DEFAULT '',
    claim_catalog    INTEGER NOT NULL DEFAULT 0,   -- the library event books this person claims go to (0 = ask on the event)     -- the page NovelCheck opens on ('' = Check a book for parents, Library for kids)
    theme            TEXT NOT NULL DEFAULT '',     -- '' = match the device, 'dark', 'light'
    font             TEXT NOT NULL DEFAULT '',     -- '' or 'dyslexic'
    motion           TEXT NOT NULL DEFAULT '',     -- '' = match the device, 'reduce'
    kosync_code      TEXT NOT NULL DEFAULT '',     -- KOReader progress sync code ('' = not set up)
    pin_hash         TEXT NOT NULL DEFAULT '',     -- bcrypt of a 4-digit PIN for family devices ('' = none)
    owner            INTEGER NOT NULL DEFAULT 0,   -- 1 = the main admin (decides other admins' areas)
    hardcover_push   INTEGER NOT NULL DEFAULT 0,   -- 1 = also send reading progress to the person's Hardcover
    libby_library    TEXT NOT NULL DEFAULT '',     -- the person's library key at OverDrive/Libby (e.g. "lapl")
    libby_name       TEXT NOT NULL DEFAULT '',     -- its name, for display
    hardcover_token  TEXT NOT NULL DEFAULT '',     -- the person's Hardcover API token (secret; never sent to the browser)
    admin_areas      TEXT NOT NULL DEFAULT '',     -- other admins: areas they may reach (ai,deep,calibre,services,system,users)
    created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS sessions (
    token_hash TEXT PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at DATETIME NOT NULL,
    remember   INTEGER NOT NULL DEFAULT 1,
    viewed_by  INTEGER NOT NULL DEFAULT 0, -- an admin viewing the app as this person (read-only); 0 = their own
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Shared devices where everyone picks their profile ("Who's reading?"):
-- the device keeps a private key in a cookie; only its digest is stored.
CREATE TABLE IF NOT EXISTS family_devices (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    token_hash TEXT NOT NULL UNIQUE,
    name       TEXT NOT NULL DEFAULT '',
    created_by TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_used  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS catalogs (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT NOT NULL UNIQUE COLLATE NOCASE,
    source     TEXT NOT NULL DEFAULT 'custom' CHECK (source IN ('calibre', 'drive', 'custom')),
    owner_id   INTEGER REFERENCES users(id) ON DELETE SET NULL,  -- who imported it; NULL = the family's (e.g. Calibre)
    private    INTEGER NOT NULL DEFAULT 0,                        -- 1 = only the owner and admins see its books
    physical   INTEGER NOT NULL DEFAULT 0,                        -- 1 = paper books on a shelf (no files)
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- A book is one logical title; catalog_books records where copies live.
CREATE TABLE IF NOT EXISTS books (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    norm_key         TEXT NOT NULL UNIQUE,
    title            TEXT NOT NULL,
    author           TEXT NOT NULL DEFAULT '',
    isbn             TEXT NOT NULL DEFAULT '',
    description      TEXT NOT NULL DEFAULT '',
    blurb            TEXT NOT NULL DEFAULT '',
    status           TEXT NOT NULL DEFAULT 'pending'
                     CHECK (status IN ('pending', 'queued', 'processing', 'analyzed', 'error')),
    classification   TEXT,
    nudity           INTEGER NOT NULL DEFAULT 0,
    solo_acts        INTEGER NOT NULL DEFAULT 0,
    heavy_innuendo   INTEGER NOT NULL DEFAULT 0,
    playful_fantasy  INTEGER NOT NULL DEFAULT 0,
    dark_occult      INTEGER NOT NULL DEFAULT 0,
    demonic_presence INTEGER NOT NULL DEFAULT 0,
    lgbtq_content    INTEGER NOT NULL DEFAULT 0,   -- retired in v1.19: now the book_content item "lgbtq"
    summary_verdict  TEXT NOT NULL DEFAULT '',
    confidence       TEXT NOT NULL DEFAULT '',      -- the AI's certainty (high, medium, low)
    premise          TEXT NOT NULL DEFAULT '',     -- 1-2 spoiler-free sentences on what the book is about (the AI, from the blurb)
    approved         INTEGER NOT NULL DEFAULT 0,   -- parent marked "OK": bypasses filters
    approved_by      TEXT NOT NULL DEFAULT '',
    age_level        INTEGER NOT NULL DEFAULT 0,   -- parent-set age group, 1 young kids .. 5 adults; 0 = not set
    spice_level      INTEGER,                      -- 0-5 peppers; NULL = rated before the pepper scale (or not rated)
    spice_reason     TEXT NOT NULL DEFAULT '',     -- short "why this many peppers", e.g. "Heavy innuendo, on-page foreplay"
    rules_version    INTEGER NOT NULL DEFAULT 0,   -- store.RulesVersion the rating was made under
    flags_version    INTEGER NOT NULL DEFAULT 0,   -- custom filters version the rating checked
    content_version  INTEGER NOT NULL DEFAULT 0,   -- content.Version the book was checked for content items; 0 = not yet
    content_amounts  TEXT NOT NULL DEFAULT '',     -- Deep Scan amount per group, e.g. "violence:3,gore:1" (1 a little .. 3 a lot)
    rated_modified   TEXT NOT NULL DEFAULT '',     -- the Calibre change time the rating saw (delta scanning)
    series           TEXT NOT NULL DEFAULT '',     -- series name from Calibre, or taken from the title
    series_index     REAL NOT NULL DEFAULT 0,      -- number in the series; 0 = none
    title_fix        TEXT NOT NULL DEFAULT '',     -- Calibre's title when NovelCheck tidied it ("01 - Dune"); '' = already tidy
    name_checked     INTEGER NOT NULL DEFAULT 0,   -- the name finder: 1 = checked against Open Library, 2 = a parent typed it
    title_suggest    TEXT NOT NULL DEFAULT '',     -- the true title the name finder found for a Calibre book, to save in Calibre
    hc_rating        REAL NOT NULL DEFAULT 0,      -- Hardcover readers' average rating, 0 to 5 (0 = none)
    hc_ratings       INTEGER NOT NULL DEFAULT 0,   -- how many Hardcover readers rated it
    hc_rated_at      INTEGER NOT NULL DEFAULT 0,   -- when it was last looked up (Unix seconds)
    hc_warnings      TEXT NOT NULL DEFAULT '',     -- Hardcover readers' content warnings, comma-separated (evidence for rating)
    hc_moods         TEXT NOT NULL DEFAULT '',     -- and moods
    hc_id            INTEGER NOT NULL DEFAULT 0,   -- the book's id on Hardcover, once found (for similar books and the audiobook)
    big_rules        INTEGER NOT NULL DEFAULT 0,   -- the rules version at which the bigger (Deep Scan) model re-rated a "not sure" rating
    tags             TEXT NOT NULL DEFAULT '',     -- Calibre's tags, comma-separated
    genres           TEXT NOT NULL DEFAULT '',     -- categories (package genres) as ",fantasy,romance,"
    kind             TEXT NOT NULL DEFAULT '',     -- fiction, nonfiction or '' (unknown)
    genre_source     TEXT NOT NULL DEFAULT '',     -- calibre (from tags), hardcover or ai; '' = none yet
    hc_genres        TEXT NOT NULL DEFAULT '',     -- the categories Hardcover's readers give it (they are in genres too, beside Calibre's)
    cover_url        TEXT NOT NULL DEFAULT '',     -- a cover address kept with a book that has no file (from a series lookup)
    calibre_added    TEXT NOT NULL DEFAULT '',     -- when Calibre says the book was added to its library (the earliest entry); '' = unknown
    age_set_by       TEXT NOT NULL DEFAULT '',
    analysis_model   TEXT NOT NULL DEFAULT '',
    analysis_error   TEXT NOT NULL DEFAULT '',
    analyzed_at      DATETIME,
    created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_books_status ON books(status);
CREATE INDEX IF NOT EXISTS idx_books_surname ON books(substr(norm_key, instr(norm_key, '|') + 1)); -- finding a book by its author (matchloose.go)

CREATE TABLE IF NOT EXISTS catalog_books (
    catalog_id  INTEGER NOT NULL REFERENCES catalogs(id) ON DELETE CASCADE,
    book_id     INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    path        TEXT NOT NULL DEFAULT '',
    format      TEXT NOT NULL DEFAULT '',
    external_id TEXT NOT NULL DEFAULT '',
    modified    TEXT NOT NULL DEFAULT '',  -- Calibre's last change to the entry or file (UTC), for delta scanning
    added_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (catalog_id, book_id, path)
);
CREATE INDEX IF NOT EXISTS idx_catalog_books_book ON catalog_books(book_id);

CREATE TABLE IF NOT EXISTS queue_items (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id       INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    position      INTEGER NOT NULL DEFAULT 0,
    status        TEXT NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'reading', 'finished')),
    delivery_note TEXT NOT NULL DEFAULT '',
    updated_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (user_id, book_id)
);

CREATE TABLE IF NOT EXISTS settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS token_usage (
    id                INTEGER PRIMARY KEY AUTOINCREMENT,
    at                DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    book_id           INTEGER,
    model             TEXT NOT NULL,
    prompt_tokens     INTEGER NOT NULL DEFAULT 0,
    completion_tokens INTEGER NOT NULL DEFAULT 0,
    cost              REAL,                          -- USD at the time (tokens and electricity); NULL on older rows
    seconds           REAL NOT NULL DEFAULT 0        -- how long the call took
);
CREATE INDEX IF NOT EXISTS idx_token_usage_at ON token_usage(at);

-- How each AI model did on real work: one row per try (ok = the answer was usable). Kept 90 days.
CREATE TABLE IF NOT EXISTS model_runs (
    id      INTEGER PRIMARY KEY AUTOINCREMENT,
    at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    model   TEXT NOT NULL,
    ok      INTEGER NOT NULL,
    seconds REAL NOT NULL DEFAULT 0,
    why     TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_model_runs_at ON model_runs(at);

-- Admin notifications: problems NovelCheck noticed on its own. Repeats of the
-- same unread problem bump count instead of adding rows.
CREATE TABLE IF NOT EXISTS notifications (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    level      TEXT NOT NULL DEFAULT 'warning' CHECK (level IN ('info', 'warning', 'error')),
    source     TEXT NOT NULL,
    message    TEXT NOT NULL,
    link       TEXT NOT NULL DEFAULT '',
    count      INTEGER NOT NULL DEFAULT 1,
    read       INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_notifications_unread ON notifications(read, updated_at);

-- Parents' notes on books (e.g. after reading them).
CREATE TABLE IF NOT EXISTS book_notes (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    book_id    INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    body       TEXT NOT NULL,
    visibility TEXT NOT NULL DEFAULT 'everyone' CHECK (visibility IN ('everyone', 'parents')),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_book_notes_book ON book_notes(book_id);

-- The family's own AI filters (e.g. "Heavy swearing"): the AI checks every
-- book for each one, and the Library gets a Hide checkbox per filter.
CREATE TABLE IF NOT EXISTS custom_flags (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    key         TEXT NOT NULL UNIQUE,      -- JSON key the AI answers with, e.g. "swearing"
    label       TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',  -- what the AI should look for
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS book_flags (
    book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    flag_id INTEGER NOT NULL REFERENCES custom_flags(id) ON DELETE CASCADE,
    PRIMARY KEY (book_id, flag_id)
);

-- Detailed content items a book contains (package content) and who said so:
-- the quick AI rating, a Deep Scan, or a parent.
CREATE TABLE IF NOT EXISTS book_content (
    book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    key     TEXT NOT NULL,
    source  TEXT NOT NULL DEFAULT 'ai' CHECK (source IN ('ai', 'deep', 'parent')),
    PRIMARY KEY (book_id, key)
);
CREATE INDEX IF NOT EXISTS idx_book_content_key ON book_content(key);

-- A user's content hide rules: an item key, "g:<group>" or "flag:<custom key>".
CREATE TABLE IF NOT EXISTS user_hidden_content (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    key     TEXT NOT NULL,
    PRIMARY KEY (user_id, key)
);

-- Stuff Your Kindle events: an event's list of books (often free for a
-- day). An event is archived when it ends (ends_at, UTC), or else after 30
-- days unless pinned. asin/link point at Amazon when known.
CREATE TABLE IF NOT EXISTS events (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    name        TEXT NOT NULL,
    source_url  TEXT NOT NULL DEFAULT '',
    created_by  TEXT NOT NULL DEFAULT '',
    pinned      INTEGER NOT NULL DEFAULT 0,
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    ends_at     TEXT NOT NULL DEFAULT '',
    archived_at TEXT NOT NULL DEFAULT '',
    group_name  TEXT NOT NULL DEFAULT '' -- lists saved together from one page share it ("Stuff Your Kindle · Nov 13")
);
CREATE TABLE IF NOT EXISTS event_books (
    event_id INTEGER NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    book_id  INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    position INTEGER NOT NULL DEFAULT 0,
    asin     TEXT NOT NULL DEFAULT '',
    link     TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (event_id, book_id)
);

-- Collections: shelves across libraries, made by a parent or filled by the AI
-- from a theme. "idea" = the AI's weekly proposal, waiting for a parent.
-- season = the seasonal shelf (internal/seasons) the collection stands for.
CREATE TABLE IF NOT EXISTS collections (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    name        TEXT NOT NULL,
    icon        TEXT NOT NULL DEFAULT '📚',
    description TEXT NOT NULL DEFAULT '',
    kind        TEXT NOT NULL DEFAULT 'manual' CHECK (kind IN ('manual', 'ai', 'idea')),
    theme       TEXT NOT NULL DEFAULT '',
    season      TEXT NOT NULL DEFAULT '',
    created_by  TEXT NOT NULL DEFAULT '',
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS collection_books (
    collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    book_id       INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    reason        TEXT NOT NULL DEFAULT '',  -- why the AI picked it
    added_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (collection_id, book_id)
);
CREATE INDEX IF NOT EXISTS idx_collection_books_book ON collection_books(book_id);
-- The collections a kid with only_collections may see.
CREATE TABLE IF NOT EXISTS user_collections (
    user_id       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, collection_id)
);

-- Deep reads: the AI reads a book's whole EPUB in parts. Admins start them;
-- anyone else requests one for an admin to approve. notes is a JSON list of
-- what each part contained.
-- What a Deep Scan noted about each part of a book (who is on the page, how big their role is, what a flagged item refers to),
-- kept so questions about the book can be answered later without reading it again. JSON list of {label, text}.
CREATE TABLE IF NOT EXISTS book_digests (
    book_id    INTEGER PRIMARY KEY REFERENCES books(id) ON DELETE CASCADE,
    digest     TEXT NOT NULL DEFAULT '',
    model      TEXT NOT NULL DEFAULT '',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- The parts of a Deep Scan already read (JSON list of {label, words, result, digest}), so a scan stopped by a restart goes on from the last
-- finished part instead of starting the book again. Removed when the scan ends.
CREATE TABLE IF NOT EXISTS deep_progress (
    deep_id    INTEGER PRIMARY KEY REFERENCES deep_reads(id) ON DELETE CASCADE,
    data       TEXT NOT NULL DEFAULT '',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS deep_reads (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    position     INTEGER NOT NULL DEFAULT 0,  -- order in the queue (an admin can drag it)
    book_id      INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    status       TEXT NOT NULL DEFAULT 'requested'
                 CHECK (status IN ('requested', 'queued', 'reading', 'done', 'error', 'declined', 'cancelled')),
    requested_by TEXT NOT NULL DEFAULT '',
    reason       TEXT NOT NULL DEFAULT '',
    approved_by  TEXT NOT NULL DEFAULT '',
    words        INTEGER NOT NULL DEFAULT 0,
    parts_total  INTEGER NOT NULL DEFAULT 0,
    parts_done   INTEGER NOT NULL DEFAULT 0,
    est_tokens   INTEGER NOT NULL DEFAULT 0,
    model        TEXT NOT NULL DEFAULT '',
    notes        TEXT NOT NULL DEFAULT '',
    error        TEXT NOT NULL DEFAULT '',
    source       TEXT NOT NULL DEFAULT 'admin', -- admin | request | batch | auto (a chosen user's Nightstand) | agent (read by an AI app)
    prev_level   INTEGER,                       -- peppers before the scan (the blurb rating); NULL = unrated
    new_level    INTEGER,                       -- peppers the full text earned
    checks       INTEGER NOT NULL DEFAULT 1,    -- version of Deep Scan's checks it was made with (store.DeepChecks)
    held         INTEGER NOT NULL DEFAULT 0,    -- 1 = a big jump waiting for an admin to accept
    proposed_level INTEGER,                     -- the level a held scan suggests
    proposal     TEXT NOT NULL DEFAULT '',      -- JSON: the rating a held scan would save
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_deep_reads_open ON deep_reads(book_id) WHERE status IN ('requested', 'queued', 'reading');

-- The family wishlist: books someone would like to get (usually found with
-- Check a book). Parents approve them ("to get") and they're marked acquired
-- once they show up in a library.
CREATE TABLE IF NOT EXISTS wishlist (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    book_id    INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    user_id    INTEGER REFERENCES users(id) ON DELETE SET NULL,
    username   TEXT NOT NULL DEFAULT '',
    note       TEXT NOT NULL DEFAULT '',
    status     TEXT NOT NULL DEFAULT 'wanted' CHECK (status IN ('wanted', 'approved', 'acquired', 'declined')),
    decided_by TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
-- (the open-wish index is made in migrate.go: it includes the format column)

-- Private KOReader (OPDS) feed addresses: /opds/<token> lists the person's
-- Nightstand with download links. KOReader can't sign in, so the token is the key.
CREATE TABLE IF NOT EXISTS opds_tokens (
    user_id    INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    token      TEXT NOT NULL UNIQUE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Phones and browsers that turned on push notifications. scope: "all"
-- (problems and everyday events) or "problems"; kids only get their own.
CREATE TABLE IF NOT EXISTS push_subscriptions (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    endpoint   TEXT NOT NULL UNIQUE,
    p256dh     TEXT NOT NULL,
    auth       TEXT NOT NULL,
    scope      TEXT NOT NULL DEFAULT 'all' CHECK (scope IN ('all', 'problems')),
    device     TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Requests (by any user) to delete a book; an admin reviews them. Title and
-- author are copied so the history survives the book being deleted.
CREATE TABLE IF NOT EXISTS delete_requests (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    book_id    INTEGER REFERENCES books(id) ON DELETE SET NULL,
    title      TEXT NOT NULL,
    author     TEXT NOT NULL DEFAULT '',
    user_id    INTEGER REFERENCES users(id) ON DELETE SET NULL,
    username   TEXT NOT NULL DEFAULT '',
    reason     TEXT NOT NULL DEFAULT '',
    status     TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'deleted', 'dismissed', 'done')),
    decided_by TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    decided_at DATETIME
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_delete_requests_pending ON delete_requests(book_id, user_id) WHERE status = 'pending';

-- Suggested Reads: each person's 👍/👎 on a suggestion. norm_key is the
-- book's NormKey, so a vote on a book outside the library still counts if
-- the book is added later.
CREATE TABLE IF NOT EXISTS suggestion_votes (
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    norm_key   TEXT NOT NULL,
    title      TEXT NOT NULL,
    author     TEXT NOT NULL DEFAULT '',
    vote       INTEGER NOT NULL CHECK (vote IN (-1, 1)),
    reason     TEXT NOT NULL DEFAULT '',     -- why a 👎: read, story, author, series, spicy; '' = not given
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, norm_key)
);

-- The AI's latest suggestions per person (made at most once a day).
CREATE TABLE IF NOT EXISTS suggestion_sets (
    user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    made_at TEXT NOT NULL,                -- UTC "2006-01-02 15:04:05"
    mode    TEXT NOT NULL DEFAULT '',     -- the suggest_mode setting it was made under
    data    TEXT NOT NULL DEFAULT '{}'    -- JSON: library picks with reasons, books outside the library
);

-- Covers someone flagged as wrong, for an admin to fix in Calibre.
CREATE TABLE IF NOT EXISTS cover_reports (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    book_id    INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    user_id    INTEGER REFERENCES users(id) ON DELETE SET NULL,
    username   TEXT NOT NULL DEFAULT '',
    note       TEXT NOT NULL DEFAULT '',
    status     TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'fixed', 'dismissed')),
    decided_by TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_cover_reports_open ON cover_reports(book_id, user_id) WHERE status = 'open';

-- "Report a problem or idea" from anyone in the family, for an admin to
-- look into (and pass on through Diagnose if it's a NovelCheck bug).
CREATE TABLE IF NOT EXISTS problem_reports (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id    INTEGER REFERENCES users(id) ON DELETE SET NULL,
    username   TEXT NOT NULL DEFAULT '',
    text       TEXT NOT NULL,
    page       TEXT NOT NULL DEFAULT '',   -- where they were in the app
    device     TEXT NOT NULL DEFAULT '',   -- the browser's user agent
    version    TEXT NOT NULL DEFAULT '',   -- NovelCheck version at the time
    status     TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'done')),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Discover: books on outside lists (Hardcover trending, Open Library
-- classics), refreshed daily. list is "hc:<row>" or "ol:<subject>".
CREATE TABLE IF NOT EXISTS discover_items (
    list          TEXT NOT NULL,
    rank          INTEGER NOT NULL,
    book_id       INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    weeks_on_list INTEGER NOT NULL DEFAULT 0,   -- no longer used
    cover_url     TEXT NOT NULL DEFAULT '',     -- the list's cover image, used when Open Library has none
    link          TEXT NOT NULL DEFAULT '',     -- the book's Open Library page, when known
    PRIMARY KEY (list, book_id)
);
CREATE INDEX IF NOT EXISTS idx_discover_items_book ON discover_items(book_id);

-- Each person's last searches in the Library (newest first, 10 kept).
CREATE TABLE IF NOT EXISTS search_history (
    user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    query       TEXT NOT NULL COLLATE NOCASE,
    searched_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, query)
);

-- Books a seasonal shelf matches by its words (see store.seasonReady): made
-- again when the books change, so Discover and the Library needn't search
-- every description on each visit.
CREATE TABLE IF NOT EXISTS season_books (
    season  TEXT NOT NULL,
    book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    PRIMARY KEY (season, book_id)
);
-- Books a parent took off a shelf ("Not for this shelf"): shelf is
-- "season:<key>" or "collection:<id>". Words and the AI never put them back.
CREATE TABLE IF NOT EXISTS shelf_rejects (
    shelf       TEXT NOT NULL,
    book_id     INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    rejected_by TEXT NOT NULL DEFAULT '',
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (shelf, book_id)
);

-- Titles a parent said are the same book as another ("Same book as…"): a
-- book under one of these keys joins that book instead of becoming a new one.
CREATE TABLE IF NOT EXISTS book_aliases (
    norm_key TEXT PRIMARY KEY,
    book_id  INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE
);

-- Box sets (omnibus editions, "Books 1-3"): found by title, split into their
-- books only after a parent confirms. A split box set's books share its
-- files and count as owned wherever the box set is.
CREATE TABLE IF NOT EXISTS box_sets (
    book_id    INTEGER PRIMARY KEY REFERENCES books(id) ON DELETE CASCADE,
    state      TEXT NOT NULL DEFAULT 'found' CHECK (state IN ('found', 'split', 'not_box')),
    proposal   TEXT NOT NULL DEFAULT '[]',
    decided_by TEXT NOT NULL DEFAULT '',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS box_members (
    box_id   INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    book_id  INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    position INTEGER NOT NULL DEFAULT 0,
    created  INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (box_id, book_id)
);
CREATE INDEX IF NOT EXISTS idx_box_members_book ON box_members(book_id);

-- KOReader progress sync: which book each KOReader fingerprint is (worked
-- out from the files NovelCheck has), and where each reader is in it.
CREATE TABLE IF NOT EXISTS kosync_docs (
    document TEXT PRIMARY KEY,
    book_id  INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE
);
-- Formats a parent removed from Calibre (format cleanup), for Undo: calibre
-- keeps the files in its recycle bin (.caltrash/f/<calibre id>/).
CREATE TABLE IF NOT EXISTS format_removals (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    book_id     INTEGER REFERENCES books(id) ON DELETE SET NULL,
    title       TEXT NOT NULL,
    calibre_id  TEXT NOT NULL,
    format      TEXT NOT NULL,
    file_name   TEXT NOT NULL,
    size        INTEGER NOT NULL DEFAULT 0,
    batch       TEXT NOT NULL DEFAULT '',  -- one cleanup run, for "Undo all"
    removed_by  TEXT NOT NULL DEFAULT '',
    removed_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    restored_at DATETIME
);
CREATE INDEX IF NOT EXISTS idx_format_removals_batch ON format_removals(batch);
-- Books opened on a reader's KOReader devices, from KOReader's reading
-- statistics (synced to their NovelCheck WebDAV folder); replaced on each sync.
CREATE TABLE IF NOT EXISTS koreader_books (
    user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title        TEXT NOT NULL,
    authors      TEXT NOT NULL DEFAULT '',
    md5          TEXT NOT NULL DEFAULT '',
    book_id      INTEGER REFERENCES books(id) ON DELETE SET NULL,
    pages        INTEGER NOT NULL DEFAULT 0,
    percent      REAL NOT NULL DEFAULT 0,
    read_seconds INTEGER NOT NULL DEFAULT 0,
    last_open    INTEGER NOT NULL DEFAULT 0,  -- Unix seconds
    PRIMARY KEY (user_id, title, authors, md5)
);
CREATE INDEX IF NOT EXISTS idx_koreader_books_book ON koreader_books(book_id);
-- A reader's books on Hardcover (reading and read), replaced on each sync.
CREATE TABLE IF NOT EXISTS hardcover_books (
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title      TEXT NOT NULL,
    authors    TEXT NOT NULL DEFAULT '',
    isbns      TEXT NOT NULL DEFAULT '',
    book_id    INTEGER REFERENCES books(id) ON DELETE SET NULL,
    status     INTEGER NOT NULL DEFAULT 0,  -- Hardcover's status_id: 2 reading, 3 read
    percent    REAL NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL DEFAULT 0,  -- Unix seconds
    PRIMARY KEY (user_id, title, authors)
);
CREATE INDEX IF NOT EXISTS idx_hardcover_books_book ON hardcover_books(book_id);
-- What was last sent to a reader's Hardcover, so nothing is sent twice.
CREATE TABLE IF NOT EXISTS hardcover_pushed (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    status  INTEGER NOT NULL DEFAULT 0,
    pages   INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, book_id)
);

-- Bookmarks in NovelCheck's reader: a place in a book someone wants to come back to.
CREATE TABLE IF NOT EXISTS reader_bookmarks (
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id    INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    cfi        TEXT NOT NULL,
    fraction   REAL NOT NULL DEFAULT 0,
    label      TEXT NOT NULL DEFAULT '',  -- the chapter it is in
    created_at INTEGER NOT NULL DEFAULT 0, -- Unix seconds
    PRIMARY KEY (user_id, book_id, cfi)
);
-- Books on a reader's e-reader, as the KOReader plugin reports them (the
-- device's whole list is replaced on each report).
CREATE TABLE IF NOT EXISTS device_books (
    user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device      TEXT NOT NULL,
    md5         TEXT NOT NULL DEFAULT '',
    filename    TEXT NOT NULL,
    title       TEXT NOT NULL DEFAULT '',
    format      TEXT NOT NULL DEFAULT '',
    size        INTEGER NOT NULL DEFAULT 0,
    book_id     INTEGER REFERENCES books(id) ON DELETE SET NULL,
    reported_at INTEGER NOT NULL DEFAULT 0,  -- Unix seconds
    PRIMARY KEY (user_id, device, filename)
);
-- Which plugin version each e-reader runs (so Profile can say when it is out of date).
CREATE TABLE IF NOT EXISTS device_info (
    user_id        INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device         TEXT NOT NULL,
    plugin_version TEXT NOT NULL DEFAULT '',
    reported_at    INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, device)
);
CREATE TABLE IF NOT EXISTS kosync_progress (
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    document   TEXT NOT NULL,
    progress   TEXT NOT NULL DEFAULT '',
    percentage REAL NOT NULL DEFAULT 0,
    device     TEXT NOT NULL DEFAULT '',
    device_id  TEXT NOT NULL DEFAULT '',
    updated_at INTEGER NOT NULL DEFAULT 0,  -- Unix seconds, as KOReader expects
    PRIMARY KEY (user_id, document)
);
-- What each reader last said about a file, whether it counted or not (store/takeplace.go): kosync_progress has the one place to
-- go by. The second statement knows the readers from before this table.
CREATE TABLE IF NOT EXISTS reader_places (
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    document   TEXT NOT NULL,
    reader     TEXT NOT NULL,               -- the id it signs with, else its name
    device     TEXT NOT NULL DEFAULT '',
    progress   TEXT NOT NULL DEFAULT '',
    percentage REAL NOT NULL DEFAULT 0,
    base       REAL NOT NULL DEFAULT 0,     -- where it was before it was told of the newest place
    at         INTEGER NOT NULL DEFAULT 0,  -- Unix seconds
    PRIMARY KEY (user_id, document, reader)
);
INSERT OR IGNORE INTO reader_places (user_id, document, reader, device, progress, percentage, base, at)
    SELECT user_id, document, IIF(device_id != '', device_id, device), device, progress, percentage, percentage, updated_at FROM kosync_progress;
-- When a kind of reader last asked where someone is in a file (the question doesn't say which reader it is).
CREATE TABLE IF NOT EXISTS place_asks (
    user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    document TEXT NOT NULL,
    xteink   INTEGER NOT NULL,
    at       INTEGER NOT NULL,
    PRIMARY KEY (user_id, document, xteink)
);
-- A reader's reading by the hour (UTC), from the page turns in KOReader's
-- statistics; replaced on each sync. The browser draws it in local time.
CREATE TABLE IF NOT EXISTS reading_hours (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    hour    INTEGER NOT NULL,             -- Unix seconds, start of the hour (UTC)
    title   TEXT NOT NULL,
    authors TEXT NOT NULL DEFAULT '',
    md5     TEXT NOT NULL DEFAULT '',
    seconds INTEGER NOT NULL DEFAULT 0,
    pages   INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, hour, title, authors, md5)
);
-- Which library files have been fingerprinted (KOReader's partial MD5), so a
-- book on an e-reader is recognised by its file whatever it is called.
CREATE TABLE IF NOT EXISTS file_fingerprints (
    path     TEXT PRIMARY KEY,
    md5      TEXT NOT NULL DEFAULT '',
    book_id  INTEGER NOT NULL DEFAULT 0,
    modified TEXT NOT NULL DEFAULT ''  -- catalog_books.modified when it was fingerprinted: Calibre may rewrite the file
);
-- A person's own decision about a book on their e-reader: it is this library
-- book, or it is not a book (a thumbnail, a guide). Kept by file fingerprint.
CREATE TABLE IF NOT EXISTS kindle_overrides (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    key     TEXT NOT NULL,
    book_id INTEGER NOT NULL DEFAULT 0,
    ignored INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, key)
);

-- Pairs of entries a person said are different books (not offered as duplicates again).
CREATE TABLE IF NOT EXISTS dup_ignores (
    a_id INTEGER NOT NULL,
    b_id INTEGER NOT NULL,
    PRIMARY KEY (a_id, b_id)
);

-- Logs the KOReader plugin sent from a device ("Send log to NovelCheck"), for troubleshooting.
CREATE TABLE IF NOT EXISTS device_logs (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    username   TEXT NOT NULL DEFAULT '',
    device     TEXT NOT NULL DEFAULT '',
    version    TEXT NOT NULL DEFAULT '',
    body       TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- What went wrong on the server (failed requests with the real cause), shown in the bug-report link.
CREATE TABLE IF NOT EXISTS error_log (
    id       INTEGER PRIMARY KEY AUTOINCREMENT,
    code     TEXT NOT NULL,
    at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    method   TEXT NOT NULL DEFAULT '',
    path     TEXT NOT NULL DEFAULT '',
    status   INTEGER NOT NULL DEFAULT 0,
    username TEXT NOT NULL DEFAULT '',
    detail   TEXT NOT NULL DEFAULT ''
);

-- The libraries a person borrows from through Libby (OverDrive): more than one is common (a city and a county library).
CREATE TABLE IF NOT EXISTS user_libby (
    user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    key      TEXT NOT NULL,
    name     TEXT NOT NULL DEFAULT '',
    position INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, key)
);

-- What each person's libraries say about the audiobook of a book they do not have as audio (checked in the
-- background and kept, so the Library can filter by "audiobook at my library" without asking every time).
CREATE TABLE IF NOT EXISTS libby_audio (
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id    INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    found      INTEGER NOT NULL DEFAULT 0,
    available  INTEGER NOT NULL DEFAULT 0,
    holds      INTEGER NOT NULL DEFAULT 0,
    copies     INTEGER NOT NULL DEFAULT 0,
    wait_days  INTEGER NOT NULL DEFAULT 0,
    url        TEXT NOT NULL DEFAULT '',
    library    TEXT NOT NULL DEFAULT '',
    checked_at INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, book_id)
);
CREATE INDEX IF NOT EXISTS idx_libby_audio_found ON libby_audio (user_id, found);

-- Debug recording (Settings, Developer): while an admin has it on, what people do is kept here for a short while
-- (pages, taps, typed text except passwords, server calls, errors), shown to the admin and added to bug reports.
CREATE TABLE IF NOT EXISTS activity_log (
    id       INTEGER PRIMARY KEY AUTOINCREMENT,
    at       TEXT NOT NULL,
    username TEXT NOT NULL DEFAULT '',
    source   TEXT NOT NULL DEFAULT '',
    kind     TEXT NOT NULL DEFAULT '',
    detail   TEXT NOT NULL DEFAULT ''
);

-- A person's own star rating of a book (1 to 5 in quarter steps), for Wrapped and trophies.
CREATE TABLE IF NOT EXISTS user_ratings (
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id    INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    stars      REAL NOT NULL,
    updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, book_id)
);

-- The star ratings last sent to a reader's Hardcover, so nothing is sent twice.
CREATE TABLE IF NOT EXISTS hardcover_rated (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    stars   REAL NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, book_id)
);

-- Corrections suggested for the Calibre library from Hardcover (Admin, Library cleanup): reviewed, then applied.
CREATE TABLE IF NOT EXISTS hc_suggestions (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    book_id    INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    calibre_id INTEGER NOT NULL,
    title      TEXT NOT NULL DEFAULT '',
    field      TEXT NOT NULL,
    current    TEXT NOT NULL DEFAULT '',
    shown      TEXT NOT NULL DEFAULT '',
    payload    TEXT NOT NULL DEFAULT '',
    confidence TEXT NOT NULL DEFAULT '',
    status     TEXT NOT NULL DEFAULT 'new',
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_hc_sugg_status ON hc_suggestions (status, calibre_id);

-- Books Calibre could not convert to EPUB (Library cleanup): the reason, and whether the owner said to
-- leave the book as it is (as_is = 1: it is not offered for converting again).
CREATE TABLE IF NOT EXISTS convert_failures (
    calibre_id TEXT PRIMARY KEY,
    title      TEXT NOT NULL DEFAULT '',
    format     TEXT NOT NULL DEFAULT '',
    reason     TEXT NOT NULL DEFAULT '',
    as_is      INTEGER NOT NULL DEFAULT 0,
    at         TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Books a person finished somewhere else and brought in with a list (Goodreads, StoryGraph…): the day they
-- finished, the pages and their own stars, so Reading stats can count them. One row per person and book.
CREATE TABLE IF NOT EXISTS imported_reads (
    user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id  INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    finished TEXT NOT NULL DEFAULT '',   -- YYYY-MM-DD; '' when the list had no day
    pages    INTEGER NOT NULL DEFAULT 0,
    rating   REAL NOT NULL DEFAULT 0,
    format   TEXT NOT NULL DEFAULT '',   -- paper, ebook or audio, when the list says
    reads    INTEGER NOT NULL DEFAULT 0, -- times read, when the list says
    PRIMARY KEY (user_id, book_id)
);

-- Books NovelCheck removed from Calibre (to Calibre's recycle bin): who, when, from which page, and the
-- title Calibre had, so a drop in the library's size can be explained later. Format removals have their own
-- log (removed_formats).
CREATE TABLE IF NOT EXISTS calibre_removals (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    at         TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    by_user    TEXT NOT NULL DEFAULT '',
    tool       TEXT NOT NULL DEFAULT '',
    calibre_id INTEGER NOT NULL,
    title      TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_calibre_removals_at ON calibre_removals(at);

-- Where a person is in a book in NovelCheck's own reader: an EPUB CFI and how far through (0 to 1).
CREATE TABLE IF NOT EXISTS reader_positions (
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id    INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    cfi        TEXT NOT NULL DEFAULT '',
    fraction   REAL NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL DEFAULT 0, -- Unix seconds
    PRIMARY KEY (user_id, book_id)
);

-- Books a friend's account checked (Check a book): their pages open for her
-- even when the family has the book. Friends never see the family's copies.
CREATE TABLE IF NOT EXISTS friend_checks (
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id    INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    checked_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, book_id)
);

-- The Audiobookshelf cleanup (api/absclean.go): when each audiobook was last
-- matched against Hardcover, and the fixes waiting for a parent because the
-- match was not certain.
CREATE TABLE IF NOT EXISTS abs_checked (
    item_id    TEXT PRIMARY KEY,
    checked_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS abs_fixes (
    item_id    TEXT PRIMARY KEY,
    title      TEXT NOT NULL,              -- as Audiobookshelf has it
    author     TEXT NOT NULL DEFAULT '',
    fix        TEXT NOT NULL,              -- audiobookshelf.Fix as JSON
    why        TEXT NOT NULL DEFAULT '',   -- why it isn't certain
    created_at INTEGER NOT NULL
);

-- Highlights and notes a person made in a book on an e-reader (KOReader), sent by the plugin and shown on the
-- book's page. key is a hash of the device, the moment and the words, so sending the same ones again adds nothing.
CREATE TABLE IF NOT EXISTS book_highlights (
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id    INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    key        TEXT NOT NULL,
    text       TEXT NOT NULL,
    note       TEXT NOT NULL DEFAULT '',
    chapter    TEXT NOT NULL DEFAULT '',
    page       TEXT NOT NULL DEFAULT '',
    taken_at   TEXT NOT NULL DEFAULT '',   -- when it was made on the device ("2026-11-12 21:04:11")
    device     TEXT NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, book_id, key)
);

-- Which e-reader reports are one Kindle: the KOReader plugin and the Kindle app on the same Kindle (kindle = its name).
CREATE TABLE IF NOT EXISTS device_links (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device  TEXT NOT NULL,
    kindle  TEXT NOT NULL,
    PRIMARY KEY (user_id, device)
);
-- Library cleanup's own log: each action's result when something wasn't done (skipped, refused, failed), with why.
CREATE TABLE IF NOT EXISTS cleanup_log (
    id     INTEGER PRIMARY KEY AUTOINCREMENT,
    at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    action TEXT NOT NULL DEFAULT '',
    text   TEXT NOT NULL DEFAULT ''
);
-- Books a person took out of their own view of the library ("Remove from my library"); nobody else is affected.
CREATE TABLE IF NOT EXISTS hidden_books (
    user_id   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id   INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    hidden_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, book_id)
);
-- Library books that left someone's e-reader, waiting for them to say: keep, remove from my library, or ask to delete.
CREATE TABLE IF NOT EXISTS kindle_left (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    device  TEXT NOT NULL DEFAULT '',
    left_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, book_id)
);
-- Words looked up in Amazon's reader (the Kindle app reads the Kindle's Vocabulary Builder), per person and book.
CREATE TABLE IF NOT EXISTS kindle_words (
    user_id   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id   INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    word      TEXT NOT NULL,
    usage     TEXT NOT NULL DEFAULT '',
    looked_at TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (user_id, book_id, word, looked_at)
);

-- What was decided about a book, kept when its row is deleted (it left every library, list and event) and put
-- back when the same book (the same norm_key) comes again, so it is not rated twice. Filled and read by two
-- triggers (internal/db/ratingmemory.go), so every way of deleting or adding a book is covered.
CREATE TABLE IF NOT EXISTS rating_memory (
    norm_key         TEXT PRIMARY KEY,
    last_id          INTEGER NOT NULL DEFAULT 0,   -- the id the book had (its found cover is stored under it)
    classification   TEXT,
    nudity           INTEGER NOT NULL DEFAULT 0,
    solo_acts        INTEGER NOT NULL DEFAULT 0,
    heavy_innuendo   INTEGER NOT NULL DEFAULT 0,
    playful_fantasy  INTEGER NOT NULL DEFAULT 0,
    dark_occult      INTEGER NOT NULL DEFAULT 0,
    demonic_presence INTEGER NOT NULL DEFAULT 0,
    summary_verdict  TEXT NOT NULL DEFAULT '',
    confidence       TEXT NOT NULL DEFAULT '',
    premise          TEXT NOT NULL DEFAULT '',
    approved         INTEGER NOT NULL DEFAULT 0,
    approved_by      TEXT NOT NULL DEFAULT '',
    age_level        INTEGER NOT NULL DEFAULT 0,
    age_set_by       TEXT NOT NULL DEFAULT '',
    spice_level      INTEGER,
    spice_reason     TEXT NOT NULL DEFAULT '',
    rules_version    INTEGER NOT NULL DEFAULT 0,
    flags_version    INTEGER NOT NULL DEFAULT 0,
    content_version  INTEGER NOT NULL DEFAULT 0,
    content_amounts  TEXT NOT NULL DEFAULT '',
    genres           TEXT NOT NULL DEFAULT '',
    kind             TEXT NOT NULL DEFAULT '',
    genre_source     TEXT NOT NULL DEFAULT '',
    hc_rating        REAL NOT NULL DEFAULT 0,
    hc_ratings       INTEGER NOT NULL DEFAULT 0,
    hc_rated_at      INTEGER NOT NULL DEFAULT 0,
    hc_warnings      TEXT NOT NULL DEFAULT '',
    hc_moods         TEXT NOT NULL DEFAULT '',
    hc_genres        TEXT NOT NULL DEFAULT '',
    hc_id            INTEGER NOT NULL DEFAULT 0,
    big_rules        INTEGER NOT NULL DEFAULT 0,
    analysis_model   TEXT NOT NULL DEFAULT '',
    analyzed_at      DATETIME,
    saved_at         INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS content_memory (
    norm_key TEXT NOT NULL,
    key      TEXT NOT NULL,
    source   TEXT NOT NULL DEFAULT 'ai',
    PRIMARY KEY (norm_key, key)
);
CREATE TABLE IF NOT EXISTS flag_memory (
    norm_key TEXT NOT NULL,
    flag_id  INTEGER NOT NULL,
    PRIMARY KEY (norm_key, flag_id)
);

-- Reading summaries (api/summaries.go): which of the weekly, monthly and yearly notices a person wants (no row = all
-- three), and which period each notice was sent for, so it goes out once.
CREATE TABLE IF NOT EXISTS summary_prefs (
    user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    week    INTEGER NOT NULL DEFAULT 1,
    month   INTEGER NOT NULL DEFAULT 1,
    year    INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS summary_sent (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    period  TEXT NOT NULL,          -- w:2026-11-09 (the Monday), m:2026-10 or y:2026
    sent_at INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, period)
);

-- Phone notices a person switched off (api/noticeprefs.go): one row per kind; no row = on. Devices that were set to
-- "Only problems" before the switches existed become "everyday events" off (the second statement makes this run once).
CREATE TABLE IF NOT EXISTS push_mutes (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind    TEXT NOT NULL,
    PRIMARY KEY (user_id, kind)
);
INSERT OR IGNORE INTO push_mutes (user_id, kind) SELECT DISTINCT user_id, 'events' FROM push_subscriptions WHERE scope = 'problems';
UPDATE push_subscriptions SET scope = 'all' WHERE scope = 'problems';

-- The book page's "From Hardcover" answers (api/hcmore.go), kept so a restart or a week later is not a 13 second wait.
CREATE TABLE IF NOT EXISTS hc_more_cache (
    hc_id INTEGER PRIMARY KEY,
    data  TEXT NOT NULL,
    at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Library books that were on an e-reader at its last backup: the library has the file, so the backup holds only this note.
CREATE TABLE IF NOT EXISTS backup_books (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device  TEXT NOT NULL,
    path    TEXT NOT NULL,                 -- where it is on the e-reader
    size    INTEGER NOT NULL DEFAULT 0,    -- of the file there
    book_id INTEGER REFERENCES books(id) ON DELETE SET NULL, -- NULL: it has left the library since
    PRIMARY KEY (user_id, device, path)
);

-- Book files from an e-reader's backup that the library doesn't have. The ones marked to be added go into Calibre by themselves
-- (api/backupadd.go); the others wait for an admin (E-readers & Delivery), with the reason in why.
CREATE TABLE IF NOT EXISTS kindle_unknown (
    id       INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device   TEXT NOT NULL DEFAULT '',
    path     TEXT NOT NULL,
    filename TEXT NOT NULL,
    title    TEXT NOT NULL DEFAULT '',
    author   TEXT NOT NULL DEFAULT '',
    size     INTEGER NOT NULL DEFAULT 0,
    seen_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (user_id, path)
);

-- Things the admin asked for in the app that a Kindle does at its next sync (Admin → Library → Kindle tasks): the
-- plugin asks for the waiting ones, does them and reports back. Only a fixed list of kinds exists.
CREATE TABLE IF NOT EXISTS kindle_tasks (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device     TEXT NOT NULL DEFAULT '',          -- '' = whichever Kindle checks in first
    kind       TEXT NOT NULL,                     -- backup, tidy, crashlogs, delete_books, download_books, move_books
    args       TEXT NOT NULL DEFAULT '{}',
    status     TEXT NOT NULL DEFAULT 'waiting',   -- waiting, done, failed, skipped, canceled
    note       TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    done_at    DATETIME
);

-- "Show on my pages" per person and library (Libraries page). No row = the default: shown, except that an
-- admin starts with other people's private libraries off.
CREATE TABLE IF NOT EXISTS catalog_views (
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    catalog_id INTEGER NOT NULL REFERENCES catalogs(id) ON DELETE CASCADE,
    shown      INTEGER NOT NULL,
    PRIMARY KEY (user_id, catalog_id)
);

-- Who added which Calibre book by drag and drop (so they can fix its title afterwards, and only theirs).
CREATE TABLE IF NOT EXISTS upload_log (
    calibre_id TEXT NOT NULL,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    at         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (calibre_id, user_id)
);

-- 2.0: a person's own level for a book ("I disagree"), kept with what the AI said then, so the AI can be scored.
CREATE TABLE IF NOT EXISTS rating_feedback (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    book_id       INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    user_id       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    level         INTEGER NOT NULL CHECK (level BETWEEN 0 AND 5),
    ai_level      INTEGER,
    model         TEXT NOT NULL DEFAULT '',
    rules_version INTEGER NOT NULL DEFAULT 0,
    note          TEXT NOT NULL DEFAULT '',
    created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (book_id, user_id)
);

-- 2.0: a person asks for a book (a kid asks a parent); a parent says yes or no.
CREATE TABLE IF NOT EXISTS book_requests (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title      TEXT NOT NULL,
    author     TEXT NOT NULL DEFAULT '',
    note       TEXT NOT NULL DEFAULT '',
    book_id    INTEGER REFERENCES books(id) ON DELETE SET NULL,
    status     TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'declined', 'done')),
    answer     TEXT NOT NULL DEFAULT '',
    decided_by TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    decided_at DATETIME
);

-- 2.0: an item on the Home inbox that a person set aside until a day.
CREATE TABLE IF NOT EXISTS inbox_snooze (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    item    TEXT NOT NULL,
    until   DATETIME NOT NULL,
    PRIMARY KEY (user_id, item)
);

-- 2.1.23: what a book's own first pages say it is (title and author as printed), read by the AI, so an unsure book can be named
-- or an unsure duplicate settled. An empty title means it was tried and the pages did not say (retried after a month).
CREATE TABLE IF NOT EXISTS book_identity (
    book_id INTEGER PRIMARY KEY REFERENCES books(id) ON DELETE CASCADE,
    title   TEXT NOT NULL DEFAULT '',
    author  TEXT NOT NULL DEFAULT '',
    isbn    TEXT NOT NULL DEFAULT '', -- the ISBN printed on its copyright page (or in its package), when valid
    at      INTEGER NOT NULL DEFAULT 0
);
-- Reading sessions for the reading log: measured ones (KOReader's page turns, NovelCheck's reader) with real
-- minutes and pages. KOReader's rows are replaced whenever its statistics file arrives; the reader's are keyed by
-- the id the browser gave the session.
CREATE TABLE IF NOT EXISTS reading_sessions (
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    source     TEXT NOT NULL,                -- 'koreader', 'app' or 'xteink'
    sid        TEXT NOT NULL,                -- the session's own key within its source
    book_id    INTEGER REFERENCES books(id) ON DELETE SET NULL,
    title      TEXT NOT NULL DEFAULT '',
    authors    TEXT NOT NULL DEFAULT '',
    device     TEXT NOT NULL DEFAULT '',
    started_at INTEGER NOT NULL,             -- Unix seconds
    ended_at   INTEGER NOT NULL,
    seconds    INTEGER NOT NULL DEFAULT 0,   -- time actually reading
    pages      INTEGER NOT NULL DEFAULT 0,   -- pages turned (the reader's own pages)
    from_pct   REAL NOT NULL DEFAULT 0,      -- 0..1
    to_pct     REAL NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, source, sid)
);
CREATE INDEX IF NOT EXISTS idx_reading_sessions_time ON reading_sessions(user_id, ended_at);
-- Every place a reader synced (KOReader-style progress sync), so reading on a device that sends only its place
-- (an Xteink, the Kindle app) can be shown as an estimated session.
CREATE TABLE IF NOT EXISTS reading_marks (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    device  TEXT NOT NULL DEFAULT '',
    pct     REAL NOT NULL,
    at      INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_reading_marks ON reading_marks(user_id, book_id, at);
-- Gift lists: books a family member would like as a present. Others can mark "I'll buy this"; the person the gift is
-- for never sees who (or whether anyone) is buying.
CREATE TABLE IF NOT EXISTS gift_ideas (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    for_user   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id    INTEGER REFERENCES books(id) ON DELETE SET NULL,
    title      TEXT NOT NULL,
    author     TEXT NOT NULL DEFAULT '',
    note       TEXT NOT NULL DEFAULT '',
    buyer      INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_gift_ideas_for ON gift_ideas(for_user);
-- Reading challenges: a board of squares ("a book with a map") each person fills with books, or a family goal
-- (a number of books or hours by a date). Squares keep the rule that matches books and, for the AI's searches,
-- the books it found (JSON).
CREATE TABLE IF NOT EXISTS challenges (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT NOT NULL,
    kind       TEXT NOT NULL DEFAULT 'board' CHECK (kind IN ('board', 'goal')),
    goal       INTEGER NOT NULL DEFAULT 0,
    unit       TEXT NOT NULL DEFAULT 'books' CHECK (unit IN ('books', 'hours')),
    verified   INTEGER NOT NULL DEFAULT 1,   -- 1: story squares take only books NovelCheck read, with a passage as proof
    starts     TEXT NOT NULL,                -- YYYY-MM-DD
    ends       TEXT NOT NULL,                -- YYYY-MM-DD, the last day
    created_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS challenge_squares (
    challenge_id INTEGER NOT NULL REFERENCES challenges(id) ON DELETE CASCADE,
    pos          INTEGER NOT NULL,
    prompt       TEXT NOT NULL,
    rule         TEXT NOT NULL DEFAULT 'pick',
    meaning      TEXT NOT NULL DEFAULT '',   -- what counts, in one plain sentence (the AI's, or the maker's)
    picks        TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (challenge_id, pos)
);
CREATE TABLE IF NOT EXISTS challenge_marks (
    challenge_id INTEGER NOT NULL REFERENCES challenges(id) ON DELETE CASCADE,
    user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    pos          INTEGER NOT NULL,
    book_id      INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    at           INTEGER NOT NULL,
    PRIMARY KEY (challenge_id, user_id, pos)
);
-- A cover's main colors (package challenge), worked out once per book.
CREATE TABLE IF NOT EXISTS book_colors (
    book_id INTEGER PRIMARY KEY REFERENCES books(id) ON DELETE CASCADE,
    colors  TEXT NOT NULL DEFAULT ''
);
-- A person's daily reading goal: minutes a day, an optional reminder time ("20:30", in their own time zone), whether
-- listening counts, and the day the last reminder went out.
CREATE TABLE IF NOT EXISTS reading_goals (
    user_id       INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    minutes       INTEGER NOT NULL DEFAULT 20,
    remind_at     TEXT NOT NULL DEFAULT '',
    listening     INTEGER NOT NULL DEFAULT 1,
    tz            TEXT NOT NULL DEFAULT '',
    last_reminded TEXT NOT NULL DEFAULT ''
);
-- Series news: when each series was last looked up at Hardcover, and which "next book" notices went to whom.
CREATE TABLE IF NOT EXISTS series_checked (
    name       TEXT PRIMARY KEY COLLATE NOCASE,
    checked_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS series_alerts (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    series  TEXT NOT NULL COLLATE NOCASE,
    title   TEXT NOT NULL COLLATE NOCASE,
    at      INTEGER NOT NULL,
    PRIMARY KEY (user_id, series, title)
);
-- When a wish was last found ready to borrow at a Libby library (so the notice isn't repeated for two weeks).
CREATE TABLE IF NOT EXISTS libby_wish_alerts (
    wish_id INTEGER PRIMARY KEY REFERENCES wishlist(id) ON DELETE CASCADE,
    at      INTEGER NOT NULL
);
-- "Wrong book?" on the Kindle page: this e-reader book (by its fingerprint, else its file name) is not that library
-- book. The matcher skips that book for it and may still find the right one.
CREATE TABLE IF NOT EXISTS device_wrong (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    key     TEXT NOT NULL,
    book_id INTEGER NOT NULL,
    PRIMARY KEY (user_id, key, book_id)
);
-- The smart library: what NovelCheck learned reading a book once (package facts), kept so nothing is read again.
-- book_facts.words and grade are measured without AI; done_at 0 means the parts aren't all read yet.
CREATE TABLE IF NOT EXISTS book_facts (
    book_id   INTEGER PRIMARY KEY REFERENCES books(id) ON DELETE CASCADE,
    words     INTEGER NOT NULL DEFAULT 0,
    grade     REAL NOT NULL DEFAULT 0,
    parts     INTEGER NOT NULL DEFAULT 0,
    done_at   INTEGER NOT NULL DEFAULT 0,
    model     TEXT NOT NULL DEFAULT '',
    error     TEXT NOT NULL DEFAULT '',
    questions TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS book_parts (
    book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    idx     INTEGER NOT NULL,
    words   INTEGER NOT NULL,
    from_pct REAL NOT NULL,
    to_pct   REAL NOT NULL,
    label   TEXT NOT NULL DEFAULT '',
    recap   TEXT NOT NULL DEFAULT '',
    people  TEXT NOT NULL DEFAULT '[]',
    themes  TEXT NOT NULL DEFAULT '',   -- "christmas,winter"
    heavy   TEXT NOT NULL DEFAULT '',   -- "violence,death"; only counts when checked says so (older versions put guesses here)
    when_key TEXT NOT NULL DEFAULT '',  -- the holiday or season the story is in there
    why     TEXT NOT NULL DEFAULT '',   -- why it has no recap or no themes (no recap and no reason: it is asked for again)
    checked TEXT NOT NULL DEFAULT '',   -- looked through for heavy scenes: '' not yet, 'yes', or why not all of it could be
    PRIMARY KEY (book_id, idx)
);
-- How much of each read book each theme is part of (worked out from book_parts when the book is finished).
CREATE TABLE IF NOT EXISTS book_themes (
    book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    theme   TEXT NOT NULL,
    share   REAL NOT NULL,
    match    REAL NOT NULL DEFAULT -1,     -- how well it matches, 0 to 1 (-1: not worked out, use share)
    set_then INTEGER NOT NULL DEFAULT 0,   -- the story is set at this holiday or season
    PRIMARY KEY (book_id, theme)
);
CREATE INDEX IF NOT EXISTS idx_book_themes ON book_themes(theme, share);

-- A person's own fields on books ("Gift from", "Lent to"): private to them, shown on the book's page, sortable by value.
CREATE TABLE IF NOT EXISTS field_defs (
    id      INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name    TEXT NOT NULL,
    kind    TEXT NOT NULL CHECK (kind IN ('text', 'date', 'number', 'yesno')),
    UNIQUE (user_id, name)
);
CREATE TABLE IF NOT EXISTS field_values (
    user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id  INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    field_id INTEGER NOT NULL REFERENCES field_defs(id) ON DELETE CASCADE,
    value    TEXT NOT NULL,
    PRIMARY KEY (user_id, book_id, field_id)
);
CREATE INDEX IF NOT EXISTS idx_field_values_field ON field_values(field_id, value);

-- Readwise: a person's access token, and which highlights have been sent (so each goes once).
CREATE TABLE IF NOT EXISTS readwise_tokens (
    user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    token   TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS readwise_sent (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    key     TEXT NOT NULL,
    PRIMARY KEY (user_id, book_id, key)
);

-- Read-only keys for a person's own scripts (they can read what the person can read, never change anything, never reach
-- the admin pages). Only a digest of the key is kept; the key itself is shown once, when it is made.
CREATE TABLE IF NOT EXISTS api_keys (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name      TEXT NOT NULL,
    digest    TEXT NOT NULL UNIQUE,
    created_at INTEGER NOT NULL,
    last_used  INTEGER NOT NULL DEFAULT 0,
    diagnostics INTEGER NOT NULL DEFAULT 0, -- 1: may also read the server's errors and health (an admin's key only)
    agent INTEGER NOT NULL DEFAULT 0, -- 1: an agent key (a parent's only): an AI app may also check, rate and deep scan books
    expires_at INTEGER NOT NULL DEFAULT 0, -- unix seconds; 0 = never
    connector INTEGER NOT NULL DEFAULT 0 -- the version of the connector's tool list the AI app has; 0 = not used yet
);

-- Highlights and bookmarks an e-reader keeps in step through its own sync (an Xteink's "CrossPoint extras"), as it sent
-- them, so another reader gets them back unchanged. Highlights also go to book_highlights, for people to read.
CREATE TABLE IF NOT EXISTS reader_items (
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind       TEXT NOT NULL,              -- 'clippings' or 'bookmarks'
    document   TEXT NOT NULL,              -- the book file's fingerprint, as in kosync_progress
    id         TEXT NOT NULL,              -- the reader's own id for it
    revision   INTEGER NOT NULL,           -- goes up with every change; a reader asks for what came after the last it saw
    deleted    INTEGER NOT NULL DEFAULT 0, -- kept, so a reader that syncs later deletes it too
    body       TEXT NOT NULL DEFAULT '{}',
    updated_at INTEGER NOT NULL,           -- Unix seconds
    PRIMARY KEY (user_id, kind, document, id)
);
CREATE INDEX IF NOT EXISTS idx_reader_items ON reader_items(user_id, kind, document, revision);
-- How long a book was read on one day, from an e-reader that counts by the day (an Xteink). A day sent again keeps the
-- larger value. The reading log shows what its timed sittings leave over (reading_sessions, source 'xteink').
CREATE TABLE IF NOT EXISTS reader_days (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book    TEXT NOT NULL,                 -- 'b<book id>', or 't<title>' for a book NovelCheck doesn't know
    day     TEXT NOT NULL,                 -- YYYY-MM-DD, the reader's own day
    seconds INTEGER NOT NULL,
    PRIMARY KEY (user_id, book, day)
);
-- Where a book's own story ends in its file, as a share of the text (1: at the end). A sample of the next book, "Also by" and
-- the like come after it, so someone who got that far has finished the book.
CREATE TABLE IF NOT EXISTS story_ends (
    book_id  INTEGER PRIMARY KEY REFERENCES books(id) ON DELETE CASCADE,
    modified TEXT NOT NULL DEFAULT '',     -- Calibre's last change to the file it was read from
    part     REAL NOT NULL
);
-- Books someone says they haven't read, whatever a reader, a list or Hardcover says, until they read them after that.
CREATE TABLE IF NOT EXISTS not_read (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    at      INTEGER NOT NULL,              -- Unix seconds
    PRIMARY KEY (user_id, book_id)
);
CREATE INDEX IF NOT EXISTS idx_reading_sessions_book ON reading_sessions(user_id, book_id, ended_at);
-- Where a book stands in a series that someone else's list (Hardcover) names it in and Calibre doesn't: number 12 of the
-- novellas, filed as book 5.7 of the main series.
CREATE TABLE IF NOT EXISTS series_places (
    series       TEXT NOT NULL COLLATE NOCASE,
    book_id      INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    series_index REAL NOT NULL,
    PRIMARY KEY (series, book_id)
);
