-- The sleep screen: it shows the book being read and tells NovelCheck the place, the reading time and the passages by itself.
-- The Go side checks what arrived.
local function mark(seq, title, text) table.insert(reader.inbox, { seq = seq, kind = 'text', text = text, book_title = title, at = os.time() + reader.later - 60 }) end
local function sent() -- how often it has asked NovelCheck
  local n = 0
  for _, a in ipairs(reader.asked) do if a:find('/kosync/plugin/asleep', 1, true) then n = n + 1 end end
  return n
end

-- the app was never opened: the sign-in inside the file is enough
mark(1, 'The Quiet Harbor', 'The light had been out for years.')
asleep('35-asleep')
shows('The Quiet Harbor')
shows('Mara Ellison')
shows('40%')
shows('about 2 h 15 min left')
shows('In step with NovelCheck · ')
assert(canvas.texts[#canvas.texts].s:match('%d:%d%d [AP]M$'), canvas.texts[#canvas.texts].s)
assert(sent() == 1 and reader.every == 3600)

-- nothing new: no Wi-Fi for that. A few pages on it waits until five minutes after the last time.
asleep(nil, 'timer')
assert(sent() == 1)
local harbor = books.current
harbor.percent, harbor.read_sec = 55, 6600
books.days[2].sec = 3000
asleep()
shows('55%')
shows('Last in step with NovelCheck')
assert(sent() == 1 and reader.every <= 300 and reader.every > 200, reader.every)

-- by then there is no connection, so it tries again after a quarter of an hour
reader.later, reader.offline = 301, true
asleep('36-asleep-offline', 'timer')
shows('Last in step with NovelCheck')
assert(sent() == 2 and reader.every == 900)
reader.offline = false
asleep(nil, 'timer')
assert(sent() == 2 and reader.every > 800)
reader.later = 1300
asleep(nil, 'timer')
shows('In step with NovelCheck · ')
assert(sent() == 3 and reader.every == 3600)

-- the app knows what the sleep screen sent. A passage of a book NovelCheck doesn't have stays until the app has said so.
mark(2, 'Field Notes', 'Rain, all day.')
mark(3, 'The Quiet Harbor', 'She counted the steps, and there was one more.')
reader.later = 1900
asleep()
assert(sent() == 4 and #reader.inbox == 3)
open()
shows('“Field Notes” is not in NovelCheck yet. What you sent from it waits here.')
tap('Not now')
shows('Sent to NovelCheck, ')
tap('More')
find('Settings')
shows('1 passage waiting here')
tap('Passages from a book')
shows('“Field Notes”: 1 passage')
assert(#reader.inbox == 0 and file('storage/sync.json'):find('Rain, all day.', 1, true) and not file('storage/sync.json'):find('She counted', 1, true))
mark(1, 'The Quiet Harbor', 'And then the bell.') -- a reader that counts from one again
tap('More')
find('Sync now')
shows('In step with NovelCheck.')
close()

-- a finished book, and none at all
harbor.percent, harbor.finished, reader.later = 100, true, 2600
asleep('37-asleep-finished')
shows('Finished')
assert(sent() == 5)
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
reader.later = 9000
asleep(nil, nil, function(ctx) ctx.reader.book_days = nil end)
assert(file('storage/lock.json'):find('book_days'), file('storage/lock.json'))
