-- Backup and restore. An app can only reach the reader's shared folders, so those are copied to NovelCheck (without the books
-- that came from it), with this app's own settings and the reading history. Books elsewhere on the card and the reader's own
-- settings are out of reach; the reading place, highlights and bookmarks go through the reader's own sync (More, Reading place).
local A = require('app')
local C = require('conf')
local N = require('net')
local J = require('job')
local R = require('reader')
local D = require('down')
local B = {}
local FOLDERS = { 'Documents', 'Downloads', 'Public', 'Pushed Books', 'Pictures', 'Pushed Images', 'Pushed Fonts', 'Fonts', 'Music' }
local OWN, PIECE, MOST = 'NovelCheck app/', 65536, 100000000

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
        if deep < 3 then list(f, top, path .. '/', out, deep + 1) end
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
    out[#out + 1] = { path = OWN .. name .. '.json', size = #s, own = true, read = function(at) return s:sub(at + 1, at + PIECE) end }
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
  local files, by, ours = {}, {}, {}
  for _, g in pairs(D.got) do ours[g.folder .. '/' .. g.name] = true end
  for _, name in ipairs(FOLDERS) do
    local f = D.folder(name)
    A.at('looking for files in ' .. name)
    if f then list(f, name, '', files, 1) end
    J.pause()
  end
  own(files)
  local ask = {}
  for _, f in ipairs(files) do
    if not ours[f.path] and not f.path:match('%.xtapp$') then
      by[f.path] = f
      -- shortcut: the firmware gives no change times, so a file edited without changing its size is not sent again; the
      -- app's own files always are
      ask[#ask + 1] = { path = f.path, size = f.size, mtime = f.own and A.now().epoch or nil }
    end
  end
  local r, err = S.post('kindle/check', { device = C.v.device, mode = 'backup', files = ask })
  if not r then return nil, err end
  local start, sent = A.now().epoch, 0
  for i, path in ipairs(r.send or {}) do
    if not asked and A.now().epoch - start > 240 then
      A.log('backup: ' .. sent .. ' of ' .. #r.send .. ' files sent, the rest next time')
      return 'Not finished yet; it goes on at the next sync.'
    end
    S.step = 'Backing up ' .. i .. ' of ' .. #r.send
    A.redraw()
    local ok, why = by[path] and send(S, by[path])
    if ok then sent = sent + (by[path].own and 0 or 1)
    elseif by[path] then
      if N.offline or S.halt then return nil, S.halt and 'The backup was stopped; it goes on the next time.' or why end
      A.problem('backup of ' .. path .. ' failed: ' .. tostring(why))
    end
  end
  S.v.backup = A.now().epoch
  A.log('backup: ' .. sent .. ' new, ' .. (r.have or 0) .. ' there already')
  if asked == 'backup' then A.say(sent == 0 and 'The backup was up to date.' or 'Backed up ' .. A.count(sent, 'file') .. '.') end
  return A.count(sent, 'file') .. ' sent, ' .. (r.have or 0) .. ' were there already.'
end

-- restore brings back this app's settings and the files that are missing here; a file that is here stays as it is
function B.restore()
  local S = require('sync')
  if S.busy then return A.say('Wait until the sync is done.') end
  S.busy, S.step = true, 'Looking at the backup'
  J.go(function()
    local r, err = S.ask({ path = '/kosync/plugin/restore?' .. N.dev(), big = true })
    if not r then return A.say(err) end
    if #(r.files or {}) == 0 then return A.say('NovelCheck has no backup of a reader called “' .. C.v.device .. '”. Settings has the name.') end
    local n, bad = 0, 0
    for i, f in ipairs(r.files) do
      S.step = 'Restoring ' .. i .. ' of ' .. #r.files
      A.redraw()
      local from = '/kosync/plugin/restore/file?' .. N.dev() .. '&path=' .. N.enc(f.path)
      local top, rest = f.path:match('^([^/]+)/(.+)$')
      local dir = top and top .. '/' ~= OWN and D.folder(top)
      if f.path == OWN .. 'books.json' then
        for id, g in pairs(S.ask({ path = from }) or {}) do
          if type(g) == 'table' and g.name and not D.got[id] then
            D.got[id] = g
            if not D.there(id) then D.got[id] = nil end
          end
        end
        C.write('books.json', D.got)
      elseif f.path == OWN .. 'settings.json' then
        for k, v in pairs(S.ask({ path = from }) or {}) do if type(v) == type(C.v[k]) then C.v[k] = v end end
        C.save()
      elseif dir and not A.try(function() return dir:exists(rest) end) then
        if D.save(from, f.size, top, rest) then n = n + 1 else bad = bad + 1 end
      end
      if N.offline or S.halt then break end
    end
    A.say(n == 0 and bad == 0 and 'Nothing was missing here.' or A.count(n, 'file') .. ' restored' .. (bad > 0 and ', ' .. bad .. ' could not be written.' or '.'))
  end, function()
    S.busy, S.halt, S.step = false, nil, nil
    A.redraw()
  end)
end

return B
