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
shows('3 of 8')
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
shows('Read next: Tidewater #2')
shows('The Iron Quay')
draw('58-read-next')
hides('Download')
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
for _, s in ipairs({ '1\nThe Glass Harbor\n', '1.1\nSalt Letters\n', 'The Lost Logs #1', '2\nThe Iron Quay\nRead next', '2.1\nThe Lost Logs #2\nNot in your library',
  '2.2\nLow Water\n', 'The Lost Logs #3', 'Download', '2.3\nThe Slack Tide\nNot in your library', 'The Lost Logs #4', '3\nThe Far Shore\n' }) do
  local next = order:find(s, at + 1, true)
  assert(next, s .. ' is not where it should be:\n' .. order)
  at = next
end
hides('Sort')
hides('Tidewater #1') -- the number in front says it
tap('The Lost Logs #2') -- a number nobody knows a book for
shows('Look for it in NovelCheck on your phone.')
tap('The Slack Tide')
shows('Ask for the ebook')
key('back')
tap('Download') -- the reader has it under its whole title
tap('Low Water')
shows('The Lost Logs: Low Water')
shows('Read it')

-- the next one isn't in the library: it is named all the same, and can be asked for
tap('Options')
tap('I finished it')
tap('Finished, no stars')
shows('Read next: The Lost Logs #4 The Slack Tide Not in your library')
draw('67-ask-for-the-next')
tap('Request')
shows('Asked for.')
shows('Requested')
key('back')
key('back')
tap('Request') -- the list was made before that: NovelCheck knows of it already
shows('Requested')
tap('The Slack Tide')
shows('You asked for it')
key('back')
key('back')
tap('Tidewater #2')
shows('Requested')
hides('Request ')
find('High Water')
shows('Tidewater #4')
key('back')
shows('Comes out May 5, 2099')
draw('64-series-end')
close()
