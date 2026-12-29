-- Lists of books: what was saved the last time shows at once, then the newest from NovelCheck. The order and which books show
-- are the same for every list, and remembered.
local A = require('app')
local U = require('ui')
local C = require('conf')
local N = require('net')
local D = require('down')
local M = require('menu')
local L = {}
L.ROW = 83
L.SPICE = { [0] = 'No Romance', 'Sweet Romance', 'Romantic', 'Steamy Closed-Door', 'Explicit / Open Door', 'Very Explicit / Erotica-Level' }
local SORTS = { { 'recent', "NovelCheck's order" }, { 'title', 'Title, A to Z' }, { 'author', 'Author, by last name' },
  { 'low', 'Spice level, low to high' }, { 'high', 'Spice level, high to low' }, { 'stars', 'Hardcover rating' } }
local SHOW = { { 'all', 'Show every book' }, { 'off', 'Only books not on this device' }, { 'on', 'Only books on this device' } }

-- slim keeps of each book only what the lists need, as memory is scarce
function L.slim(books)
  local out = {}
  for i, b in ipairs(books or {}) do
    out[i] = { id = b.id, title = b.title, short = b.short, author = b.author, format = b.format, size = b.size, level = b.level, url = b.url, stars = b.stars,
      place = b.place, order = b.order, also = b.also, missing = b.missing, asked = b.asked, mine = b.mine, there = b.there, own = b.own, series = b.series, queue = b.queue or b.status, after = b.after and L.slim({ b.after })[1], n = b.n, of = b.of }
  end
  return out
end

-- series is "The Lost Logs #1" in width w: a long name is cut, but never the number
function L.series(s, w)
  local name, n = s:match('^(.-)( #[%d.]+)$')
  return U.fit(name or s, 'small', w - U.width(n or '', 'small')) .. (n or '')
end

