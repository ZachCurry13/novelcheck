-- More, in three tabs: the device (sync, backup, the reading place), the lists of books, and the settings (settings.lua).
local A = require('app')
local C = require('conf')
local N = require('net')
local D = require('down')
local R = require('reader')
local M = require('menu')
local F = require('find')
local S = require('sync')
local X = require('update')
local O = {}

local function when(at) -- at counts like A.now().epoch
  if (at or 0) == 0 then return 'Not yet' end
  local t = A.now()
  return 'Last: ' .. A.clock(at + t.here - t.epoch)
end

local PLACE = [[
The device's own sync carries your place, highlights and bookmarks from one e-reader to another. Set it up once, in the device's Settings, Network, KOReader progress sync:

1. Server: %s/kosync
2. User name: %s
3. Password: %s
4. Sign in there.
5. Sync options: Auto sync reading progress On, Book matching Content. Tap Save options.
6. CrossPoint extras: Server type CrossPoint Sync, then switch on Sync reading stats, Upload clippings and Sync bookmarks. Tap Save options.

It works by itself only while you read with Wi-Fi on. By hand: in a book, More, KOReader progress sync.

With NovelCheck as sleep screen (under Settings here), your place and reading time also go to NovelCheck by themselves, a few minutes after the device went to sleep.

Read the copy you downloaded from NovelCheck on every e-reader: the sync knows a book by its file.]]

