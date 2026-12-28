-- Talking to NovelCheck. The reader allows one request at a time, so they wait in a line; what someone tapped goes first.
-- At home the app uses the home address an admin set on the server (faster, and it needs no internet): a knock says whether
-- it answers, and that is remembered for ten minutes. The first request goes to the main address, as a short knock would fail
-- while Wi-Fi is still waking up.
local A = require('app')
local C = require('conf')
local N = { offline = false }
local line, busy, home = {}, false, { ok = false, at = nil, awake = false }

local function fresh() return home.at ~= nil and A.now().epoch - home.at < 600 end
local function base()
  if (C.v.home or '') ~= '' and home.ok and fresh() then return C.v.home, true end
  return C.v.server or '', false
end
local function knock_due() return (C.v.home or '') ~= '' and home.awake and not fresh() end

-- A request the reader can't make may never be answered (every method but GET and POST, on one firmware), and all the others
-- wait behind it: watch gives it up some seconds after its own time limit.
local pump
local open, watching = nil, false
local function watch()
  watching = open ~= nil
  if not open then return end
  open.left = open.left - 5
  if open.left <= 0 then
    local o = open
    A.try(function() o.job:cancel() end)
    A.problem(o.name .. ': the reader never answered')
    o.fn({ err = 'given up' })
  end
  if open then A.after(5000, watch) else watching = false end
end

