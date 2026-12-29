-- The plugin's window: every module of the plugin with stand-ins for KOReader's own (koreader.lua): lua window.lua <plugin folder> <json.lua>
local folder, J = arg[1], dofile(arg[2])
local K = dofile(arg[0]:match('^(.*)/') .. '/koreader.lua')(J)
local NC = assert(loadfile(folder .. '/main.lua'))()
assert(#NC.load_errors == 0, table.concat(NC.load_errors, '\n'))

-- NovelCheck, made up: its answers by the beginning of a path (a table, a text, a code, a function that gives one of those, or false:
-- no answer at all), and what it was asked
local answers, asked = {}, {}
function NC:request(path, file, body)
  asked[#asked + 1] = { path = path, body = body and J:decode(body) }
  local best
  for p in pairs(answers) do if path:sub(1, #p) == p and (not best or #p > #best) then best = p end end
  local a = answers[best]
  if type(a) == 'function' then a = a() end
  if a == false then return nil, 'timeout' end
  if type(a or 404) == 'number' then return a or 404, '{}' end
  if file then K.files[file] = a end
  return 200, type(a) == 'table' and J:encode(a) or a
end
local reports = 0
function NC:reportQuietly() reports = reports + 1 end
local ui = { menu = { registerToMainMenu = function() end }, switchDocument = function(_, path) K.opened = path end }
package.preload['apps/reader/readerui'] = function() return { showReader = function(_, path) K.opened = path end } end
local nc = NC:new{ ui = ui }

-- see checks what the screen says; a line may be a part of what is there, false is any line
local function see(what, want)
  local got = K.lines(NC.window)
  for i, text in ipairs(want) do
    assert(not text or got[i] == text, ('%s, line %d:\n  %s\nand not\n  %s\nin\n%s'):format(what, i, tostring(got[i]), tostring(text), table.concat(got, '\n')))
  end
  return got
end
local function tap(name)
  local it = assert(K.find(NC.window, name), 'nothing to tap: ' .. name .. ' in\n' .. table.concat(K.lines(NC.window), '\n'))
  ;(it.tap or it.callback)()
end
local function said(text)
  local w = table.remove(K.shown)
  assert(w and w.text and w.text:find(text, 1, true), text .. ' is not in: ' .. tostring(w and (w.text or w.title)))
  return w
end
local TABS = 'Reading | Nightstand | New | Search | More'
local DAY, TODAY = 86400, '2026-12-29'

-- ----- how far a book is read, here and elsewhere
K.files['/ko/settings/statistics.sqlite3'] = ''
local quay = '/books/NovelCheck/The-Iron-Quay.epub'
local function place(here, there, minutes)
  K.files[quay], K.read[quay] = here and 'x' or nil, here and { percent_finished = here[1], partial_md5_checksum = 'quay' } or nil
  K.history[1] = here and { file = quay, text = 'The-Iron-Quay.epub', time = K.now - here[2] } or nil
  K.today[1], K.today[2] = { 'quay' }, { (minutes or 0) * 60 }
  nc:lookAtHistory()
  return nc:placeOf({ url = '/kosync/plugin/book/2/The-Iron-Quay.epub', there = there })
end
for i, c in ipairs({
  { { .46, 600 }, nil, 35, '35 min today', 46 }, { { .46, 600 }, nil, 75, '1 h 15 min today', 46 }, { { .464, 600 }, nil, 0, 'Read today', 46 },
  { nil, { percent = 12, device = 'Xteink', day = '2026-12-28', at = K.now - DAY }, 0, 'Last read yesterday · 12% on Xteink', 12, true },
  { nil, { percent = 12, device = 'Xteink', day = '2026-12-24' }, 0, 'Last read Dec 24 · 12% on Xteink', 12, true }, -- an older NovelCheck does not say when
  { { .46, 3 * DAY }, { percent = 60, device = 'Xteink', day = TODAY, at = K.now - 60 }, 0, 'Read today · 60% on Xteink', 60, true },
  { { .46, 600 }, { percent = 60, device = 'Xteink', day = '2026-12-28', at = K.now - DAY }, 0, 'Read today', 46 }, -- the newest counts, not the furthest
  { { .46, 3 * DAY }, { percent = 46, device = 'Xteink', day = TODAY, at = K.now - 60 }, 0, 'Read today', 46 },
  { { .46, 3 * DAY }, { percent = 60, device = 'Kindle', day = TODAY, at = K.now - 60, here = true }, 0, 'Read today', 60 },
  { nil, nil, 0, 'Not on this Kindle', 0 },
}) do
  local p = place(c[1], c[2], c[3])
  assert(p.line == c[4] and p.percent == c[5] and not p.away == not c[6], i .. ': ' .. tostring(p.line) .. ', ' .. p.percent .. '%')
end

-- ----- not connected, and then connected
nc:openWindow()
see('not connected', { 'Reading | 8:10 PM   81% | ✕', 'This device is not connected to NovelCheck yet.', 'Connect…', 'Not sent to NovelCheck yet', TABS })
assert(#asked == 0, 'asked without knowing whom')
tap('Connect…')
local dialog = table.remove(K.shown)
dialog.getFields = function() return { 'http://home/', 'sam', ' sam ', '', '' } end
dialog.buttons[1][2].callback()
K.pass(40)
assert(K.settings:readSetting('server') == 'http://home' and K.settings:readSetting('code') == 'sam' and reports == 1, 'NovelCheck hears at once what is here')
nc:back()
assert(not NC.window, 'back on the first screen closes the window')
K.now, asked, reports = K.now - 40, {}, 0

-- ----- the first screen
place({ .46, 600 }, nil, 35)
local function book(id, title, more)
  local b = { id = id, title = title, author = 'Mara Ellison', level = 1, status = 'queued', url = '/kosync/plugin/book/' .. id .. '/' .. title:gsub(' ', '-') .. '.epub', there = J.null }
  for k, v in pairs(more or {}) do b[k] = v end
  return b
end
local winter = book(5, 'Winter at Fallow House', { author = 'Priya Anand', level = 0, status = 'reading', there = { percent = 12, device = 'Xteink', day = '2026-12-28', at = K.now - DAY, here = false } })
local ferry = { id = 4, title = 'Night Ferry', author = 'Mara Ellison', place = 'The Lost Logs #2', missing = 'Not in your library', have = false, n = 4, of = 9 }
local iron = book(2, 'The Iron Quay', { status = 'reading', series = 'Tidewater #2', after = ferry, on_device = true })
local list = { books = { winter, iron, book(9, 'The Quiet Harbor', { author = 'Tomas Reed', series = 'Harbor Lights #1', on_device = true, filename = 'quiet (2).epub' }),
  book(12, 'The Lantern Keeper', { status = 'queued', level = J.null }), book(13, 'Low Water', { url = '' }) } }
answers['/kosync/plugin/up-next'] = list
nc:openWindow()
see('before the answer', { false, 'One moment…' })
K.pass(1)
assert(asked[1].path == '/kosync/plugin/up-next?after=1&device=Kindle', asked[1].path)
see('the first screen', { 'Reading | 8:10 PM   81% | ✕',
  'The Iron Quay | The Iron Quay | Mara Ellison | Tidewater #2 › | 35 min today | 46%', -- the last one read first
  'Winter at Fallow House | Winter at Fallow House | Priya Anand | Last read yesterday · 12% on Xteink | 12%',
  'Next in the series | 4 of 9', 'Night Ferry | Mara Ellison · Not in your library | The Lost Logs #2 | Request',
  'Your Nightstand | 5 books', 'The Quiet Harbor | Tomas Reed · Spice level 1 | Harbor Lights #1 | On Kindle', 'Not sent to NovelCheck yet', TABS })
answers['/kosync/plugin/wish'] = 500
tap('Request')
K.pass(1)
said('Could not reach NovelCheck.')
answers['/kosync/plugin/wish'] = 409 -- asked for before
tap('Request')
K.pass(1)
assert(asked[#asked].path == '/kosync/plugin/wish' and asked[#asked].body.book_id == 4 and asked[#asked].body.format == 'ebook')
said('It is on the wishlist now.')
see('asked for', { false, false, false, false, 'Night Ferry | Mara Ellison · Not in your library | The Lost Logs #2 | Requested' })
ferry.asked = true
answers['/kosync/plugin/cover/2?size=s'] = 'a picture'
NC.cover_tried = {}
nc:redraw()
K.pass(1)
see('with a cover', { false, '[cover-2.jpg] | The Iron Quay | Mara Ellison | Tidewater #2 › | 35 min today | 46%' })
tap('The Iron Quay')
assert(K.opened == quay and not NC.window, 'a tap on a card goes on reading')

for i = 20, 24 do list.books[#list.books + 1] = book(i, 'Book ' .. i, { status = 'reading' }) end
nc:openWindow()
K.pass(1)
assert(see('many books being read', {})[5]:find('^1 of 3', 1) or see('', {})[5]:find('1 of 3', 1, true), 'three on a page')
nc:turnPage(1)
nc:turnPage(1)
assert(not table.concat(see('page 3', {}), '\n'):find('Your Nightstand'), 'the rest is only on the first page')
for _ = 20, 24 do table.remove(list.books) end
iron.after = { id = 9, title = 'The Quiet Harbor', author = 'Tomas Reed', url = 'x/quiet.epub', on_device = true, level = 1, n = 2, of = 3 }
nc:openWindow()
K.pass(1)
see('the next one is on the Nightstand too', { false, false, false, 'Next in the series | 2 of 3', 'The Quiet Harbor | Tomas Reed · Spice level 1 | On Kindle', 'Your Nightstand | 5 books', 'The Lantern Keeper | Mara Ellison · Not rated yet | Download' })
iron.after = ferry

-- ----- lists: what can be done with a book, and getting it
nc:openTab('nightstand')
K.pass(1)
see('the Nightstand', { 'Nightstand | 8:10 PM   81% | ✕', '5 books | Download all 2 that are not here ›', 'Winter at Fallow House | Priya Anand · Spice level 0 | Download',
  'The Iron Quay | Mara Ellison · Spice level 1 | Tidewater #2 | On Kindle', false, 'The Lantern Keeper | Mara Ellison · Not rated yet | Download', 'Low Water | Mara Ellison · Spice level 1 | No file' })
NC.getting[12] = true
nc:redraw()
see('one is on its way', { false, '5 books', false, false, false, 'The Lantern Keeper | Mara Ellison · Not rated yet | Downloading…' })
NC.getting[12] = nil
nc:redraw()
answers['/kosync/plugin/book/5/'], answers['/kosync/plugin/book/12/'] = 'a book', 'a book'
tap('Download')
see('on its way', { false, '5 books', 'Winter at Fallow House | Priya Anand · Spice level 0 | Downloading…' })
K.pass(1)
see('here', { false, '5 books', 'Winter at Fallow House | Priya Anand · Spice level 0 | On Kindle' })
assert(reports == 1 and K.files['/books/NovelCheck/Winter-at-Fallow-House.epub'] == 'a book' and not K.files['/books/NovelCheck/Winter-at-Fallow-House.epub.part'])
K.files['/books/NovelCheck/Winter-at-Fallow-House.epub'] = nil
answers['/kosync/plugin/book/5/'] = false
nc:redraw()
asked = {}
tap('5 books')
K.pass(1)
said('The download failed.\nWinter at Fallow House')
assert(#asked == 1 and next(NC.getting) == nil, 'without an answer the other books are not tried')

-- ----- without Wi-Fi, and when NovelCheck has trouble
K.wifi = false
nc:openTab('nightstand')
assert(see('kept', { false, '5 books | Download all 2 that are not here ›' })[8] == 'Offline: this is from 8:10 PM' and K.wanted_wifi == 0, 'what was kept shows, and Wi-Fi stays off')
nc:openTab('new')
see('nothing kept', { false, 'There is no Wi-Fi.', 'Try again', TABS })
assert(K.wanted_wifi == 1, 'KOReader is asked for Wi-Fi')
K.wifi = true
answers['/kosync/plugin/new'] = { books = { book(9, 'The Quiet Harbor') } }
NC.window:onNetworkConnected()
K.pass(1)
see('Wi-Fi is back', { false, 'Latest arrivals | 1 book', 'The Quiet Harbor | Mara Ellison · Spice level 1 | Download' })
K.files['/ko/cache/novelcheck/new.json'] = nil
answers['/kosync/plugin/new'] = '<html>'
nc:openTab('new')
K.pass(1)
see('nonsense', { false, 'NovelCheck answered something unexpected.', 'Try again' })
for answer, note in pairs({ [false] = 'Offline: this is from 8:10 PM', [502] = 'Could not reach NovelCheck.', [401] = 'Wrong username or sync code.' }) do
  answers['/kosync/plugin/up-next'] = answer
  nc:openTab('nightstand')
  K.pass(1)
  assert(see('no list', { false, '5 books | Download all 2 that are not here ›' })[8] == note, note)
end
answers['/kosync/plugin/up-next'] = list

-- ----- shelves: a row opens the list of it
answers['/kosync/plugin/discover'] = { rows = { { title = 'Popular in the family', books = { iron } } } }
nc:showDiscover()
K.pass(1)
see('Discover', { '‹ Discover | 8:10 PM   81% | ✕', 'Popular in the family | 1 book | ›' })
tap('Popular in the family')
see('one of its rows', { false, 'Popular in the family | 1 book', 'The Iron Quay | Mara Ellison · Spice level 1 | Tidewater #2 | On Kindle' })
answers['/kosync/plugin/collections'] = { collections = { { id = 7, name = 'Harbor books', books = 2, about = J.null, ai = true } } }
answers['/kosync/plugin/collection/7'] = { books = { winter, iron } }
nc:showCollections()
K.pass(1)
see('the collections', { false, 'Harbor books | 2 books · made by AI | ›' })
tap('Harbor books')
K.pass(1)
see('a collection', { false, 'Harbor books | 2 books', 'Winter at Fallow House | Priya Anand · Spice level 0 | Download' })

-- ----- a series, open at the next one
local books = {}
for i = 1, 12 do books[i] = { id = 30 + i, title = 'Log ' .. i, level = 1, order = tostring(i), mine = i < 9 and 'finished' or i == 9 and 'reading' or '', url = '/kosync/plugin/book/' .. i .. '/log-' .. i .. '.epub', there = i == 9 and { percent = 7, device = 'Xteink', day = TODAY, at = K.now } or J.null, also = i == 10 and 'Tidewater: The Lost Logs #1' or J.null } end
answers['/kosync/plugin/series/2'] = { name = 'Tidewater', next = 40, books = books, gaps = { { at = 10, order = '9.1', place = 'The Lost Logs #1', missing = 'Not in your library' }, { at = 99, order = '14', place = 'Tidewater #14', missing = 'Comes out in 2099' } } }
nc:openTab('nightstand')
nc:showSeries(2)
K.pass(1)
local got = see('a series', { '‹ The series in order | 8:10 PM   81% | ✕', 'Tidewater | 8 of 14 read' })
local all = table.concat(got, '\n')
assert(all:find('9 | Log 9 | Reading · 7% | Download', 1, true) and all:find('Download\n9.1 | The Lost Logs #1 | Not in your library\n10 | Log 10 | Read next · Spice level 1 | Tidewater: The Lost Logs #1 | Download', 1, true), all)
assert(NC.window.screens[2].page == 2 and not all:find('Log 1 ', 1, true), 'opens where the next one is')
nc:turnPage(-1)
see('its first page', { false, false, '1 | Log 1 | Spice level 1 | Finished' })
asked = {}
nc:back()
see('back', { 'Nightstand | 8:10 PM   81% | ✕' })
K.pass(1)
assert(asked[1].path:find('up-next', 1, true), 'what was done on the other screen may have changed this one')

-- ----- a book's page
local info = { id = 2, title = 'The Iron Quay', author = 'Mara Ellison', series = 'Tidewater', series_index = 2, level = 1, reason = 'One short kiss', url = '/kosync/plugin/book/2/The-Iron-Quay.epub', in_library = true, on_device = true,
  queue = 'reading', status = 'analyzed', request = { 'audio' }, wished = J.null, genres = { 'Fantasy' }, content = J.null, summary = ('A long story about a harbor. '):rep(200), hc_rating = 4.12, hc_ratings = 2130, my_stars = J.null, there = J.null }
answers['/kosync/plugin/info/2'] = info
nc:showBook(iron)
K.pass(1)
got = see('a book', { '‹ Nightstand | 8:10 PM   81% | ✕', '[cover-2.jpg] | The Iron Quay | Mara Ellison | Tidewater #2 › | Spice level 1: Sweet Romance | You are at 46% · 35 min today', 'Open | Remove from Nightstand', 'Request the audiobook' })
assert(got[5]:find('^Why this level: One short kiss\n\nA long story') and got[5]:find('★ 4.1 from 2130 Hardcover readers', 1, true))
local s, line = NC.window.screens[2], 1
assert(s.pages > 2)
for page = 1, s.pages do -- every line of the text is on one page, and only on one
  local text = NC.window[1][1][2]
  text = text[#text]
  assert(text.virtual_line_num == line, 'page ' .. page .. ' begins at line ' .. text.virtual_line_num .. ', not ' .. line)
  line = line + text:getSize().lines
  if page == s.pages then assert(line == text:getAllLineCount() + 1, 'the end is missing') end
  see('page ' .. page, {})
  nc:turnPage(1)
end
nc:turnPage(-9)
info.queue, info.on_device, K.files[quay] = '', false, nil
nc:load(s)
K.pass(1)
see('not here', { false, false, 'Download | Add to Nightstand' })
NC.getting[2] = true
nc:redraw()
see('on its way', { false, false, 'Downloading… | Add to Nightstand' })
NC.getting[2] = nil
nc:redraw()
answers['/kosync/plugin/book/2/'] = function()
  info.queue = 'queued'
  return 'a book'
end
tap('Download')
K.pass(1)
see('on the Nightstand with it', { false, false, 'Open | Remove from Nightstand' })
tap('Remove from Nightstand')
K.pass(1)
assert(asked[#asked - 1].path == '/kosync/plugin/nightstand/remove' or asked[#asked].path == '/kosync/plugin/nightstand/remove')
said('Taken off your Nightstand.')

answers['/kosync/plugin/info/4'] = { id = 4, title = 'Night Ferry', author = 'Mara Ellison', in_library = false, url = '', request = { 'ebook', 'audio' }, status = 'pending' }
answers['/kosync/plugin/free'] = { free = true, from = 'Project Gutenberg', can_add = true }
nc:showBook(ferry)
K.pass(1)
see('a missing book', { '‹ The Iron Quay | 8:10 PM   81% | ✕', false, 'Not in your library. A free copy is available (Project Gutenberg).', 'Add to NovelCheck (free) | Request the ebook', 'Request the audiobook' })
answers['/kosync/plugin/info/8'] = { id = 8, blocked = true, ask = true, message = 'This book is not for your account.' }
answers['/kosync/plugin/access-request'] = {}
nc:showBook(book(8, 'The Heron Year'))
K.pass(1)
see('a blocked book', { false, 'The Heron Year | The Heron Year | Mara Ellison', 'This book is not for your account.', 'Ask a parent for access' })
tap('Ask a parent for access')
K.pass(1)
see('asked', { false, false, false, 'Asked' })
said('A parent will look at it')

-- ----- a book the library does not have: looked up, checked, and asked for until the rating is there
answers['/kosync/plugin/search'] = { books = {} }
answers['/kosync/plugin/lookup'] = { sure = true, choices = { { title = 'The Lost Harbor', author = 'Lena Voss', year = 2016, isbn = '1' } } }
answers['/kosync/plugin/check'] = { id = 50 }
local times = 0
answers['/kosync/plugin/info/50'] = function()
  times = times + 1
  return times < 4 and { id = 50, status = 'processing', pending = true } or { id = 50, title = 'The Lost Harbor', author = 'Lena Voss', in_library = false, url = '', level = 2, status = 'analyzed', message = J.null }
end
nc:openTab('search', 'lost harbor')
K.pass(1)
see('not found', { false, 'lost harbor', 'The library does not have it.', 'Not here? Look it up online | Checks it, and you can ask for it | ›' })
tap('Not here? Look it up online')
K.pass(1)
see('being checked', { '‹ Search | 8:10 PM   81% | ✕', 'The Lost Harbor | The Lost Harbor | Lena Voss | Not rated yet', 'Checking this book. It can take a minute.' })
K.pass(30)
see('checked', { false, 'The Lost Harbor | The Lost Harbor | Lena Voss | Spice level 2: Romantic' })
local n = times
K.pass(60)
assert(n < 7 and times == n, 'it goes on asking: ' .. times)
times = 0
nc:openTab('search', 'lost harbor')
K.pass(1)
tap('Not here? Look it up online')
K.pass(1)
nc:back()
K.pass(30)
assert(times == 1, 'nobody looks at it any more: ' .. times)

-- ----- More: what is not one of the five buttons, in three tabs, and the switches
nc:openTab('more')
got = see('More', { 'More | 8:12 PM   81% | ✕', 'Device | Books | Settings', 'On this Kindle | Open or delete your books here | ›', 'Sync now | Not sent to NovelCheck yet | ›' })
ui.document, K.opened = { file = quay }, nil
nc:openTab('more')
see('while a book is open', { false, false, 'Finish this book… | Give it stars, and see what comes next | ›' })
nc:openPath(quay)
assert(not NC.window and not K.opened, 'the book is open already')
ui.document = nil
nc:openTab('more')
tap('Books')
see('its second tab', { 'More | 8:12 PM   81% | ✕', 'Device | Books | Settings', 'Discover | Picked for you from the library | ›', 'Collections | Books that belong together | ›' })
tap('Discover')
nc:back()
see('the same tab after a page', { false, false, 'Discover | Picked for you from the library | ›' })
tap('Settings')
see('its third tab', { false, false, 'Set up | Your place and reading statistics go to NovelCheck | ›' })
tap('Automatic jobs')
see('the switches', { '‹ Automatic jobs | 8:12 PM   81% | ✕', 'Report books | On', 'Download Nightstand | Off' })
tap('Download Nightstand')
see('one switched', { false, 'Report books | On', 'Download Nightstand | On' })
assert(K.settings:readSetting('auto_download') == true)

-- ----- the automatic jobs: a run that never ended (a frozen Kindle) pauses them; closing KOReader while they run does not, and a
-- new version of the plugin starts afresh
local jobs = 0
function NC:deleteCrashLogsQuietly() jobs = jobs + 1 end -- the second of them
local function run(how) -- KOReader ends in this way, starts again and is online: do the jobs run?
  if how then nc[how](nc) end
  K.stop()
  NC._auto = nil
  nc = NC:new{ ui = ui }
  K.settings:saveSetting('last_auto', 0)
  local n = jobs
  nc:onNetworkConnected()
  K.pass(30)
  return jobs > n
end
K.settings:delSetting('auto_version') -- as the version before left it, which didn't say its number
K.settings:saveSetting('auto_paused', true)
K.settings:saveSetting('auto_inflight', 1)
assert(run(), 'a new version stays paused')
K.settings:delSetting('reported_version') -- not told NovelCheck yet: every connection starts them
local once = jobs
nc:onNetworkConnected()
K.pass(30)
assert(jobs == once and not K.settings:readSetting('auto_paused'), 'a second connection starts them again, or pauses them')
K.pass(400)
nc:onNetworkConnected()
K.pass(30)
assert(jobs == once + 1, 'they never run again until KOReader is started anew')
for _, how in ipairs({ 'onExit', 'onRestart', 'onPowerOff', 'onReboot' }) do assert(run(how), how .. ' is taken for a freeze') end
K.pass(400)
assert(run(), 'a run that came to its end is taken for a freeze')
local told
function NC:dlog(kind, msg) told = kind == 'error' and msg or told end -- an error in the log sends it to NovelCheck
assert(not run(), 'a freeze goes unnoticed')
said('The automatic jobs stopped early last time')
assert(told and told:find('stopped early', 1, true), 'NovelCheck is not told about it')
assert(not run(), 'the pause is forgotten')
nc:openWindow()
assert(table.concat(K.lines(NC.window), '\n'):find('Automatic jobs are paused: see More > Settings', 1, true), 'nothing on the screen says so')
nc:closeWindow()
K.pass(6 * 24 * 3600)
assert(not run(), 'the pause ends too early')
K.pass(24 * 3600)
assert(run(), 'the pause never ends')
assert(not run(), 'another freeze goes unnoticed')
nc:openTab('more')
tap('Settings')
assert(table.concat(K.lines(NC.window), '\n'):find('Automatic jobs | Paused until Jan %d+ | ›'), 'More does not say until when')
tap('Automatic jobs')
tap('Resume now')
said('The automatic jobs are on again')
nc:closeWindow()
assert(run(), 'they stay paused')
nc:openTab('more')
tap('Settings')
tap('Automatic jobs')
assert(not K.find(NC.window, 'Resume now'), 'there is nothing to resume')
nc:closeWindow()
assert(not run(), 'a third freeze goes unnoticed')
K.settings:saveSetting('auto_version', '1.0')
assert(run(), 'the next version stays paused')
