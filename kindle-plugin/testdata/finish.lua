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
local kinds = { buttondialog = 'buttons', confirmbox = 'question', infomessage = 'message' }
for name, kind in pairs(kinds) do package.preload['ui/widget/' .. name] = function() return widget(kind) end end
for name, module in pairs({
  ['ui/network/manager'] = { runWhenOnline = function(_, fn) fn() end },
  ['ui/uimanager'] = { show = function(_, w) shown[#shown + 1] = w end, close = function() end,
    nextTick = function(_, fn) fn() end, scheduleIn = function(_, _, fn) fn() end },
  gettext = function(s) return s end,
  json = json,
  util = { partialMD5 = function() return 'sum' end, urlEncode = function(s) return s end },
  datastorage = {}, device = {},
  ['libs/libkoreader-lfs'] = { attributes = function(path) return files[path] and 'file' or nil end },
}) do package.preload[name] = function() return module end end

local kept, at = {}, 0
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
function P:propsCache() return { readSetting = function() return { ['low.epub'] = { path = '/books/Tides/low.epub' } } end } end
function P:closeWindow() end
function P:fetchBook(b)
  files[self:bookPath(b)] = true
  return true
end
function P:request(path, _, body)
  asked[#asked + 1] = { path = path, body = body and json.decode(body) }
  return 200, json.encode(answer)
end
for _, name in ipairs({ 'place', 'finishbook', 'series' }) do assert(loadfile(folder .. '/' .. name .. '.lua'))()(P, {}) end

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

answer.next = { id = 3, title = 'The Lost Logs: Low Water', short = 'Low Water', place = 'The Lost Logs #2', filename = 'low.epub' } -- NovelCheck says it is on this device
P:finishBook({ md5 = '', filename = 'x', title = 'x', author = '' }, 0)
take('message', 'Read next: The Lost Logs #2\nLow Water\n\nIt is on this device: low.epub')
files['/books/Tides/low.epub'] = true -- in a folder of its own, where the last look through the folders found it
P:finishBook({ md5 = '', filename = 'x', title = 'x', author = '' }, 0)
take('question', 'Low Water\n\nOpen it now?').ok_callback()
assert(opened == '/books/Tides/low.epub')
-- one that the library doesn't have is offered to be asked for, once
local wished
function P:requestBook(b) wished = b.id end
answer.next = { id = 4, title = 'High Water', place = 'Tidewater #4', missing = 'Comes out in 2099' }
P:finishBook({ md5 = '', filename = 'x', title = 'x', author = '' }, 0)
take('question', 'Read next: Tidewater #4\nHigh Water\n\nComes out in 2099. Ask for it?').ok_callback()
assert(wished == 4)
answer.next.asked = true
P:finishBook({ md5 = '', filename = 'x', title = 'x', author = '' }, 0)
take('message', 'High Water\nComes out in 2099. You asked for it.')

-- a parent is asked whether the AI's level was right, before the next book
answer.next, answer.ask_level = { id = 5, title = 'Night Ferry', filename = 'ferry.epub' }, { id = 7, title = 'x', level = 2 }
P.SPICE, P.dlog = { [2] = 'Romantic' }, function() end
P:finishBook({ md5 = '', filename = 'x', title = 'x', author = '' }, 0)
local window = take('buttons', 'Was the spice level right?\nThe AI said 2: Romantic')
local rows = window.buttons
window.tap_close_callback() -- a tap beside it
take('message', 'Read next:\nNight Ferry')
local others = {}
for i, b in ipairs(rows[2]) do others[i] = b.text end
assert(table.concat(others) == '01345' and rows[1][1].text == 'Yes, it was' and rows[3][1].text == 'Skip')
for _, x in ipairs({ { rows[1][1], 2, 'Thanks, that is noted.' }, { rows[2][4], 4, 'Thanks, that is noted.' }, { rows[3][1], nil, 'Marked finished in NovelCheck.\n5 ★' } }) do
  x[1].callback()
  local sent = asked[#asked]
  assert(sent.path == '/kosync/plugin/level' and sent.body.id == 7 and sent.body.level == x[2] and sent.body.skip == (x[2] == nil))
  take('message', x[3] .. '\n\nRead next:\nNight Ferry')
end
