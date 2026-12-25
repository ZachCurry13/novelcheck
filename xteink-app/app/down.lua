-- Downloads. A book is fetched into the app's own storage (at most 8 MB at a time, the reader's limit), then copied into a
-- folder the reader's library shows. What was downloaded is remembered with its fingerprint, the one KOReader and the
-- reader's own sync use, so NovelCheck knows which book a reading place belongs to.
local A = require('app')
local C = require('conf')
local N = require('net')
local J = require('job')
local R = require('reader')
local D = { now = nil, part = 0 }
local PART, PIECE, TMP = 8388608, 65536, 'part.tmp'
local OPENS = { epub = true, txt = true, xtc = true, xtch = true, xtcz = true }
D.FOLDERS = { 'Pushed Books', 'Downloads', 'Documents', 'Public' }

function D.load()
  D.got = C.read('books.json') or {} -- by book id: name, folder, title, author, format, size, md5, at
  D.line = C.read('waiting.json') or {} -- books asked for and not here yet
  D.deleted = C.read('deleted.json') or {} -- by book id: deleted in this app, and NovelCheck doesn't know yet
  D.gone = C.read('gone.json') or {} -- by book id: deleted here in any way, so the Nightstand doesn't bring it back by itself
  local half = C.read('copying.json') -- the app was closed while it wrote this file: a cut-off book must not stay
  if half then
    A.try(function() D.folder(half.folder):remove(half.name) end)
    C.drop('copying.json')
  end
end
local function keep() C.write('waiting.json', D.line) end

function D.opens(format) return OPENS[format or ''] == true end
-- folder is one of the reader's shared folders, or one inside it ("Downloads/NovelCheck"): then every name gets that in front
function D.folder(path)
  local top, inner = tostring(path):match('^([^/]+)/(.+)$')
  local f = A.try(function() return A.ctx.files:folder(top or path) end)
  if not f or not inner then return f end
  return setmetatable({}, { __index = function(_, call) return function(_, name, ...) return f[call](f, inner .. '/' .. name, ...) end end })
end
-- takes says whether an app may write into a folder, tried with a small file; one inside another is made by that
function D.takes(path)
  local f, name = D.folder(path), 'novelcheck-test.txt'
  if not f or not A.try(function() return f:write(name, 'ok') end) then return false end
  A.try(function() f:remove(name) end)
  return true
end
-- there says whether a downloaded book's file is still on the card
function D.there(id)
  local g = D.got[tostring(id)]
  local f = g and D.folder(g.folder)
  return f and A.try(function() return f:exists(g.name) end) and g or nil
end
-- check drops the books whose files were deleted on the reader
function D.check()
  local changed
  for id in pairs(D.got) do if not D.there(id) then D.got[id], D.gone[id], changed = nil, true, true end end
  if not changed then return end
  C.write('books.json', D.got)
  C.write('gone.json', D.gone)
end
function D.have(b) return b.id and D.got[tostring(b.id)] ~= nil or R.find(b.title, b.author) ~= nil end
function D.waits(b)
  for _, w in ipairs(D.line) do if w.id == b.id then return true end end
  return false
end

-- safe makes a name the card accepts
function D.safe(name, ext)
  local s = name:gsub('[%c\\/:%*%?"<>|~]', ' '):gsub('%s+', ' '):gsub('^[%. ]+', '')
  while #s > 110 do s = s:sub(1, (utf8.offset(s, -1) or #s) - 1) end
  s = s:gsub('[%. ]+$', '')
  return (s == '' and 'book' or s) .. ext
end

-- copy moves the fetched part into the folder, piece by piece; marks collects the bytes the fingerprint is made of
local MARKS = { [0] = true, [1024] = true, [4096] = true, [16384] = true, [65536] = true, [262144] = true, [1048576] = true, [4194304] = true, [16777216] = true, [67108864] = true, [268435456] = true }
local function copy(f, name, at, marks)
  local off = 0
  A.at('copying ' .. name)
  while true do
    A.try(function() A.ctx.budget:extend() end)
    local s = A.ctx.files:read(TMP, off, PIECE)
    if not s then return nil, 'the saved part could not be read' end
    if s == '' then break end
    for m in pairs(MARKS) do
      if m >= at + off and m < at + off + #s then marks[#marks + 1] = { m, s:sub(m - at - off + 1, m - at - off + 1024) } end
    end
    local ok, err
    if at + off == 0 then ok, err = f:write(name, s) else ok, err = f:append(name, s) end
    if not ok then return nil, err or 'the card could not be written' end
    off = off + #s
    if #s < PIECE then break end
    J.pause()
  end
  return off
