-- A series with novellas: its list in the order to read it, and what comes after a novella that ends before the end of its file.
local quay = { id = 'r5', title = 'The Iron Quay', author = 'Mara Ellison', format = 'epub', percent = 60, finished = false }
local letters = { id = 'r6', title = 'Salt Letters', author = 'Mara Ellison', format = 'epub', percent = 30, finished = false, last_date = day(0) }
table.insert(books.library, quay)
table.insert(books.library, letters)
books.current = letters
open()
tap('Not now') -- the question about the sleep screen
letters.percent = 35 -- read on since the first report, so NovelCheck has it as being read
reader.later = reader.later + 61
tap('More')
find('Sync now') -- NovelCheck says where these two stories end
tap('Reading')
shows('35%')
shows('Tidewater: The Lost Logs #1 >')
shows('Next in the series')
shows('3 of 5')
shows('The Iron Quay')
draw('63-reading')
tap('Tidewater: The Lost Logs #1 >')
shows('The series in order')
key('back')

-- read to the end of the story, with a sample of the next book after it
letters.percent = 82
reader.ms = reader.ms + 3600000
close()
open()
shows('Finished “Salt Letters”')
touch(24 + 4 * 88 + 40, 470)
reader:idle()
shows('Read next: #2')
shows('The Iron Quay')
draw('58-read-next')
hides('Get')
tap('Read') -- it is on the reader already
assert(table.remove(reader.opened) == 'The Iron Quay')
key('back')
hides('Salt Letters') -- it is over

-- the list, from a book's page
tap('New')
find('The Iron Quay')
shows('Tidewater #2')
tap('Tidewater #2')
draw('59-series')
shows('Tidewater')
local order = {}
for _, t in ipairs(canvas.texts) do order[#order + 1] = t.s end
order = table.concat(order, '\n')
local at = 0
for _, s in ipairs({ 'The Glass Harbor', '#1', 'Salt Letters', 'The Lost Logs #1', 'The Iron Quay', 'Read next', 'Low Water', 'The Lost Logs #2', 'The Far Shore', '#3' }) do
  local next = order:find(s, at + 1, true)
  assert(next, s .. ' is not where it should be:\n' .. order)
  at = next
end
hides('Sort')
tap('Low Water')
shows('Tidewater: The Lost Logs #2')
close()
