-- Finding books: Search, looking one up online, Want to read, Free books, Discover, Collections, and what is on the reader.
local A = require('app')
local U = require('ui')
local N = require('net')
local D = require('down')
local R = require('reader')
local M = require('menu')
local L = require('lists')
local C = require('conf')
local F = {}

local function book(b) require('book').open(b) end

-- field draws the box that opens the keyboard
local function field(text, fn)
  U.box(U.M, 72, U.W - 2 * U.M, 52, 2)
  U.text(U.M + 14, 86, U.fit(text, 'medium', 400), 'medium')
  U.hit(U.M, 72, U.W - 2 * U.M, 52, fn)
  return 140
end

-- check has NovelCheck rate a book the library doesn't have, then shows its page
local function check(c)
  A.say('Asking NovelCheck about “' .. c.title .. '”…')
  N.call({ method = 'POST', path = '/kosync/plugin/check', body = { title = c.title, author = c.author or '', isbn = c.isbn or '' }, timeout = 60000, first = true,
    done = function(r, err)
      if err then return A.say(err) end
      book({ id = r.id, title = c.title, author = c.author })
    end })
end

function F.lookup(q)
  A.say('Looking for “' .. q .. '” online…')
  N.call({ path = '/kosync/plugin/lookup?q=' .. N.enc(q), timeout = 40000, first = true, done = function(r, err)
    if err then return A.say(err) end
    A.go(M.screen({ title = 'Which one?', tab = 'Search', empty = 'No book of that name was found.', rows = function()
      local rows = {}
      for i, c in ipairs(r.choices or {}) do
        rows[i] = { c.title, (c.author or '') .. (tostring(c.year or '') ~= '' and tostring(c.year) ~= '0' and ' · ' .. c.year or ''), function() check(c) end }
      end
      return rows
    end }))
  end })
end

function F.search(q)
  local function again() A.typed('Title or author', q or '', function(s) if s ~= '' then A.swap(F.search(s)) end end) end
  return L.screen({ title = 'Check a book', tab = 'Search', heading = q and 'In the library', path = q and '/kosync/plugin/search?q=' .. N.enc(q) .. '&' .. N.dev(),
    empty = q and 'The library does not have it.' or 'Tap the box to search your library. A book it does not have can be looked up, checked and asked for.',
    top = function() return field(q or 'Title or author', again) end, foot = q and { 'Not here? Look it up online', function() F.lookup(q) end } })
end

function F.new()
  return L.screen({ title = 'New in the library', tab = 'New', heading = 'Latest arrivals', path = '/kosync/plugin/new?' .. N.dev(), cache = 'c-new.json' })
end

function F.want()
  local off
  local o = L.screen({ title = 'Want to read', tab = 'More', heading = 'Your Hardcover shelf', path = '/kosync/plugin/want', cache = 'c-want.json', timeout = 40000,
    pick = function(d)
      off = d.connected == false
      for _, b in ipairs(d.books or {}) do if b.id == 0 then b.id = nil end end
      return d.books or {}
    end,
    side = function(b) return D.have(b) and 'On reader' or b.downloadable and 'In library' or b.in_library and 'No file' or b.free and 'Free copy' or 'Check it' end,
    tap = function(b) if b.id then book(b) else check(b) end end })
  local draw = o.draw
  function o:draw()
    o.empty = off and 'Connect Hardcover in NovelCheck, under Settings, to see your Want to read shelf here.' or 'Your Want to read shelf is empty.'
    draw(o)
  end
  return o
end

function F.free(q)
  local can = true
  local function again() A.typed('Title or author', q or '', function(s) A.swap(F.free(s ~= '' and s or nil)) end) end
  return L.screen({ title = 'Free books', tab = 'More', heading = q and 'Found' or 'Most read classics', path = '/kosync/plugin/free-search?q=' .. N.enc(q),
    top = function() return field(q or 'Search the free books', again) end, empty = 'Nothing found.',
    pick = function(d)
      can = d.can_add ~= false
      for _, b in ipairs(d.books or {}) do b.id = nil end -- the free library's own number, not a book of NovelCheck's
      return d.books or {}
    end,
    side = function(b) return D.have(b) and 'On reader' or 'Free' end,
    tap = function(b)
      if not can then return A.say('Adding free books is off for your account. Ask a parent.') end
      M.ask('Add this book?', '“' .. b.title .. '” is out of copyright and free. NovelCheck adds it to the library; then you can download it here.', { { 'Add it', function()
        A.say('Adding it. This takes a moment…')
        N.call({ method = 'POST', path = '/kosync/plugin/free-add', body = { title = b.title, author = b.author }, timeout = 60000, first = true, done = function(r, err)
          if err then return A.say(err) end
          if (r.book_id or 0) > 0 then book({ id = r.book_id, title = b.title, author = b.author }) else A.say('Added. It shows under New in a minute.') end
        end })
      end }, { 'Not now' } })
    end })
