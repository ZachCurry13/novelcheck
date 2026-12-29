-- A whole Nightstand at once over a slow connection, as on a reader's first day: sixty small books and a large one, of which four
-- megabytes take more than the minute a request gets, and after that the reader can't save under the same name again. Then books are
-- taken off the Nightstand here, and opened.
reader.speed, reader.clings = 60, true
open()
tap('Not now') -- the question about the sleep screen
tap('Nightstand')
shows('62 books')
tap('Sort')
find('Download all 62 not here yet')
shows('62 books are in your library.')
assert(#file('card/Downloads/Letter 60 - Rosa Quill.epub') == 3 * 1024)
assert(#file('card/Downloads/Salt & Starlight A Novel of the Outer Islands and the People Who Stayed There - Inés Calder.epub') == 9 * 1024 * 1024)
assert(reader.clings == 'part.tmp' and not file('files/part2.tmp'))
close()
open()
tap('Nightstand')
hides('Download')
shows('On device')

-- off the Nightstand, but still on the reader and in the library: in the list, and on the book's page
tap('Edit')
draw('57-edit-nightstand')
hides('On device')
tap('Remove') -- the first one
shows('“The Lantern Keeper” is off your Nightstand. It stays in your library.')
tap('Done')
hides('The Lantern Keeper')
assert(file('card/Downloads/The Lantern Keeper - Theo Marsh.epub'))
tap('Letter 1')
shows('Remove from Nightstand')
tap('Remove from Nightstand')
shows('Add to Nightstand')
key('back')
hides('Letter 1 ')
shows('Letter 2')

-- one that waits for a connection does not come any more
os.remove(dir .. '/reader/card/Downloads/Letter 2 - Rosa Quill.epub')
close()
open()
tap('Nightstand')
reader.offline = true
tap('Letter 2')
tap('Download to this device')
shows('Waiting to download')
reader.offline = false
tap('Remove from Nightstand')
shows('Off your Nightstand.')
close()
reader.offline = true -- the list kept here has none of them either
open()
tap('Nightstand')
hides('Letter 2')
shows('Letter 3')
reader.offline = false
assert(not file('storage/waiting.json'):find('Letter', 1, true))
close()

-- the reader goes by the name of a file that brings no title of its own: its place still belongs to that book
books.recent[2] = { id = 'named', title = 'Letter 6 - Rosa Quill', format = 'epub', percent = 40, finished = false }
books.stats[3] = { id = 'named', title = 'Letter 6 - Rosa Quill', percent = 40, sec = 60, finished = false, last_date = os.date('%Y-%m-%d') }
open()
tap('More')
tap('Sync now')
shows('In step with NovelCheck.')
close()

-- opening: the reader's own number of a book is of no use when that file was moved; a firmware that opens files in shared
-- folders needs no copy; and one that opens none says where the file is
books.recent[2] = { id = 'moved', title = 'Letter 3', author = 'Rosa Quill', format = 'epub', percent = 12, finished = false }
reader.shares = true
open()
tap('Nightstand')
tap('Letter 3')
tap('Read it')
assert(table.remove(reader.opened) == 'Letter 3 - Rosa Quill.epub' and file('card/Downloads/Letter 3 - Rosa Quill.epub'))
reader.shares = false
key('back')
tap('Letter 4')
tap('Read it')
assert(table.remove(reader.opened) == 'letter-4-rosa-quill.epub' and #file('files/letter-4-rosa-quill.epub') == 3 * 1024)
shows('Read it')
close()
open(nil, function(ctx) ctx.system.can_open = function() return false end end)
tap('Nightstand')
tap('Letter 5')
tap('Read it')
shows('It is in Downloads, in All Files.')
close()