local PASSAGES = [[
To keep a passage: in a book, hold a finger on the text and drag over what you want. In the menu that opens, tap To NovelCheck.

It goes to the book's page and your highlights in NovelCheck, with the next sync, or when the device goes to sleep with NovelCheck as its sleep screen.

No such button? The device's own settings switch it on and off for each app.]]

-- place shows what to type into the reader's own sync. The sync code comes from NovelCheck each time and is not kept here.
local function place()
  local s = M.page('Reading place', 'One moment…', 'More')
  A.go(s)
  N.call({ path = '/kosync/plugin/config.lua?server=' .. N.enc(C.v.server), raw = true, first = true, done = function(_, err, _, r)
    local code = not err and type(r.body) == 'string' and r.body:match('code%s*=%s*"([^"]+)"')
    s.text = PLACE:format(C.v.server, C.v.user, code or 'your sync code (NovelCheck shows it under Kindle, Setup)')
    A.redraw()
  end })
end

-- gone lists the books this app downloaded that are no longer on the reader, to say what that means
local function gone()
  A.go(M.screen({ title = 'Left your device', tab = 'More', empty = 'Nothing to decide.', rows = function()
    local rows = {}
    for i, b in ipairs(S.v.left) do
      local function choose(choice, said)
        N.post('/kosync/plugin/left', { book_id = b.id, choice = choice }, function(_, err)
          if err then return A.say(err) end
          table.remove(S.v.left, i)
          S.save()
          A.say(said)
        end, true)
      end
      rows[i] = { b.title, b.author, function()
        M.ask(b.title, 'This book was on your device and is not any more. What should NovelCheck do?', {
          { 'Keep it in my library', function() choose('keep', 'Kept.') end },
          { 'Take it off my Nightstand', function()
            require('home').remove(b.id, function() choose('keep', 'Off your Nightstand. It stays in your library.') end)
          end },
          { "Don't show it to me any more", function() choose('hide', 'Hidden. Books I hid, under More and Books, brings it back.') end },
          { 'Ask to delete it for everyone', function() choose('delete', 'Asked. An admin decides.') end } })
      end }
    end
    return rows
  end }))
end

local function hidden()
  local list
  local s = M.screen({ title = 'Books I hid', tab = 'More', busy = true, empty = 'You have not hidden any.', rows = function()
    local rows = {}
    for i, b in ipairs(list or {}) do
      rows[i] = { b.title, (b.author or '') .. ' · tap to show it again', function()
        N.post('/kosync/plugin/unhide', { book_id = b.id }, function(_, err)
          if err then return A.say(err) end
          table.remove(list, i)
          A.say('“' .. b.title .. '” shows again.')
        end, true)
      end }
    end
    return rows
  end })
  A.go(s)
  N.get('/kosync/plugin/hidden', function(d, err)
    s.busy, list = false, d and d.books
    s.empty = err or s.empty
    A.redraw()
  end, true)
end

-- own are the reader's own pages, for when NovelCheck is its home screen
local function own()
  A.go(M.screen({ title = "Device's pages", tab = 'More', rows = function()
    local rows = {}
    for i, p in ipairs({ { 'shelf', 'Bookshelf' }, { 'files', 'All Files' }, { 'apps', 'Ink Apps' }, { 'settings', "The device's settings" }, { 'menu', "The device's menu" } }) do
      rows[i] = { p[2], nil, function() if not R.leave(p[1]) then A.say('The device did not open it.') end end }
    end
    return rows
  end }))
end

-- waiting are the passages that are still here: without a connection, or as NovelCheck doesn't have the book
local function waiting()
  local n, t = 0, {}
  for i, b in ipairs(S.v.passages or {}) do n, t[i] = n + #b.highlights, '“' .. b.title .. '”: ' .. A.count(#b.highlights, 'passage') end
  return n, t
end
local function passages()
  local n, t = waiting()
  A.go(M.page('Passages', PASSAGES .. (n > 0 and '\n\nThese wait here until NovelCheck can be reached and has the book:\n' .. table.concat(t, '\n') or ''), 'More'))
end

-- space offers to delete downloads that are finished
local function space()
  local done = {}
  R.load(60)
  D.check()
  for id, g in pairs(D.got) do
    local b = R.got(g)
    if b and b.finished then done[#done + 1] = { id = id, title = g.title, size = g.size or 0 } end
  end
  if #done == 0 then return A.say('No finished book that came from NovelCheck is on this device.') end
  local names, bytes = {}, 0
  for i, b in ipairs(done) do
    bytes = bytes + b.size // 1024
    if i <= 8 then names[i] = b.title end
  end
  M.ask('Free up space', 'Delete ' .. A.count(#done, 'finished book') .. ' (' .. string.format('%.1f', math.max(bytes / 1024, 0.1)) .. ' MB) from this device? ' ..
    table.concat(names, ', ') .. (#done > 8 and ' and ' .. #done - 8 .. ' more' or '') .. '. NovelCheck keeps every one.', { { 'Delete them here', function()
      local n = 0
      for _, b in ipairs(done) do if D.remove(b.id) then n = n + 1 end end
      A.say(A.count(n, 'book') .. ' deleted from this device.')
      D.done()
    end }, { 'Keep them' } })
end

local function mine()
  local rows, here = {}, 0
  local function add(...) rows[#rows + 1] = { ... } end
  if S.busy or D.now then
    add('Stop', S.step or D.now and 'Downloading' or 'Syncing with NovelCheck', function()
      S.halt, D.halt = S.busy, D.now ~= nil
      A.say('Stopping after this step.')
    end)
  end
  if X.new() then add('Update NovelCheck', 'Version ' .. X.new() .. ' is ready', X.get) end
  if #S.v.left > 0 then add('These left your device', A.count(#S.v.left, 'book') .. ' to decide about', gone) end
  if not S.busy then add('Sync now', when(S.v.last), function() S.run(true) end) end
  for _, b in ipairs(R.all) do if b.here then here = here + 1 end end
  add('On this device', A.count(here, 'book'), function() A.go(F.mine()) end)
  if not S.busy then add('Back up now', when(S.v.backup), function() S.run('backup') end) end
  add('Restore from NovelCheck', 'Missing files, books and settings', function() require('restore').ask() end)
  add('Free up space', 'Delete finished books from here', space)
  add('Reading place', 'Page, highlights and bookmarks', place)
  if A.try(function() return A.ctx.system:is_home() end) then add("The device's own pages", 'Bookshelf, files, apps, settings', own) end
  return rows
end

local function books()
  local kept = waiting()
  return {
    { 'Discover', 'Picked for you from the library', function() A.go(F.discover()) end },
    { 'Collections', 'Books that belong together', function() A.go(F.collections()) end },
    { 'Want to read', 'Your Hardcover shelf', function() A.go(F.want()) end },
    { 'Free books', 'Classics, free to add', function() A.go(F.free()) end },
    { 'Books I hid', 'Show them again', hidden },
    { 'Passages from a book', kept > 0 and A.count(kept, 'passage') .. ' waiting here' or 'Mark text, then tap To NovelCheck', passages } }
end

function O.screen()
  local s = M.screen({ title = 'More', tab = 'More', parts = { { 'Device', mine }, { 'Books', books }, { 'Settings', require('settings').rows } } })
  s.again = A.redraw
  return s
end

return O
