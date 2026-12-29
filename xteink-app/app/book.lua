-- A book's page: cover, spice level, heads-up, what it is about, and what can be done with it.
local A = require('app')
local U = require('ui')
local N = require('net')
local D = require('down')
local R = require('reader')
local M = require('menu')
local P = require('pics')
local L = require('lists')
local B = {}

local function post(path, body, fn)
  N.post('/kosync/plugin/' .. path, body, function(data, err) if err then A.say(err) else fn(data) end end, true)
end

local function about(i) -- the text under the heads-up, a paragraph each
  local t = {}
  local function add(s) if (s or '') ~= '' then t[#t + 1] = s end end
  if i.there then add('You are at ' .. i.there.percent .. '% on ' .. i.there.device .. '.') end
  add(i.message)
  add(i.summary)
  if (i.reason or '') ~= '' then add('Why this level: ' .. i.reason) end
  add(i.verdict)
  if i.flags and #i.flags > 0 then add('Has: ' .. table.concat(i.flags, ', ') .. '.') end
  for _, g in ipairs(i.content or {}) do add(g.group .. ': ' .. table.concat(g.items or {}, ', ') .. '.') end
  if i.genres and #i.genres > 0 then add('Genres: ' .. table.concat(i.genres, ', '):gsub('[-_]', ' ') .. '.') end
  if (i.hc_rating or 0) > 0 then add(string.format('%.1f of 5 stars from %d Hardcover readers.', i.hc_rating, i.hc_ratings or 0)) end
  if (i.my_stars or 0) > 0 then add('You gave it ' .. A.count(i.my_stars, 'star') .. '.') end
  if i.old_rules then add('This level is from an older check; NovelCheck looks at the book again by itself.') end
  return t
end

local function ask(s, format)
  post('wish', { book_id = s.b.id, format = format }, function()
    s.b.asked = s.b.asked or format == 'ebook'
    A.say('Asked for. It is on the wishlist now.')
    s:load()
  end)
end

local function free(s)
  A.say('Adding the free copy. This takes a moment…')
  N.call({ method = 'POST', path = '/kosync/plugin/free-add', body = { title = s.b.title, author = s.b.author }, timeout = 60000, first = true, done = function(r, err)
    A.say(err or 'Added to the library.')
    if r and (r.book_id or 0) > 0 then s.b.id = r.book_id end
    s:load()
  end })
end

local function shelf(s, add)
  local H = require('home')
  local function now(queue, said)
    s.b.queue = queue
    if s.i then s.i.queue = queue end
    A.say(said)
  end
  if not add then return H.remove(s.b.id, function() now(nil, 'Off your Nightstand. It stays in your library.') end) end
  post('nightstand', { book_id = s.b.id }, function()
    H.added(s.b.id)
    now('queued', 'On your Nightstand.')
  end)
end

-- first is the big button: the next sensible thing to do. No function: it only says how things stand.
local function first(s)
  local b, i = s.b, s.i or {}
  if D.now == b.id then return 'Downloading… ' .. (D.part > 0 and math.floor(D.part * 100) .. '%' or '') end
  if D.waits(b) then return 'Waiting to download' end
  if D.have(b) then return 'Read it', function() require('open')(b) end end
  if b.url and D.opens(b.format) then return 'Download to this device', function() D.get(b, function(got) if got > 0 and A.top() == s then s:load() end end) end end -- NovelCheck puts it on the Nightstand
  if b.url then return "This device can't open a " .. b.format:upper() end
  if i.pending then return 'Being rated now…' end
  if i.ask then return 'Ask a parent for this book', function()
    post('access-request', { book_id = b.id }, function() A.say('Asked. You will see it here when a parent says yes.') end)
  end end
  if i.free then return 'Add the free copy', function() free(s) end end
  for _, f in ipairs(i.request or {}) do if f == 'ebook' then return 'Ask for the ebook', function() ask(s, 'ebook') end end end
  for _, f in ipairs(i.wished or {}) do if f == 'ebook' then return 'You asked for it' end end
  return s.busy and 'One moment…' or s.err and 'Try again' or 'Nothing to download', s.err and function() s:load() end or nil
end

-- more is everything else, behind the small button
local function more(s)
  local b = s.b
  A.go(M.screen({ title = b.title, rows = function()
    local rows, i = {}, s.i or {}
    local function add(...) rows[#rows + 1] = { ... } end
    if (i.series or '') ~= '' and not i.blocked then
      add('The series in order', 'With the novellas, and what to read next', function()
        A.back()
        s.series()
      end)
    end
    if not i.rating_only and not i.blocked then
      add('I finished it', 'Marks it as read, with stars if you like', function()
        A.back()
        require('finish').open({ id = b.id, title = b.title, author = b.author })
      end)
    end
    for _, f in ipairs(i.request or {}) do
      add(f == 'audio' and 'Ask for the audiobook' or 'Ask for the ebook', nil, function()
        A.back()
        ask(s, f)
      end)
    end
    if not i.rating_only and not i.blocked then
      add('Change cover', 'Pick another one', function()
        A.back()
        require('covers').open(b)
      end)
    end
    if b.own and not D.there(b.id) then -- NovelCheck knows which book a file of its own is
      add('Wrong book?', 'The device has it as “' .. b.own.title .. '”', function()
        A.back()
        require('match').wrong(b)
      end)
    end
    if D.there(b.id) then
      add('Delete it from this device', 'It stays in NovelCheck', function()
        A.back()
        local gone = D.remove(b.id)
        A.say(gone and 'Deleted from this device.' or 'The file could not be deleted.')
        if gone then D.done() end
      end)
    end
    if not i.rating_only and not i.blocked then
      add("Don't show this book", 'Only for you', function()
        A.back()
        M.ask('Hide this book?', 'It goes away from your lists in NovelCheck and on this device. Books I hid, under More and Books, brings it back.', { { 'Hide it', function()
          post('left', { book_id = b.id, choice = 'hide' }, function()
            A.back()
            A.say('Hidden.')
          end)
        end }, { 'Keep it' } })
      end)
    end
    add('Check again', 'Ask NovelCheck for this page once more', function()
      A.back()
      s:load()
    end)
    return rows
  end }))
end

-- open shows the page: b is a row of a list, or at least {id, title}
function B.open(b)
  local s = { b = b, back = 'Back', title = 'Book: ' .. (b.title or b.id), at = 1, tries = 0 }
  function s.series() A.go(require('find').series(b)) end
  function s:open()
    P.book(b.id)
    self:load()
  end
  function s:load()
    self.busy, self.err = true, nil
    A.redraw()
    N.get('/kosync/plugin/info/' .. b.id, function(i, err)
      self.busy, self.err = false, err
      if i then
        self.i = i
        for _, k in ipairs({ 'title', 'author', 'format', 'size', 'url', 'level', 'there' }) do b[k] = i[k] or b[k] end
        -- a book being rated now: ask again every few seconds, for a few minutes, while this page is open
        if (i.pending or i.status == 'pending' or i.status == 'processing') and self.tries < 45 then
          self.tries = self.tries + 1
          A.after(4000, function() if A.top() == self then self:load() end end)
        end
      end
      A.redraw()
    end, true)
  end
  function s:lines() -- the text in lines, and how many fit on the first page
    local i, out = self.i or {}, {}
    if self.err then out[1] = self.err end
    for _, p in ipairs(about(i)) do
      if #out > 0 then out[#out + 1] = '' end
      for _, l in ipairs(U.wrap(p, 'small', U.W - 2 * U.M)) do out[#out + 1] = l end
    end
    return out
  end
  function s:head()
    U.cover(P.get('b' .. b.id), 20, 78, 140, 210, b.title)
    local i, y = self.i or {}, 82
    y = y + U.para(178, y, 284, b.title, 'large', 3, true) + 6
    y = y + U.para(178, y, 284, b.author or '', 'medium', 2) + 2
    if (i.series or '') ~= '' then
      local h = U.para(178, y, 284, i.series .. ((i.series_index or 0) > 0 and ' #' .. i.series_index or '') .. ' >', 'small', 2)
      U.hit(178, y - 8, 284, h + 16, s.series)
      y = y + h
    end
    if b.format then
      local size = b.size or 0
      U.text(178, math.max(y + 6, 262), b.format:upper() .. (size > 0 and string.format(' · %.1f MB', math.max(size / 1048576, 0.1)) or ''), 'small')
    end
    y = 306
    if not i.blocked then -- the message says why there is no level
      local level = b.level and 'Spice level ' .. b.level .. ': ' .. (L.SPICE[b.level] or '') or i.pending and 'Being rated now…' or 'Not rated yet'
      y = y + U.para(U.M, y, U.W - 2 * U.M, level, 'medium', 2, true) + 6
    end
    if i.heads_up and #i.heads_up > 0 then
      local lines = U.wrap('Heads-up: ' .. table.concat(i.heads_up, ' · '), 'medium', 408, 3)
      U.box(U.M, y, U.W - 2 * U.M, #lines * 27 + 18, 2)
      for n, l in ipairs(lines) do U.text(U.M + 16, y + 10 + (n - 1) * 27, l, 'medium') end
      y = y + #lines * 27 + 28
    end
    return y
  end
  function s:draw()
    local under = A.stack[#A.stack - 1] or {}
    U.header(under.back or under.title or 'Back', true)
    local pitch, lines, y, from, n = 24, self:lines(), 76, 1, nil
    local fits = (576 - y) // pitch
    if self.at == 1 then
      y = self:head()
      self.first = math.max(0, (576 - y) // pitch)
      n = self.first
    else
      n = fits
      from = self.first + (self.at - 2) * fits + 1
    end
    self.pages = 1 + math.max(0, (#lines - self.first + fits - 1) // fits)
    for k = 0, n - 1 do
      local l = lines[from + k]
      if l and l ~= '' then U.text(U.M, y + k * pitch, l, 'small') end
    end
    local label, fn = first(self)
    U.button(U.M, 584, 440, 58, label, fn, fn ~= nil)
    local i = self.i or { queue = b.queue }
    local on = i.queue == 'queued' or i.queue == 'reading'
    if (self.i or on) and not i.rating_only and not i.blocked and not i.pending then
      U.button(U.M, 650, 318, 48, on and 'Remove from Nightstand' or 'Add to Nightstand', function() shelf(self, not on) end)
    end
    U.button(346, 650, 114, 48, 'Options', function() more(self) end)
    U.strip(self.busy and 'Asking NovelCheck…', self.at, self.pages)
    U.tabs()
  end
  A.go(s)
end

return B
