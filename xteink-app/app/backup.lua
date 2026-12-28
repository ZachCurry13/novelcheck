-- Backup. An app can only reach the reader's shared folders, so those are copied to NovelCheck, with this app's own
-- settings, the reading history and the list of the books that came from NovelCheck: it has those, so a restore (restore.lua)
-- downloads them again. Books elsewhere on the card and the reader's own settings are out of reach; the reading place, highlights
-- and bookmarks go through the reader's own sync (More, Reading place).
local A = require('app')
local C = require('conf')
local N = require('net')
local J = require('job')
local R = require('reader')
local D = require('down')
local K = require('card')
local B = {}
local FOLDERS = { 'Documents', 'Downloads', 'Public', 'Pushed Books', 'Pictures', 'Pushed Images', 'Pushed Fonts', 'Fonts', 'Music' }
local PIECE, MOST = 65536, 1000000000
B.OWN = 'NovelCheck app/'

-- list adds the files of a folder and the folders in it. Whether list takes a folder is not known for every firmware: when it
-- answers with the folder itself again, it does not.
local function list(f, top, dir, out, deep)
  local got = A.try(function() return dir == '' and f:list() or f:list(dir:sub(1, -2)) end)
  local here = dir:match('([^/]+)/?$')
  for _, e in ipairs(type(got) == 'table' and got or {}) do if here and e.dir and e.name == here then return end end
  for _, e in ipairs(type(got) == 'table' and got or {}) do
    if type(e) == 'table' and type(e.name) == 'string' and #out < 3000 then
      local path = dir .. e.name
      if e.dir then
        if deep < 8 then list(f, top, path .. '/', out, deep + 1) end
      elseif (math.tointeger(e.size) or 0) > 0 and e.size <= MOST and not e.name:match('^%.') then
        out[#out + 1] = { path = top .. '/' .. path, size = math.tointeger(e.size), read = function(at) return f:read(path, at, PIECE) end }
      end
    end
  end
end

-- own is what this app keeps, as files of its own in the backup; the sign-in stays out
local function own(out)
  local set = {}
  for k, v in pairs(C.v) do if k ~= 'key' and k ~= 'from' and k ~= 'server' and k ~= 'user' then set[k] = v end end
  for name, t in pairs({ settings = set, books = D.got, reading = { books = R.all, days = R.days(A.date(A.day() - 364), A.today()) } }) do
    local s = A.ctx.json:encode(t)
    out[#out + 1] = { path = B.OWN .. name .. '.json', size = #s, own = true, read = function(at) return s:sub(at + 1, at + PIECE) end }
  end
end

-- send copies one file in pieces. A 409 says where the server is, so a copy cut off half way goes on from there.
local function send(S, f)
  local p = S.v.part
  local at, again = p and p.path == f.path and p.size == f.size and p.at or 0, 0
  while at < f.size do
    local s = A.try(f.read, at)
    if type(s) ~= 'string' or s == '' then return nil, f.path .. ' could not be read' end
    local r, err, status, raw = S.ask({ method = 'POST', path = '/kosync/plugin/kindle/chunk?' .. N.dev() .. '&mode=backup&path=' .. N.enc(f.path) .. '&offset=' .. at .. '&total=' .. f.size,
      body = s, headers = { ['Content-Type'] = 'application/octet-stream' }, timeout = 40000 })
    if status == 409 and again < 3 then
      again = again + 1
      at = (C.decode(raw.body) or {}).have or 0
      if at >= f.size then at = 0 end
    elseif not r then return nil, err
    else at = at + #s end
    S.v.part = { path = f.path, size = f.size, at = at }
    if S.halt then return nil, 'stopped' end
  end
  S.v.part = nil
  return true
end

-- run makes a backup inside a job. By itself it works for four minutes at most and goes on the next time; asked for, it goes
-- on until everything is there.
function B.run(asked)
  local S = require('sync')
  if not S.v.newest then return nil, 'The backup needs a newer NovelCheck on the server.' end -- one that knows this app takes its pieces
  if not asked and not S.v.backup and not require('restore').first(S) then return nil, 'The backup waits for an answer.' end
  local files, by, ours, sums, now = {}, {}, {}, C.read('sums.json') or {}, {}
  for _, g in pairs(D.got) do ours[g.folder .. '/' .. g.name] = true end
  for _, name in ipairs(FOLDERS) do
    local f = K.folder(name)
    A.at('looking for files in ' .. name)
    if f then list(f, name, '', files, 1) end
    J.pause()
  end
  own(files)
  local ask = {}
  A.at('comparing the files with the last backup')
  for i, f in ipairs(files) do
    if not ours[f.path] and not f.path:match('NovelCheck[^/]*%.xtapp$') then -- this app's own file holds the sign-in
      by[f.path] = f
      -- shortcut: the firmware gives no change times. A small file goes again when its text is not the one sent last, the app's
      -- own files always do; a larger one only when its size is another one, as reading all of it each day would take too long
      if f.size <= PIECE and not f.own then
        f.sum = K.md5(A.try(f.read, 0) or '')
        if f.sum == sums[f.path] then now[f.path] = f.sum end
      end
      ask[#ask + 1] = { path = f.path, size = f.size, mtime = (f.own or f.sum and not now[f.path]) and 1 or nil } -- 1 is never the time of NovelCheck's copy, so it takes this one
    end
    if i % 8 == 0 then J.pause() end
  end
  local r, err = S.post('kindle/check', { device = C.v.device, mode = 'backup', files = ask })
  if not r then return nil, err end
  local start, sent, stop, why = A.now().epoch, 0, nil, nil
  for i, path in ipairs(r.send or {}) do
    if not asked and A.now().epoch - start > 240 then
      A.log('backup: ' .. sent .. ' of ' .. #r.send .. ' files sent, the rest next time')
      stop = 'Not finished yet; it goes on at the next sync.'
      break
    end
    S.step = 'Backing up ' .. i .. ' of ' .. #r.send
    A.redraw()
    local f, ok = by[path], nil
    if f then ok, why = send(S, f) end
    if ok then sent, now[path] = sent + (f.own and 0 or 1), f.sum
    elseif f then
      if N.offline or S.halt then break end
      A.problem('backup of ' .. path .. ' failed: ' .. tostring(why))
    end
  end
  C.write('sums.json', now)
  if stop then return stop end
  if N.offline or S.halt then return nil, S.halt and 'The backup was stopped; it goes on the next time.' or why end
  S.v.backup = A.now().epoch
  A.log('backup: ' .. sent .. ' new, ' .. (r.have or 0) .. ' there already')
  if asked == 'backup' then A.say(sent == 0 and 'The backup was up to date.' or 'Backed up ' .. A.count(sent, 'file') .. '.') end
  return A.count(sent, 'file') .. ' sent, ' .. (r.have or 0) .. ' were there already.'
end

return B
