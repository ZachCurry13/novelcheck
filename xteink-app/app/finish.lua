-- The end of a book: how long it took, stars, whether its spice level was right (a parent is asked), and the next one in its series.
local A = require('app')
local U = require('ui')
local C = require('conf')
local N = require('net')
local D = require('down')
local R = require('reader')
local P = require('pics')
local L = require('lists')
local F = {}

-- time is "6 h 12 min over 9 days"
local function time(b)
  if (b.sec or 0) < 60 then return nil end
  local h, m, days = b.sec // 3600, b.sec % 3600 // 60, 0
  for _, d in ipairs(R.days(A.date(A.day() - 364), A.today())) do if R.same(d.title, b.title) then days = days + 1 end end
  return (h > 0 and h .. ' h ' or '') .. m .. ' min' .. (days > 0 and ' over ' .. A.count(days, 'day') or '')
end

-- open asks about a book; b is {id (NovelCheck's), title, author}
function F.open(b)
  local r = R.find(b.title, b.author, true) or {}
  local s = { title = 'Finished', b = b }
  local took = time({ sec = math.floor(r.sec or 0), title = b.title })
  if r.id then P.reader(r.id, b.id) else P.book(b.id) end

  local function done(stars)
    if s.sent then return end
    s.stars, s.sent = stars, true
    local got
    for id, g in pairs(D.got) do if id == tostring(b.id) or R.same(g.title, b.title) then got = g end end
    local body = { md5 = got and got.md5 or '', filename = got and got.name or b.title .. '.epub', title = b.title, author = b.author or '', device = C.v.device, stars = stars,
      day = (r.last or '') ~= '' and r.last or A.today(), open = true }
    N.post('/kosync/plugin/finish', body, function(d, err, status)
      if d then
        s.next, s.ask = d.next, d.ask_level
        A.say(stars > 0 and 'Saved: ' .. A.count(stars, 'star') .. '.' or 'Marked as finished.')
      elseif status == 0 then
        local S = require('sync')
        S.v.unsent[#S.v.unsent + 1] = body
        S.save()
        A.say('No connection: this is sent at the next sync.')
      else
        s.sent = false
        A.say(err)
      end
    end, true)
  end

  -- was says whether the AI's level was right (nil: no answer, and don't ask again). The book keeps its level: the answers show how
  -- far the AI can be trusted.
  local function was(level)
    N.post('/kosync/plugin/level', { id = s.ask.id, level = level, skip = level == nil }, function(d, err)
      if not d then return A.say(err) end
      s.ask = nil
      A.say(level and 'Thanks, that is noted.' or 'Skipped.')
    end, true)
  end

  function s:draw()
    U.header('NovelCheck', #A.stack > 1)
    U.cover(P.get('r' .. tostring(r.id)) or P.get('b' .. tostring(b.id)), 170, 76, 140, 210, b.title)
    local lines = U.wrap('Finished “' .. b.title .. '”', 'large', 440, 2, true)
    if #lines == 2 then lines = U.wrap('Finished “' .. b.title .. '”', 'medium', 440, 2, true) end
    for i, l in ipairs(lines) do U.center(20, 302 + (i - 1) * 27, 440, l, #lines == 2 and 'medium' or 'large', true) end
    if took and not s.ask then U.center(20, 360, 440, took, 'small') end
    if s.ask then
      local ai = s.ask.level
      U.center(20, 366, 440, 'Was the spice level right?', 'medium', true)
      U.center(20, 398, 440, 'The AI said ' .. ai .. ': ' .. L.SPICE[ai], 'small')
      for n = 0, 5 do U.button(24 + n * 73, 434, 67, 72, tostring(n), function() was(n) end, n == ai, 'large') end
      U.button(24, 522, 432, 52, 'Skip', function() was() end)
    else
      U.center(20, 398, 440, s.sent and s.stars == 0 and 'Marked as finished' or s.sent and 'Your stars' or 'How many stars?', 'medium')
      for n = 1, 5 do
        local x = 24 + (n - 1) * 88
        U.box(x, 434, 80, 72, 2)
        U.star(x + 40, 470, 25, n <= (s.stars or 0))
        if not s.sent then U.hit(x, 434, 80, 72, function() done(n) end) end
      end
      if not s.sent then U.button(24, 522, 432, 52, 'Finished, no stars', function() done(0) end) end
    end
    local x = s.next
    if x then
      local name, label, fn = x.short or x.title, nil, nil
      if D.have(x) then label, fn = 'Read', function() require('open')(x) end
      elseif x.url and D.opens(x.format) then label, fn = D.waits(x) and '…' or 'Download', function() D.get(x) end
      elseif x.missing then label, fn = x.asked and 'Requested' or 'Request', not x.asked and function() L.request(x) end or nil end
      local wide = label and (label == 'Read' and 84 or 122) or 0
      local w = 400 - wide
      local two = U.width(name, 'medium', true) > w -- a long title takes two lines
      U.box(16, 586, 448, 110, 2)
      U.text(32, two and 594 or 600, U.fit('Read next' .. ((x.place or '') ~= '' and ': ' .. x.place or ''), 'small', w), 'small')
      U.para(32, two and 616 or 628, w, name, 'medium', 2, true)
      U.text(32, two and 671 or 662, U.fit(x.missing or x.level and 'Spice level ' .. x.level .. ': ' .. L.SPICE[x.level] or 'Not rated yet', 'small', w), 'small')
      U.hit(16, 586, w + 24, 110, function() require('book').open(x) end)
      if label then U.button(448 - wide, 616, wide, 54, label, fn, fn ~= nil, 'small') end
    end
    U.strip()
    U.tabs('Reading')
  end
  A.go(s)
end

-- over says whether a book is finished: the reader marked it, or it was read to where NovelCheck says its story ends (a sample of
-- another book follows; reader and server count the parts of a book a little differently)
function F.over(b)
  local stop = (require('sync').v.ends or {})[R.key(b.title)]
  return b.finished == true or stop ~= nil and (tonumber(b.percent) or 0) / 100 >= stop - 0.04
end

-- check asks about a book that was finished since the last look (the newest, when there are more), if NovelCheck knows it. The
-- first look only notes what was finished before this app came, and the first with ends of stories what was read to them.
function F.check()
  local S, new, fresh = require('sync'), nil, {}
  local first, quiet = S.v.seen == nil, S.v.ends and not S.v.ended
  S.v.seen, S.v.ended = S.v.seen or {}, S.v.ends and true or nil
  for _, b in ipairs(R.all) do
    local k = R.key(b.title)
    if not S.v.seen[k] and F.over(b) then
      if quiet and not b.finished then S.v.seen[k] = true
      else
        fresh[#fresh + 1] = k
        if not new or (b.last or '') > (new.last or '') then new = b end
      end
    end
  end
  if quiet then S.save() end
  if not new and not first then return false end
  local function noted()
    for _, k in ipairs(fresh) do S.v.seen[k] = true end
    S.save()
  end
  if first or not C.v.stars then
    noted()
    return false
  end
  for id, g in pairs(D.got) do
    if R.same((g.own or g).title, new.title) then
      noted()
      F.open({ id = math.tointeger(tonumber(id)), title = new.title, author = new.author })
      return true
    end
  end
  N.get('/kosync/plugin/kindle-mine?' .. N.dev(), function(d) -- a book from elsewhere; without a connection it is asked next time
    if not d then return end
    local b = R.known(d.books)(new)
    if b and b.id == 0 then b = nil end
    if b and #A.stack > 1 then return end -- on another page by now: the next time
    noted()
    if b then F.open({ id = b.id, title = new.title, author = new.author }) end
  end)
  return false
end

return F
