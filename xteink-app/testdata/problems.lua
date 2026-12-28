-- What goes wrong is told to NovelCheck by itself. The Go side checks what arrived.
local function problems() return file('storage/problems.json') or '' end
local star = Canvas.polygon
local function finished() -- the page with the stars
  find('Winter at Fallow House')
  tap('Options')
  tap('I finished it')
end

-- a screen that can't be drawn gives way to a page that says so; the note names the file and the line
open()
tap('Not now') -- the question about the sleep screen
Canvas.polygon = nil
finished()
shows('Something went wrong here.')
shows("attempt to call a nil value (method 'polygon')")
hides('index')
draw('31-error')
assert(problems():find('ui.lua:%d+: attempt to call'), problems())
assert(problems():find('"told":true'), problems())
tap('Go on')
shows('Your Nightstand')
-- the same again is counted and not sent again
finished()
tap('Go on')
Canvas.polygon = star
close()

-- without a connection it waits, and goes at the next start
reader.offline = true
open((source():gsub('function F%.new%(%)', "%0 error('no new books, offline') ")))
tap('New')
shows('Something went wrong. NovelCheck gets a note about it.')
shows('Your Nightstand')
assert(problems():find('no new books, offline'), problems())
close()
reader.offline = false
open()
close()

-- a mistake in the sync leaves the screen alone; a firmware with the debug library also tells the way to it
reader.with = { 'debug', 'xpcall' }
open((source():gsub('function S%.report%(%)', "%0 error('the report broke') ")))
shows('Your Nightstand')
tap('More')
find('Sync now')
shows('Something went wrong. NovelCheck gets a note about it.')
reader.with = nil
close()

-- a request the reader never answers is given up, and the ones after it work
reader.mute = 'plugin/hidden'
open()
tap('More')
find('Settings')
find('Books I hid')
shows("Can't reach NovelCheck")
reader.mute = nil
tap('New')
shows('The Larch Tree')

-- a list that a slow connection cut off is asked for once more, with more time; when that is not enough, the saved one stays, and
-- there is nothing to report
local function lists() local n = 0 for _, a in ipairs(reader.asked) do if a:find('/plugin/new$') then n = n + 1 end end return n end
local told, n = problems(), lists()
tap('Nightstand')
local fast = reader.speed
reader.speed = #file('storage/c-new.json') / 30000
tap('New')
hides('Offline')
assert(lists() == n + 2, lists() - n)
tap('Nightstand')
reader.speed = reader.speed / 100
tap('New')
shows('The Larch Tree')
shows('Offline: this is from')
assert(lists() == n + 4 and problems() == told, problems())
reader.speed = fast
close()

-- the reader closes the app in the middle of something: the next start says what it was, and after the second time in a row the
-- app stops first, so that at least the note gets out
reader:start(source())
draw()
reader:idle(2)
open()
shows('Your Nightstand')
assert(problems():find('closed in the middle of: '), problems())
for _ = 1, 2 do
  reader:start(source())
  draw()
  reader:idle(2)
end
open()
shows('closed 2 times in a row')
draw('32-stuck')
tap('Go on')
shows('Your Nightstand')
close()
open()
hides('in a row')
close()
