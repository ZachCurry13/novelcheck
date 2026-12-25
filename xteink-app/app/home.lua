-- The first screen: the book being read, and the Nightstand under it.
local A = require('app')
local U = require('ui')
local R = require('reader')
local P = require('pics')
local L = require('lists')
local X = require('update')
local H = {}

function H.screen()
  local S = require('sync')
  local now -- the book being read, unless it is finished
  local function look()
    now = R.current()
    if now and (now.finished or (tonumber(now.percent) or 0) >= 100) then now = nil end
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
    U.text(160, 222, U.fit(S.sent(now), 'small', 292), 'small')
    U.hit(16, 70, 448, 196, function()
      if not R.open(now.title, now.author) then A.say('Open it from your library: this app could not.') end
    end)
    return 286
  end
  local function card()
    local y = now and reading() or U.TOP + 12
    if not X.here() then return y end
    U.button(16, y - 6, 448, 48, 'Version ' .. X.new() .. ' is here: install it', X.get, true)
    return y + 56
  end
  local o = L.screen({ title = 'NovelCheck', back = 'Nightstand', heading = 'Your Nightstand', tab = 'Nightstand', path = '/kosync/plugin/up-next', cache = 'c-nightstand.json',
    empty = 'Nothing here yet. Find a book under New or Search and add it to your Nightstand.', top = card,
    skip = function(b) return now ~= nil and R.same(b.title, now.title) end })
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
