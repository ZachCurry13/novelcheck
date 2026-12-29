-- A stand-in for the reader's firmware, as strict as the public notes on it: one request at a time, a minute for it at most,
-- 128 KB answers in memory, 64 KB reads, plain file names, no os or io for the app. Its card is slow and it closes an app that
-- keeps it waiting (Reader:call). It runs the app against a NovelCheck server on this computer.
-- It can't show what the real firmware does where nobody has written that down.
local json = require('json')
local Canvas = require('canvas')
local Reader = {}
Reader.__index = Reader
require('lockscreen')(Reader)

local function sh(s) return "'" .. s:gsub("'", "'\\''") .. "'" end
local function slurp(path)
  local f = io.open(path, 'rb')
  if not f then return nil end
  local s = f:read('a')
  f:close()
  return s
end
local function spit(path, s, mode)
  local f = io.open(path, mode or 'wb')
  if not f then return nil, 'io_error' end
  f:write(s)
  f:close()
  return true
end

-- files makes the calls of a storage folder of reader r; ok says which names it takes. How long each call takes is a guess from
-- a real reader's log: asking whether each of 57 files is there took about a second.
local function files(r, dir, ok, free)
  local F = { path = dir }
  local function takes(ms) r.ms = r.ms + ms end
  local function at(name) return type(name) == 'string' and ok(name) and dir .. '/' .. name or nil end
  function F:exists(name)
    takes(18)
    return at(name) and slurp(at(name)) ~= nil or false
  end
  function F:read(name, off, len)
    assert((len or 0) <= 65536, 'a read of more than 64 KB')
    local f = at(name) and io.open(at(name), 'rb')
    if not f then return nil, 'not_found' end
    f:seek('set', off or 0)
    local s = f:read(off and (len or 65536) or 'a') or ''
    f:close()
    takes(8 + #s // 2048)
    return s
  end
  function F:size(name)
    local f = at(name) and io.open(at(name), 'rb')
    if not f then return nil, 'not_found' end
    local n = f:seek('end')
    f:close()
    return n
  end
  local function put(mode)
    return function(_, name, s)
      assert(type(s) == 'string' and #s <= 262144, 'a write of more than 256 KB, or not a string')
      if free == false then return nil, 'not_supported' end
      if not at(name) then return nil, 'invalid_argument' end
      takes(45 + #s // 512)
      if name:find('/') then os.execute('mkdir -p ' .. sh((at(name):gsub('/[^/]*$', '')))) end
      return spit(at(name), s, mode)
    end
  end
  F.write, F.append = put('wb'), put('ab')
  function F:remove(name)
    takes(30)
    return at(name) and os.remove(at(name)) and true or nil, 'not_found'
  end
  function F:list(sub)
    local out = {}
    local p = io.popen('find ' .. sh(dir .. (sub and '/' .. sub or '')) .. " -mindepth 1 -maxdepth 1 -printf '%y %s %f\\n' | sort -k3")
    for l in p:lines() do
      local kind, size, name = l:match('^(%a) (%d+) (.*)$')
      out[#out + 1] = { name = name, size = tonumber(size), dir = kind == 'd' }
    end
    p:close()
    takes(30 + 2 * #out)
    return out
  end
  function F:usage() return { max_bytes = 134217728, max_files = 512 } end
  return F
end
local function plain(name) return #name <= 64 and name:match('^[a-z0-9_-][a-z0-9._-]*$') and not name:match('%.$') end
local function free(name)
  for part in name:gmatch('[^/]+') do if #part > 128 or part:find('[%c\\:*?"<>|~]') or part:match('^%.') or part:match('[. ]$') then return false end end
  return not name:match('^/')
end
local FOLDERS = { 'Pushed Books', 'Downloads', 'Documents', 'Public', 'Pictures', 'Music', 'Pushed Images', 'Pushed Fonts', 'Fonts' }

-- new starts a reader: dir is its card and memory, books its own data ({current, stats, recent, library, days})
function Reader.new(dir, books)
  local r = setmetatable({ dir = dir, books = books, timers = {}, ms = 0, typed = {}, opened = {}, inbox = {}, later = 0, n = 0, home = false, asked = {}, wrong = {} }, Reader)
  os.execute('mkdir -p ' .. sh(dir .. '/storage') .. ' ' .. sh(dir .. '/files'))
  for _, f in ipairs(FOLDERS) do os.execute('mkdir -p ' .. sh(dir .. '/card/' .. f)) end
  return r
end

-- call runs one of the app's functions, as a step in which the reader can do nothing else. A real one closes an app whose step
-- takes too long. How long that is nobody has written down: 2.7 seconds went well, and writing the list of waiting books once
-- for each of fifty did not. The app is held to less (it logs a step of more than 800 ms as slow, too), its sleep screen to two
-- seconds, which it often took.
function Reader:call(what, fn, ...)
  local began = self.ms
  local back = fn(...)
  local took = self.ms - began
  if took > (self.ctx.lock and 2000 or 800) then self.wrong[#self.wrong + 1] = what .. ' took ' .. took .. ' ms (' .. tostring(self.asked[#self.asked]) .. ')' end
  if took > 3000 then error('the reader closes the app: ' .. what .. ' took ' .. took .. ' ms', 0) end
  return back
end

-- request does what the firmware's network call does, with curl
function Reader:request(o, fn)
  local why = (math.type(o.timeout_ms or 20000) ~= 'integer' or (o.timeout_ms or 20000) < 1000 or (o.timeout_ms or 20000) > 60000) and 'timeout_ms'
    or (o.method or 'GET') == 'GET' and o.body and 'a body with GET' or #o.url > 1024 and 'a long address' or o.body and #o.body > 65536 and 'a body over 64 KB'
  if why then -- a mistake in the app, which may try again another way and hide it
    self.wrong[#self.wrong + 1] = 'the reader refuses ' .. o.url:match('^[^?]*') .. ': ' .. why
    return nil, 'invalid_argument'
  end
  if self.job or self.hung then return nil, 'busy' end
  local function answer(res) return self:call('an answer', fn, self.ctx, res) end
  assert(o.url:match('^https?://[%w%-._:]+/[%w%-._~:/?#%[%]@!$&\'()*+,;=%%]*$'), 'not an address: ' .. o.url)
  self.asked[#self.asked + 1] = o.method .. ' ' .. o.url:match('^[^?]*')
  if o.method ~= 'GET' and o.method ~= 'POST' or self.mute and o.url:find(self.mute) then -- one firmware never answers these
    self.hung = true
    return { cancel = function() self.hung = nil end }
  end
  self.job = function()
    local tmp, cfg = self.dir .. '/net', {}
    local function set(k, v) cfg[#cfg + 1] = k .. ' = "' .. tostring(v):gsub('[\\"]', '\\%0') .. '"' end
    set('url', o.url)
    set('request', o.method or 'GET')
    set('max-time', (o.timeout_ms or 20000) // 1000)
    set('output', tmp .. '.body')
    set('dump-header', tmp .. '.head')
    for k, v in pairs(o.headers or {}) do set('header', k .. ': ' .. v) end
    if o.body then
      spit(tmp .. '.send', o.body)
      set('data-binary', '@' .. tmp .. '.send')
    end
    spit(tmp .. '.cfg', table.concat(cfg, '\n'))
    os.remove(tmp .. '.body')
    if self.refuse and o.url:find(self.refuse) then return answer({ ok = true, status = 404, headers = {}, body = '404 page not found' }) end
    if self.dead and o.url:find(self.dead, 1, true) or self.offline or not os.execute('curl -s -K ' .. sh(tmp .. '.cfg')) then return answer({ ok = false, err = 'connect_failed' }) end
    local res, body = { ok = true, headers = {} }, slurp(tmp .. '.body') or ''
    for l in (slurp(tmp .. '.head') or ''):gmatch('[^\r\n]+') do
      res.status = tonumber(l:match('^HTTP/%S+ (%d+)')) or res.status
      local k, v = l:match('^([^:]+): (.*)$')
      if k then res.headers[k:lower()] = v end
    end
    local ms = 100 + #body // (self.speed or 500) -- bytes for each millisecond
    self.ms = self.ms + math.min(ms, o.timeout_ms or 20000)
    if ms > (o.timeout_ms or 20000) then
      res.ok, res.err = false, 'timeout' -- the rest of it did not come in time
      if self.clings and o.save then self.clings = o.save.name end -- once a real one could not save after that
    elseif o.save and o.save.name == self.clings then res.err = 'io_error'
    elseif o.save and res.status < 300 then
      if #body > 8388608 then res.err = 'limit_exceeded' else
        spit(self.dir .. '/files/' .. o.save.name, body)
        res.saved = true
      end
    elseif #body > 131072 then res.err = 'limit_exceeded'
    else res.body = body end
    answer(res)
  end
  return { cancel = function() self.job = nil end }
end

function Reader:context()
  local r, ctx, fonts = self, {}, {}
  self.ctx = ctx
  for name, f in pairs(Canvas.FONTS) do fonts[name] = { name = name, line_height = f[2], measure = function(_, s) return Canvas.width(s, name) end } end
  local function look() r.ms = r.ms + 300 end -- each of the reader's own lists takes about that long
  local function list(k) return function()
    if k ~= 'current' then look() end
    return r.books[k]
  end end
  local function digest(tool) return function(_, s)
    spit(r.dir .. '/sum', s)
    local p = io.popen(tool .. ' ' .. sh(r.dir .. '/sum'))
    local hex = p:read('a'):match('^%x+')
    p:close()
    return (hex:gsub('%x%x', function(h) return string.char(tonumber(h, 16)) end))
  end end
  ctx.fonts, ctx.json, ctx.api = fonts, json, { major = 2, minor = 43 }
  ctx.storage, ctx.files = files(r, r.dir .. '/storage', plain), files(r, r.dir .. '/files', plain)
  function ctx.files:folder(name) for _, f in ipairs(FOLDERS) do if f == name then return files(r, r.dir .. '/card/' .. name, free, not name:match('^Pushed ') and name ~= 'Fonts') end end return nil, 'invalid_argument' end
  ctx.net = { request = function(_, o, fn) return r:request(o, fn) end, keep_wifi = function(_, ms) assert(math.type(ms) == 'integer') end }
  ctx.clock = { millis = function() return r.ms end, now = function()
    local t = os.time() + r.later
    local d = os.date('!*t', t)
    return { epoch_sec = t, local_sec = t, hour = d.hour, minute = d.min, second = d.sec, year = d.year, month = d.month, day = d.day, valid = true, hour12 = not r.long }
  end }
  ctx.hash, ctx.hex = { md5 = digest('md5sum') }, { encode = function(_, s) return (s:gsub('.', function(c) return ('%02x'):format(c:byte()) end)) end }
  ctx.device = { firmware = '26122502', model = 'XTEINK X4 Pro', battery = function() return { percent = 84, charging = false } end, display = function() return { dark = false } end }
  ctx.budget, ctx.gc = { extend = function() return true end }, { collect = function() collectgarbage() end, count = function() return collectgarbage('count') end }
  ctx.input = { text = function(_, o, fn)
    assert(#o.title <= 64 and type(o.text) == 'string' and o.max_bytes >= 1 and o.max_bytes <= 256, 'the keyboard refuses this')
    local answer = table.remove(r.typed, 1)
    if answer then ctx:after(1, function() fn(ctx, answer) end) end
    return true
  end }
  -- decode reads a JPEG and makes it no larger than asked for. How long that takes is a guess from the same log.
  local function decode(s, o)
    assert(s:sub(1, 3) == '\xFF\xD8\xFF', 'only JPEG is safe')
    local at, w, h = 3, nil, nil
    while not w do -- the part that names the size
      local kind, long = string.unpack('>xBI2', s, at)
      if kind >= 0xC0 and kind <= 0xC3 then h, w = string.unpack('>I2I2', s, at + 5) end
      at = at + 2 + long
    end
    r.ms = r.ms + w * h // 2000
    local k = math.min(1, o.max_w / w, o.max_h / h)
    w, h = math.floor(w * k), math.floor(h * k)
    spit(r.dir .. '/pic', s)
    local p = io.popen('base64 -w0 ' .. sh(r.dir .. '/pic'))
    local img = { width = w, height = h, data = p:read('a') }
    p:close()
    function img:release() self.data = nil end
    return img
  end
  ctx.image = { decode = function(_, s, o) return decode(s, o) end }
  ctx.reader = { current = list('current'), books = list('recent'), all_books = list('stats'),
    cover = function(_, _, o) -- the one inside the book, at the size asked for; the reader's own small one is missing
      if o and o.source == 'epub' and r.books.cover then
        r.ms = r.ms + 800 -- it takes the book apart for it
        return decode(r.books.cover, o)
      end
      return nil, 'not_found'
    end,
    library = function(_, o) -- a real one took no sorting and twenty books at a time; whether it knows offset is not known (r.stuck)
      look()
      if o.sort or o.limit > 20 then return nil, 'invalid_argument' end
      local all, page = {}, {}
      for _, b in ipairs(r.books.library) do if not o.status or (o.status == 'unread') == (b.percent == 0) then all[#all + 1] = b end end
      for i = 1, o.limit do page[i] = all[(r.stuck and 0 or o.offset or 0) + i] end
      return { books = page, total = #all }
    end,
    book_days = function(_, from, to)
      look()
      local out = {}
      for _, d in ipairs(r.books.days or {}) do if d.date >= from and d.date <= to then out[#out + 1] = d end end
      return out
    end, days = function() return {} end }
  -- opens says whether the firmware opens a file by its name: one in the app's own folder, or (shares) in a shared one as well; an
  -- app file only as some versions do (not plain)
  local function opens(o)
    if o.name:match('%.xtapp$') then return not r.plain end
    local f = not o.folder and ctx.files or r.shares and files(r, r.dir .. '/card/' .. o.folder, free)
    return f and (o.name:match('%.epub$') or o.name:match('%.txt$')) and f:exists(o.name) or false
  end
  ctx.system = { is_home = function() return r.home end, can_open = function(_, what, o) return what ~= 'file' or not o or opens(o) end, clear_home = function() r.home = false return true end,
    set_home = function(_, fn) r.home = true ctx:after(1, function() fn(ctx, true) end) return true end,
    open = function(_, what, o)
      if what ~= 'file' and what ~= 'book' then r.opened[#r.opened + 1] = what return end -- a page of its own: it says nothing when it works
      if what == 'file' then
        if not opens(o) then return nil, 'not_found' end
        r.opened[#r.opened + 1] = o.name
        return
      end
      for _, b in ipairs(r.books.library) do if b.id == o.id then r.opened[#r.opened + 1] = b.title return true end end
      return nil, 'not_found'
    end }
  function ctx:invalidate() r.dirty = true end
  function ctx:after(ms, fn)
    r.n = r.n + 1
    r.timers[#r.timers + 1] = { at = r.ms + ms, n = r.n, fn = fn }
    return { cancel = function() end }
  end
  self:sleeping(ctx)
  return ctx
end

-- start runs the app from the beginning, as after leaving it.
function Reader:start(source) self:run(source, '@index.lua') end

-- run gives a file only what the firmware gives it; less takes away some more.
function Reader:run(source, name, less)
  self.timers, self.job, self.hung = {}, nil, nil
  local env = { math = math, string = string, table = table, utf8 = utf8, coroutine = coroutine }
  for _, k in ipairs({ 'assert', 'error', 'ipairs', 'next', 'pairs', 'pcall', 'select', 'setmetatable', 'getmetatable', 'tonumber', 'tostring', 'type', 'rawget', 'rawset' }) do env[k] = _G[k] end
  for _, k in ipairs(self.with or {}) do env[k] = _G[k] end -- what only some firmware may give an app
  assert(load(source, name, 't', env))()
  self.app = env
  local ctx = self:context()
  if less then less(ctx) end
  if self.twist then self.twist(ctx) end
  self:call('the start', env.on_load, ctx)
end
function Reader:leave() self.app.on_leave(self.ctx) end

-- idle lets everything that waits happen: requests first, then timers by their time
function Reader:idle(most)
  for _ = 1, most or 20000 do
    if self.job then
      local job = self.job
      self.job = nil
      job()
    elseif #self.timers > 0 then
      table.sort(self.timers, function(a, b) if a.at ~= b.at then return a.at < b.at end return a.n < b.n end)
      local t = table.remove(self.timers, 1)
      self.ms = math.max(self.ms, t.at)
      self:call('a step', t.fn, self.ctx)
    else return end
  end
  if not most then error('the app never comes to rest') end
end

return Reader