-- view is the list as the choices ask for it, and how many books it has without them
local function view(all, skip)
  local out, some, keys, total = {}, next(C.v.levels), {}, 0
  for i, b in ipairs(all) do
    local on, there = D.have(b), not (skip and skip(b))
    if there then total = total + 1 end
    if there and (C.v.show == 'all' or (C.v.show == 'on') == on) and (not some or C.v.levels['L' .. (b.level or 'x')]) then
      out[#out + 1] = b
      local k = C.v.sort
      local author = (b.author or ''):gsub('%s*[;&].*$', '')
      local key = k == 'title' and (b.short or b.title or ''):lower():gsub('^the ', ''):gsub('^an? ', '')
        or k == 'author' and (author:match(',') and author or (author:match('(%S+)%s*$') or '') .. ' ' .. author):lower()
        or k == 'low' and (b.level or 9) or k == 'high' and -(b.level or -1) or k == 'stars' and -(b.stars or 0) or 0
      keys[b] = { key, i }
    end
  end
  table.sort(out, function(a, b)
    local x, y = keys[a], keys[b]
    if x[1] ~= y[1] then return x[1] < y[1] end
    return x[2] < y[2]
  end)
  return out, total
end

-- options is the screen behind the Sort button
local function options(list)
  A.go(M.screen({ title = 'Sort and show', rows = function()
    local rows, missing = {}, {}
    for _, b in ipairs(list.shown) do
      if b.url and D.opens(b.format) and not D.have(b) and not D.waits(b) then missing[#missing + 1] = b end
    end
    if #missing > 0 then
      rows[1] = { 'Download all ' .. #missing .. ' not here yet', 'They download one after another', function()
        A.back()
        D.add(missing)
        D.run()
      end }
    end
    for _, t in ipairs({ { 'sort', SORTS }, { 'show', SHOW } }) do
      for _, v in ipairs(t[2]) do
        rows[#rows + 1] = { v[2], nil, function()
          C.set(t[1], v[1])
          A.redraw()
        end, mark = C.v[t[1]] == v[1] }
      end
    end
    rows[#rows + 1] = { 'Only these spice levels', 'None ticked: every level shows' }
    for n = 0, 5 do
      rows[#rows + 1] = { 'Spice level ' .. n, L.SPICE[n], function()
        C.v.levels['L' .. n] = not C.v.levels['L' .. n] or nil
        C.save()
        A.redraw()
      end, mark = C.v.levels['L' .. n] == true }
    end
    return rows
  end }))
end

-- under is the second line of a row
local function under(b)
  if b.taken then return 'In NovelCheck: ' .. b.taken end
  local t = { b.next and 'Read next' or nil }
  if not b.order and (b.author or '') ~= '' then t[#t + 1] = b.author end -- a series mostly has one
  if b.missing then t[#t + 1] = b.missing elseif b.level then t[#t + 1] = 'Spice level ' .. b.level elseif b.id then t[#t + 1] = 'not rated yet' end
  return table.concat(t, ' · ')
end

-- request asks for the ebook of a book that the library doesn't have
function L.request(b)
  N.post('/kosync/plugin/wish', { book_id = b.id, format = 'ebook' }, function(_, err, status)
    if err and status ~= 409 then return A.say(err) end -- 409: asked for before
    b.asked = true
    A.say('Asked for. It is on the wishlist now.')
  end, true)
end

-- row draws a book: its title over the whole width, under it on the right what can be done with it, and in the list of a series its
-- number on the left. One without an id is a number of the series that nobody knows a book for.
function L.row(b, y, o)
  local side, get = not o.editing and o.side and o.side(b) or nil, nil
  if o.editing then get = { 'Remove', 104, function() o.remove(b) end }
  elseif side or not b.id then get = nil
  elseif D.now == b.id then side = D.part > 0 and math.floor(D.part * 100) .. '%' or 'Downloading…'
  elseif D.have(b) then side = 'On device'
  elseif D.waits(b) then side = 'Waiting'
  elseif not b.url and b.missing then
    if b.asked then side = 'Requested' else get = { 'Request', 104, function() L.request(b) end } end
  elseif not b.url then side = 'No file'
  elseif not D.opens(b.format) then side = b.format:upper()
  else get = { 'Download', 122, function() D.get(b) end } end
  local place, x = not b.taken and (b.place or b.series) or '', U.M
  if b.order then place, x = b.also or '', U.M + 56 end
  local w, high = U.W - U.M - x, place ~= '' or get ~= nil
  if b.order then U.text(U.M, y + (high and 5 or 14), b.order, 'medium', true) end
  U.text(x, y + (high and 5 or 14), U.fit(b.short or b.title, 'medium', w, not b.missing), 'medium', not b.missing)
  w = w - 14 - (get and get[2] or U.width(side or '', 'small'))
  U.text(x, y + (high and 32 or 44), U.fit(under(b), 'small', w), 'small')
  if place ~= '' then U.text(x, y + 54, L.series(place, w), 'small') end
  if side then U.right(U.W - U.M, y + 44, side, 'small') end
  U.line(y + 79)
  U.hit(0, y, U.W, L.ROW, function() o.tap(b) end)
  if get then
    U.button(U.W - U.M - get[2], y + 33, get[2], 42, get[1], nil, true, 'small')
    U.hit(U.W - U.M - get[2] - 8, y + 28, get[2] + 8 + U.M, L.ROW - 28, get[3]) -- larger than its frame: it is low
  end
end

-- screen takes {title, heading (true: how many books), tab, path, cache, pick(data), top(), skip(b), side(b), tap(b), remove(b), empty, plain, start,
-- foot = {label, fn}}: top draws above the list and gives where it ends, remove takes a book off the list, plain keeps NovelCheck's
-- order and every book, start is the book to open the list at, foot is a button after the last book
function L.screen(o)
  o.at, o.all, o.shown, o.total = 1, o.all or {}, {}, 0
  o.tap = o.tap or function(b) require('book').open(b) end
  function o:see()
    if o.plain then o.shown, o.total = o.all, #o.all else o.shown, o.total = view(o.all, o.skip) end
    A.redraw()
  end
  o.again = o.see
  function o:open()
    if o.cache and #o.all == 0 then
      local c = C.read(o.cache)
      if c then o.all, o.saved = c.list or {}, c.at end
    end
    o:see()
    o:load()
  end
  function o:load()
    if not o.path then return end
    o.busy = true
    N.call({ path = o.path, big = true, first = true, timeout = o.timeout, done = function(data, err)
      o.busy, o.err = false, err
      if data then
        o.all, o.saved = o.pick and o.pick(data) or L.slim(data.books), A.now().here
        if o.cache then C.write(o.cache, { list = o.all, at = o.saved }) end
      end
      o:see()
    end })
  end
  function o:draw()
    U.header(o.title, #A.stack > 1)
    local y = o.top and o.top() or U.TOP + 12
    if o.heading then
      local some, right = #o.shown ~= o.total, o.remove and 314 or 388
      if o.heading == true then
        if o.total > 0 then U.text(U.M, y + 3, (some and #o.shown .. ' of ' or '') .. A.count(o.total, 'book'), 'small') end
      else
        local n = some and #o.shown .. '/' .. o.total or ''
        U.text(U.M, y, U.fit(o.heading, 'medium', right - U.M - (some and U.width(n, 'small') + 12 or 0), true), 'medium', true)
        U.right(right, y + 3, n, 'small')
      end
      o.editing = o.editing and #o.shown > 0
      if o.remove and #o.shown > 0 then
        U.button(326, y - 6, 68, 36, o.editing and 'Done' or 'Edit', function()
          o.editing = not o.editing
          A.redraw()
        end, false, 'small')
      end
      if #o.all > 0 and not o.plain then U.button(402, y - 6, 58, 36, 'Sort', function() options(o) end, false, 'small') end
      y = y + 38
      U.line(y - 2)
    end
    local per, foot = (U.BOTTOM + 4 - y) // L.ROW, not o.busy and o.foot
    o.pages = math.max(1, (#o.shown + (foot and 1 or 0) + per - 1) // per)
    if o.start then o.at, o.start = (o.start - 1) // per + 1, nil end
    o.at = math.min(o.at, o.pages)
    if #o.shown == 0 then
      local why = o.busy and 'One moment…' or o.err or o.total > 0 and 'No book fits what you ticked under Sort.' or o.empty or 'Nothing here yet.'
      y = y + 16 + U.para(U.M, y + 16, U.W - 2 * U.M, why, 'medium')
    end
    for i = 1, per do
      local n, top = (o.at - 1) * per + i, y + (i - 1) * L.ROW
      if o.shown[n] then L.row(o.shown[n], top, o)
      elseif foot and n == #o.shown + 1 then U.button(U.M, top + 14, U.W - 2 * U.M, 56, foot[1], foot[2]) end
    end
    U.strip(o.err and #o.all > 0 and 'Offline: this is from ' .. A.clock(o.saved or 0) or o.busy and #o.all > 0 and 'Asking NovelCheck…', o.at, o.pages)
    U.tabs(o.tab)
  end
  return o
end

return L
