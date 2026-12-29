-- Restore: what is missing on this reader comes back from the backup in NovelCheck (backup.lua), and the books that came from
-- NovelCheck are downloaded again.
local A = require('app')
local C = require('conf')
local N = require('net')
local J = require('job')
local D = require('down')
local K = require('card')
local M = require('menu')
local OWN = require('backup').OWN
local B = {}

-- ask is the question before a restore. first (below) gives what a no does, and why it asks
function B.ask(no, why)
  M.ask('Restore', (why or '') .. 'Bring back what this device is missing from the backup of “' .. C.v.device .. '”: files, the books you had downloaded, and the settings of this app? What is here stays as it is.',
    { { 'Restore', function() B.restore() end }, { no and 'No, start fresh' or 'Not now', no } })
end

-- first is for a reader that never made a backup: reset, or with the app installed anew. When NovelCheck has one this app made
-- under the same name, it asks whether to restore that, as the next backup replaces the settings and the list of books in it.
-- True means that there is nothing to ask.
function B.first(S)
  local r = S.ask({ path = '/kosync/plugin/restore?' .. N.dev(), big = true })
  for _, f in ipairs(r and r.files or {}) do
    if f.path:sub(1, #OWN) == OWN then
      B.ask(function()
        S.v.backup = 0
        S.save()
      end, 'NovelCheck has a backup of a device with this name. ')
      return false
    end
  end
  return r ~= nil
end

-- again downloads the books that came from NovelCheck and are not here; one that was deleted on this reader stays away. The mark at
-- the address says that nobody picked them now, so none goes on the Nightstand.
local function again(S, ids)
  local list = {}
  for i, id in ipairs(ids) do
    if N.offline or S.halt then break end
    S.step = 'Looking up your books, ' .. i .. ' of ' .. #ids
    A.redraw()
    local b = not D.gone[id] and S.ask({ path = '/kosync/plugin/info/' .. id })
    if b and b.url then
      b.url = b.url .. '?restore=1'
      list[#list + 1] = b
    end
  end
  D.add(list)
  if not D.line[1] then return 0 end
  S.step = 'Downloading your books'
  return J.wait(function(done) D.run(done) end)
end

-- restore brings back this app's settings, the files that are missing here and the books that came from NovelCheck; a file that
-- is here stays as it is
function B.restore(told)
  local S, done = require('sync'), nil
  if S.busy then
    if not told then A.say('This starts when the sync is done.') end
    return A.after(1000, function() B.restore(true) end)
  end
  S.busy, S.step = true, 'Looking at the backup'
  J.go(function()
    local r, err = S.ask({ path = '/kosync/plugin/restore?' .. N.dev(), big = true })
    if not r then return A.say(err) end
    if #(r.files or {}) == 0 then return A.say('NovelCheck has no backup of a device called “' .. C.v.device .. '”. Settings has the name.') end
    local n, bad, shut, books, takes = 0, 0, 0, {}, {}
    for i, f in ipairs(r.files) do
      S.step = 'Restoring ' .. i .. ' of ' .. #r.files
      A.redraw()
      local from = '/kosync/plugin/restore/file?' .. N.dev() .. '&path=' .. N.enc(f.path)
      local top, rest = f.path:match('^([^/]+)/(.+)$')
      local dir = top and top .. '/' ~= OWN and K.folder(top)
      if f.path == OWN .. 'books.json' then
        for id, g in pairs(S.ask({ path = from }) or {}) do
          if type(g) == 'table' and g.name and not D.got[id] then
            D.got[id] = g
            if not D.there(id) then D.got[id], books[#books + 1] = nil, id end
          end
        end
        C.write('books.json', D.got)
      elseif f.path == OWN .. 'settings.json' then
        for k, v in pairs(S.ask({ path = from }) or {}) do if type(v) == type(C.v[k]) then C.v[k] = v end end
        C.save()
      elseif dir and not A.try(function() return dir:exists(rest) end) then
        if takes[top] == nil then takes[top] = K.takes(top) end
        if not takes[top] then shut = shut + 1 elseif K.save(from, f.size, top, rest) then n = n + 1 else bad = bad + 1 end
      end
      if N.offline or S.halt then break end
    end
    local got, why = again(S, books)
    local back, said = {}, {}
    if n > 0 then back[1] = A.count(n, 'file') end
    if got > 0 then back[#back + 1] = A.count(got, 'book') end
    if back[1] then said[1] = table.concat(back, ' and ') .. (n + got == 1 and ' is back.' or ' are back.') end
    if bad > 0 then said[#said + 1] = bad .. ' could not be written.' end
    if shut > 0 then said[#said + 1] = A.count(shut, 'file') .. " can't be put back by an app." end -- NovelCheck keeps them
    said[#said + 1] = why
    said = said[1] and table.concat(said, ' ') or 'Nothing was missing here.'
    A.log('restore: ' .. said)
    A.say(said)
    done = not N.offline and not S.halt
    if done then S.v.backup = S.v.backup or 0 end
  end, function()
    S.busy, S.halt, S.step = false, nil, nil
    A.redraw()
    if done then S.run() end -- so that NovelCheck hears which books are here again
  end)
end

return B
