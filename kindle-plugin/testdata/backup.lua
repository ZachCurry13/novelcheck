-- The note a backup keeps, with stand-ins for KOReader's own modules: lua backup.lua <plugin folder> <json.lua>
local folder, J = arg[1], dofile(arg[2])
local json = { encode = function(v) return J:encode(v) end, decode = function(s) return J:decode(s) end }
local tree = { -- the device: size, change time
  ['/mnt/us/Books/harbor.epub'] = { 10, 1 }, ['/mnt/us/Books/quay.epub'] = { 20, 1 },
  ['/mnt/us/koreader/settings.reader.lua'] = { 30, 1 }, ['/mnt/us/koreader/cache/x'] = { 40, 1 },
}
local function kind(path)
  if tree[path] then return 'file' end
  for p in pairs(tree) do if p:sub(1, #path + 1) == path .. '/' then return 'directory' end end
end
local lfs = {}
function lfs.attributes(path, what)
  local f = tree[path] or {}
  local a = { mode = kind(path), size = f[1], modification = f[2] }
  if what then return a[what] end
  return a.mode and a
end
function lfs.dir(dir)
  local names, list = {}, {}
  for p in pairs(tree) do
    local n = p:sub(1, #dir + 1) == dir .. '/' and p:sub(#dir + 2):match('^[^/]+')
    if n and not names[n] then names[n], list[#list + 1] = true, n end
  end
  local i = 0
  return function() i = i + 1; return list[i] end
end
local notes, saved = {}, 0
local none = {}
for name, module in pairs({
  datastorage = { getSettingsDir = function() return '/settings' end },
  luasettings = { open = function(_, path)
    assert(path == '/settings/.novelcheck_backup.lua')
    return { readSetting = function(_, k) return notes[k] end, saveSetting = function(o, k, v) notes[k] = v; return o end,
      flush = function() saved = saved + 1 end }
  end },
  ['ui/widget/infomessage'] = { new = function(_, o) return o end },
  ['ui/uimanager'] = { show = function() end, scheduleIn = function(_, _, fn) fn() end },
  gettext = function(s) return s end, json = json, ['libs/libkoreader-lfs'] = lfs,
  ltn12 = none, socket = none, socketutil = none, ['socket.http'] = none, ['ssl.https'] = none, ['ffi/sha2'] = none,
}) do package.preload[name] = function() return module end end
io.open = function(path) -- luacheck: ignore
  local f = tree[path]
  return f and { read = function() return ('x'):rep(f[1]) end, seek = function() end, close = function() end }
end

local asked, sent, answers = {}, {}, {}
local kept = { server = 'http://home', user = 'reader' }
local P = { settings = { readSetting = function(_, k) return kept[k] end, saveSetting = function(_, k, v) kept[k] = v end, flush = function() end } }
function P:isConnected() return true end
function P:deviceName() return 'Kindle' end
function P:dlog() end
function P:request(path, _, body)
  assert(path == '/kosync/plugin/kindle/check')
  asked[#asked + 1] = json.decode(body)
  return 200, json.encode(table.remove(answers, 1) or { send = {} }):gsub('"send":{}', '"send":[]')
end
for _, name in ipairs({ 'backupnote', 'kindlecopy' }) do assert(loadfile(folder .. '/' .. name .. '.lua'))()(P, {}) end
function P:sendPiece(q)
  sent[#sent + 1] = q:match('path=([^&]+)')
  return 200
end

-- run makes a backup and gives the first request's files (sorted, by name)
local function run(...)
  asked, sent, answers = {}, {}, { ... }
  P:backupKindle(true)
  assert(not P.kindle_copy_running)
  local names = {}
  for _, f in ipairs(asked[1].files or {}) do names[#names + 1] = f.path:match('[^/]+$') end
  table.sort(names)
  return table.concat(names, ' ')
end

assert(run({ send = { '/mnt/us/Books/quay.epub' } }) == 'harbor.epub quay.epub settings.reader.lua', 'the first backup asks about every file')
assert(#sent == 1 and sent[1] == '/mnt/us/Books/quay.epub' and saved > 0 and asked[1].noted == 0)
assert(run() == '' and #asked == 1 and asked[1].files == nil and asked[1].noted == 3, 'nothing changed: one short request')

tree['/mnt/us/koreader/settings.reader.lua'] = { 30, 2 }
tree['/mnt/us/Books/harbor.epub'] = nil
assert(run({ send = { '/mnt/us/koreader/settings.reader.lua' } }) == 'settings.reader.lua')
assert(#sent == 1 and asked[1].noted == 1 and not notes.files['/mnt/us/Books/harbor.epub'])

tree['/mnt/us/koreader/settings.reader.lua'] = { 30, 3 }
P.sendPiece = function() return 500 end
run({ send = { '/mnt/us/koreader/settings.reader.lua' } })
assert(run() == 'settings.reader.lua', 'what could not be sent is asked about again')

assert(run({ again = true }) == '' and #asked == 2 and #asked[2].files == 2 and asked[2].noted == 0, 'the server lost its copies')
notes.at = os.time() - 8 * 24 * 3600
assert(run() == 'quay.epub settings.reader.lua', 'every file once a week')
kept.user = 'other'
assert(run() == 'quay.epub settings.reader.lua', 'another account')
