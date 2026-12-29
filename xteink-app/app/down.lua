-- Downloads: the books asked for and not here yet, fetched one after another into a folder the reader's library shows (card.lua
-- has how). What was downloaded is remembered with its fingerprint, the one KOReader and the reader's own sync use, so NovelCheck
-- knows which book a reading place belongs to.
local A = require('app')
local C = require('conf')
local J = require('job')
local K = require('card')
local R = require('reader')
local D = { now = nil, part = 0 }
local OPENS = { epub = true, txt = true, xtc = true, xtch = true, xtcz = true }
D.FOLDERS = { 'Pushed Books', 'Downloads', 'Documents', 'Public' }

function D.load()
  D.got = C.read('books.json') or {} -- by book id: name, folder, title, author, format, size, md5, at, and own: what the reader calls it (sync.lua)
  D.line = C.read('waiting.json') or {} -- books asked for and not here yet
  D.deleted = C.read('deleted.json') or {} -- by book id: deleted in this app, and NovelCheck doesn't know yet
  D.gone = C.read('gone.json') or {} -- by book id: deleted here in any way, so the Nightstand doesn't bring it back by itself
  K.tidy()
end
local function keep() C.write('waiting.json', D.line) end

function D.opens(format) return OPENS[format or ''] == true end
-- there says whether a downloaded book's file is still on the card
function D.there(id)
  local g = D.got[tostring(id)]
  local f = g and K.folder(g.folder)
  return f and A.try(function() return f:exists(g.name) end) and g or nil
