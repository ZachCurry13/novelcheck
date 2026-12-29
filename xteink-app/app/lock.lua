-- The sleep screen: the cover of the book being read, with the place in it on a card. While the reader sleeps it also tells
-- NovelCheck that place, the reading time and the passages sent from a book, so that nobody has to open the app for it. The reader
-- runs this file by itself in short sessions (some 15 seconds): one when it locks, later ones by its timer. The one at the lock
-- only draws, once, uses no network and leaves out all that can wait: someone is looking at it and may want to go on reading, and
-- a real reader once could not be unlocked after one that asked the server and drew again. A few minutes later, if there is news,
-- the next one sends it. A session may end at any moment, so what matters is written down before the slow part. What it remembers
-- is in lock.json.
local A = require('app')
local B = require('report')
local C = require('conf')
local R = require('reader')
local U = require('ui')
local K, book, pic, waiting, ready = {}, nil, nil, false, nil -- ready: what the log says about the lock, until it is drawn

local function save() C.write('lock.json', K) end
-- note keeps the last lines of what this screen did, for the app to send along with its own log
local function note(text)
  local t = A.now()
  K.log = K.log or {}
  K.log[#K.log + 1] = string.format('%s %02d:%02d %s', A.today(), t.hour, t.minute, text)
  if #K.log > 40 then table.remove(K.log, 1) end
end

-- a problem is told once: with the next message, or by the app when it opens
local noting
function A.problem(text)
  if noting then return end
  noting = true
  local line = text:match('^[^\n]*')
  K.told = K.told or {}
  if not K.told[line] then
    K.told[line], K.problem = true, text
    note('problem: ' .. line)
    pcall(save)
  end
  noting = false
end

-- wake asks for the next session: sec seconds from now or somewhat later, an hour at most. The reader doesn't count from now but
-- wakes when its clock shows a multiple of the interval, so this takes the one that comes round soonest after that.
local function wake(sec)
  local here, best, soonest = A.now().here, 3600, nil
  for m = 4, 60 do
    local rest = m * 60 - here % (m * 60)
    if 1440 % m == 0 and rest >= sec and (not soonest or rest < soonest) then best, soonest = m * 60, rest end
  end
  A.try(function() A.ctx.lock:set_interval(best) end)
end

-- tell sends what changed since the last time; at the lock it only asks for a session to do that in, SOON seconds later: the
-- reader gives Wi-Fi to one session in three minutes (net_interval_sec in the manifest). Not more often than every five minutes,
-- as short naps would keep Wi-Fi on; without an answer it waits a quarter of an hour, and after a few of those an hour.
local SOON = 195
local function tell(locking)
  if not C.signed() then return end
  local now = A.now().epoch
  local key = book and table.concat({ book.title, tostring(book.percent), tostring(book.finished), tostring(book.read_sec) }, '|') or ''
  local fails, since = K.fails or 0, now - (K.tried or 0)
  local rest = since >= 0 and (fails == 0 and 300 or fails < 4 and 900 or 3600) - since or 0
  if locking then -- the reader's own lists take it a moment each; nobody sends a passage without having read
    if K.problem or (K.key or ''):match('^(.*)|') ~= key then wake(math.max(rest, SOON)) end
    return
  end
  local got = B.downloads(C.read('books.json'))
  local add, recent = R.index()
  for _, b in ipairs(R.recent()) do add(b) end
  local function who(title) -- nothing for a book whose author the reader doesn't say here: the app finds it in the longer lists
    local b = book and R.same(title, book.title) and book or recent(title)
    local g = got(title, b and b.author)
    return (b or g) and B.book(b or g, g)
  end
  local days = B.days((K.day or A.day()) - 1, who)
  local sent, last, _, out = B.passages(K.seq, who)
  key = key .. '|' .. last
  if key == K.key and not K.problem then return end
  if rest > 15 then return wake(math.max(rest, SOON)) end -- the reader may wake some seconds early

  K.tried, K.fails = now, fails + 1 -- a session that is cut off counts as no answer
  save()
  wake(900)
  if not A.ctx.net then -- a low battery, or it failed a few times
    note('the reader gave no Wi-Fi')
    return save()
  end
  if book then
    book.last = A.today()
    for _, d in ipairs(days) do if R.same(d.title, book.title) then book.last = d.date end end
  end
  local body = { device = C.v.device, plugin_version = 'xteink ' .. A.version, book = book and who(book.title),
    days = days[1] and days, highlights = sent[1] and sent, problem = K.problem }
  local began = A.ms()
  local job, err = A.try(function()
    return A.ctx.net:request({ url = C.v.server .. '/kosync/plugin/asleep', method = 'POST', timeout_ms = 15000, body = A.ctx.json:encode(body),
      headers = { ['x-auth-user'] = C.v.user, ['x-auth-key'] = C.v.key, ['Accept'] = 'application/json', ['Content-Type'] = 'application/json' } }, function(c, r)
      A.ctx, waiting = c or A.ctx, false
      A.guard(function()
        r = type(r) == 'table' and r or {}
        local d = r.status == 200 and C.decode(r.body)
        if d then
          K.key, K.fails, K.day, K.at, K.problem = key, 0, A.day(), A.now().here, nil
          if (d.unmatched or 0) == 0 and not out then K.seq = last end -- else the app sends them again and says of which book they are
          if book then K.place = { title = book.title, percent = book.percent, at = K.at } end
          wake(3600)
        end
        note((d and 'sent' or 'not sent (' .. tostring(r.err or r.status) .. ')') .. ' in ' .. (A.ms() - began) // 100 / 10 .. ' s')
        save()
      end)
      A.redraw()
    end)
  end)
  waiting = job ~= nil
  if waiting then return end
  note('not sent: ' .. tostring(err))
  save()
end

-- left is about how long the rest takes at this pace; nothing when the pace can't be right, as for a book begun on another reader
local function left(percent)
  local sec = math.floor(tonumber(book.read_sec) or 0)
  if percent < 3 or percent > 99 or sec < 300 or sec // percent < 18 then return nil end
  local min = sec // percent * (100 - percent) // 60
  if min > 10 then min = (min + 2) // 5 * 5 end
  local h, m = min // 60, min % 60
  return 'about ' .. (h > 0 and h .. ' h' or '') .. (h > 0 and m > 0 and ' ' or '') .. ((m > 0 or h == 0) and math.max(m, 1) .. ' min' or '') .. ' left'
end

local function page()
  if not book then
    U.center(20, 330, 440, 'NovelCheck', 'large', true)
    U.center(20, 376, 440, 'No book is open right now.', 'medium')
    local next = (C.read('c-nightstand.json') or {}).list or {}
    if next[1] then U.center(20, 440, 440, 'Next on your Nightstand', 'small') end
    for i = 1, math.min(3, #next) do U.center(20, 440 + i * 34, 440, U.fit(next[i].title, 'medium', 440, true), 'medium', true) end
    return
  end
  if pic then -- it fills the page: what sticks out is cut off, or if this firmware won't have that, the whole cover is on the page
    local x, y = U.W / pic.width, U.H / pic.height
    for _, k in ipairs({ math.max(x, y), math.min(x, y) }) do
      local w, h = math.ceil(pic.width * k), math.ceil(pic.height * k)
      local _, err = U.g:image(pic, (U.W - w) // 2, (U.H - h) // 2, { w = w, h = h, gray = book.gray })
      if not err then break end
    end
  else U.cover(nil, 90, 70, 300, 450, book.title) end
  U.g:rect(16, 600, 448, 184, { fill = true, color = 0 })
  U.g:rect(16, 600, 448, 184, { line_width = 3 })
  local percent = book.finished and 100 or math.floor(tonumber(book.percent) or 0)
  local size = U.width(book.title, 'large', true) <= 420 and 'large' or 'medium'
  U.center(30, size == 'large' and 616 or 620, 420, U.fit(book.title, size, 420, true), size, true)
  U.center(30, 654, 420, U.fit(book.author or '', 'small', 420), 'small')
  U.bar(84, 690, 254, 16, percent / 100)
  U.text(352, 686, percent .. '%', 'medium', true)
  U.center(30, 722, 420, percent >= 100 and 'Finished' or left(percent) or '', 'small')
  local p = K.place
  local step = p and p.title == book.title and p.percent == book.percent and 'In step with NovelCheck' or K.at and 'Last in step with NovelCheck'
  if step then U.center(30, 752, 420, step .. ' · ' .. A.clock(p and step:sub(1, 2) == 'In' and p.at or K.at), 'small') end
end

-- cover is the one the app keeps for this (pics.lua), else the one inside the book, as sharp but about a second's work, else the
-- small one of the reader's library; and which it was. A kept one is not ok while it is tried for the first time: if that ends the
-- session, or no picture comes of it, it is left alone until the app brings another.
local function cover()
  local how, c = { max_w = 1200, max_h = U.H, gray = book.gray }, K.cover
  if c and c.title == book.title and c.ok ~= false and A.ctx.files and A.ctx.image then
    local new = not c.ok
    if new then
      c.ok = false
      save()
    end
    local s = C.file(c.file)
    local img = s:sub(1, 3) == '\xFF\xD8\xFF' and A.try(function() return A.ctx.image:decode(s, how) end) or nil
    c.ok = img ~= nil
    if new or not img then save() end
    if img then return img, 'kept here' end
  end
  how.source = 'epub'
  return A.try(function() return A.ctx.reader:cover(book.id, how) end) or R.cover(book.id), 'from the book'
end

local function sec(since) return string.format('%.2f s', (A.ms() - since) / 1000) end

function on_load(ctx)
  A.ctx = ctx
  A.guard(function()
    wake(3600) -- first of all: else the reader comes back every three minutes, as the manifest has it
    local began, locking = A.ms(), ctx.lock.reason ~= 'timer'
    C.load()
    K = C.read('lock.json') or {}
    if K.version ~= A.version then K.version, K.told = A.version, nil end
    K.ran = A.now().here
    if not locking then save() end -- at the lock that waits for the drawing
    book = R.current()
    local from
    if book then
      local ok, still = pcall(function() return A.ctx.screen.gray_still end)
      book.gray = ok and still == 4 or nil
      pic, from = cover()
    end
    tell(locking)
    ready = locking and 'locked, ready in ' .. sec(began) .. (from and ' with the cover ' .. from or '')
  end)
end

function on_draw(ctx, g)
  A.ctx = ctx
  local began = A.ms()
  U.begin(g)
  local ok, err = A.run(page)
  if not ok then
    A.failed(err)
    U.begin(g)
    pcall(U.center, 20, 380, 440, 'NovelCheck', 'large', true)
  end
  if ready then -- for whoever looks into a reader that is slow to lock, or would not wake up
    note(ready .. ', drawn in ' .. sec(began) .. ', counter ' .. A.ms() // 1000)
    save()
    ready = nil
  end
  if not waiting then A.try(function() A.ctx.lock:done() end) end -- the session is over, the page stays
end

function on_tick() end
function on_input() return false end
