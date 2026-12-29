-- Uses the app the way a person would, on the stand-in reader, against a NovelCheck test server:
--   lua5.5 run.lua <folder> <server> <script>
-- folder holds index.lua (the app), lockscreen.lua (its sleep screen) and cover.jpg, and becomes the reader's card and memory;
-- pictures of the screens go to folder/pics.
-- script is a file that gets the helpers below as its environment. Prints what went wrong and ends with 1, or nothing.
local dir, server, script = arg[1], arg[2], arg[3]
package.path = arg[0]:gsub('[^/]*$', '') .. '?.lua'
local Reader, Canvas = require('reader'), require('canvas')

local E = setmetatable({ server = server, dir = dir, Canvas = Canvas }, { __index = _G })
local wrong, seen = {}, {}
os.execute("mkdir -p '" .. dir .. "/pics'")

local function days(back) return os.date('!%Y-%m-%d', os.time() - back * 86400) end
E.day = days
-- what the reader knows by itself: one book begun, one finished long ago whose file is gone, one never opened
E.books = {
  current = { id = 'r1', title = 'The Quiet Harbor', author = 'Mara Ellison', format = 'epub', percent = 40, page = 96, total_pages = 240, finished = false, read_sec = 5400 },
  stats = { { id = 'r1', title = 'The Quiet Harbor', author = 'Mara Ellison', percent = 40, sec = 5400, finished = false, last_date = days(0) },
    { id = 's9', title = 'A Paper Moon', percent = 100, sec = 20000, finished = true, last_date = days(300) } },
  recent = { { id = 'r1', title = 'The Quiet Harbor', author = 'Mara Ellison', format = 'epub', percent = 40, finished = false } },
  library = { { id = 'r1', title = 'The Quiet Harbor', author = 'Mara Ellison', format = 'epub', percent = 40, finished = false },
    { id = 'r2', title = 'Field Notes', author = 'Unknown', format = 'txt', percent = 0, finished = false } },
  days = { { date = days(1), id = 'r1', title = 'The Quiet Harbor', sec = 3600 }, { date = days(0), id = 'r1', title = 'The Quiet Harbor', sec = 1800 } },
}
E.reader = Reader.new(dir .. '/reader', E.books)

function E.source(name)
  local f = assert(io.open(dir .. '/' .. (name or 'index.lua'), 'rb'))
  local s = f:read('a')
  f:close()
  return s
end
E.books.cover = E.source('cover.jpg')
-- settle draws the screen and lets the app work until it rests; a drawing may ask for more, such as the covers of what it shows
local function settle()
  for _ = 1, 5 do
    E.draw()
    if not E.reader.job and #E.reader.timers == 0 then return end
    E.reader:idle()
  end
  error('the screen is drawn again and again')
end
-- open starts the app and lets it work until it rests; twist may change the firmware's calls first
function E.open(source, twist)
  E.reader.twist = twist
  E.reader:start(source or E.source())
  settle()
end
-- asleep locks the reader. Its sleep screen has to be done after one drawing, without the network, so that the reader can be
-- woken again at once; it gives the milliseconds that took. later goes on to the session after that, which may ask NovelCheck and is drawn again with the answer; it
-- gives the seconds in between.
local function session(name, reason, twist)
  local from = E.reader.ms
  E.reader.twist = twist
  E.reader:sleep(E.source('lockscreen.lua'), reason)
  E.draw(name)
  return E.reader.ms - from
