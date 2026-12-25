-- Keeping NovelCheck and the reader in step: what NovelCheck asked for, which books are here and how far they are read, how
-- long was read each day, the log, the books that left, the Nightstand's downloads, and a backup.
local A = require('app')
local C = require('conf')
local N = require('net')
local J = require('job')
local R = require('reader')
local D = require('down')
local T = require('trouble')
local S = { v = {} }

function S.load()
  S.v = C.read('sync.json') or {}
  S.v.left, S.v.unsent = S.v.left or {}, S.v.unsent or {}
end
function S.save() C.write('sync.json', S.v) end
-- ask makes a request inside a job: the answer, or nil, why not and the status
function S.ask(o) return J.wait(function(done)
  o.done = done
  N.call(o)
end) end
function S.post(path, body) return S.ask({ method = 'POST', path = '/kosync/plugin/' .. path, body = body, timeout = 40000 }) end

-- due says whether it is time to sync: every so many minutes (0: only by hand), and after a failure not before 15 minutes
function S.due()
  local now, every = A.now().epoch, C.v.every
  return every > 0 and now - (S.v.last or 0) >= every * 60 and now - (S.v.tried or 0) >= 900
end

-- sent is the line under the book being read
function S.sent(b)
  local p = S.v.place
  if p and p.title == b.title and p.percent == b.percent then return 'Sent to NovelCheck at ' .. A.clock(p.at) end
  return S.busy and 'Sending to NovelCheck…' or 'Not sent to NovelCheck yet'
end

local function row(b, g)
  local percent = b.finished and 1 or (b.percent or 0) / 100
  g = g or {}
  return { md5 = g.md5 or '', filename = g.name or b.title .. '.' .. (b.format or 'epub'), title = g.title or b.title, author = g.author or b.author or '',
    format = g.format or b.format or 'epub', size = g.size or 0, percent = percent, opened_on = b.last or '', finished = b.finished == true, finished_on = b.finished and b.last or '' }
end

