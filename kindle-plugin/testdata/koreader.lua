-- Stand-ins for what the plugin uses of KOReader: widgets that know their size and their words, a clock and files that are only made
-- up. dofile(this)(json.lua) puts them where require finds them, and gives back K: what a test can look at and change.
local W, H = 600, 800
return function(J)
  local K = { files = {}, shown = {}, wifi = true, wanted_wifi = 0, read = {}, history = {}, today = {}, opened = nil }

  -- ----- the clock: it only moves when a test lets time pass
  local real_time, real_date, waiting = os.time, os.date, {}
  K.now = real_time({ year = 2026, month = 12, day = 29, hour = 20, min = 10, sec = 0 })
  os.time = function(t) return t and real_time(t) or K.now end -- luacheck: ignore
  os.date = function(how, at) return real_date(how or '%c', at or K.now) end -- luacheck: ignore
  function K.pass(seconds)
    local till, turns = K.now + seconds, 0
    while true do
      local first
      for i, w in ipairs(waiting) do if w.at <= till and (not first or w.at < waiting[first].at) then first = i end end
      if not first then break end
      local w = table.remove(waiting, first)
      K.now, turns = math.max(K.now, w.at), turns + 1
      assert(turns < 500, 'it never rests')
      w.fn()
    end
    K.now = till
  end

  function K.stop() for i = #waiting, 1, -1 do waiting[i] = nil end end -- KOReader ends: nothing that waits is done any more

  -- ----- files
  local folders = { ['/books'] = true, ['/books/NovelCheck'] = true, ['/ko'] = true }
  local open = io.open
  io.open = function(path, mode) -- luacheck: ignore
    if path:sub(1, 1) ~= '/' or path:find('^/home') or path:find('^/tmp') then return open(path, mode) end
    if mode and mode:find('w') then return { write = function(_, t) K.files[path] = (K.files[path] or '') .. t end, close = function() end } end
    local text = K.files[path]
    return text and { read = function() return text end, close = function() end }
  end
  os.rename = function(a, b) K.files[b], K.files[a] = K.files[a], nil return true end -- luacheck: ignore
  os.remove = function(a) K.files[a] = nil return true end -- luacheck: ignore
  local lfs = { mkdir = function(path) folders[path] = true end, dir = function() return function() end end }
  function lfs.attributes(path, what)
    local a = { mode = K.files[path] and 'file' or folders[path] and 'directory' or nil, modification = K.now, size = 1 }
    if not a.mode then return nil end
    return what and a[what] or a
  end

  -- ----- widgets
  local Widget = {}
  function Widget:extend(o) return setmetatable(o or {}, { __index = self }) end
  function Widget:new(o)
    o = self:extend(o)
    if o._init then o:_init() end
    if o.init then o:init() end
    return o
  end
  function Widget:getSize() return self.dimen end
  function Widget:free() end
  local function long(text, size) return math.floor(select(2, text:gsub('[^\128-\191]', '')) * size * 0.55) end
  local function group(across)
    return Widget:extend{ getSize = function(self)
      local s = { w = 0, h = 0 }
      for _, piece in ipairs(self) do
        local p = piece:getSize()
        s.w, s.h = across and s.w + p.w or math.max(s.w, p.w), across and math.max(s.h, p.h) or s.h + p.h
      end
      return s
    end }
  end
  local Text = Widget:extend{ setText = function(self, text) self.text = text end }
  function Text:isTruncated() return self.max_width ~= nil and long(self.text, self.face.size) > self.max_width end
  function Text:getSize() return { w = math.min(long(self.text, self.face.size), self.max_width or 1 / 0), h = math.floor(self.face.size * 1.36) } end
  local Para = Widget:extend{}
  function Para:getAllLineCount()
    local n = 0
    for part in (self.text .. '\n'):gmatch('(.-)\n') do n = n + math.max(1, math.ceil(long(part, self.face.size) / self.width)) end
    return n
  end
  function Para:getSize()
    local line, n = math.floor(1.3 * self.face.size + 0.5), self:getAllLineCount() - (self.virtual_line_num or 1) + 1
    if self.height then n = math.min(n, math.floor(self.height / line)) end
    return { w = self.width, h = n * line, lines = n }
  end
  local Button = Widget:extend{ text_font_size = 20, padding_h = 0, padding_v = 0 }
  function Button:getSize() return { w = self.width or long(self.text, self.text_font_size) + 2 * self.padding_h, h = math.floor(self.text_font_size * 1.36) + 2 * self.padding_v } end
  local Frame = Widget:extend{ bordersize = 0, padding = 0 }
  function Frame:getSize()
    local s = self[1]:getSize()
    return { w = self.width or s.w + (self.padding_left or self.padding) + (self.padding_right or self.padding) + 2 * self.bordersize,
      h = self.height or s.h + 2 * self.padding + 2 * self.bordersize }
  end
  local Picture = Widget:extend{ getSize = function(self) return { w = self.width, h = self.height } end }
  local Focus = Widget:extend{ _init = function(self) self.key_events, self.ges_events, self.selected = {}, {}, { x = 1, y = 1 } end, moveFocusTo = function() end, FOCUS_ONLY_ON_NT = 1, NOT_UNFOCUS = 2 }
  local function asked(kind) return Widget:extend{ kind = kind, onShowKeyboard = function() end, getInputText = function(self) return self.input end } end

  local settings = {}
  local function store(name)
    local kept = settings[name] or {}
    settings[name] = kept
    return { readSetting = function(_, k) return kept[k] end, saveSetting = function(self, k, v) kept[k] = v return self end, delSetting = function(_, k) kept[k] = nil end, flush = function() end }
  end
  K.settings = store('/ko/settings/novelcheck.lua')
  local function plain(v, null) -- KOReader's reader gives null as a function, or leaves it out when it is asked to be simple
    if type(v) ~= 'table' then return v end
    local out = {}
    for k, x in pairs(v) do if x ~= J.null then out[k] = plain(x, null) else out[k] = null end end
    return out
  end
  local json = { encode = function(v) return J:encode(v) end, decode = setmetatable({ simple = {} }, { __call = function(self, text, how)
    local v = J:decode(text)
    if v == nil then error('not JSON') end
    return plain(v, how ~= self.simple and error or nil)
  end }) }

  local screen = { getWidth = function() return W end, getHeight = function() return H end, scaleBySize = function(_, n) return math.floor(n + 0.5) end }
  G_reader_settings = { isTrue = function() return true end, isFalse = function() return false end, readSetting = function(_, k) return k == 'home_dir' and '/books' or nil end } -- luacheck: ignore
  local modules = {
    ['libs/libkoreader-lfs'] = lfs, json = json, gettext = function(s) return s end, bit = { bor = function(a, b) return a + b end },
    datastorage = { getDataDir = function() return '/ko' end, getSettingsDir = function() return '/ko/settings' end },
    device = { screen = screen, model = 'Kindle', isKindle = function() return true end, hasKeys = function() return false end, hasBattery = function() return true end,
      getPowerDevice = function() return { getCapacity = function() return 81 end } end },
    docsettings = { hasSidecarFile = function(_, path) return K.read[path] ~= nil end, open = function(_, path) return { readSetting = function(_, k) return K.read[path][k] end } end },
    readhistory = { hist = K.history }, luasettings = { open = function(_, path) return store(path) end },
    ['lua-ljsqlite3/init'] = { open = function() return { close = function() end, exec = function() return { K.today[1], K.today[2] } end } end },
    datetime = { secondsToHour = function(at) return (os.date('%I:%M %p', at):gsub('^0', '')) end },
    util = { urlEncode = function(s) return (s:gsub('[^%w]', function(c) return ('%%%02X'):format(c:byte()) end)) end, partialMD5 = function(path) return 'sum of ' .. path end },
    ['ffi/util'] = { runInSubProcess = function() end, purgeDir = function(dir) for path in pairs(K.files) do if path:find(dir, 1, true) == 1 then K.files[path] = nil end end end },
    ['ffi/blitbuffer'] = { COLOR_BLACK = 0, COLOR_WHITE = 255, COLOR_GRAY_5 = 85, COLOR_GRAY_9 = 153 }, ['ffi/sha2'] = { md5 = function(s) return s end },
    ['ui/font'] = { getFace = function(_, _, size) return { size = size } end }, ['ui/bidi'] = { flipDirectionIfMirroredUILayout = function(d) return d end },
    ['ui/geometry'] = Widget, ['ui/gesturerange'] = Widget, ['ui/event'] = Widget,
    ['ui/network/manager'] = { isConnected = function() return K.wifi end, runWhenOnline = function(_, fn) if K.wifi then fn() end end,
      runWhenConnected = function(_, fn) if K.wifi then fn() else K.wanted_wifi = K.wanted_wifi + 1 end end },
    ['ui/widget/container/widgetcontainer'] = Widget, ['ui/widget/focusmanager'] = Focus, ['ui/widget/container/framecontainer'] = Frame, ['ui/widget/linewidget'] = Widget,
    ['ui/widget/container/leftcontainer'] = Widget, ['ui/widget/container/rightcontainer'] = Widget, ['ui/widget/container/centercontainer'] = Widget,
    ['ui/widget/horizontalgroup'] = group(true), ['ui/widget/verticalgroup'] = group(false), ['ui/widget/imagewidget'] = Picture, ['ui/widget/progresswidget'] = Picture,
    ['ui/widget/horizontalspan'] = Widget:extend{ getSize = function(self) return { w = self.width, h = 0 } end },
    ['ui/widget/verticalspan'] = Widget:extend{ getSize = function(self) return { w = 0, h = self.width } end, free = false },
    ['ui/widget/textwidget'] = Text, ['ui/widget/textboxwidget'] = Para, ['ui/widget/button'] = Button,
    ['ui/widget/infomessage'] = asked('message'), ['ui/widget/confirmbox'] = asked('question'), ['ui/widget/buttondialog'] = asked('buttons'),
    ['ui/widget/inputdialog'] = asked('words'), ['ui/widget/multiinputdialog'] = asked('fields'),
    socket = {}, socketutil = {}, ltn12 = {}, ['socket.http'] = {}, ['ssl.https'] = {},
    ['ui/uimanager'] = { show = function(_, w) K.shown[#K.shown + 1] = w end, close = function(_, w) if w.onCloseWidget then w:onCloseWidget() end end,
      nextTick = function(_, fn) waiting[#waiting + 1] = { at = K.now, fn = fn } end, scheduleIn = function(_, s, fn) waiting[#waiting + 1] = { at = K.now + s, fn = fn } end,
      unschedule = function(_, fn) for i = #waiting, 1, -1 do if waiting[i].fn == fn then table.remove(waiting, i) end end end,
      setDirty = function() end, forceRePaint = function() end },
  }
  for name, module in pairs(modules) do package.preload[name] = function() return module end end

  -- ----- looking at a window
  -- words gives what is written in a piece, in the order it is drawn; a picture is [its file]
  local function words(piece, out)
    if piece.text and piece.text ~= '' then out[#out + 1] = piece.text end
    if piece.file then out[#out + 1] = '[' .. piece.file:match('[^/]+$') .. ']' end
    for _, p in ipairs(piece) do words(p, out) end
    return out
  end
  -- lines gives the window's top screen, a line for each piece; it also checks that everything fits
  function K.lines(win)
    local all, out = win[1][1], {}
    local size = all:getSize()
    assert(size.w <= W - 40 and size.h <= H, ('the screen is %d x %d'):format(size.w, size.h))
    for i, part in ipairs(all) do
      for _, piece in ipairs(i == 2 and part or { part }) do
        local line = table.concat(words(piece, {}), ' | ')
        if line ~= '' then out[#out + 1] = line end
      end
    end
    return out
  end
  -- find gives the first thing with these words, or this name, that can be tapped
  function K.find(piece, name)
    if (piece.tap or piece.callback) and (piece.what == name or piece.text == name) then return piece end
    for _, p in ipairs(piece) do
      local found = K.find(p, name)
      if found then return found end
    end
  end
  return K
end
