-- The end of a book in the plugin, with stand-ins for KOReader's own modules: lua finish.lua <plugin folder> <json.lua>
local folder, J = arg[1], dofile(arg[2])
local json = { encode = function(v) return J:encode(v) end, decode = function(s) return J:decode(s) end }
local shown, files, opened, asked = {}, {}, nil, {}
local function widget(kind)
  return { new = function(_, o)
    o.kind = kind
    return o
  end }
end
local kinds = { buttondialog = 'buttons', confirmbox = 'question', infomessage = 'message', menu = 'list' }
for name, kind in pairs(kinds) do package.preload['ui/widget/' .. name] = function() return widget(kind) end end
for name, module in pairs({
  ['ui/network/manager'] = { runWhenOnline = function(_, fn) fn() end },
  ['ui/uimanager'] = { show = function(_, w) shown[#shown + 1] = w end, close = function() end,
    nextTick = function(_, fn) fn() end, scheduleIn = function(_, _, fn) fn() end },
  gettext = function(s) return s end,
  json = json,
  util = { partialMD5 = function() return 'sum' end, urlEncode = function(s) return s end },
  device = { screen = { getWidth = function() return 600 end, getHeight = function() return 800 end } },
  ['libs/libkoreader-lfs'] = { attributes = function(path) return files[path] and 'file' or nil end },
}) do package.preload[name] = function() return module end end

local kept, at = {}, 0
local series = { name = 'Tidewater', next = 2, books = { { id = 1, title = 'The Lost Logs: Salt Letters', short = 'Salt Letters', place = 'The Lost Logs #1', also = 'The Lost Logs #1', order = '1.1', mine = 'finished' },
  { id = 2, title = 'The Iron Quay', place = 'Tidewater #2', order = '2', mine = '' }, { id = 3, title = 'High Water', place = 'Tidewater #3', order = '3', mine = '', missing = 'Not in your library' } },
  gaps = { { place = 'The Lost Logs #2', order = '1.2', at = 2, missing = 'Not in your library' }, { place = 'Tidewater #4', order = '4', at = 5, missing = 'Not in your library' } } }
local answer = { stars = 5, next = { id = 2, title = 'The Iron Quay', place = 'Book 2', have = true, url = '/kosync/plugin/book/2/The Iron Quay.epub' } }
local P = {
  settings = { readSetting = function(_, k) return kept[k] end, saveSetting = function(_, k, v) kept[k] = v end, flush = function() end },
  ui = { document = { file = '/books/Salt Letters.epub', info = {} }, rolling = { getLastPercent = function() return at end },
    switchDocument = function(_, path) opened = path end },
}
function P:isConnected() return true end
function P:autoEnabled() return true end
function P:deviceName() return 'Kindle' end
function P:bookProps() return 'Salt Letters', 'Mara Ellison' end
function P:downloadDir() return '/books/NovelCheck' end
function P:libraryDir() return '/books' end
function P:bookPath(b) return '/books/NovelCheck/' .. b.url:match('([^/]+)$') end
function P:fetchBook(b)
  files[self:bookPath(b)] = true
  return true
end
function P:request(path, _, body)
  asked[#asked + 1] = { path = path, body = body and json.decode(body) }
  return 200, json.encode(answer)
end
function P:getJSON(path)
  asked[#asked + 1] = { path = path }
  return series
end
for _, name in ipairs({ 'finishbook', 'series' }) do assert(loadfile(folder .. '/' .. name .. '.lua'))()(P, {}) end

local function turn(part)
  at = part
  P:onPageUpdate()
end
-- take gives the newest window and forgets the others
local function take(kind, text)
  local w = shown[#shown]
  assert(w and w.kind == kind, 'a ' .. kind .. ', not ' .. tostring(w and w.kind))
  assert((w.text or w.title):find(text, 1, true), text .. ' is not in: ' .. (w.text or w.title))
  shown = {}
  return w
end

turn(0.7)
P:noteEnds('{"ends":{"Salt Letters.epub":0.84}}')
turn(0.8)
turn(0.83)
turn(0.4)
turn(0.95) -- a jump, as to look something up
assert(#shown == 0, 'asked too early')
turn(0.82)
turn(0.85)
take('buttons', 'Finished “Salt Letters”').buttons[1][5].callback()
assert(asked[1].path == '/kosync/plugin/finish' and asked[1].body.stars == 5 and asked[1].body.open == true)
take('question', 'Read next: Book 2\nThe Iron Quay\n\nDownload it now?').ok_callback()
take('question', 'Open it now?').ok_callback()
assert(opened == '/books/NovelCheck/The Iron Quay.epub')
turn(0.83)
turn(0.85)
assert(#shown == 0, 'asked twice')

answer.next = { id = 3, title = 'The Lost Logs: Low Water', short = 'Low Water', place = 'The Lost Logs #2', filename = 'low.epub' } -- on this device, in a folder of its own
P:finishBook({ md5 = '', filename = 'x', title = 'x', author = '' }, 0)
take('message', 'Read next: The Lost Logs #2\nLow Water\n\nIt is on this device: low.epub')
answer.next = { id = 4, title = 'High Water', place = 'Tidewater #4', missing = 'Comes out in 2099' }
P:finishBook({ md5 = '', filename = 'x', title = 'x', author = '' }, 0)
take('message', 'Read next: Tidewater #4\nHigh Water\nComes out in 2099')

P:showSeries(1)
local list = take('list', 'Tidewater')
assert(list.item_table.current == 3, 'opens at the next one')
for i, want in ipairs({ { '1.1  Salt Letters  ·  The Lost Logs #1', 'read', false }, { '1.2  The Lost Logs #2', 'Not in your library', true }, { '2  The Iron Quay', 'read next', false },
  { '3  High Water', 'Not in your library', true }, { '4  Tidewater #4', 'Not in your library', true } }) do
  local it = list.item_table[i]
  assert(it.text == want[1] and it.mandatory == want[2] and it.dim == want[3], i .. ': ' .. it.text .. ' | ' .. tostring(it.mandatory))
end
list.item_table[2].callback() -- a number nobody knows a book for has no page
take('message', 'Look for it in NovelCheck')
