-- The Reading tab with four books being read: the open one, two more on this reader and one on another.
local function add(b)
  table.insert(books.library, b)
  table.insert(books.recent, b)
end
add({ id = 'r7', title = 'The Long Way Round the Outer Islands in a Very Small Boat', author = 'Mara Ellison', format = 'epub', percent = 3, finished = false, last_date = day(20) })
-- the reader has it under another title than NovelCheck, which says so once it has had a report
local letters = { id = 'r8', title = 'Tidewater 1 - Salt Letters', author = 'Mara Ellison', format = 'epub', percent = 35, finished = false, last_date = day(1) }
add(letters)
open()
tap('Not now') -- the question about the sleep screen
close()
open()
local order = {}
for _, t in ipairs(canvas.texts) do order[#order + 1] = t.s end
order = table.concat(order, '\n')
local at = 0
for _, s in ipairs({ 'The Quiet Harbor', 'Harbor Lights #1 >', '30 min today', '40%', 'Salt Letters', 'Tidewater #1 >', 'Last read yesterday', '35%',
  'Low Water', 'Ebb and Flow #3 >', "58% on Sam's Kindle", '58%', '2 of 3', 'Next after Salt Letters', 'The Iron Quay', 'Download', '1 of 2' }) do
  local next = order:find(s, at + 1, true)
  assert(next, s .. ' is not where it should be:\n' .. order)
  at = next
end
hides('The Long Way Round')
assert(canvas.images == 3, 'three covers')
draw('64-reading-three')

-- the next page: the long names are cut, the number is not
touch(240, 400, 'swipe_left')
shows('The Long Way Round')
shows('… #12.5 >')
shows('Last read ')
shows('Your Nightstand')
hides('Next after')
reader:idle()
draw('65-reading-more')
assert(canvas.images == 1)
touch(240, 400, 'swipe_right')
shows('Salt Letters')
reader:idle()
draw()
assert(canvas.images == 3, 'the covers of the first page are back')

-- a book that is here opens; one that isn't opens its page, where it can be taken off
tap('Salt Letters')
assert(table.remove(reader.opened) == 'Tidewater 1 - Salt Letters')
key('back')
tap('Low Water')
shows("You are at 58% on Sam's Kindle.")
key('back')
tap('Ebb and Flow #3 >') -- its series, in order
tap('Low Water')
tap('Remove from Nightstand')
key('back')
key('back')
hides('Low Water')
shows('The Long Way Round') -- it moved up

-- a download whose file has a title of its own: the reader's library names the file, which says that the two are one book
tap('Download')
assert(file('card/Downloads/The Iron Quay - Mara Ellison.epub'))
tap('Tidewater #1 >')
tap('Download')
assert(file('card/Downloads/The Far Shore - Mara Ellison.epub'))
key('back')
local quay = { id = 'r9', title = 'TQ2 retail', author = 'Unknown', format = 'epub', percent = 12, finished = false, file = '/card/Downloads/The Iron Quay - Mara Ellison.epub' }
table.insert(books.library, { id = 'r10', title = 'The Iron Quay', author = 'Mara Ellison', format = 'epub', percent = 0, finished = false, file = 'The Far Shore - Mara Ellison.epub' }) -- another book's title
table.insert(books.library, { id = 'r11', title = quay.title, author = 'Unknown', format = 'epub', percent = 0, finished = false, file = 'a copy.epub' })
table.insert(books.library, quay)
table.insert(books.days, { date = day(0), id = 'r9', title = quay.title, sec = 600 })
reader.later = reader.later + 61 -- the app reads the reader's lists once a minute at most
tap('More')
find('Sync now')
find('On this device')
shows('TQ2 retail')
shows('In NovelCheck: The Iron Quay')
shows('12%')
shows('In NovelCheck: The Far Shore')
for _, t in ipairs(canvas.texts) do assert(t.s ~= 'The Far Shore', 'it stands there twice') end
key('back')
tap('Reading')
tap('The Iron Quay') -- the next book of the series
tap('Read it')
assert(table.remove(reader.opened) == 'TQ2 retail')
key('back')
tap('Reading')

-- the lists know it by the reader's title too, and so does the question about stars
tap('Nightstand')
find('Salt Letters')
shows('Read it')
key('back')
letters.finished, letters.percent = true, 100
close()
assert(file('storage/log.json'):find('2 of 2 downloads by their file', 1, true), file('storage/log.json'))
open()
shows('Finished “Tidewater 1 - Salt Letters”')

-- the book open in the reader is one card as well when its file has the author in its title
for _, b in ipairs({ books.current, books.stats[1], books.recent[1], books.library[1], books.days[1], books.days[2] }) do b.title = 'The Quiet Harbor - Mara Ellison' end
close()
open()
tap('More')
find('Sync now') -- NovelCheck hears of the title, and says from now on which book that is
close()
open()
shows('Harbor Lights #1 >')
shows('30 min today')
hides('The Quiet Harbor - Mara Ellison')
close()

-- the sleep screen can't ask for the names of files: it goes by the title the app has noted
books.current, quay.percent = quay, 15
asleep()
later()
