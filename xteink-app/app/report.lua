-- What NovelCheck is told about this reader: a book and its place, the reading time by day, and the passages someone sent from a
-- book. The app and its sleep screen both make it here, so that NovelCheck gets the same from either and counts nothing twice.
local A = require('app')
local R = require('reader')
local B = {}

-- downloads makes a way to find what this app downloaded by title and author, NovelCheck's or the reader's; got is the list of it
-- (down.lua)
function B.downloads(got)
  local add, find = R.index()
  for _, g in pairs(got or {}) do add(g) end
  for _, g in pairs(got or {}) do if g.own then add({ title = g.own.title, author = g.own.author, g = g }) end end -- after all of NovelCheck's titles
  return function(title, author)
    local g = find(title, author)
    return g and (g.g or g)
  end
end

-- book describes one, by the title and author the reader has: b is its own entry, g what was noted when its file was downloaded
function B.book(b, g)
  g = g or {}
  local done = b.finished == true
  return { md5 = g.md5 or '', filename = g.name or b.title .. '.' .. (b.format or 'epub'), title = b.title, author = b.author or g.author or '',
    format = g.format or b.format or 'epub', size = g.size or 0, percent = done and 1 or (tonumber(b.percent) or 0) / 100, opened_on = b.last or '',
    finished = done, finished_on = done and b.last or '', seconds = math.floor(tonumber(b.sec) or 0) }
end

-- days is the reading time since a day (counted from 1970), a row for each book and day. The reader names a book by its title
-- there; who(title) gives what B.book says about it, or nothing for one to leave out.
function B.days(from, who)
  local rows = {}
  for _, d in ipairs(R.days(A.date(from), A.today())) do
    local sec = math.floor(tonumber(d.sec) or 0)
    local b = sec > 0 and type(d.title) == 'string' and #rows < 2000 and who(d.title)
    if b then rows[#rows + 1] = { date = d.date, seconds = sec, title = b.title, author = b.author, md5 = b.md5, filename = b.filename } end
  end
  return rows
end

-- passages is what was sent from a book with the reader's button "To NovelCheck", by book, after number seq; then the number of
-- the last one the reader keeps (0: none), how many it gave (50 at most), and whether who left a book out. Only the app may
-- clear them there.
function B.passages(seq, who)
  local list = A.ctx.inbox and A.try(function() return A.ctx.inbox:list(50) end) or {}
  local rows, by, last, out, t = {}, {}, 0, false, A.now()
  for _, p in ipairs(list) do
    local n = math.tointeger(tonumber(p.seq)) or 0
    if n > (seq or 0) and p.kind == 'text' and type(p.text) == 'string' and type(p.book_title) == 'string' then
      local b = by[p.book_title]
      if not b then
        b = who(p.book_title)
        b = b and { title = b.title, author = b.author, md5 = b.md5, filename = b.filename, highlights = {} }
        rows[#rows + 1], by[p.book_title] = b, b
      end
      local at = math.tointeger(tonumber(p.at)) or 0
      local here = at + t.here - t.epoch
      if b then
        b.highlights[#b.highlights + 1] = { text = p.text, datetime = at > 0 and string.format('%s %02d:%02d:%02d', A.date(here // 86400),
          here % 86400 // 3600, here % 3600 // 60, here % 60) or '' }
      else out = true end
    end
    last = math.max(last, n)
  end
  return rows, last, #list, out
end

return B
