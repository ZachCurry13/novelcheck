-- A reader with many books and a slow card: every book is found, a page at a time, and nothing keeps the reader waiting for long
-- (the Go side looks into the log for that).
for i = 1, 45 do books.library[#books.library + 1] = { id = 'v' .. i, title = 'Volume ' .. i, author = 'Rosa Quill', format = 'epub', percent = i == 45 and 30 or 0, finished = false } end
local function slow(ctx)
  for _, k in ipairs({ 'all_books', 'books', 'library' }) do
    local call = ctx.reader[k]
    ctx.reader[k] = function(...)
      reader.ms = reader.ms + 400
      return call(...)
    end
  end
end
open(nil, slow)
tap('Not now') -- the question about the sleep screen
tap('More')
shows('47 books')
find('On this reader')
find('Volume 45')
tap('Read it')
assert(table.remove(reader.opened) == 'Volume 45')
close()

-- a reader that gives the first page again and again: those, and one that is only in its statistics, as it may be here too
reader.stuck = true
open()
tap('More')
shows('21 books')
close()

-- books go to a folder apps can't write to, as an older version let one choose: the next check of the reader finds another one
put('storage/settings.json', (file('storage/settings.json'):gsub('"folder":"[^"]*"', '"folder":"Pushed Books"')))
put('storage/sync.json', (file('storage/sync.json'):gsub('"checked":"[^"]*"', '"checked":"an older version"')))
open()
tap('More')
find('Settings')
shows('Pushed Books')
tap('More')
find('Sync now')
find('Settings')
shows('Downloads')
hides('Pushed Books')
close()
