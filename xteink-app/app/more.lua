-- The More tab: every list, sync, backup, the reading place and the settings.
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
The reader's own sync carries your place, highlights and bookmarks from one e-reader to another. Set it up once, in the reader's Settings, Network, KOReader progress sync:

1. Server: %s/kosync
2. User name: %s
3. Password: %s
4. Sign in there.
5. Sync options: Auto sync reading progress On, Book matching Content. Tap Save options.
6. CrossPoint extras: Server type CrossPoint Sync, then switch on Sync reading stats, Upload clippings and Sync bookmarks. Tap Save options.

It works by itself only while you read with Wi-Fi on. By hand: in a book, More, KOReader progress sync.

With NovelCheck as sleep screen (under Settings here), your place and reading time also go to NovelCheck by themselves, a few minutes after the reader went to sleep.

Read the copy you downloaded from NovelCheck on every e-reader: the sync knows a book by its file.]]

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
  A.go(M.screen({ title = 'Left your reader', tab = 'More', empty = 'Nothing to decide.', rows = function()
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
        M.ask(b.title, 'This book was on your reader and is not any more. What should NovelCheck do?', {
          { 'Keep it in my library', function() choose('keep', 'Kept.') end },
          { 'Take it off my Nightstand', function()
            require('home').remove(b.id, function() choose('keep', 'Off your Nightstand. It stays in your library.') end)
          end },
          { "Don't show it to me any more", function() choose('hide', 'Hidden. Books I hid, under Settings, brings it back.') end },
          { 'Ask to delete it for everyone', function() choose('delete', 'Asked. An admin decides.') end } })
      end }
    end
    return rows
  end }))
end

function O.hidden()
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
  A.go(M.screen({ title = "Reader's pages", tab = 'More', rows = function()
    local rows = {}
    for i, p in ipairs({ { 'shelf', 'Bookshelf' }, { 'files', 'All Files' }, { 'apps', 'Ink Apps' }, { 'settings', "The reader's settings" }, { 'menu', "The reader's menu" } }) do
      rows[i] = { p[2], nil, function() if not R.leave(p[1]) then A.say('The reader did not open it.') end end }
    end
    return rows
  end }))
end

function O.screen()
  local s = M.screen({ title = 'More', tab = 'More', rows = function()
    local rows = {}
    local function add(...) rows[#rows + 1] = { ... } end
    if S.busy or D.now then
      add('Stop', S.step or D.now and 'Downloading' or 'Syncing with NovelCheck', function()
        S.halt, D.halt = S.busy, D.now ~= nil
        A.say('Stopping after this step.')
      end)
    end
    if X.new() then add('Update NovelCheck', 'Version ' .. X.new() .. ' is ready', X.get) end
    if #S.v.left > 0 then add('These left your reader', A.count(#S.v.left, 'book') .. ' to decide about', gone) end
    if not S.busy then add('Sync now', when(S.v.last), function() S.run(true) end) end
    local here = 0
    for _, b in ipairs(R.all) do if b.here then here = here + 1 end end
    add('On this reader', A.count(here, 'book'), function() A.go(F.mine()) end)
    add('Discover', 'Picked for you from the library', function() A.go(F.discover()) end)
    add('Collections', 'Books that belong together', function() A.go(F.collections()) end)
    add('Want to read', 'Your Hardcover shelf', function() A.go(F.want()) end)
    add('Free books', 'Classics, free to add', function() A.go(F.free()) end)
    add('Reading place', 'Page, highlights and bookmarks', place)
    if not S.busy then add('Back up now', when(S.v.backup), function() S.run('backup') end) end
    if A.try(function() return A.ctx.system:is_home() end) then add("The reader's own pages", 'Bookshelf, files, apps, settings', own) end
    add('Settings', C.v.device .. ' · ' .. C.v.user, function() A.go(require('settings').screen()) end)
    return rows
  end })
  s.again = A.redraw
  return s
end

return O
