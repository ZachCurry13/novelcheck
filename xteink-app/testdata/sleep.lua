-- The sleep screen: it shows the book being read and tells NovelCheck the place, the reading time and the passages by itself.
-- The Go side checks what arrived.
local function mark(seq, title, text) table.insert(reader.inbox, { seq = seq, kind = 'text', text = text, book_title = title, at = os.time() + reader.later - 60 }) end
local function sent() -- how often it has asked NovelCheck
  local n = 0
  for _, a in ipairs(reader.asked) do if a:find('/kosync/plugin/asleep', 1, true) then n = n + 1 end end
  return n
end

reader.later = 36000 - os.time() % 86400 -- it is ten in the morning: just before midnight the waiting times come out differently

-- the app was never opened: the sign-in inside the file is enough. The lock only draws; some minutes later NovelCheck gets the news.
mark(1, 'The Quiet Harbor', 'The light had been out for years.')
local ms = asleep('35-asleep')
assert(ms > 800 and ms < 1100, ms) -- the cover inside the book, and none of the reader's own lists
shows('The Quiet Harbor')
shows('Mara Ellison')
shows('40%')
shows('about 2 h 15 min left')
hides('In step with NovelCheck')
assert(sent() == 0)
local took = later('35-asleep-later')
assert(took >= 195 and took <= 240, took)
shows('In step with NovelCheck · ')
assert(canvas.texts[#canvas.texts].s:match('%d:%d%d [AP]M$'), canvas.texts[#canvas.texts].s)
assert(sent() == 1 and reader.every == 3600)

-- nothing new: no Wi-Fi for that, and an hour's sleep. A few pages on it waits until five minutes after the last time.
later()
asleep()
shows('In step with NovelCheck · ')
assert(sent() == 1 and reader.every == 3600)
local harbor = books.current
harbor.percent, harbor.read_sec = 55, 6600
books.days[2].sec = 3000
asleep()
shows('55%')
shows('Last in step with NovelCheck')
later()
assert(sent() == 2)
harbor.percent = 56
asleep()
took = later()
assert(took >= 285 and sent() == 3, took)

-- without a connection it tries again after a quarter of an hour, also when the reader was awake in between, or gives no Wi-Fi
harbor.percent, reader.offline = 57, true
asleep()
later('36-asleep-offline')
shows('Last in step with NovelCheck')
assert(sent() == 4)
reader.offline = false
asleep()
took = later(nil, function(ctx) ctx.net = nil end)
assert(took >= 885 and sent() == 4, took)
took = later()
shows('In step with NovelCheck · ')
assert(took >= 885 and sent() == 5 and reader.every == 3600, took)
assert(file('storage/lock.json'):find('the reader gave no Wi%-Fi'))

-- the app knows what the sleep screen sent. A passage of a book NovelCheck doesn't have stays until the app has said so.
mark(2, 'Field Notes', 'Rain, all day.')
mark(3, 'The Quiet Harbor', 'She counted the steps, and there was one more.')
asleep()
later()
assert(sent() == 6 and #reader.inbox == 3)
open()
shows('“Field Notes” is not in NovelCheck yet. What you sent from it waits here.')
tap('Not now')
shows('Sent to NovelCheck ')
tap('More')
find('Books')
shows('1 passage waiting here')
tap('Passages from a book')
shows('“Field Notes”: 1 passage')
assert(#reader.inbox == 0 and file('storage/sync.json'):find('Rain, all day.', 1, true) and not file('storage/sync.json'):find('She counted', 1, true))
mark(1, 'The Quiet Harbor', 'And then the bell.') -- a reader that counts from one again
tap('More')
find('Sync now')
shows('In step with NovelCheck.')
close()

-- the app has kept the cover of the book being read, so the lock takes next to no time. One that ends the session, or is no
-- picture for this firmware, is left alone until the app brings another a day later.
local function kept() return file('storage/lock.json'):match('"still%-%d+%.jpg"') and file('storage/lock.json'):match('"ok":(%l+)') end
local noted
local function broken(ctx)
  function ctx.image:decode()
    noted = kept()
    error('no memory')
  end
end
assert(kept() == nil and file('storage/lock.json'):find('still-', 1, true))
asleep(nil, broken)
assert(noted == 'false', 'nothing says that it is being tried')
assert(asleep() > 800 and kept() == 'false')
assert(file('storage/lock.json'):find('s with the cover from the book, drawn in 0%.%d%d s, counter'))
reader.offline, reader.later = true, reader.later + 86400
local before = #reader.asked
open()
close()
local tried = table.concat(reader.asked, '\n', before + 1)
assert(select(2, tried:gsub('/cover/', '')) < 2, 'goes on asking for it without a connection:\n' .. tried)
reader.offline = false
open()
close()
ms = asleep('35-asleep-kept')
assert(ms < 300 and kept() == 'true', ms)
assert(file('storage/lock.json'):find('ready in 0%.%d%d s with the cover kept here, drawn in'))
assert(asleep() < 200)
-- it is asked for once a day; a book without a cover brings a drawing, which the reader is never given
local at = file('storage/lock.json'):match('still%-%d+%.jpg')
local function put(s)
  local f = assert(io.open(dir .. '/reader/files/' .. at, 'wb'))
  f:write(s)
  f:close()
end
put('<svg xmlns="http://www.w3.org/2000/svg"/>')
open()
close()
assert(file('files/' .. at):sub(1, 4) == '<svg', 'asked for twice in a day')
assert(asleep() > 800 and kept() == 'false' and not file('storage/lock.json'):find('only JPEG'))
-- another book is not shown with this one's cover, and when the app opens, its own takes the place
books.current = { id = 'r7', title = 'The Lantern Keeper', author = 'Theo Marsh', format = 'epub', percent = 3, finished = false, read_sec = 600 }
assert(asleep() > 800)
open()
close()
assert(asleep() < 300 and not file('files/' .. at), 'the cover of the book before is still here')
local other = books.current
books.current, reader.later = harbor, reader.later + 86400
open()
close()
assert(asleep() < 300)
books.current = other
assert(asleep() > 800, 'another book has the cover kept for this one')
books.current = harbor

-- a finished book, and none at all
harbor.percent, harbor.finished = 100, true
asleep('37-asleep-finished')
shows('Finished')
later()
assert(sent() == 7)
books.current = nil
asleep('38-asleep-no-book')
shows('No book is open right now.')
shows('The Lantern Keeper')

-- a firmware that won't draw past the edges of the screen, a book without a cover, and a call that is missing
books.current = harbor
local image = Canvas.image
function Canvas:image(img, x, y, o)
  if x < 0 or y < 0 then return nil, 'invalid_argument' end
  return image(self, img, x, y, o)
end
asleep()
Canvas.image = image
books.cover, harbor.title = nil, 'A Book with a Title That Is Much Too Long for the Card at the Bottom of the Screen'
asleep('39-asleep-no-cover')
asleep()
later(nil, function(ctx) ctx.reader.book_days = nil end)
assert(file('storage/lock.json'):find('book_days'), file('storage/lock.json'))
