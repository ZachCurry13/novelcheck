-- The Settings tab of More: what happens by itself, where books go, this reader's name, updates, and the sign-in.
local A = require('app')
local C = require('conf')
local M = require('menu')
local T = {}

local SLEEP = [[
The device asks whether NovelCheck may be the sleep screen. Tap OK there.

It shows only while the device's own setting is right: Settings, Display, Off wallpaper must be on Default.

To try it, open a book, then put the device to sleep. The cover comes up at once. A few minutes later, if the device still sleeps, NovelCheck gets your place, and the line at the bottom says so.

If the device does not wake up: hold the power button for about ten seconds, let go, then turn it on again.

More, Settings, NovelCheck as sleep screen, switches it off again.]]

local EVERY = { { 15, 'Each time it opens', 'At most every 15 minutes' }, { 180, 'Every 3 hours', 'When NovelCheck opens' }, { 720, 'Every 12 hours', 'When NovelCheck opens' }, { 0, 'Only when I tap Sync now' } }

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
    return A.say("The device's own home screen is back.")
  end
  M.ask('Home screen', "The device then opens NovelCheck instead of its own start page: when you turn it on, wake it, or leave a book. So it can sync after every book by itself.\n\nYour bookshelf is then under More, The device's own pages. Tap the same setting again to undo it.",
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
    return A.say("The device's own sleep screen is back.")
  end
  local ok, err = A.try(function() return L:set_default() end)
  if err or ok == false then
    A.problem('not taken as the sleep screen: ' .. tostring(err))
    return A.say('The device did not take it (' .. tostring(err) .. ').')
  end
  A.go(M.page('Sleep screen', SLEEP, 'More'))
end

-- offer asks once whether it is wanted, as nobody would look for it
function T.offer()
  if C.v.offered or not A.ctx.lockscreen or asleep() then return end
  C.set('offered', true)
  M.ask('Sleep screen', 'When the device sleeps, it can show the cover of your book with your place in it. A few minutes later it then sends your place and reading time to NovelCheck by itself, without opening this app.', {
    { 'Use it', sleep }, { 'Not now' } })
end

local function about()
  local fw = A.try(function() return A.ctx.device.firmware end)
  A.go(M.page('About', 'NovelCheck for Xteink, version ' .. A.version .. '\nDevice firmware ' .. tostring(fw or 'unknown') .. '\n\nServer: ' .. C.v.server .. '\nSigned in as ' .. C.v.user ..
    '\nAt home it uses: ' .. ((C.v.home or '') ~= '' and C.v.home or 'the same address (an admin can set a home address in NovelCheck)') ..
    '\n\nNovelCheck syncs while it is open: when you open it, or after every book when it is the home screen. As the sleep screen it also sends your place, your reading time and what you picked in a book, a few minutes after the device went to sleep. More than that an app can not do in the background on this device.' ..
    '\n\nThe backup holds what is in the shared folders (Documents, Downloads, Public, Pushed Books, pictures, music, fonts), your settings here, your reading history and the list of the books from NovelCheck, which a restore downloads again. It can not reach other folders of the card or the settings of the device itself. Highlights and bookmarks go through the device\'s own sync: More, Reading place.' ..
    '\n\nWhen something goes wrong, the app sends a note to your own NovelCheck by itself: what it was doing, its last steps (they can name books), the firmware and the battery. Never your password or sync key, and nothing goes to anyone else.', 'More'))
end

local function flip(k)
  return function()
    C.set(k, not C.v[k])
    A.redraw()
  end
end
function T.rows()
  local every
  for _, e in ipairs(EVERY) do if e[1] == C.v.every then every = e[2] end end
  local is, dark, k = A.try(function() return A.ctx.system:is_home() end) == true, asleep(), C.read('lock.json') or {}
  return {
    { 'Sync by itself', every or 'Every ' .. C.v.every .. ' minutes', function()
      M.choose('Sync by itself', 'An app only runs while it is open. As the home screen it opens after every book, and as the sleep screen it sends your place whenever the device sleeps.', EVERY, C.v.every, function(v) C.set('every', v) end)
    end },
    { 'NovelCheck as sleep screen', not dark and 'Your book and place, and it syncs' or k.ran and 'Last shown ' .. A.clock(k.ran) or 'Set Display, Off wallpaper to Default', sleep, mark = dark },
    { 'NovelCheck as home screen', 'Opens after every book and syncs', function() athome(is) end, mark = is },
    { 'Download my Nightstand', 'By itself, at each sync', flip('nightstand'), mark = C.v.nightstand },
    { 'Ask for stars', 'When you finish a book', flip('stars'), mark = C.v.stars },
    { 'Back up by itself', 'Once a day, after a sync', flip('backup'), mark = C.v.backup },
    { 'Books go to', C.v.folder ~= '' and C.v.folder or 'Chosen at the first download', function() A.go(require('folders').screen()) end },
    { 'Name of this device', C.v.device, function()
      A.typed('Name of this device', C.v.device, function(t) C.set('device', C.name(t)) end)
    end },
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
    { 'Sign out', 'Downloads stay on the device', function()
      M.ask('Sign out?', 'This device stops syncing until someone signs in again. Books stay on it.', { { 'Sign out', function()
        C.set('key', '')
        A.start()
      end }, { 'Stay signed in' } })
    end },
    { 'About', 'Version ' .. A.version, about },
  }
end

return T