end
-- check drops the books whose files were deleted on the reader. It reads each folder once: asking for every file took a real
-- reader a second for fifty books, in which no touch came through.
function D.check()
  local ids, folders, changed = {}, {}, false
  for id in pairs(D.got) do ids[#ids + 1] = id end
  for i, id in ipairs(ids) do
    local g = D.got[id]
    if g and not folders[g.folder] then
      local names = {}
      for _, e in ipairs(K.list(g.folder)) do names[e.name] = true end
      folders[g.folder] = names
    end
    if g and not folders[g.folder][g.name] and not D.there(id) then D.got[id], D.gone[id], changed = nil, true, true end
    if i % 16 == 0 then J.rest() end
  end
  if not changed then return end
  C.write('books.json', D.got)
  C.write('gone.json', D.gone)
end
-- of gives the reader's own entry for a book of a list: a download's by its file, any other by its title
function D.of(b)
  local g = b.id and D.got[tostring(b.id)]
  return g and R.got(g) or R.of(b)
end
function D.have(b) return b.id and D.got[tostring(b.id)] ~= nil or R.of(b) ~= nil end
function D.waits(b)
  for _, w in ipairs(D.line) do if w.id == b.id then return true end end
  return false
end

-- place is the folder books go to: the chosen one, or the first this firmware lets an app write to
function D.place()
  for _, name in ipairs({ C.v.folder, table.unpack(D.FOLDERS) }) do
    if name ~= '' and K.takes(name) then
      if name ~= C.v.folder then
        A.log('books go to ' .. name)
        C.set('folder', name)
      end
      return name
    end
  end
  return 'Downloads'
end

local function one(b)
  if not OPENS[b.format or ''] then return nil, 'This device opens EPUB books; this one is ' .. tostring(b.format or 'missing a file'):upper() .. '.' end
  local folder = D.place()
  local name = K.free(K.folder(folder), K.safe(b.title .. (b.author and b.author ~= '' and ' - ' .. b.author or ''), ''), '.' .. b.format)
  local md5, err, status = K.save(b.url, math.tointeger(b.size) or 0, folder, name, function(part)
    D.part = part
    A.redraw()
  end)
  if not md5 then return nil, err, status end
  D.got[tostring(b.id)] = { name = name, folder = folder, title = b.title, author = b.author, format = b.format, size = b.size, md5 = md5, at = A.now().epoch }
  C.write('books.json', D.got)
  D.fresh, R.at = true, nil -- the reader's own list is read again when someone needs it: after each book took a second more
  A.log('downloaded ' .. name)
  return true
end

-- run fetches the waiting books one after another; without a connection they wait for the next time. finished gets how many
-- came, and what went wrong last.
local after = {}
function D.run(finished)
  if finished then after[#after + 1] = finished end
  if D.now then return end
  local got, last, bad = 0, nil, nil
  D.now = 0
  J.go(function()
    while D.line[1] and not D.halt do
      local b = D.line[1]
      D.now, D.part = b.id, 0
      A.redraw()
      local ok, err, status = one(b)
      if not ok and status == 0 then
        bad = 'No connection. Your downloads start again by themselves.'
        break
      end
      for i = #D.line, 1, -1 do if D.line[i].id == b.id then table.remove(D.line, i) end end
      keep()
      if ok then
        got = got + 1
        last = '“' .. b.title .. '” is in your library.'
      else
        bad = err
        A.problem('download failed: ' .. b.title .. ': ' .. tostring(err))
      end
      A.redraw()
    end
  end, function()
    D.now, D.halt = nil, nil
    if bad or last then A.say(bad or got > 1 and got .. ' books are in your library.' or last) end
    local list = after
    after = {}
    for _, fn in ipairs(list) do fn(got, bad) end
    if got > 0 and D.done then D.done() end
  end)
end

-- add puts books into the waiting line, those that are neither here nor in it and that this reader opens, and says how many. The
-- line is saved once: after each of some fifty books, that took so long that a real reader closed the app.
function D.add(books)
  local n = 0
  for _, b in ipairs(books) do
    if b.url and D.opens(b.format) and not D.have(b) and not D.waits(b) then
      D.line[#D.line + 1] = { id = b.id, title = b.title, author = b.author, format = b.format, size = b.size, url = b.url }
      n = n + 1
    end
  end
  if n > 0 then keep() end
  return n
end
function D.get(b, finished)
  if D.add({ b }) > 0 then D.run(finished) end
end
-- forget takes a book out of the line, unless it is coming in right now
function D.forget(id)
  local n = #D.line
  for i = n, 1, -1 do if D.line[i].id == id and D.now ~= id then table.remove(D.line, i) end end
  if #D.line < n then keep() end
end

-- own moves a downloaded book into this app's own folder and gives its name there, or nil and why not. That folder may not take
-- every name: then it gets a plainer one.
-- shortcut: the folder holds 128 MB; when it is full the book stays where it was, and All Files opens it
function D.own(id, moved)
  local g, why = D.there(id), nil
  if not g then return nil, 'the file is gone' end
  if g.folder == K.OWN then return g.name end
  local stem, ext = g.name:match('^(.*)(%.%w+)$')
  local plain = stem:lower():gsub('[^a-z0-9]+', '-'):gsub('^%-', ''):sub(1, 50):gsub('%-$', '')
  for _, s in ipairs({ stem, plain ~= '' and plain or 'book-' .. id }) do
    local as, ok = K.free(A.ctx.files, s, ext), nil
    ok, why = K.move(g.folder, g.name, as, moved)
    if ok then
      g.folder, g.name = K.OWN, as
      C.write('books.json', D.got)
      return as
    end
  end
  return nil, why
end

-- remove deletes a downloaded file; only ones this app put there
function D.remove(id)
  local g = D.there(id)
  if g and A.try(function() return K.folder(g.folder):remove(g.name) end) then
    A.log('deleted ' .. g.name)
    id = tostring(id)
    D.got[id], D.deleted[id], D.gone[id] = nil, true, true
    C.write('books.json', D.got)
    C.write('deleted.json', D.deleted)
    C.write('gone.json', D.gone)
    local b = R.got(g)
    if b then b.here = false end
    return true
  end
  return false
end

return D
