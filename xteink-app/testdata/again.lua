-- A few days later: jobs asked for in NovelCheck, finished books, no connection, a backup and a restore.
put('card/Documents/Recipes.txt', ('flour, sugar, butter\n'):rep(9000)) -- three pieces
put('card/Pictures/Lighthouse.jpg', '\xFF\xD8\xFF' .. ('x'):rep(500))
local lantern = { id = 'r3', title = 'The Lantern Keeper', author = 'Theo Marsh', format = 'epub', percent = 0, finished = false }
table.insert(books.library, lantern)
local harbor = books.library[1]
harbor.finished, harbor.percent, books.current = true, 100, harbor
books.stats[1].finished, books.stats[1].percent, books.stats[1].last_date = true, 100, day(1)

-- a finished book asks for its stars by itself: one the family owns, but that did not come from this app
open()
shows('Finished “The Quiet Harbor”')
shows('1 h 30 min over 2 days')
touch(24 + 3 * 88 + 40, 470)
reader:idle()
shows('Was the spice level right? The AI said 1: Sweet Romance')
draw('20-was-it-right')
tap('1')
shows('Thanks, that is noted.')
shows('Your stars')
key('back')
shows('You are not reading a book right now.')

-- what was asked for in NovelCheck is done
tap('More')
tap('Sync now')
shows('“The Ash Tree” is in your library.')
assert(#file('card/Downloads/NovelCheck/The Ash Tree - June Whitlock.epub') == 3 * 1024)
assert(not file('card/Downloads/Salt & Starlight A Novel of the Outer Islands and the People Who Stayed There - Inés Calder.epub'))
draw('22-synced')

-- no connection: the lists are there, a download and a finished book wait, and all of it goes through afterward
reader.offline = true
tap('New')
shows('Offline: this is from')
draw('23-offline')
tap('Download')
shows('Waiting')
shows('No connection. Your downloads start again by themselves.')
tap('Nightstand')
tap('The Lantern Keeper')
shows("Can't reach NovelCheck")
draw('24-book-offline')
tap('Options')
tap('I finished it')
tap('Finished, no stars')
shows('No connection: this is sent at the next sync.')
reader.offline = false
tap('More')
find('Sync now')
shows('“The Larch Tree” is in your library.')
assert(#file('card/Downloads/NovelCheck/The Larch Tree - June Whitlock.epub') == 3 * 1024)

-- at home the app uses the home address; when that stops answering, the main one; and without internet, home alone will do
local home = server:gsub('127.0.0.1', 'localhost')
assert(reader.asked[#reader.asked]:find(home, 1, true), reader.asked[#reader.asked])
reader.dead = 'localhost'
tap('New')
hides('Offline')
assert(reader.asked[#reader.asked]:find(server, 1, true))
reader.dead = '127.0.0.1'
tap('Nightstand')
hides('Offline')
assert(reader.asked[#reader.asked]:find(home, 1, true))
reader.dead = nil

-- restore brings back what is missing and leaves the rest alone
os.remove(dir .. '/reader/card/Documents/Recipes.txt')
put('card/Pictures/Lighthouse.jpg', 'newer')
tap('More')
find('Restore from NovelCheck')
draw('25-restore')
tap('Restore')
shows('1 file is back.')
assert(file('card/Documents/Recipes.txt') == ('flour, sugar, butter\n'):rep(9000))
assert(file('card/Pictures/Lighthouse.jpg') == 'newer')
close()

-- a finished download: its stars, the next one of the series, and room made for it
lantern.finished, lantern.percent = true, 100
open()
shows('Finished “The Lantern Keeper”')
touch(24 + 4 * 88 + 40, 470)
reader:idle()
shows("Read next: Book 2 The Lantern Keeper's Oath")
reader.offline = true
tap('Skip')
shows("Can't reach NovelCheck")
reader.offline = false
tap('Skip')
shows('Your stars')
draw('21-finished')
tap('Download')
assert(#file("card/Downloads/NovelCheck/The Lantern Keeper's Oath - Theo Marsh.epub") == 5 * 1024)
tap('More')
find('Free up space')
shows('Delete 1 finished book')
draw('26-space')
tap('Delete them here')
shows('1 book deleted from this device.')
assert(not file('card/Downloads/The Lantern Keeper - Theo Marsh.epub'))
assert(not file('files/the-lantern-keeper-theo-marsh.epub')) -- where it was moved to when it was opened
key('back')
hides('These left your device') -- deleted here, so there is nothing to decide

-- a book deleted some other way is asked about
os.remove(dir .. '/reader/card/Downloads/NovelCheck/The Ash Tree - June Whitlock.epub')
find('Sync now')
find('These left your device')
tap('The Ash Tree')
draw('30-left')
tap('Keep it in my library')
shows('Kept.')

-- hiding a book and showing it again
tap('New')
find('The Birch Tree')
tap('Options')
tap("Don't show this book")
tap('Hide it')
shows('Hidden.')
tap('More')
find('Books')
find('Books I hid')
tap('The Birch Tree')
shows('shows again')

-- the Nightstand comes by itself, but not a book of it that was deleted here
local fir = 'card/Downloads/NovelCheck/The Fir Tree - June Whitlock.epub'
tap('New')
find('The Fir Tree')
tap('Add to Nightstand')
tap('More')
find('Settings')
find('Download my Nightstand')
tap('Device')
find('Sync now')
assert(file(fir))
os.remove(dir .. '/reader/' .. fir)
find('Sync now')
assert(not file(fir))
find('These left your device')
tap('The Fir Tree')
tap('Keep it in my library')
tap('More')
find('Settings')
find('Download my Nightstand')
close()

-- closed in the middle of a copy: the half file is gone at the next start
put('card/Downloads/NovelCheck/Half.epub', 'half')
put('storage/copying.json', '{"folder":"Downloads/NovelCheck","name":"Half.epub"}')
open()
assert(not file('card/Downloads/NovelCheck/Half.epub'))
close()

-- a new version: a sync fetches it into a folder by itself, a button on the first screen has the steps to install it; the file
-- goes once that version runs
open((source():gsub('version = "[%d.]+"', 'version = "0.9.1"', 1)))
hides('install it')
tap('More')
find('Sync now')
tap('Reading')
shows('is here: install it')
draw('27-update')
tap('is here: install it') -- this firmware opens it: straight to the installer, but only once
assert(file('files/' .. table.remove(reader.opened)):sub(1, 4) == 'XTAP')
close()
open((source():gsub('version = "[%d.]+"', 'version = "0.9.1"', 1)))
tap('is here: install it')
shows('The device installs it itself')
draw('28-update-steps')
local name = table.concat((function()
  local t = {}
  for _, w in ipairs(canvas.texts) do t[#t + 1] = w.s:match('NovelCheck%-[%d.]+%.xtapp') end
  return t
end)())
assert(file('card/Downloads/' .. name):sub(1, 4) == 'XTAP')
tap('Open All Files')
assert(table.remove(reader.opened) == 'files')
os.remove(dir .. '/reader/card/Downloads/' .. name) -- deleted by hand: it is fetched again
reader.plain = true -- and a firmware that doesn't open such a file has the steps at once
tap('More')
find('Settings')
find('Look for an update')
shows('The device installs it itself')
assert(file('card/Downloads/' .. name):sub(1, 4) == 'XTAP')
close()
open()
assert(not file('card/Downloads/' .. name) and not file('files/novelcheck.xtapp'))

-- an old NovelCheck without the newest pages, and a firmware that lacks half of the calls: the app still works
reader.refuse = 'xteink%-app'
open(nil, function(ctx)
  ctx.reader.library, ctx.reader.book_days, ctx.reader.current, ctx.gc, ctx.budget = nil, nil, nil, nil, nil
  ctx.system, ctx.fonts.small.measure, ctx.device = {}, nil, {}
end)
shows('Your Nightstand')
tap('More')
tap('Sync now')
shows('In step with NovelCheck.')
draw('29-old-firmware')
close()
