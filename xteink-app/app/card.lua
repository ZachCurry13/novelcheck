-- Files on the reader: its shared folders, and how a file from NovelCheck gets into one of them. It is fetched in parts into the
-- app's own storage, the only place the reader saves an answer to (8 MB at a time at most), and copied from there.
local A = require('app')
local C = require('conf')
local N = require('net')
local J = require('job')
local K = {}
local LEAST, PIECE, TMP = 262144, 65536, 'part.tmp'
K.OWN = 'AppFiles/novelcheck' -- this app's own folder, by the name All Files has for it
local part = 4194304 -- how much is asked for at a time

-- tidy is for the start: the app was closed while it wrote this file, and a cut-off book must not stay
function K.tidy()
  local half = C.read('copying.json')
  if not half then return end
  A.try(function() K.folder(half.folder):remove(half.name) end)
  C.drop('copying.json')
end

-- folder is one of the reader's shared folders, or one inside it ("Downloads/NovelCheck"): then every name gets that in front
function K.folder(path)
  if path == K.OWN then return A.ctx.files end
  local top, inner = tostring(path):match('^([^/]+)/(.+)$')
  local f = A.try(function() return A.ctx.files:folder(top or path) end)
  if not f or not inner then return f end
  return setmetatable({}, { __index = function(_, call) return function(_, name, ...) return f[call](f, inner .. '/' .. name, ...) end end })
end
-- list is what lies in a folder. Whether the firmware lists one inside a shared folder is not known for every version: when it
-- answers with that folder itself, it does not, and the list is empty.
function K.list(path)
  local top, inner = tostring(path):match('^([^/]+)/(.+)$')
  local got = A.try(function()
    if path == K.OWN then return A.ctx.files:list() end
    local f = A.ctx.files:folder(top or path)
    if inner then return f:list(inner) end
    return f:list()
  end)
  got = type(got) == 'table' and got or {}
  local last = inner and inner:match('[^/]+$')
  for _, e in ipairs(got) do if last and e.dir and e.name == last then return {} end end
  return got
end
-- takes says whether an app may write into a folder, tried with a small file; one inside another is made by that
function K.takes(path)
  local f, name = K.folder(path), 'novelcheck-test.txt'
  if not f or not A.try(function() return f:write(name, 'ok') end) then return false end
  A.try(function() f:remove(name) end)
  return true
end
-- safe makes a name the card accepts
function K.safe(name, ext)
  local s = name:gsub('[%c\\/:%*%?"<>|~]', ' '):gsub('%s+', ' '):gsub('^[%. ]+', '')
  while #s > 110 do s = s:sub(1, (utf8.offset(s, -1) or #s) - 1) end
  s = s:gsub('[%. ]+$', '')
  return (s == '' and 'book' or s) .. ext
end

function K.md5(s)
  return A.try(function()
    local d = A.ctx.hash:md5(s)
    return #d == 32 and d or A.ctx.hex:encode(d)
  end) or ''
end

-- copy writes a file into folder f under a name, piece by piece, from byte at on; marks collects the bytes the fingerprint is made
-- of, moved hears how many bytes went over
local MARKS = { [0] = true, [1024] = true, [4096] = true, [16384] = true, [65536] = true, [262144] = true, [1048576] = true, [4194304] = true, [16777216] = true, [67108864] = true, [268435456] = true }
local function copy(from, source, f, name, at, marks, moved)
  local off = 0
  A.at('copying ' .. name)
  while true do
    A.try(function() A.ctx.budget:extend() end)
    local s = from:read(source, off, PIECE)
    if not s then return nil, 'the file could not be read' end
    if s == '' then break end
    for m in pairs(MARKS) do
      if m >= at + off and m < at + off + #s then marks[#marks + 1] = { m, s:sub(m - at - off + 1, m - at - off + 1024) } end
    end
    local ok, err
    if at + off == 0 then ok, err = f:write(name, s) else ok, err = f:append(name, s) end
    if not ok then return nil, err or 'the card could not be written' end
    off = off + #s
    if moved then moved(off) end
    if #s < PIECE then break end
    J.pause()
  end
  return off
