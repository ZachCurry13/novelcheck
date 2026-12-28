-- What the reader itself knows: the book being read, the books in its library, reading time by day. It gives titles and
-- authors, and only its library names the files, so most books are matched to NovelCheck's by name.
local A = require('app')
local R = { all = {} }

-- key is a title made comparable: no article in front, letters and digits only, curly quotes and dashes gone too
function R.key(title)
  local s = tostring(title or ''):lower():gsub('&', ' and '):gsub('\xE2\x80[\x90-\x9F]', '')
  local k = s:gsub('^%s*the ', ''):gsub('^%s*an? ', ''):gsub('[%c%p ]', '')
  return k ~= '' and k or s
end
-- short is the key without a subtitle or what stands in brackets
local function short(title) return R.key(tostring(title or ''):gsub('(.)[:%(%[].*$', '%1')) end
-- same compares two titles. A subtitle only one of them has doesn't count: "Dune: A Novel" is "Dune", but two books that
-- start with the name of their series stay apart.
function R.same(a, b)
  local x, y = R.key(a), R.key(b)
  if x == y then return true end
  local s = short(a)
  return s == short(b) and (s == x or s == y)
end
local function surname(author)
  author = tostring(author or ''):lower():gsub('%s*[;&].*$', '')
  if author:find(',', 1, true) then author = author:match('^[^,]*') end
  return author:match('(%S+)%s*$') or ''
end

-- index makes a way to look up a list of books by title and author: the same title first, then one without its subtitle
function R.index()
  local by = {}
  local function add(b)
    local k = short(b.title)
    by[k] = by[k] or {}
    table.insert(by[k], b)
  end
  return add, function(title, author, ok)
    local s, loose = surname(author), nil
    for _, b in ipairs(by[short(title)] or {}) do
      local theirs = surname(b.author)
      if (s == '' or theirs == '' or s == theirs) and (not ok or ok(b)) then
        if R.key(b.title) == R.key(title) then return b end
        if not loose and R.same(b.title, title) then loose = b end
      end
    end
    return loose
  end
end
local lookup, files = function() end, {} -- files: the books of its library by the name of their file, false for two of one name

-- known looks a book of the reader's own lists up in NovelCheck's list of the books here: by its file, else by the title and
-- author the reader has for it
function R.known(books)
  local by, add, find = {}, R.index()
  for _, k in ipairs(books or {}) do
    by[k.filename or ''] = k
    add({ title = (k.own or '') ~= '' and k.own or k.title, author = k.own and k.own_author or k.author, k = k })
  end
  return function(b) return b.file and by[b.file] or (find(b.title, b.author) or {}).k end
end

local function calls(name, ...)
  local arg = table.pack(...)
  local t = A.try(function() return (A.ctx.reader[name] or error('no reader:' .. name))(A.ctx.reader, table.unpack(arg, 1, arg.n)) end)
  return type(t) == 'table' and t or nil
end

function R.current()
  local b = calls('current')
  return b and b.title and b or nil
end
function R.recent() return calls('books') or {} end
function R.days(from, to) return calls('book_days', from, to) or {} end
function R.cover(id) return A.try(function() return A.ctx.reader:cover(id) end) end

