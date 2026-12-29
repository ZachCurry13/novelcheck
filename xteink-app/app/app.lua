-- What every screen shares: the reader's interface (A.ctx), the stack of open screens, the message line, the log, the clock.
-- The reader runs Lua 5.5 with whole numbers up to 2^31 and no os, io or load; every ctx call is written with a colon.
local P = require('package')
local A = { version = P.version, stack = {}, lines = {}, told = {} }

function A.log(text)
  local t = A.now()
  A.lines[#A.lines + 1] = string.format('%s %02d:%02d:%02d %s', A.today(), t.hour, t.minute, t.second, text)
  if #A.lines > 120 then table.remove(A.lines, 1) end
end

-- readable turns a line of the one file this is packed as into the file and the line it was written in
local function readable(text)
  text = tostring(text):gsub('%[string "[^"]*"%]', 'index')
  return (text:gsub('[%w%._/%-]+:(%d+)([:>])', function(n, after)
    local name, first
    for _, m in ipairs(P.lines) do if m[1] <= tonumber(n) then first, name = m[1], m[2] end end
    return name and name .. '.lua:' .. tonumber(n) - first + 1 .. after
  end))
end

-- problem writes down what went wrong and sends it to NovelCheck, at notes what the app is about to do (A.doing): trouble.lua
-- takes both over, and the sleep screen (lock.lua) has a problem of its own. failed does it with an error and gives back its
-- first line.
function A.problem(text) A.log(text) end
function A.at() end
function A.failed(err)
  local text = readable(err)
  A.problem(text:sub(1, 1500))
  return text:match('^[^\n]*')
end

-- run is pcall; on a firmware with the debug library, the error comes with the calls that led to it
local ok, trace = pcall(function() return debug.traceback end)
A.run = ok and trace and xpcall and function(fn, ...) return xpcall(fn, trace, ...) end or pcall

-- try gives fn's results, or nil when it fails: a function an older firmware doesn't have, say. Each reason is noted once.
function A.try(fn, ...)
  local ok, a, b = pcall(fn, ...)
  if ok then return a, b end
  if not A.told[a] then
    A.told[a] = true
    A.failed('not possible here: ' .. tostring(a))
  end
  return nil -- one value, as tonumber() and the like refuse none
end

-- ----- time. now() is the reader's clock; an answer it can't give counts as a clock that was never set.
function A.now()
  local ok, t = pcall(function() return A.ctx.clock:now() end)
  if not ok or type(t) ~= 'table' then t = {} end
  return { epoch = math.tointeger(t.epoch_sec) or 0, here = math.tointeger(t.local_sec) or math.tointeger(t.epoch_sec) or 0,
    hour = math.tointeger(t.hour) or 0, minute = math.tointeger(t.minute) or 0, second = math.tointeger(t.second) or 0, half = t.hour12 == true }
end

-- date is "2026-12-25" for a day counted from 1970.
function A.date(days)
  local z = days + 719468
  local era = z // 146097
  local doe = z - era * 146097
  local yoe = (doe - doe // 1460 + doe // 36524 - doe // 146096) // 365
  local doy = doe - (365 * yoe + yoe // 4 - yoe // 100)
  local mp = (5 * doy + 2) // 153
  local m = mp < 10 and mp + 3 or mp - 9
  return string.format('%04d-%02d-%02d', yoe + era * 400 + (m <= 2 and 1 or 0), m, doy - (153 * mp + 2) // 5 + 1)
end
function A.day() return A.now().here // 86400 end
function A.ms() return math.tointeger(A.try(function() return A.ctx.clock:millis() end)) or 0 end
function A.today() return A.date(A.day()) end

-- short is "Dec 24" for "2026-12-24"
local MONTHS = { 'Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec' }
function A.short(date) return (MONTHS[tonumber(date:sub(6, 7))] or '?') .. ' ' .. tonumber(date:sub(9, 10)) end

-- clock is "9:20" ("9:20 AM" when the reader's clock is set to twelve hours), or "Dec 24" for another day; at counts seconds the
-- way now().here does.
function A.clock(at)
  local s = at % 86400
  if at // 86400 == A.day() then
    local h, m = s // 3600, s % 3600 // 60
    return A.now().half and string.format('%d:%02d %s', (h + 11) % 12 + 1, m, h < 12 and 'AM' or 'PM') or string.format('%d:%02d', h, m)
  end
  return A.short(A.date(at // 86400))
end

-- ----- screens: a table with draw(self); it may have open(self), again(self) for coming back to it, close(self), and the page
-- shown (at) of so many (pages), which draw sets
function A.redraw() pcall(function() A.ctx:invalidate() end) end
function A.top() return A.stack[#A.stack] end
function A.after(ms, fn)
  return A.ctx:after(ms, function(c)
    A.ctx = c or A.ctx
    A.guard(fn)
  end)
end

-- wrong is for an error: it is noted, and the screen stays; only one that can't be drawn gives way to a page (main.lua)
function A.wrong(err)
  local why = A.failed(err)
  if A.stack[1] then A.say('Something went wrong. NovelCheck gets a note about it.') else A.broken = why end
end

-- guard runs fn and takes care of an error in it. The reader closes an app that keeps it waiting for long, so slow work is
-- logged as well.
local inside = 0
function A.guard(fn, ...)
  local began = inside == 0 and A.ms()
  inside = inside + 1
  local ok, a = A.run(fn, ...)
  inside = inside - 1
  if began and A.ms() - began > 800 then A.log('slow: ' .. A.ms() - began .. ' ms, ' .. (A.doing or 'nothing noted')) end
  if ok then return a end
  A.wrong(a)
end

function A.go(s)
  A.note = nil
  A.stack[#A.stack + 1] = s
  A.at('the screen ' .. (s.title or '?'))
  if s.open then s:open() end
  A.redraw()
end
local function drop()
  local s = table.remove(A.stack)
  if s and s.close then s:close() end
end
-- swap replaces the screen on top (a book's page drawn again, a question that was answered)
function A.swap(s)
  drop()
  A.go(s)
end
function A.root(s)
  while A.stack[1] do drop() end
  A.go(s)
end
function A.back()
  if #A.stack < 2 then return false end
  drop()
  A.note = nil
  local t = A.top()
  if t.again then t:again() end
  A.redraw()
  return true
end

-- turn goes a page on or back; back on the first page leaves the screen when a finger did it (orback)
function A.turn(by, orback)
  local s = A.top()
  local to = (s.at or 1) + by
  if to >= 1 and to <= (s.pages or 1) then
    s.at = to
    A.redraw()
  elseif orback and to < 1 then
    A.back()
  end
end

-- say puts a message above the tabs; it stays until the next tap.
function A.say(text)
  A.note = text
  A.redraw()
end

-- typed opens the reader's keyboard; fn gets what was written
function A.typed(title, text, fn, secret)
  local _, err = A.try(function()
    return A.ctx.input:text({ title = title, text = text or '', max_bytes = 200, secret = secret or nil }, function(c, s)
      A.ctx = c or A.ctx
      if type(s) == 'string' then A.guard(fn, secret and s or s:match('^%s*(.-)%s*$')) end
      A.redraw()
    end)
  end)
  if err then
    A.problem('the keyboard did not open: ' .. tostring(err))
    A.say("The device's keyboard did not open (" .. tostring(err) .. ').')
  end
end

function A.count(n, one, many) return n .. ' ' .. (n == 1 and one or many or one .. 's') end

return A