end
function E.asleep(name, twist)
  local r, took = E.reader, session(name, 'first', twist)
  assert(r.over and not r.dirty and not r.job and not r.hung and #r.timers == 0, 'the lock is not over after one drawing')
  return took
end
function E.later(name, twist)
  local took = E.reader:sleeps_on()
  session(name, 'timer', twist)
  E.reader:idle()
  E.draw(name)
  assert(E.reader.over, 'the sleep screen never says that it is done')
  return took
end
function E.draw(name)
  local c = Canvas.new()
  E.reader:call('drawing', E.reader.app.on_draw, E.reader.ctx, c)
  E.canvas = c
  local first = c.texts[1] and c.texts[1].s or 'an empty screen'
  for _, w in ipairs(c:check()) do
    if not seen[w] then seen[w], wrong[#wrong + 1] = true, (name or first) .. ': ' .. w end
  end
  if name then c:save(dir .. '/pics/' .. name .. '.svg') end
end
local function words(with)
  local out = {}
  for _, t in ipairs(E.canvas.texts) do out[#out + 1] = t.s end
  return table.concat(out, with or ' | ')
end
local function where(text, exact)
  E.draw()
  for _, t in ipairs(E.canvas.texts) do -- not the title at the top
    if t.y > 58 and (exact and t.s == text or not exact and t.s:find(text, 1, true)) then return t end
  end
end
-- shows and hides look at everything written, also at words that go on in the next line
function E.shows(text)
  E.draw()
  if not words(' '):find(text, 1, true) then error('“' .. text .. '” is not on the screen: ' .. words(), 2) end
end
function E.hides(text)
  E.draw()
  if words(' '):find(text, 1, true) then error('“' .. text .. '” should not be on the screen: ' .. words(), 2) end
end
function E.touch(x, y, gesture)
  local r = E.reader
  r.app.on_input(r.ctx, { type = 'pointer', phase = 'down', x = x, y = y })
  r:call('a touch', r.app.on_input, r.ctx, { type = 'pointer', phase = 'up', gesture = gesture or 'tap', x = x, y = y })
end
-- tap touches the words on the screen and waits until the app rests (or not: later)
function E.tap(text, later)
  local t = where(text, true) or where(text)
  if not t then error('there is no “' .. text .. '” to tap: ' .. words(), 2) end
  E.touch(math.floor(t.x + t.w / 2), math.floor(t.y + t.h / 2))
  E.draw()
  if not later then settle() end
end
-- find turns pages, from the first one on, until the words are there, then taps them
function E.find(text)
  for _ = 1, 30 do E.reader.app.on_input(E.reader.ctx, { type = 'pointer', phase = 'up', gesture = 'swipe_down', x = 240, y = 400 }) end
  for _ = 1, 30 do
    if where(text) then return E.tap(text) end
    local before = words()
    E.touch(240, 400, 'swipe_left')
    E.draw()
    if words() == before then break end
  end
  error('“' .. text .. '” is on no page: ' .. words(), 2)
end
function E.key(k)
  local kept = E.reader:call('a button', E.reader.app.on_input, E.reader.ctx, { type = 'key', key = k, phase = 'down' })
  E.reader.ms = E.reader.ms + 1000
  settle()
  return kept
end
function E.type(...) for _, s in ipairs({ ... }) do table.insert(E.reader.typed, s) end end
function E.close() E.reader:leave() end
function E.file(path)
  local f = io.open(dir .. '/reader/' .. path, 'rb')
  if not f then return nil end
  local s = f:read('a')
  f:close()
  return s
end
function E.put(path, s)
  local f = assert(io.open(dir .. '/reader/' .. path, 'wb'))
  f:write(s)
  f:close()
end

local ok, err = xpcall(assert(loadfile(script, 't', E)), debug.traceback)
if not ok then wrong[#wrong + 1] = err end
for _, w in ipairs(E.reader.wrong) do if not seen[w] then seen[w], wrong[#wrong + 1] = true, w end end
if #wrong > 0 then
  pcall(E.close) -- which writes the app's log
  local log = E.file('storage/log.json')
  print(table.concat(wrong, '\n'))
  if E.reader.app then print('asked: ' .. table.concat(E.reader.asked, ', ', math.max(1, #E.reader.asked - 15))) end
  if log then print('log: ' .. log) end
  os.exit(1)
end
