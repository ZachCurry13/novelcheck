-- Keeping NovelCheck and the reader in step: what NovelCheck asked for, which books are here and how far they are read, how
-- long was read each day, the log, the books that left, the Nightstand's downloads, and a backup.
local A = require('app')
local C = require('conf')
local N = require('net')
local J = require('job')
local R = require('reader')
local D = require('down')
local T = require('trouble')
local B = require('report')
local S = { v = {} }

-- asleep takes over what the sleep screen (lock.lua) sent in the meantime, for the line under the book being read
function S.asleep()
  local p, k = S.v.place, C.read('lock.json')
  if k and k.place and (not p or k.place.at > p.at) then S.v.place = k.place end
end
function S.load()
  S.v = C.read('sync.json') or {}
  S.v.left, S.v.unsent = S.v.left or {}, S.v.unsent or {}
  S.asleep()
end
function S.save() return C.write('sync.json', S.v) end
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
  if p and p.title == b.title and p.percent == b.percent then return 'Sent to NovelCheck ' .. A.clock(p.at) end
  return S.busy and 'Sending to NovelCheck…' or 'Not sent to NovelCheck yet'
end

-- report says what is on the reader. NovelCheck notes a book as gone only when this app had downloaded it.
function S.report()
  R.load(60)
  D.check()
  D.fresh = nil
  local rows, named, whose, renamed, sure = {}, {}, {}, false, 0
  for _, g in pairs(D.got) do
    local b = R.got(g)
    if b and b.title ~= (g.own or g).title then g.own, renamed = { title = b.title, author = b.author }, true end
    b = b or { title = g.title }
    if b.file == g.name then sure = sure + 1 end
    rows[#rows + 1], named[b] = B.book(b, g), true
    whose[#rows] = b.title
  end
  local ours = #rows
  for _, b in ipairs(R.all) do
    if b.here and not named[b] and #rows < 499 then
      rows[#rows + 1] = B.book(b)
      whose[#rows] = b.title
    end
  end
  if renamed then C.write('books.json', D.got) end
  local now = R.current()
  local r, err = S.post('device', { device = C.v.device, plugin_version = 'xteink ' .. A.version, books = rows })
  if not r then return nil, err end
  A.log('reported ' .. A.count(#rows, 'book') .. ', ' .. (r.matched or 0) .. ' known, ' .. sure .. ' of ' .. ours .. ' downloads by their file (' .. (R.counts or '') .. ')')
  for _, l in ipairs(r.left or {}) do
    local had = D.deleted[tostring(l.id)]
    if had then S.post('left', { book_id = l.id, choice = 'keep' }) end -- deleted in this app, which says that NovelCheck keeps it
    for _, o in ipairs(S.v.left) do had = had or o.id == l.id end
    if not had then S.v.left[#S.v.left + 1] = { id = l.id, title = l.title, author = l.author } end
  end
  D.deleted = {}
  C.drop('deleted.json')
  S.v.ends = r.ends and {} -- where the stories of these books end (finish.lua)
  for i, b in ipairs(rows) do if r.ends and r.ends[b.filename] then S.v.ends[R.key(whose[i])] = r.ends[b.filename] end end
  if now then S.v.place = { title = now.title, percent = now.percent, at = A.now().here } end
  return true
end

-- who makes the look-up of a book the reader names by its title
local function who()
  local got = B.downloads(D.got)
  return function(title)
    local b = R.find(title, nil, true) or { title = title }
    return B.book(b, got(title, b.author))
  end
end

-- days sends the reading time by day since the last sync; the day before is sent again, as it may have grown
local function days()
  if not S.v.newest then return A.log('this NovelCheck does not take reading time yet') end -- one from before this app
  local to = A.day()
  local rows = B.days((S.v.days or to - 364) - 1, who())
  if #rows > 0 then
    local r, err = S.post('reading-days', { device = C.v.device, days = rows })
    if not r then return A.log('reading time not sent: ' .. tostring(err)) end
    A.log('reading time sent: ' .. A.count(#rows, 'day'))
  end
  S.v.days = to
end

-- passages sends what someone picked in a book with the reader's button "To NovelCheck". It is kept here first and then cleared on
-- the reader, so that nothing gets lost without a connection or while the book isn't in the library: that gives a sentence for
-- the person, once. The sleep screen has sent some already (seq), but can't clear them.
local function passages()
  local wait, seq = S.v.passages or {}, (C.read('lock.json') or {}).seq
  repeat
    local rows, last, n = B.passages(seq, who())
    for _, b in ipairs(rows) do wait[#wait + 1] = b end
    S.v.passages = wait[1] and wait
    if last == 0 or not S.save() or not A.try(function() A.ctx.inbox:ack(last) return true end) then break end
    local k = C.read('lock.json')
    if k and k.seq then -- the reader may count from one again
      k.seq = nil
      C.write('lock.json', k)
    end
    seq = nil
  until n < 50
  if not wait[1] then return end
  local r, err = S.post('highlights', { device = C.v.device, books = wait })
  if not r then return A.log('passages not sent: ' .. tostring(err)) end
  local left, lost = {}, nil
  for i, b in ipairs(wait) do
    local ok = r.ok and r.ok[i]
    A.log(A.count(#b.highlights, 'passage') .. ' of ' .. b.title .. (ok and ' sent' or ': not in the library'))
    if not ok then
      if not b.told then lost = '“' .. b.title .. '” is not in NovelCheck yet. What you sent from it waits here.' end
      left[#left + 1], b.told = b, true
    end
  end
  S.v.passages = left[1] and left
  S.save()
  return lost
end

-- sendlog sends the app's own log to NovelCheck's bug log, with the problems it hasn't heard of: once a day, and by itself when
-- something goes wrong (trouble.lua). What was sent is cleared here, so it isn't reported again every day.
function S.sendlog(why, more)
  local n, fresh = #A.lines, T.fresh()
  local problems, told = T.text()
  local parts = { 'XTEINK APP LOG (' .. why .. (fresh and why ~= 'a problem' and ', with a problem' or '') .. ')\n' .. T.about() }
  local asleep = table.concat((C.read('lock.json') or {}).log or {}, '\n')
  for _, s in ipairs({ problems, more or '', asleep ~= '' and 'SLEEP SCREEN\n' .. asleep or '', table.concat(A.lines, '\n') }) do if s ~= '' then parts[#parts + 1] = s end end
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
  local lost = passages()
  require('tasks').run(t.tasks or {})
  if C.v.nightstand then
    local up, gone, list = S.ask({ path = '/kosync/plugin/up-next', big = true }), {}, {}
    for _, b in ipairs(up and up.books or {}) do
      local id = tostring(b.id)
      if D.gone[id] then gone[id] = true else list[#list + 1] = b end
    end
    D.add(list)
    if up and next(D.gone) then -- one that left the Nightstand and is put there again comes again
      D.gone = gone
      C.write('gone.json', gone)
    end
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
  if lost or by_hand and not A.note then A.say(lost or ok and 'In step with NovelCheck.' or why) end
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
    if #A.stack == 1 then require('finish').check() end -- NovelCheck may know by now that a story is over
  end)
end

-- a book someone downloaded or deleted is reported at once; the ones a sync downloads are reported by it
function D.done()
  if not S.busy then J.go(S.report, S.save) end
end

return S