end

-- save fetches path into folder/name (inside J.go) and gives the fingerprint, or nil and why not. moved hears how much of it is
-- here, from 0 to 1.
function K.save(path, size, folder, name, moved)
  local f = K.folder(folder)
  if not f then return nil, 'the folder ' .. folder .. " can't be opened" end
  local at, marks = 0, {}
  C.write('copying.json', { folder = folder, name = name })
  local function fail(err, status)
    A.try(function() A.ctx.files:remove(TMP) end)
    if at > 0 then A.try(function() f:remove(name) end) end
    C.drop('copying.json')
    return nil, err, status
  end
  -- fetch asks for the next part. The reader gives a request a minute at most and refuses to wait longer, so over a slow connection
  -- it asks for less, and does so for the next books too. After such a part a real reader once could not save the next one: then it
  -- is asked for again, to be saved under another name.
  local function fetch(again)
    local headers = size > part and { Range = 'bytes=' .. at .. '-' .. (math.min(at + part, size) - 1) } or nil
    local _, err, status, r = J.wait(function(done)
      N.call({ path = path, headers = headers, save = { to = 'files', name = TMP }, timeout = 60000, done = done })
    end)
    if err and status > 0 and r.err == 'timeout' and size > LEAST and part > LEAST then
      part = part // 4
      A.log('a slow connection: from now on parts of ' .. part // 1024 .. ' KB')
      return fetch()
    end
    if err and status > 0 and r.err == 'io_error' and not again then
      A.log('a part could not be saved; once more')
      A.try(function() A.ctx.files:remove(TMP) end)
      TMP = TMP == 'part.tmp' and 'part2.tmp' or 'part.tmp'
      return fetch(true)
    end
    return headers, err, status, r
  end
  repeat
    local headers, err, status, r = fetch()
    if err then return fail(err, status) end
    -- the answer's own word on the size: the list may be old, and large numbers in it may be rounded
    local h = r.headers or {}
    size = math.tointeger(tonumber(headers and tostring(h['content-range']):match('/(%d+)$') or not headers and h['content-length'] or nil)) or size
    if headers and status ~= 206 then return fail('NovelCheck could not send it in parts') end
    local n, why = copy(A.ctx.files, TMP, f, name, at, marks)
    if not n then
      at = 1 -- something may have been written
      return fail(why == 'io_error' and 'the card may be full' or why)
    end
    at = at + n
    if moved and size > 0 then moved(at / size) end
    if n == 0 then break end
  until at >= size
  if size > 0 and at ~= size then return fail('the file arrived cut off') end
  A.try(function() A.ctx.files:remove(TMP) end)
  C.drop('copying.json')
  table.sort(marks, function(a, b) return a[1] < b[1] end)
  for i = 1, #marks do marks[i] = marks[i][2] end
  return K.md5(table.concat(marks))
end

-- free makes a name no other file in folder f has
function K.free(f, stem, ext)
  local name, n = stem .. ext, 1
  while f and A.try(function() return f:exists(name) end) do
    n = n + 1
    name = stem .. ' (' .. n .. ')' .. ext
  end
  return name
end

-- move brings a file into this app's own folder (inside J.go); moved hears how much of it is there, from 0 to 1
function K.move(folder, name, as, moved)
  local f = K.folder(folder)
  local size = f and A.try(function() return f:size(name) end)
  if not size then return nil, 'the file could not be read' end
  C.write('copying.json', { folder = K.OWN, name = as })
  local n, why = copy(f, name, A.ctx.files, as, 0, {}, function(at) moved(at / math.max(size, 1)) end)
  if n ~= size then A.try(function() A.ctx.files:remove(as) end) end
  C.drop('copying.json')
  if n ~= size then return nil, why or 'the copy was cut off' end
  A.try(function() f:remove(name) end)
  return true
end

return K