end

-- shelves is a menu of lists that come from NovelCheck; rows(data) makes it, pick(data) takes what is needed
local function shelves(title, path, cache, rows, pick)
  local s, data
  s = M.screen({ title = title, tab = 'More', rows = function() return data and rows(data) or {} end })
  function s:open()
    data, s.busy = C.read(cache), true
    N.call({ path = path, big = true, first = true, done = function(d, err)
      s.busy, s.empty = false, err
      if d then
        data = pick and pick(d) or d
        C.write(cache, data)
      elseif data then A.say(err) end
      A.redraw()
    end })
  end
  return s
end
function F.discover()
  return shelves('Discover', '/kosync/plugin/discover?' .. N.dev(), 'c-discover.json', function(d)
    local rows = {}
    for i, r in ipairs(d.rows or {}) do
      rows[i] = { r.title, A.count(#r.books, 'book'), function() A.go(L.screen({ title = 'Discover', tab = 'More', heading = r.title, all = r.books })) end }
    end
    return rows
  end, function(d)
    local out = {}
    for i, r in ipairs(d.rows or {}) do out[i] = { title = r.title, books = L.slim(r.books) } end
    return { rows = out }
  end)
end
function F.collections()
  return shelves('Collections', '/kosync/plugin/collections', 'c-collections.json', function(d)
    local rows = {}
    for i, c in ipairs(d.collections or {}) do
      rows[i] = { c.name, A.count(c.books, 'book') .. ((c.about or '') ~= '' and ' · ' .. c.about or ''), function()
        A.go(L.screen({ title = 'Collections', tab = 'More', heading = c.name, path = '/kosync/plugin/collection/' .. c.id .. '?' .. N.dev(), cache = 'c-col-' .. c.id .. '.json' }))
      end }
    end
    return rows
  end)
end

-- series is a book's series in the order to read it, with the novellas and sequels that belong to it and the ones that are
-- missing, open at the next one
function F.series(b)
  local o
  o = L.screen({ title = 'The series in order', heading = 'One moment…', plain = true, path = '/kosync/plugin/series/' .. b.id .. '?' .. N.dev(),
    pick = function(d)
      local list = L.slim(d.books)
      for _, g in ipairs(d.gaps or {}) do table.insert(list, math.min(g.at, #list + 1), { title = g.place, order = g.order, missing = g.missing }) end
      o.heading = d.name
      for i, x in ipairs(list) do if x.id == d.next then x.next, o.start = true, i end end
      return list
    end,
    side = function(x) return x.mine == 'finished' and 'Read' or x.mine == 'reading' and 'Reading' or nil end,
    tap = function(x) if x.id then book(x) else A.say('Look for it in NovelCheck on your phone.') end end })
  return o
end

-- mine is what is on the reader: the reader's own list, with the spice levels NovelCheck knows. A book NovelCheck took for one
-- of another name says so, and its page then has "Wrong book?" (own: what it said about the reader's file).
function F.mine()
  local function pick(d)
    local out, known = {}, R.known(d.books)
    R.load(60)
    for _, b in ipairs(R.all) do
      local k = known(b) or {}
      if b.here then
        local id = k.id ~= 0 and k.id or nil
        out[#out + 1] = { id = id, title = b.title, author = b.author, level = k.level, stars = k.stars, series = k.series, percent = b.percent, finished = b.finished,
          taken = id and not R.same(k.title, b.title) and k.title or nil,
          own = k.own and { filename = k.filename, md5 = k.md5, title = k.own, author = k.own_author or '' } or nil }
      end
    end
    for id, g in pairs(D.got) do
      if not R.got(g) then
        local k = known(g) or {}
        out[#out + 1] = { id = math.tointeger(tonumber(id)), title = g.title, author = g.author, level = k.level, series = k.series, percent = 0 }
      end
    end
    return out
  end
  return L.screen({ title = 'On this reader', tab = 'More', heading = 'Your books here', path = '/kosync/plugin/kindle-mine?' .. N.dev(), saved = A.now().here, all = pick({}), pick = pick,
    side = function(b) return b.finished and 'Finished' or (b.percent or 0) > 0 and math.floor(b.percent) .. '%' or 'Not started' end,
    tap = function(b)
      if b.id then book(b) elseif b.own then require('match').unknown(b) else require('open')(b) end
    end })
end

return F
