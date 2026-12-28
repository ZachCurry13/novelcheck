-- Further in a book on another reader: the app says where, as it can't turn to a page.
open()
tap('Not now') -- the question about the sleep screen
shows("71% on Sam's Kindle")
draw('60-further')

tap('The Quiet Harbor')
shows("On Sam's Kindle you are at 71%, here at 40%.")
draw('61-further-asks')
tap('Not now')
assert(#reader.opened == 0)
tap('The Quiet Harbor')
tap('Open the book')
assert(table.remove(reader.opened) == 'The Quiet Harbor')
key('back')
tap('The Quiet Harbor') -- said once is enough
assert(table.remove(reader.opened) == 'The Quiet Harbor')

-- there already: nothing to say
books.current.percent, books.library[1].percent, books.recent[1].percent, books.stats[1].percent = 70, 70, 70, 70
close()
open()
hides("on Sam's Kindle")

-- a book's page says it too, also for a book that isn't on this reader
tap('The Lantern Keeper')
shows("You are at 58% on Sam's Kindle.")
draw('62-further-book')
key('back')
tap('New')
find('A Paper Moon')
hides('You are at') -- over
