-- What the reader itself knows: the book being read, the books in its library, reading time by day. It gives titles and
-- authors, not files, so books are matched to NovelCheck's by name.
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
local lookup = function() end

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

-- load reads everything the reader lists, each book once. all_books are its reading statistics, where a book stays after its
-- file is gone; books are the last ones read, library is its library. here says that the book is on the reader: when library
-- names a book that was started, it lists more than unread books and can be trusted for that.
function R.load()
  A.at("reading the reader's own lists")
  A.try(function() A.ctx.budget:extend() end)
  local stats, last = calls('all_books') or {}, R.recent()
  local shelf = calls('library', { sort = 'added', limit = 500 }) or calls('library', { sort = 'added', limit = 100 }) or {}
  R.all = {}
  local add, find = R.index()
  local seen, sure = {}, false
  for _, list in ipairs({ stats, last, shelf }) do
    for _, b in ipairs(list) do
      if type(b) == 'table' and type(b.title) == 'string' then
        local had = b.id and seen[b.id] or find(b.title, b.author)
        if not had then
          had = { id = b.id, title = b.title }
          R.all[#R.all + 1] = had
          add(had)
        elseif list ~= stats then had.id = b.id or had.id end -- the number to open it with
        if b.id then seen[b.id] = had end
        -- each of the lists knows other things about a book
        had.author, had.format = had.author or b.author, had.format or b.format
        had.percent, had.last = had.percent or tonumber(b.percent), had.last or b.last_date
        had.sec = had.sec or tonumber(b.sec) or tonumber(b.read_sec)
        had.finished = had.finished or b.finished == true
        had.here = had.here or list ~= stats
        if list == shelf and ((had.percent or 0) > 0 or had.finished) then sure = true end
      end
    end
  end
  if not sure then for _, b in ipairs(R.all) do b.here = true end end
  lookup = find
  R.counts = #stats .. ' with statistics, ' .. #last .. ' recent, ' .. #shelf .. ' in the library'
end

-- find gives the reader's own entry for a book that is here; with any also for one whose file is gone
local function here(b) return b.here end
function R.find(title, author, any) return lookup(title, author, not any and here or nil) end

-- leave opens a page of the reader's own, which closes this app; it answers only when it refuses
function R.leave(what, o)
  A.at(nil)
  local went, why = A.try(function() local _, no = A.ctx.system:open(what, o) return true, no end)
  if why then A.log('the reader did not open ' .. what .. ': ' .. tostring(why)) end
  return went and not why
end

-- open opens a book; false when the reader doesn't list it (yet), or can't open it any more
function R.open(title, author)
  R.load()
  local b = R.find(title, author)
  if not b or not b.id then return false end
  A.log('open ' .. b.title)
  A.at(nil) -- the reader closes this app to open the book
  local ok, err = A.try(function() return A.ctx.system:open('book', { id = b.id }) end)
  if err then
    A.problem('“' .. b.title .. '” did not open: ' .. tostring(err))
    b.here = false
  end
  return not err and ok ~= false
end

return R
