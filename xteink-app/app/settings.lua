-- Settings: what happens by itself, where books go, this reader's name, restore, and the sign-in.
local A = require('app')
local C = require('conf')
local D = require('down')
local R = require('reader')
local M = require('menu')
local S = require('sync')
local T = {}

local SLEEP = [[
The reader asks whether NovelCheck may be the sleep screen. Tap OK there.

It shows only while the reader's own setting is right: Settings, Display, Off wallpaper must be on Default.

To try it, open a book, then put the reader to sleep. The cover comes up at once. A few minutes later, if the reader still sleeps, NovelCheck gets your place, and the line at the bottom says so.

If the reader does not wake up: hold the power button for about ten seconds, let go, then turn it on again.

Settings, NovelCheck as sleep screen, switches it off again.]]

local PASSAGES = [[
To keep a passage: in a book, hold a finger on the text and drag over what you want. In the menu that opens, tap To NovelCheck.

It goes to the book's page and your highlights in NovelCheck, with the next sync, or when the reader goes to sleep with NovelCheck as its sleep screen.

No such button? The reader's own settings switch it on and off for each app.]]

local EVERY = { { 15, 'Each time it opens', 'At most every 15 minutes' }, { 180, 'Every 3 hours', 'When NovelCheck opens' }, { 720, 'Every 12 hours', 'When NovelCheck opens' }, { 0, 'Only when I tap Sync now' } }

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

-- home makes this app the reader's home screen: it then opens after every book, and can sync by itself
local function home()
  local ok, err = A.try(function()
    return A.ctx.system:set_home(function(c, done)
      A.ctx = c or A.ctx
      A.say(done and 'NovelCheck is the home screen now.' or 'The home screen stays as it was.')
    end)
  end)
  if err or ok == false then
    A.problem('not taken as the home screen: ' .. tostring(err))
    A.say('This firmware does not let an app be the home screen (' .. tostring(err) .. ').')
  end
end
local function athome(is)
  if is then
    A.try(function() A.ctx.system:clear_home() end)
    return A.say("The reader's own home screen is back.")
  end
  M.ask('Home screen', "The reader then opens NovelCheck instead of its own start page: when you turn it on, wake it, or leave a book. So it can sync after every book by itself.\n\nYour bookshelf is then under More, The reader's own pages. Tap the same setting again to undo it.",
    { { 'Use it', home }, { 'Not now' } })
end

-- asleep says whether NovelCheck is the sleep screen (lock.lua); sleep switches it. The reader asks the person itself, and shows
-- it only while its own setting for the screen is on Default, which an app can't see.
local function asleep() return A.ctx.lockscreen ~= nil and A.try(function() return A.ctx.lockscreen:is_default() end) == true end
local function sleep()
  local L = A.ctx.lockscreen
  if not L then return A.say('This firmware does not let an app be the sleep screen.') end
  if asleep() then
    A.try(function() L:clear_default() end)
    return A.say("The reader's own sleep screen is back.")
  end
  local ok, err = A.try(function() return L:set_default() end)
  if err or ok == false then
    A.problem('not taken as the sleep screen: ' .. tostring(err))
    return A.say('The reader did not take it (' .. tostring(err) .. ').')
  end
  A.go(M.page('Sleep screen', SLEEP, 'More'))
end

-- offer asks once whether it is wanted, as nobody would look for it
function T.offer()
  if C.v.offered or not A.ctx.lockscreen or asleep() then return end
  C.set('offered', true)
  M.ask('Sleep screen', 'When the reader sleeps, it can show the cover of your book with your place in it. A few minutes later it then sends your place and reading time to NovelCheck by itself, without opening this app.', {
    { 'Use it', sleep }, { 'Not now' } })
end

-- space offers to delete downloads that are finished
local function space()
  local done = {}
  R.load(60)
  D.check()
  for id, g in pairs(D.got) do
    local b = R.find(g.title, g.author)
    if b and b.finished then done[#done + 1] = { id = id, title = g.title, size = g.size or 0 } end
  end
  if #done == 0 then return A.say('No finished book that came from NovelCheck is on this reader.') end
  local names, bytes = {}, 0
  for i, b in ipairs(done) do
    bytes = bytes + b.size // 1024
    if i <= 8 then names[i] = b.title end
  end
  M.ask('Free up space', 'Delete ' .. A.count(#done, 'finished book') .. ' (' .. string.format('%.1f', math.max(bytes / 1024, 0.1)) .. ' MB) from this reader? ' ..
    table.concat(names, ', ') .. (#done > 8 and ' and ' .. #done - 8 .. ' more' or '') .. '. NovelCheck keeps every one.', { { 'Delete them here', function()
      local n = 0
      for _, b in ipairs(done) do if D.remove(b.id) then n = n + 1 end end
      A.say(A.count(n, 'book') .. ' deleted from this reader.')
      D.done()
    end }, { 'Keep them' } })
end

local function about()
  local fw = A.try(function() return A.ctx.device.firmware end)
  A.go(M.page('About', 'NovelCheck for Xteink, version ' .. A.version .. '\nReader firmware ' .. tostring(fw or 'unknown') .. '\n\nServer: ' .. C.v.server .. '\nSigned in as ' .. C.v.user ..
    '\nAt home it uses: ' .. ((C.v.home or '') ~= '' and C.v.home or 'the same address (an admin can set a home address in NovelCheck)') ..
    '\n\nNovelCheck syncs while it is open: when you open it, or after every book when it is the home screen. As the sleep screen it also sends your place, your reading time and what you picked in a book, a few minutes after the reader went to sleep. More than that an app can not do in the background on this reader.' ..
    '\n\nThe backup holds what is in the shared folders (Documents, Downloads, Public, Pushed Books, pictures, music, fonts), your settings here, your reading history and the list of the books from NovelCheck, which a restore downloads again. It can not reach other folders of the card or the settings of the reader itself. Highlights and bookmarks go through the reader\'s own sync: More, Reading place.' ..
    '\n\nWhen something goes wrong, the app sends a note to your own NovelCheck by itself: what it was doing, its last steps (they can name books), the firmware and the battery. Never your password or sync key, and nothing goes to anyone else.', 'More'))
end

function T.screen()
  local function flip(k)
    return function()
      C.set(k, not C.v[k])
      A.redraw()
    end
  end
  local s = M.screen({ title = 'Settings', tab = 'More', rows = function()
    local every
    for _, e in ipairs(EVERY) do if e[1] == C.v.every then every = e[2] end end
    local is, dark, k, kept = A.try(function() return A.ctx.system:is_home() end) == true, asleep(), C.read('lock.json') or {}, waiting()
    return {
      { 'Sync by itself', every or 'Every ' .. C.v.every .. ' minutes', function()
        M.choose('Sync by itself', 'An app only runs while it is open. As the home screen it opens after every book, and as the sleep screen it sends your place whenever the reader sleeps.', EVERY, C.v.every, function(v) C.set('every', v) end)
      end },
      { 'NovelCheck as sleep screen', not dark and 'Your book and place, and it syncs' or k.ran and 'Last shown ' .. A.clock(k.ran) or 'Set Display, Off wallpaper to Default', sleep, mark = dark },
      { 'NovelCheck as home screen', 'Opens after every book and syncs', function() athome(is) end, mark = is },
      { 'Get my Nightstand by itself', 'Downloads new books at each sync', flip('nightstand'), mark = C.v.nightstand },
      { 'Ask for stars', 'When you finish a book', flip('stars'), mark = C.v.stars },
      { 'Back up by itself', 'Once a day, after a sync', flip('backup'), mark = C.v.backup },
      { 'Passages from a book', kept > 0 and A.count(kept, 'passage') .. ' waiting here' or 'Mark text, then tap To NovelCheck', passages },
      { 'Books go to', C.v.folder ~= '' and C.v.folder or 'Chosen at the first download', function() A.go(require('folders').screen()) end },
      { 'Name of this reader', C.v.device, function()
        A.typed('Name of this reader', C.v.device, function(t) C.set('device', C.name(t)) end)
      end },
      { 'Free up space', 'Delete finished books from here', space },
      { 'Books I hid', 'Show them again', function() require('more').hidden() end },
      { 'Restore from NovelCheck', 'Missing files, books and these settings', function() require('restore').ask() end },
      { 'Look for an update', 'This is version ' .. A.version, function()
        A.say('Looking…')
        require('job').go(function()
          local X = require('update')
          local ok, err = X.check()
          if X.new() then return X.get() end
          A.say(ok and 'This is the newest version.' or err)
        end)
      end },
      { 'Something not working?', 'Send a check to NovelCheck', function() require('check').open() end },
      { 'Sign in again', C.v.user .. ' at ' .. C.v.server, function() A.go(require('signin').screen()) end },
      { 'Sign out', 'Downloads stay on the reader', function()
        M.ask('Sign out?', 'This reader stops syncing until someone signs in again. Books stay on it.', { { 'Sign out', function()
          C.set('key', '')
          A.start()
        end }, { 'Stay signed in' } })
      end },
      { 'About', 'Version ' .. A.version, about },
    }
  end })
  s.again = A.redraw
  return s
end

return T