-- send makes a request; fn(answer) follows once, with status 0 when nothing came back
local function send(opts, fn, tries)
  local mine, err = { left = opts.timeout_ms // 1000 + 10, name = opts.method .. ' ' .. opts.url:match('^%a+://[^/]+([^?]*)') }, nil
  function mine.fn(r)
    if mine.over then return end
    mine.over, open = true, nil
    fn(type(r) == 'table' and r or {})
  end
  mine.job, err = A.try(function()
    return A.ctx.net:request(opts, function(c, r)
      A.ctx = c or A.ctx
      A.guard(mine.fn, r)
    end)
  end)
  if mine.over then return end
  if mine.job then
    open = mine
    if not watching then
      watching = true
      A.after(5000, watch)
    end
  elseif err == 'busy' and (tries or 0) < 120 then A.after(250, function() send(opts, fn, (tries or 0) + 1) end)
  else mine.fn({ err = err or 'no network' }) end
end

-- whole reads a long answer back from the file it was saved in (an answer kept in memory may have 128 KB at most)
local BIG = 'answer.tmp'
local function whole()
  local parts, off = {}, 0
  while true do
    local s = A.try(function() return A.ctx.files:read(BIG, off, 65536) end) or ''
    parts[#parts + 1] = s
    off = off + #s
    if #s < 65536 then break end
  end
  A.try(function() A.ctx.files:remove(BIG) end)
  return table.concat(parts)
end

-- these answers are normal: not signed in, not allowed, nothing there, something in the way, asked too often
local NORMAL = { [401] = true, [403] = true, [404] = true, [409] = true, [429] = true }

local function finish(o, r)
  busy = false
  local status, name = math.tointeger(r.status) or 0, (o.method or 'GET') .. ' ' .. o.path:match('^[^?]*')
  local took = A.ms() - o.began
  if took > 10000 then A.log(name .. ' took ' .. took // 1000 .. ' s') end
  if status == 0 then
    if o.at_home then -- the home address went away: this request goes to the main one
      home.ok = false
      table.insert(line, 1, o)
      return pump()
    end
    if not o.again and not o.base and not N.offline and r.err ~= 'given up' then
      o.again = true
      if (C.v.home or '') ~= '' then -- the internet may be down while the home address answers
        home.at, home.awake = nil, true
        table.insert(line, 1, o)
        return pump()
      elseif (o.method or 'GET') == 'GET' then -- Wi-Fi often needs a moment after the reader wakes
        table.insert(line, 1, o)
        return A.after(2500, pump)
      end
    end
    A.log(name .. ': no answer (' .. tostring(r.err) .. ')')
  end
  N.offline, home.awake = status == 0, status > 0
  if N.offline then home.at = nil end -- a knock without a network says nothing
  if o.big and r.saved then r.body = whole() end
  local data = not o.save and C.decode(r.body) or nil
  if o.big then -- the text of a long list is no longer needed, and the app has about 1 MB for everything
    r.body = nil
    A.try(function() A.ctx.gc:collect() end)
  end
  local cut, err = status > 0 and r.err and r.err ~= 'limit_exceeded', nil -- a slow connection: the rest did not come in time
  if cut and not (data or o.save or o.raw or o.cut) and (o.method or 'GET') == 'GET' then
    o.cut, o.timeout = true, 45000
    table.insert(line, 1, o)
    return pump()
  end
  if status == 0 then err = "Can't reach NovelCheck. Is Wi-Fi on?"
  elseif status >= 400 then
    err = data and data.message or 'NovelCheck answered ' .. status .. '.'
    if not NORMAL[status] then A.problem(name .. ' -> ' .. status .. ' ' .. err) elseif status ~= 404 then A.log(name .. ' -> ' .. status .. ' ' .. err) end
  elseif o.save and not r.saved then err = 'The reader could not save the file (' .. tostring(r.err) .. ').'
  elseif not o.save and not o.raw and not data then
    err = cut and 'The connection is too slow just now.' or 'NovelCheck sent something unexpected.'
    (cut and A.log or A.problem)(name .. ': an answer that is not a list (' .. tostring(r.err or #tostring(r.body or '')) .. ')')
  end
  if o.done then A.guard(o.done, not err and (data or r) or nil, err, status, r) end
  while N.offline and line[1] do -- one request without an answer is enough: the ones behind it don't each wait for theirs
    local w = table.remove(line, 1)
    if w.done then A.guard(w.done, nil, err, 0, {}) end
  end
  pump()
end

function pump()
  if busy or #line == 0 then return end
  busy = true
  if knock_due() then
    home.at = A.now().epoch
    return send({ url = C.v.home .. '/healthz', method = 'GET', timeout_ms = 2500 }, function(r)
      home.ok = r.status == 200 and type(r.body) == 'string' and r.body:sub(1, 2) == 'ok'
      busy = false
      pump()
    end)
  end
  local o = table.remove(line, 1)
  local b, at_home = base()
  o.at_home = at_home
  local headers = { ['x-auth-user'] = C.v.user, ['x-auth-key'] = C.v.key, ['Accept'] = 'application/json' }
  for k, v in pairs(o.headers or {}) do headers[k] = v end
  local body = o.body
  if type(body) == 'table' then
    body = A.ctx.json:encode(body)
    headers['Content-Type'] = 'application/json'
  end
  A.try(function() A.ctx.budget:extend() end)
  A.try(function() A.ctx.net:keep_wifi(60000) end) -- waking Wi-Fi takes seconds, and more requests usually follow
  local save = o.save or o.big and { to = 'files', name = BIG } or nil
  o.began = A.ms()
  A.at((o.method or 'GET') .. ' ' .. o.path:match('^[^?]*'))
  -- the second try of a request is a short one, but not of a download: a large part of a book needs its time
  local limit = (N.offline or o.again) and not (o.save or o.cut) and 12000 or o.timeout or 20000
  send({ url = (o.base or b) .. o.path, method = o.method or 'GET', headers = headers, body = body, save = save, timeout_ms = limit },
    function(r) finish(o, r) end)
end

-- call queues a request: {path, method, body (a table goes as JSON), headers, save, big (a long list), raw, timeout, first,
-- done(data, err, status, answer)}
function N.call(o)
  if o.first then table.insert(line, 1, o) else line[#line + 1] = o end
  pump()
end
function N.get(path, done, first) N.call({ path = path, done = done, first = first }) end
function N.post(path, body, done, first) N.call({ method = 'POST', path = path, body = body, done = done, first = first }) end
function N.enc(s) return (tostring(s or ''):gsub('[^%w%-_%.~]', function(c) return string.format('%%%02X', c:byte()) end)) end
function N.dev() return 'device=' .. N.enc(C.v.device) end
function N.quiet() return not busy and #line == 0 end

return N
