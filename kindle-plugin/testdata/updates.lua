-- The plugin updates itself: its own files in a folder made for this test, NovelCheck and GitHub made up:
-- lua updates.lua <plugin folder> <json.lua> <an empty folder>
local folder, J, tmp = arg[1], dofile(arg[2]), arg[3]
local open, rename, remove, execute, popen = io.open, os.rename, os.remove, os.execute, io.popen
local K = dofile(arg[0]:match('^(.*)/') .. '/koreader.lua')(J)
io.open, os.rename, os.remove = open, rename, remove -- luacheck: ignore

-- ----- real files, but only in the test's folder
local base = tmp .. '/novelcheck.koplugin'
local function ran(command) local ok = execute(command) return ok == true or ok == 0 end
local function read(path) local f = open(path, 'rb') local text = f and f:read('*a') if f then f:close() end return text end
local function write(path, text) local f = assert(open(path, 'wb')) f:write(text) f:close() end
local function list(dir)
  local out, p = {}, popen('ls "' .. dir .. '"')
  for name in p:lines() do out[#out + 1] = name end
  p:close()
  return out
end
local lfs, util = require('libs/libkoreader-lfs'), require('ffi/util')
function lfs.mkdir(path) return ran('mkdir "' .. path .. '" 2>/dev/null') or nil end
function lfs.dir(dir) local names, i = list(dir), 0 return function() i = i + 1 return names[i] end end
function lfs.attributes(path, what)
  assert(what == 'size', what)
  local f = open(path, 'rb')
  local size = f and f:seek('end')
  if f then f:close() end
  return size
end
function util.purgeDir(dir) assert(dir:sub(1, #base + 1) == base .. '/') execute('rm -rf "' .. dir .. '"') end
local synced = 0
function util.fsyncOpenedFile() synced = synced + 1 end
local function sum(text) local n = 7 for i = 1, #text do n = (n * 31 + text:byte(i)) % 2147483647 end return ('%x'):format(n) end
require('ffi/sha2').sha256 = sum
require('datastorage').getDataDir = function() return tmp end
local writable = true
io.open = function(path, how) if how == 'wb' and path == base .. '/try' and not writable then return nil end return open(path, how) end -- luacheck: ignore

-- ----- versions of the plugin: the real one with another number, and what is changed in it
local plugin = {}
for _, name in ipairs(list(folder)) do plugin[name] = read(folder .. '/' .. name) end
local own = plugin['main.lua']:match('local VERSION = "([^"]+)"')
local function release(version, change)
  local r = { version = version, files = {}, sums = {}, names = {} }
  for name, text in pairs(plugin) do r.files[name], r.names[#r.names + 1] = text, name end
  r.files['main.lua'] = r.files['main.lua']:gsub('local VERSION = "[^"]+"', 'local VERSION = "' .. version .. '"', 1)
  if change then change(r) end
  for name, text in pairs(r.files) do r.sums[name] = not r.bare and (r.sums[name] or sum(text)) or nil end
  return r
end

-- ----- what NovelCheck and GitHub answer
local server, github, tasks, fetched, results, errors = release(own), nil, {}, {}, {}, {}
local function answer(_, path, file, body)
  if not server then return nil, 'timeout' end
  if path == '/kosync/plugin/version' then
    return 200, J:encode({ version = server.version, files = server.names, sha256 = server.sums, server = server.runs or '9.0.0' })
  elseif path:find('/kosync/plugin/tasks?', 1, true) == 1 then
    return 200, J:encode({ tasks = tasks })
  elseif path == '/kosync/plugin/tasks/result' then
    results[#results + 1] = J:decode(body)
    return 200, '{}'
  end
  local name = path:match('^/kosync/plugin/file/(.+)$')
  fetched[#fetched + 1] = name
  if server.silent then return nil, 'timeout' end
  write(file, server.sent and server.sent[name] or server.files[name])
  return 200, ''
end
os.execute = function(command) -- luacheck: ignore
  if command == 'sync' then return true end
  local dest, url = command:match("^curl %-sfL %-%-max%-filesize %d+ %-m %d+ %-o '([^']+)' '([^']+)' 2>/dev/null$")
  assert(url, command)
  local releases = 'https://github.com/ZachCurry13/novelcheck/releases/'
  if not github then return false end
  if url == releases .. 'latest/download/kindle-plugin.json' then
    write(dest, J:encode({ version = github.version, min_server = github.needs or '1.104.0', files = github.names, sha256 = github.sums, prefix = 'kindle-plugin-',
      base = github.base or releases .. 'download/v9/' }))
    return true
  end
  fetched[#fetched + 1] = url
  write(dest, github.files[assert(url:match('^' .. (releases .. 'download/v9/kindle-plugin-'):gsub('%p', '%%%0') .. '(.+)$'))])
  return true
end

-- ----- KOReader
assert(ran('cp -r "' .. folder .. '" "' .. base .. '"'))
write(base .. '/config.lua', 'return { server = "http://novelcheck.test", user = "sam", code = "123" }')
local ui, NC, nc = { menu = { registerToMainMenu = function() end } }, nil, nil
-- start is KOReader starting again, after it was closed (how) or stopped by itself: the version that runs
local function start(how)
  if how then nc[how](nc) end
  K.stop()
  NC = dofile(base .. '/main.lua')
  NC.request, NC.reportQuietly = answer, function() end
  NC.dlog = function(_, kind, text) if kind == 'error' then errors[#errors + 1] = text end end
  nc = NC:new{ ui = ui }
  K.pass(5)
  return NC.VERSION
end
local function look() -- the automatic job
  fetched = {}
  nc:checkUpdate(true)
  K.pass(2)
  return #fetched
end
local function there(name) return ran('[ -e "' .. base .. '/' .. name .. '" ]') end
local function try() return read(base .. '/try') end
local function use() return (read(base .. '/use') or ''):match('^%S+') end
local function said(text)
  local w = table.remove(K.shown)
  assert(w and w.text and w.text:find(text, 1, true), text .. ' is not in: ' .. tostring(w and w.text))
end
local function quiet(when) assert(#K.shown == 0, when .. ': ' .. tostring(K.shown[1] and K.shown[1].text)) end
local function same(got, want, what) assert(got == want, ('%s: %s and not %s'):format(what, tostring(got), tostring(want))) end
local all = #release(own).names
local function item(items, name) -- what More > Settings has under this name
  for _, it in ipairs(items) do
    if it.text == name then return it end
    local found = it.sub_item_table and item(it.sub_item_table, name)
    if found then return found end
  end
end
local function under() return item(nc:menuItems(), 'Update').about() end
local function online() -- KOReader is online for the first time in hours: its automatic jobs run
  fetched = {}
  K.settings:saveSetting('last_auto', 0)
  nc:onNetworkConnected()
  K.pass(310)
  return #fetched
end
for key, value in pairs({ server = 'http://novelcheck.test', user = 'sam', code = '123' }) do K.settings:saveSetting(key, value) end

-- ----- nothing new
same(start(), own, 'the version as installed')
same(look(), 0, 'files fetched although there is nothing new')
quiet('nothing new')
nc:checkUpdate(false)
K.pass(2)
said('The plugin is up to date. (' .. own .. ')')
said('Looking for an update')
same(under(), 'Version ' .. own, 'the line under Update')

-- ----- a new version is fetched, checked and tried without a word, and starts with KOReader
server = release('9.1.0')
for _, key in ipairs({ 'auto_report', 'auto_highlights', 'auto_backup', 'auto_crashlogs' }) do K.settings:saveSetting(key, false) end
same(online(), all, 'files fetched, with only this switch on')
for _, key in ipairs({ 'auto_report', 'auto_highlights', 'auto_backup', 'auto_crashlogs' }) do K.settings:delSetting(key) end
quiet('a new version')
same(try(), '9.1.0 0', 'on trial')
assert(there('9.1.0/versions.lua') and not there('new'), 'it is not in its place')
same(under(), '9.1.0 starts when KOReader starts again', 'the line under Update')
same(look(), 0, 'fetched again before it could start')
K.settings:delSetting('server')
same(start('onExit'), '9.1.0', 'after the next start')
said('NovelCheck was updated to 9.1.0')
said('Set up NovelCheck sync?') -- connected by config.lua of the installed plugin
quiet('one message')
same(try(), '9.1.0 10', 'a start that has not ended yet')
same(under(), 'Version 9.1.0', 'the line under Update')
assert(synced > 0, 'the count is not safe')
for i, how in ipairs({ 'onExit', 'onRestart', 'onPowerOff', 'onReboot' }) do
  same(start(how), '9.1.0', how)
  same(try(), '9.1.0 ' .. 10 + i, how .. ' ends well')
end
quiet('no message again')
server = nil
look()
same(try(), '9.1.0 14', 'no answer proves nothing')
server = release('9.1.0')
same(look(), 0, 'files fetched although there is nothing new')
assert(try() == nil and use() == '9.1.0', 'it works, but that is not noted')
same(start(), '9.1.0', 'from now on')
for name, text in pairs(plugin) do same(read(base .. '/' .. name), text, 'the installed plugin was changed: ' .. name) end

-- ----- a version that stops KOReader before it could ask for the next one: three times, then the one before it runs again
server = release('9.2.0')
look()
same(start('onExit'), '9.2.0', 'the next version')
said('NovelCheck was updated to 9.2.0')
same(start(), '9.2.0', 'after one crash')
same(start(), '9.2.0', 'after two')
same(start(), '9.1.0', 'after three')
same(start('onExit'), '9.1.0', 'and after that')
quiet('the way back')
same(look(), 0, 'fetched again')
same(errors[1] and errors[1]:find('version 9.2.0 does not work here, so 9.1.0 runs on', 1, true) and #errors, 1, 'NovelCheck hears of it')
assert(not there('9.2.0') and there('9.1.0'), 'the folders')
look()
same(#errors, 1, 'heard once')
same(under(), 'Version 9.1.0', 'the line under Update')
same(start('onExit'), '9.1.0', 'the next start')
same(try(), '9.2.0 30', 'it stays given up')
fetched = {}
nc:checkUpdate(false) -- by hand it is tried again
K.pass(2)
said('9.2.0 is on this device. Restart KOReader to use it.')
said('Looking for an update')
same(#fetched, all, 'files fetched by hand')
nc:checkUpdate(true)
nc:checkUpdate(false)
said('An update is on its way already.')
said('Looking for an update')
K.pass(2)
same(try(), '9.2.0 0', 'on trial again')
same(start('onRestart'), '9.2.0', 'once more')
start()
same(start(), '9.2.0', 'the third start')
same(start('onExit'), '9.2.0', 'it ended well')
same(start(), '9.1.0', 'given up again')
quiet('said before')

-- ----- a newer one is fetched by itself again; an unwritable note means it isn't tried; one that never gets an answer is given up too
server = release('9.2.5')
same(look(), all, 'the one after it')
writable = false
same(start('onExit'), '9.1.0', 'without a count')
writable, server = true, nil
for i = 1, 30 do
  same(start('onExit'), '9.2.5', 'start ' .. i)
  look()
end
same(start('onExit'), '9.1.0', 'thirty starts without an answer')
said('NovelCheck was updated to 9.2.5')
server = release('9.3.0')
look()
same(start('onExit'), '9.3.0', 'the next one')
said('NovelCheck was updated to 9.3.0')
look()
assert(use() == '9.3.0' and not there('9.1.0'), 'the older one is no longer needed')

-- ----- what doesn't arrive whole, or doesn't load, never takes over
local function refused(version, change, count, broken, what)
  errors, server = {}, release(version, change)
  same(look(), count, what .. ': files fetched')
  same(#errors, broken and 1 or 0, what .. ': errors')
  same(try(), broken and version .. ' 30' or nil, what)
  same(start('onExit'), '9.3.0', what)
  quiet(what)
  same(look(), broken and 0 or count, what .. ': the next time')
  if broken then os.remove(base .. '/try') K.settings:delSetting('update_failed') end
end
refused('9.4.0', function(r) r.silent = true end, 1, false, 'no answer')
refused('9.4.0', function(r) r.names = { 'main.lua', 'more.lua' } r.sent = { ['main.lua'] = 'half' } end, 1, false, 'half a file')
refused('9.4.0', function(r) r.names = { 'main.lua' } r.sums['main.lua'] = 'x' end, 1, false, 'a wrong sum')
refused('9.4.0', function(r) r.names, r.bare = { 'main.lua' }, true end, 1, false, 'no sums')
refused('9.4.0', function(r) r.names = { '../main.lua' } end, 0, false, 'a strange name')
refused('../9.4.0', nil, 0, false, 'a strange version')
refused('9.0.0', nil, 0, false, 'an older version')
refused('9.4.0', function(r) r.names, r.files['main.lua'] = { 'main.lua' }, ('-'):rep(300001) end, 1, false, 'too large')
refused('9.4.0', function(r) r.files['more.lua'] = 'return function(' end, all, true, 'a broken module')
refused('9.4.0', function(r) r.files['main.lua'] = 'error("no")' end, all, true, 'a broken main.lua')
refused('9.4.0', function(r) r.files['main.lua'] = 'return {}' end, all, true, 'another main.lua')
refused('9.4.0', function(r) r.files['main.lua'] = r.files['main.lua']:gsub('9%.4%.0', '9.3.9', 1) end, all, true, 'another version than it says')

-- ----- GitHub is ahead of the person's NovelCheck
server, github = release('9.3.0'), release('9.5.0', function(r) r.needs = '9.0.1' end)
same(look(), 0, 'it needs a newer NovelCheck')
github.needs, github.base = '9.0.0', 'https://example.test/releases/download/v9/'
same(look(), 0, 'files from elsewhere')
github.base = nil
same(look(), all, 'files from GitHub')
same(try(), '9.5.0 0', 'on trial')
github = nil

-- ----- the switch: a new version is only mentioned, once
server = release('9.10.0')
item(nc:menuItems(), 'Install updates').callback()
same(look(), 0, 'switched off')
said('A NovelCheck plugin update is available: 9.10.0')
look()
quiet('mentioned once')
K.settings:delSetting('auto_update')

-- ----- asked for from NovelCheck
local function task(status, note)
  nc:runKindleTasks(true)
  K.pass(3)
  local r = table.remove(results)
  assert(r and r.id == 7 and r.status == status and r.note:find(note, 1, true), J:encode(r or {}))
  same(#results, 0, 'one answer')
end
tasks = { { id = 7, kind = 'set_auto', args = { switch = 'auto_update', on = false } } }
task('done', 'auto_update is off')
same(K.settings:readSetting('auto_update'), false, 'the switch')
K.settings:delSetting('auto_update')
tasks = { { id = 7, kind = 'update_plugin', args = {} } }
task('done', 'plugin 9.10.0 is on the device; it starts when KOReader starts again')
quiet('no question on the e-reader')
server = release('9.11.0', function(r) r.silent = true end)
task('failed', 'did not arrive whole')
server = nil
server = release('9.3.0')
task('done', 'plugin 9.3.0 is the newest')
tasks = {}

-- ----- a damaged version folder: the installed plugin runs and fetches it anew
same(start('onExit'), '9.10.0', 'the last one')
said('NovelCheck was updated to 9.10.0')
server = release('9.10.0')
look()
same(use(), '9.10.0', 'it works')
write(base .. '/9.10.0/main.lua', '')
same(start('onExit'), own, 'the way back')
same(look(), all, 'fetched anew')
errors = {}
write(base .. '/9.10.0/main.lua', '')
same(start('onExit'), own, 'damaged before it could start')
same(look(), 0, 'given up at once')
same(#errors, 1, 'NovelCheck hears of it')
nc:checkUpdate(false)
K.pass(2)
said('9.10.0 is on this device.')
said('Looking for an update')
same(start('onRestart'), '9.10.0', 'whole again')

-- ----- a newer plugin installed by hand wins over what was fetched before
write(base .. '/main.lua', (plugin['main.lua']:gsub('local VERSION = "[^"]+"', 'local VERSION = "9.12.0"', 1)))
same(start('onExit'), '9.12.0', 'installed by hand')
write(base .. '/versions.lua', 'error("damaged")')
same(start(), '9.12.0', 'without versions.lua')
same(NC.load_errors[1] and NC.load_errors[1]:match('^versions: '), 'versions: ', 'that is an error to report')
same(#NC.load_errors, 1, 'the only one')
nc:checkUpdate(false)
K.pass(2)
said('The update failed. Nothing was changed.')
