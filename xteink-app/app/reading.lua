-- The Reading tab, the first screen: the books being read, what comes next in the series and, in the room that is left, the first
-- books of the Nightstand.
local A = require('app')
local U = require('ui')
local D = require('down')
local R = require('reader')
local P = require('pics')
local L = require('lists')
local X = require('update')
local V = {}
local HIGH, MOST, HEAD = 172, 3, 36 -- of a book, how many on a page (the reader holds no more covers), and of a heading
local spent, asked = {}, nil -- seconds read today by title, and for which look at the reader's own lists that was asked

-- when says when a book was read last
local function when(c)
  local s, last = c.r and spent[R.key(c.r.title)] or 0, c.last:match('^%d%d%d%d%-%d%d%-%d%d')
  if s >= 60 then return (s >= 3600 and s // 3600 .. ' h ' or '') .. s % 3600 // 60 .. ' min today' end
  return last and (last == A.today() and 'Read today' or 'Last read ' .. (last == A.date(A.day() - 1) and 'yesterday' or A.short(last)))
end

function V.screen()
  local S, F, H = require('sync'), require('finish'), require('home')
  local cards, tried, page, now, after, o = {}, {}, 1, nil, nil, nil -- tried: the covers asked for since this page of them came up

  -- look puts the books together: the one open in the reader first, then the others NovelCheck has as being read, the last one
  -- read first
  local function look()
    R.quick()
    if R.at and R.at ~= asked then
      spent, asked = {}, R.at
      for _, d in ipairs(R.days(A.today(), A.today())) do spent[R.key(d.title)] = math.floor(tonumber(d.sec) or 0) end
    end
    cards, tried, now, after = {}, {}, R.current(), nil
    local function add(b, r)
      b.card = true
      local percent = math.floor(tonumber(r and r.percent) or 0)
      if r and (percent >= 100 or F.over(r)) then return end
      local there, last = b.there or {}, r and (r.last or (R.find(r.title, r.author) or {}).last) or ''
      if (there.day or '') > last then last = there.day end
      cards[#cards + 1] = { b = b, r = r, n = #cards, now = r ~= nil and r == now, title = b.title or r.title, short = b.short or b.title or r.title,
        author = b.author or r and r.author or '',
        here = r ~= nil or D.have(b), percent = r and percent or there.percent or 0, last = last }
    end
    local mine
    for _, b in ipairs(o.all) do
      b.card = nil
      if now and not mine and R.is(b, now.title) then mine = b end
    end
    if now then add(mine or {}, now) end
    if mine and mine.id and o.busy == false and not o.err then P.still(mine.id, now.title) end -- after the list, which it would hold up
    for _, b in ipairs(o.all) do if b ~= mine and b.queue == 'reading' and not H.off[b.id] then add(b, D.of(b)) end end
    table.sort(cards, function(a, b)
      if a.now ~= b.now then return a.now end
      if a.last ~= b.last then return a.last > b.last end
      return a.n < b.n
    end)
    for i, c in ipairs(cards) do
      if c.b.after and not after then
        after = c.b.after
        after.head = i == 1 and 'Next in the series' or 'Next after ' .. c.short
      end
    end
    if now and not (cards[1] and cards[1].now) then now = nil end -- it is over
  end

  -- card draws a book: its series opens the list of it, everything else the book
  local function card(c, y)
    local b, r = c.b, c.r
    if not tried[c] then
      tried[c] = true
      if r and r.id then P.reader(r.id, b.id) else P.book(b.id) end
    end
    U.box(16, y, 448, HIGH - 8, 2)
    U.cover(r and P.get('r' .. tostring(r.id)) or P.get('b' .. tostring(b.id)), 28, y + 12, 93, 140, c.short)
    U.hit(16, y, 448, HIGH - 8, function()
      if not c.here then return require('book').open(b) end
      require('open')({ id = b.id, title = c.title, author = c.author, own = b.own, reader = r and r.id, percent = c.percent, there = b.there })
    end)
    local x, w, top = 135, 317, y + 10
    if U.width(c.short, 'large', true) <= w then
      U.text(x, top, c.short, 'large', true)
      U.text(x, top + 35, U.fit(c.author, 'medium', w), 'medium')
      top = top + 66
    else
      top = top + U.para(x, top, w, c.short, 'medium', 2, true)
      U.text(x, top, U.fit(c.author, 'small', w), 'small')
      top = top + 23
    end
    local lines, far = {}, c.here and R.further(b.there, c.percent) or not c.here and b.there
    if (b.series or '') ~= '' then
      lines[1] = L.series(b.series, w - 20) .. ' >'
      U.hit(x, top - 6, w, 30, function() A.go(require('find').series(b)) end)
    end
    if far then lines[#lines + 1] = far.percent .. '% on ' .. far.device end
    lines[#lines + 1] = when(c) or not c.here and 'Not on this device' or nil
    for i = 1, math.min(2, #lines) do U.text(x, top + (i - 1) * 23, U.fit(lines[i], 'small', w), 'small') end
    U.bar(x, y + 138, w - 70, 14, c.percent / 100)
    U.right(452, y + 133, c.percent .. '%', 'medium', true)
  end

  o = H.list({ title = 'Reading', back = 'Reading', tab = 'Reading', skip = function(b) return b.card or after ~= nil and b.id == after.id end })
  local see = o.see
  function o:see()
    look()
    see(o)
  end
  o.again = o.see

  function o:draw()
    U.header('Reading')
    local y = U.TOP + 8
    local function heading(s, n)
      if n then U.right(U.W - U.M, y + 6, n, 'small') end
      U.text(U.M, y + 6, U.fit(s, 'small', U.W - 2 * U.M - (n and U.width(n, 'small') + 12 or 0)), 'small')
      U.line(y + 33)
      y = y + HEAD
    end
    local function row(b)
      L.row(b, y, o)
      y = y + L.ROW
    end
    local function room() return y + HEAD + L.ROW <= U.BOTTOM + 4 end
    if X.here() then
      U.button(16, y, 448, 48, 'Version ' .. X.new() .. ' is here: install it', X.get, true)
      y = y + 56
    end
    o.pages = math.max(1, (#cards + MOST - 1) // MOST)
    o.at = math.min(o.at, o.pages)
    if o.at ~= page then tried, page = {}, o.at end
    for i = (o.at - 1) * MOST + 1, math.min(o.at * MOST, #cards) do
      card(cards[i], y)
      y = y + HIGH
    end
    if #cards == 0 then
      y = y + U.para(U.M, y + 6, U.W - 2 * U.M, o.total > 0 and 'You are not reading a book right now.' or o.busy and 'One moment…' or o.err
        or 'Nothing here yet. Find a book under New or Search and add it to your Nightstand.', 'medium') + 14
    end
    if o.at == 1 and after and room() then
      heading(after.head, after.of and after.n .. ' of ' .. after.of)
      row(after)
    end
    if o.shown[1] and room() then
      heading('Your Nightstand')
      for _, b in ipairs(o.shown) do
        if y + L.ROW > U.BOTTOM + 4 then break end
        row(b)
      end
    end
    U.strip(o.err and #o.all > 0 and 'Offline: this is from ' .. A.clock(o.saved or 0) or now and S.sent(now), o.at, o.pages)
    U.tabs('Reading')
  end
  return o
end

return V