-- report says what is on the reader. NovelCheck notes a book as gone only when this app had downloaded it.
function S.report()
  R.load()
  D.check()
  D.fresh = nil
  local rows, named = {}, {}
  for _, g in pairs(D.got) do
    local b = R.find(g.title, g.author) or { title = g.title }
    rows[#rows + 1], named[b] = row(b, g), true
  end
  for _, b in ipairs(R.all) do
    if b.here and not named[b] and #rows < 499 then rows[#rows + 1] = row(b) end
  end
  local now = R.current()
  local r, err = S.post('device', { device = C.v.device, plugin_version = 'xteink ' .. A.version, books = rows })
  if not r then return nil, err end
  A.log('reported ' .. A.count(#rows, 'book') .. ', ' .. (r.matched or 0) .. ' known (' .. (R.counts or '') .. ')')
  for _, l in ipairs(r.left or {}) do
    local had = D.deleted[tostring(l.id)]
    if had then S.post('left', { book_id = l.id, choice = 'keep' }) end -- deleted in this app, which says that NovelCheck keeps it
    for _, o in ipairs(S.v.left) do had = had or o.id == l.id end
    if not had then S.v.left[#S.v.left + 1] = { id = l.id, title = l.title, author = l.author } end
  end
  D.deleted = {}
  C.drop('deleted.json')
  if now then S.v.place = { title = now.title, percent = now.percent, at = A.now().here } end
  return true
end

-- days sends the reading time by day since the last sync; the day before is sent again, as it may have grown
local function days()
  if not S.v.newest then return A.log('this NovelCheck does not take reading time yet') end -- one from before this app
  local to, rows = A.day(), {}
  for _, d in ipairs(R.days(A.date((S.v.days or to - 364) - 1), A.date(to))) do
    local sec = math.floor(tonumber(d.sec) or 0)
    if sec > 0 and type(d.title) == 'string' and #rows < 2000 then
      local md5, author = '', (R.find(d.title, nil, true) or {}).author or ''
      for _, g in pairs(D.got) do if R.same(g.title, d.title) then md5 = g.md5 end end
      rows[#rows + 1] = { date = d.date, title = d.title, author = author, md5 = md5, seconds = sec }
    end
  end
  if #rows > 0 then
    local r, err = S.post('reading-days', { device = C.v.device, days = rows })
    if not r then return A.log('reading time not sent: ' .. tostring(err)) end
    A.log('reading time sent: ' .. A.count(#rows, 'day'))
  end
  S.v.days = to
end

-- sendlog sends the app's own log to NovelCheck's bug log, with the problems it hasn't heard of: once a day, and by itself when
-- something goes wrong (trouble.lua). What was sent is cleared here, so it isn't reported again every day.
function S.sendlog(why, more)
  local n, fresh = #A.lines, T.fresh()
  local problems, told = T.text()
  local parts = { 'XTEINK APP LOG (' .. why .. (fresh and why ~= 'a problem' and ', with a problem' or '') .. ')\n' .. T.about() }
  for _, s in ipairs({ problems, more or '', table.concat(A.lines, '\n') }) do if s ~= '' then parts[#parts + 1] = s end end
  local r, err = S.post('debug', { device = C.v.device, version = 'xteink ' .. A.version, text = table.concat(parts, '\n\n') })
  if r then
    A.lines = table.move(A.lines, n + 1, #A.lines, 1, {})
    told()
  end
  return r, err
end

local function all(by_hand)
  local began = A.now().epoch
  S.v.tried = began
  local t, err, status = S.ask({ path = '/kosync/plugin/tasks?kind=xteink&' .. N.dev() })
  if not t then
    return A.say(status == 401 and 'NovelCheck does not know this reader any more. Sign in again under More, Settings.' or err)
  end
  if type(t.home) == 'string' and t.home ~= C.v.home then C.set('home', t.home) end
  while S.v.unsent[1] do -- finished books and stars given without a connection
    local r, why, code = S.post('finish', S.v.unsent[1])
    if not r and code == 0 then break end
    if not r then A.log('“' .. S.v.unsent[1].title .. '” was not marked as finished: ' .. why) end
    table.remove(S.v.unsent, 1)
  end
  local ok, why = S.report()
  require('update').check()
  days()
  require('tasks').run(t.tasks or {})
  if C.v.nightstand then
    local up = S.ask({ path = '/kosync/plugin/up-next', big = true })
    for _, b in ipairs(up and up.books or {}) do if D.opens(b.format) then D.add(b) end end
  end
  if D.line[1] then J.wait(function(done) D.run(done) end) end
  if D.fresh then S.report() end -- so NovelCheck shows the new ones as being here
  require('update').fetch()
  if ok then S.v.last = A.now().epoch end
  S.save()
  if C.v.backup and A.now().epoch - (S.v.backup or 0) >= 86400 or by_hand == 'backup' then
    local done, reason = require('backup').run(by_hand)
    if by_hand == 'backup' and not done then ok, why = nil, reason end
  end
  A.log('the sync took ' .. A.now().epoch - began .. ' s')
  local kind, told = A.version .. ' on ' .. tostring(A.try(function() return A.ctx.device.firmware end)), nil
  if S.v.checked ~= kind then -- once for every version and firmware: what this reader can do. Noted first, so that it can't close the app twice
    S.v.checked = kind
    S.save()
    told = require('check').send()
    if not told then S.v.checked = nil end
  elseif T.fresh() or A.now().epoch - (S.v.log or 0) >= 86400 then told = S.sendlog('after a sync') end
  if told then S.v.log = A.now().epoch end
  if by_hand and not A.note then A.say(ok and 'In step with NovelCheck.' or why) end
end

function S.run(by_hand)
  if S.busy or not C.signed() then return end
  S.busy = true
  A.redraw()
  J.go(function() all(by_hand) end, function()
    S.busy, S.halt, S.step = false, nil, nil
    S.save()
    if A.top().again then A.top():again() end
    A.redraw()
  end)
end

-- a book someone downloaded or deleted is reported at once; the ones a sync downloads are reported by it
function D.done()
  if not S.busy then J.go(S.report, S.save) end
end

return S