-- library is the reader's library, a page at a time, and whether that is all of it. How many books a page may have is not the
-- same everywhere, so it starts high, and what the reader refused is not asked for again.
local asks, MOST = { { limit = 100 }, { limit = 50 }, { limit = 20 }, { status = 'unread', limit = 20 } }, 300
local function library()
  local out, seen, J = {}, {}, require('job')
  while true do
    local ask, n = asks[1], #out
    local t = calls('library', { status = ask.status, limit = ask.limit, offset = n > 0 and n or nil })
    if t then
      local total = math.tointeger(t.total)
      for _, b in ipairs(type(t.books) == 'table' and t.books or t) do
        if type(b) == 'table' and not seen[b.id or b] then seen[b.id or b], out[#out + 1] = true, b end
      end
      if total and #out >= total or not total and #out - n < ask.limit then return out, true end
      if #out == n or #out >= MOST then return out, false end -- the same page again: this reader has no way to the others
    elseif n > 0 or not asks[2] then return out, false
    else table.remove(asks, 1) end
    J.rest()
  end
end

-- load reads everything the reader lists, each book once. all_books are its reading statistics, where a book stays after its
-- file is gone; books are the last ones read. here says that the book is on the reader: when library is whole and names a book
-- that was started, it lists more than unread books and can be trusted for that. This takes a second or two on a real reader:
-- with age, lists read less than so many seconds ago will do.
function R.load(age)
  local now = A.now().epoch
  if age and R.at and now >= R.at and now - R.at < age then return end
  A.at("reading the reader's own lists")
  A.try(function() A.ctx.budget:extend() end)
  local J, began, took = require('job'), A.ms(), {}
  local function timed(...)
    took[#took + 1] = A.ms() - began
    J.rest()
    began = A.ms()
    return ...
  end
  local stats = timed(calls('all_books') or {})
  local last = timed(R.recent())
  local shelf, whole = timed(library())
  R.all, files = {}, {}
  local add, find = R.index()
  local seen, sure = {}, false
  for _, list in ipairs({ stats, last, shelf }) do
    for _, b in ipairs(list) do
      if type(b) == 'table' and type(b.title) == 'string' then
        local file = type(b.file) == 'string' and b.file:match('[^/]+$') or nil
        local had = b.id and seen[b.id] or find(b.title, b.author, function(x) return not (file and x.file) end) -- another file is another book
        if not had then
          had = { id = b.id, title = b.title }
          R.all[#R.all + 1] = had
          add(had)
        elseif list ~= stats then had.id = b.id or had.id end -- the number to open it with
        if b.id then seen[b.id] = had end
        -- each of the lists knows other things about a book
        if file then had.file, files[file] = file, files[file] == nil and had end
        had.author, had.format = had.author or b.author, had.format or b.format
        had.percent, had.last = had.percent or tonumber(b.percent), had.last or b.last_date
        had.sec = had.sec or tonumber(b.sec) or tonumber(b.read_sec)
        had.finished = had.finished or b.finished == true
        had.here = had.here or list ~= stats
        if list == shelf and ((had.percent or 0) > 0 or had.finished) then sure = true end
      end
    end
  end
  if not sure or not whole then for _, b in ipairs(R.all) do b.here = true end end
  lookup, R.at = find, now
  R.counts = string.format('%d with statistics, %d recent, %d in the library%s; %s ms', #stats, #last, #shelf, whole and '' or ' (not all)', table.concat(took, ' + '))
end

-- quick does for the books read last what load does for all of them. It takes only a moment, for the first screen.
function R.quick()
  if R.at then return end
  local add, find = R.index()
  for _, b in ipairs(R.recent()) do
    if type(b) == 'table' and type(b.title) == 'string' then
      add({ id = b.id, title = b.title, author = b.author, percent = tonumber(b.percent), last = b.last_date, finished = b.finished == true, here = true })
    end
  end
  lookup = find
end

-- find gives the reader's own entry for a book that is here; with any also for one whose file is gone
local function here(b) return b.here end
function R.find(title, author, any) return lookup(title, author, not any and here or nil) end
-- of does that for a book of a list, and is says whether a book of a list is the one the reader calls title. One the reader has
-- under another title than NovelCheck brings that title along (own).
function R.of(b) return b.own and R.find(b.own.title, b.own.author) or R.find(b.title, b.author) end
function R.is(b, title) return b.own ~= nil and R.same(b.own.title, title) or R.same(b.title, title) end
-- got does it for a download (down.lua): the name of its file is sure, where the reader tells it
function R.got(g) return files[g.name] or g.own and R.find(g.own.title, g.own.author) or R.find(g.title, g.author) end

-- further is there (how far someone is in a book on another reader), when that is past where this one is
function R.further(there, percent) return there and there.percent > (tonumber(percent) or 0) + 2 and there or nil end

-- leave opens a page of the reader's own, which closes this app; it answers only when it refuses
function R.leave(what, o)
  A.at(nil)
  local went, why = A.try(function() local _, no = A.ctx.system:open(what, o) return true, no end)
  if why then A.log('the reader did not open ' .. what .. ': ' .. tostring(why)) end
  return went and not why
end

return R