end

-- save fetches path into folder/name (inside J.go) and gives the fingerprint, or nil and why not
function D.save(path, size, folder, name)
  local f = D.folder(folder)
  if not f then return nil, 'the folder ' .. folder .. " can't be opened" end
  local at, marks = 0, {}
  C.write('copying.json', { folder = folder, name = name })
  local function fail(err, status)
    A.try(function() A.ctx.files:remove(TMP) end)
    if at > 0 then A.try(function() f:remove(name) end) end
    C.drop('copying.json')
    return nil, err, status
  end
  repeat
    local headers = size > PART and { Range = 'bytes=' .. at .. '-' .. (math.min(at + PART, size) - 1) } or nil
    local _, err, status, r = J.wait(function(done)
      N.call({ path = path, headers = headers, save = { to = 'files', name = TMP }, timeout = 180000, done = done })
    end)
    if err then return fail(err, status) end
    -- the answer's own word on the size: the list may be old, and large numbers in it may be rounded
    local h = r.headers or {}
    size = math.tointeger(tonumber(headers and tostring(h['content-range']):match('/(%d+)$') or not headers and h['content-length'] or nil)) or size
    if headers and status ~= 206 then return fail('NovelCheck could not send it in parts') end
    local n, why = copy(f, name, at, marks)
    if not n then
      at = 1 -- something may have been written
      return fail(why == 'io_error' and 'the card may be full' or why)
    end
    at = at + n
    D.part = size > 0 and at / size or 0
    if n == 0 then break end
  until at >= size
  if size > 0 and at ~= size then return fail('the file arrived cut off') end
  A.try(function() A.ctx.files:remove(TMP) end)
  C.drop('copying.json')
  table.sort(marks, function(a, b) return a[1] < b[1] end)
  for i = 1, #marks do marks[i] = marks[i][2] end
  return A.try(function()
    local d = A.ctx.hash:md5(table.concat(marks))
    return #d == 32 and d or A.ctx.hex:encode(d)
  end) or ''
end

-- place is the folder books go to: the chosen one, or the first this firmware lets an app write to
function D.place()
  for _, name in ipairs({ C.v.folder, table.unpack(D.FOLDERS) }) do
    if name ~= '' and D.takes(name) then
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
  if not OPENS[b.format or ''] then return nil, 'This reader opens EPUB books; this one is ' .. tostring(b.format or 'missing a file'):upper() .. '.' end
  local folder, stem = D.place(), D.safe(b.title .. (b.author and b.author ~= '' and ' - ' .. b.author or ''), '')
  local name, f = stem .. '.' .. b.format, D.folder(folder)
  local n = 1
  while f and A.try(function() return f:exists(name) end) do -- another file of that name stays as it is
    n = n + 1
    name = stem .. ' (' .. n .. ').' .. b.format
  end
  local md5, err, status = D.save(b.url, math.tointeger(b.size) or 0, folder, name)
  if not md5 then return nil, err, status end
  D.got[tostring(b.id)] = { name = name, folder = folder, title = b.title, author = b.author, format = b.format, size = b.size, md5 = md5, at = A.now().epoch }
  C.write('books.json', D.got)
  D.fresh = true
  R.load()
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

-- add puts a book in the waiting line; get also starts it (the button)
function D.add(b)
  if D.have(b) or D.waits(b) or not b.url then return false end
  D.line[#D.line + 1] = { id = b.id, title = b.title, author = b.author, format = b.format, size = b.size, url = b.url }
  keep()
  return true
end
function D.get(b)
  if D.add(b) then D.run() end
end

-- remove deletes a downloaded file; only ones this app put there
function D.remove(id)
  local g = D.there(id)
  if g and A.try(function() return D.folder(g.folder):remove(g.name) end) then
    A.log('deleted ' .. g.name)
    id = tostring(id)
    D.got[id], D.deleted[id], D.gone[id] = nil, true, true
    C.write('books.json', D.got)
    C.write('deleted.json', D.deleted)
    C.write('gone.json', D.gone)
    R.load()
    return true
  end
  return false
end

return D
