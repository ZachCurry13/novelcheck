-- The backup and the way back: a file deep in folders, one edited without a change in size, and a reader that was reset.
local function backup(says)
  tap('More')
  find('Back up now')
  shows(says)
end
local asked -- what the last backup asked NovelCheck about
open(nil, function(ctx)
  local request = ctx.net.request
  function ctx.net:request(o, fn)
    if o.url:find('kindle/check', 1, true) then asked = o.body end
    return request(self, o, fn)
  end
end)
tap('Not now') -- the question about the sleep screen
hides('Restore') -- a new reader, of which NovelCheck has nothing
tap('New')
find('The Elm Tree')
tap('Download to this device')
shows('Read it')
tap('Remove from Nightstand')
shows('Off your Nightstand.')
key('back')
os.execute("mkdir -p '" .. dir .. "/reader/card/Documents/a/b/c/d/e'")
put('card/Documents/a/b/c/d/e/deep.txt', 'far down')
put('card/Documents/list.txt', '[ ] milk')
put('card/Downloads/Chess-1.0.xtapp', 'XTAP of another app')
put('card/Downloads/NovelCheck-9.9.9 (1).xtapp', 'XTAP with a sign-in')
put('card/Pushed Fonts/Serif.ttf', 'a font')
put('card/Music/long.mp3', ('la'):rep(40000))
backup('Backed up 5 files.')
assert(asked:find('long.mp3', 1, true) and asked:find('"noted":0', 1, true), asked)
put('card/Documents/list.txt', '[x] milk')
backup('Backed up 1 file.')
assert(asked:find('list.txt', 1, true) and not asked:find('long.mp3', 1, true) and asked:find('"noted":4', 1, true), 'only what changed: ' .. asked)
tap('More')
find('Settings')
find('Ask for stars')
backup('The backup was up to date.') -- which counts the files, not what the app keeps
close()

-- reset, the app installed again: it asks before a new backup replaces the old list of books
local function reset() os.execute("find '" .. dir .. "/reader' -type f -delete") end
local elm = 'card/Downloads/The Elm Tree - June Whitlock.epub'
reset()
open()
shows('NovelCheck has a backup of a device with this name.')
draw('55-restore-first')
tap('Restore')
shows("4 files and 1 book are back. 1 file can't be put back by an app.")
draw('56-restored')
assert(file('card/Documents/a/b/c/d/e/deep.txt') == 'far down' and file('card/Documents/list.txt') == '[x] milk' and file('card/Downloads/Chess-1.0.xtapp'))
assert(#file(elm) == 3 * 1024 and file('storage/settings.json'):find('"stars":false', 1, true))
tap('New')
find('The Elm Tree')
shows('Add to Nightstand') -- it was taken off, and stays off when a restore downloads it again
close()
open()
hides('Bring back')
close()

-- and someone who doesn't want it back is not asked again
reset()
open()
tap('No, start fresh')
tap('Not now') -- the question about the sleep screen
tap('More')
find('Sync now')
hides('Bring back')
assert(not file(elm))
close()
