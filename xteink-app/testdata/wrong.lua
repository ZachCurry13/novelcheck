-- Another cover for a book, and a book on the reader that NovelCheck doesn't know or takes for another one.
local function pictures()
  local out = {}
  draw()
  for _, s in ipairs(canvas.svg) do out[#out + 1] = s:match('^<image.*base64,(.*)"/>$') end
  return out
end
table.insert(books.days, { date = day(0), title = 'Field Notes', sec = 900 })
table.insert(reader.inbox, { seq = 1, kind = 'text', text = 'Rain, all day.', book_title = 'Field Notes', at = os.time() - 60 })
open()
tap('Not now') -- the question about the sleep screen

-- five covers to pick from and one that is no picture; the first is a PNG, which NovelCheck turns into a JPEG
tap('New')
find('The Cedar Tree')
local usual = pictures()
tap('Options')
tap('Change cover')
shows('Tap one to see it here and in NovelCheck.')
shows('No picture')
assert(#usual == 1 and #pictures() == 5, #pictures())
draw('46-covers')
touch(90, 180)
reader:idle()
shows('Cover changed.')
local mine = pictures()
assert(#mine == 1 and mine[1] ~= usual[1], 'the page shows the old cover')
tap('Options')
tap('Change cover')
tap('Back to the usual cover')
shows('The usual cover is back.')
assert(pictures()[1] == usual[1])

-- the copy the sleep screen has of a cover follows the change, for the book being read
local function still() return file('files/' .. file('storage/lock.json'):match('still%-%d+%.jpg')) end
local before = still()
tap('Nightstand')
find('The Quiet Harbor')
tap('Options')
tap('Change cover')
touch(90, 180)
reader:idle()
shows('Cover changed.')
assert(still() ~= before and still():sub(1, 3) == '\xFF\xD8\xFF', 'the sleep screen keeps the old cover')

-- a book of one's own: which one it is can be said, wrongly at first
tap('More')
find('On this device')
tap('Field Notes')
shows('NovelCheck does not know this book')
draw('47-unknown')
type('tree')
tap('Find it in NovelCheck')
draw('48-which')
find('The Elm Tree')
shows('“Field Notes” is “The Elm Tree”.')
shows('In NovelCheck: The Elm Tree')
draw('49-taken')
tap('More')
find('Sync now') -- which brings the passage and the reading time to that book
hides('is not in NovelCheck yet')
find('On this device')
tap('Field Notes')
tap('Options')
tap('Wrong book?')
draw('54-wrong-book')
type('cedar')
tap('Find the right one')
tap('The Cedar Tree')
shows('In NovelCheck: The Cedar Tree')
tap('More')
find('Sync now')
close()
