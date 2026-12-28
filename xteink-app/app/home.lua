-- The first screen: the book being read, and the Nightstand under it. A book is taken off the Nightstand here too.
local A = require('app')
local U = require('ui')
local C = require('conf')
local D = require('down')
local N = require('net')
local R = require('reader')
local P = require('pics')
local L = require('lists')
local X = require('update')
local H = {}
local CACHE = 'c-nightstand.json'
local off = {} -- taken off since the list on the screen came from NovelCheck

-- remove takes a book off the Nightstand: in NovelCheck, in the list kept here and in the line of downloads. What is on the
-- reader stays there. done follows when that went well; a 404 says that it was not on it any more.
function H.remove(id, done)
  N.post('/kosync/plugin/nightstand/remove', { book_id = id }, function(_, err, status)
    if err and status ~= 404 then return A.say(err) end
    off[id] = true
    D.forget(id)
    local c = C.read(CACHE)
    if c and c.list then
      for i = #c.list, 1, -1 do if c.list[i].id == id then table.remove(c.list, i) end end
      C.write(CACHE, c)
    end
    done()
  end, true)
end
function H.added(id) off[id] = nil end

function H.screen()
  local S = require('sync')
  local now, is, there -- the book being read, unless it is finished; whether this is the reader's home screen; the book's place on another reader
  local function look()
    there = nil
    is = A.try(function() return A.ctx.system:is_home() end) == true
    now = R.current()
    if now and (require('finish').over(now) or (tonumber(now.percent) or 0) >= 100) then now = nil end
    if now then P.reader(now.id) end
  end
  local function reading()
    local percent = math.floor(tonumber(now.percent) or 0)
    U.box(16, 70, 448, 196, 2)
    U.cover(P.get('r' .. tostring(now.id)), 30, 84, 112, 168, now.title)
    U.text(160, 92, 'Reading now', 'small')
    local y = 116
    if U.width(now.title, 'large', true) <= 292 then
      U.text(160, y, now.title, 'large', true)
      U.text(160, y + 36, U.fit(now.author or '', 'medium', 292), 'medium')
    else
      y = y + U.para(160, y, 292, now.title, 'medium', 2, true)
      U.text(160, y, U.fit(now.author or '', 'small', 292), 'small')
    end
    U.bar(160, 190, 236, 14, percent / 100)
    U.right(452, 185, percent .. '%', 'medium', true)
    local far = R.further(there, percent)
    U.text(160, 222, U.fit(far and far.device .. ': ' .. far.percent .. '%' or S.sent(now), 'small', 292), 'small')
    U.hit(16, 70, 448, 196, function() require('open')({ title = now.title, author = now.author, reader = now.id, percent = percent, there = there }) end)
    return 286
  end
  local function card()
    local y = now and reading() or U.TOP + 12
    if X.here() then
      U.button(16, y - 6, 448, 48, 'Version ' .. X.new() .. ' is here: install it', X.get, true)
      y = y + 56
    end
    if is then
      U.button(16, y - 6, 448, 40, "The reader's own menu", function() if not R.leave('menu') then A.say('The reader did not open it.') end end, false, 'small')
      y = y + 48
    end
    return y
  end
  local o
  o = L.screen({ title = 'NovelCheck', back = 'Nightstand', heading = 'Your Nightstand', tab = 'Nightstand', path = '/kosync/plugin/up-next', cache = CACHE,
    empty = 'Nothing here yet. Find a book under New or Search and add it to your Nightstand.', top = card,
    pick = function(d)
      off = {}
      local list = L.slim(d.books)
      for _, b in ipairs(list) do b.queue = 'queued' end -- its page then has the way off the Nightstand at once
      return list
    end,
    skip = function(b)
      local same = now ~= nil and R.same(b.title, now.title)
      if same then there = b.there end
      return off[b.id] or same
    end,
    remove = function(b)
      H.remove(b.id, function()
        o:see()
        A.say('“' .. b.title .. '” is off your Nightstand. It stays in your library.')
      end)
    end })
  local open, again = o.open, o.again
  function o:open()
    look()
    open(o)
  end
  function o:again()
    look()
    again(o)
  end
  return o
end

return H
