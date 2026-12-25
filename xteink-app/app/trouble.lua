-- Problems. Whatever goes wrong is written down at once in the app's own storage, with what the app was doing, and goes to the
-- NovelCheck this reader belongs to by itself: right away with a connection, else at the next start or sync. A problem is told
-- in full once and only counted after that, until a newer version runs. The sign-in is in none of it.
local A = require('app')
local C = require('conf')
local J = require('job')
local N = require('net')
local P = require('package')
local T = { list = {} }
local doing, crashes, open, most = nil, 0, nil, 0
local noting, waiting, resting, sent = false, false, false, nil

-- readable turns a line of the one file this app is packed as into the file and the line it was written in
local function readable(text)
  text = tostring(text):gsub('%[string "[^"]*"%]', 'index')
  return (text:gsub('[%w%._/%-]+:(%d+)([:>])', function(n, after)
    local name, first
    for _, m in ipairs(P.lines) do if m[1] <= tonumber(n) then first, name = m[1], m[2] end end
    return name and name .. '.lua:' .. tonumber(n) - first + 1 .. after
  end))
end

-- memory is what the app uses now, in the firmware's own measure; most is the highest seen since it opened
local function memory()
  local n = math.floor(tonumber(A.try(function() return A.ctx.gc:count() end)) or 0)
  most = math.max(most, n)
  return n
end
local function keep() C.write('log.json', { lines = A.lines, doing = doing, crashes = crashes, open = open }) end
local function save() C.write('problems.json', { version = A.version, list = T.list }) end

-- fresh says whether there is a problem NovelCheck has not heard of
function T.fresh()
  for _, p in ipairs(T.list) do if not p.told then return true end end
  return false
end

-- soon sends it, three seconds later. After one it waits ten minutes for the next; the sync takes along what is left.
local function soon()
  if waiting or not T.fresh() then return end
  waiting = true
  A.after(3000, function()
    waiting = false
    local now, S = A.now().epoch, require('sync')
    if not T.fresh() or not C.signed() or S.busy or N.offline or sent and now >= sent and now - sent < 600 then return end
    sent = now
    J.go(function() S.sendlog('a problem') end)
  end)
end

function A.problem(text)
  A.log(text:match('^[^\n]*'))
  if noting then return end -- writing down a problem had one of its own
  noting = true
  pcall(function()
    A.try(function() A.ctx.gc:collect() end)
    local p, s, t = nil, A.top(), A.now()
    for _, q in ipairs(T.list) do if q.text == text then p = q end end
    if not p then
      if #T.list >= 20 then return end
      p = { text = text, new = 0 }
      T.list[#T.list + 1] = p
    end
    p.new, p.at = p.new + 1, string.format('%s %02d:%02d', A.today(), t.hour, t.minute)
    p.screen, p.doing, p.memory = s and s.title or 'none', doing or 'nothing', memory()
    save()
    keep()
  end)
  noting = false
  soon()
end
function A.failed(err)
  local text = readable(err)
  A.problem(text:sub(1, 1500))
  return text:match('^[^\n]*')
end

-- at notes on the card what the app is about to do. When the reader closes it in the middle (out of memory, too slow), the next
-- start can say what that was. After three quiet seconds the app is doing nothing. Until the first screen is drawn it stays at
-- "opening", as every write makes someone wait.
local function rest()
  if require('sync').busy or require('down').now or not N.quiet() then return A.after(3000, rest) end
  resting = false
  memory()
  A.at(nil)
end
function A.at(what)
  if what == doing then return end
  doing = what
  if not what then crashes = 0 end
  if A.drawn or what == 'opening' then keep() end
  if what and not resting then
    resting = true
    A.after(3000, rest)
  end
end

-- load takes over what the last visit left: its log, what NovelCheck hasn't heard, and whether it ended in the middle of
-- something. Twice in a row, it gives the reason to stop and say so before the same thing happens again.
function T.load()
  local was, p = C.read('log.json') or {}, C.read('problems.json') or {}
  for _, q in ipairs(p.list or {}) do
    if p.version == A.version then T.list[#T.list + 1] = q
    elseif not q.told then
      q.text = q.text .. ' (in version ' .. tostring(p.version) .. ')'
      T.list[#T.list + 1] = q
    end
  end
  A.lines, doing, open = was.lines or {}, was.doing, true
  if doing then
    crashes = (tonumber(was.crashes) or 0) + 1
    A.problem('the app was closed in the middle of: ' .. doing)
  elseif was.open then A.log('the last visit had no end: asleep or switched off?') end
  A.log('open, version ' .. A.version)
  local why = crashes > 1 and 'NovelCheck was closed ' .. crashes .. ' times in a row, in the middle of: ' .. tostring(doing) or nil
  A.at('opening')
  soon()
  return why
end
function T.close()
  doing, crashes, open = nil, 0, nil
  keep()
end

-- text is what NovelCheck hasn't heard yet, and a function to call once it has
function T.text()
  local out, was = {}, {}
  for _, p in ipairs(T.list) do
    if p.new > 0 then
      was[p] = p.new
      out[#out + 1] = (p.told and 'Again: ' or 'Problem: ') .. p.text .. '\n  ' .. A.count(p.new, 'time') .. ', last at ' .. p.at .. '; screen: ' .. p.screen .. '; doing: ' .. p.doing .. '; memory: ' .. p.memory
    end
  end
  return table.concat(out, '\n'), function()
    for p, n in pairs(was) do p.new, p.told = p.new - n, true end
    if next(was) then save() end
  end
end

-- about says what this runs on
function T.about()
  local function get(fn) return tostring(A.try(fn) or '?') end
  return 'App ' .. A.version .. ', ' .. get(function() return A.ctx.device.model end) .. ', firmware ' .. get(function() return A.ctx.device.firmware end) ..
    ', API ' .. get(function() return A.ctx.api.major .. '.' .. A.ctx.api.minor end) .. ', memory ' .. memory() .. ' now and ' .. most .. ' at most, battery ' ..
    get(function() return A.ctx.device:battery().percent end) .. '%'
end

return T
