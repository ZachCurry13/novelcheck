-- Send a check: what this reader and its firmware can do, tried out and sent to NovelCheck's bug log. No titles in it.
local A = require('app')
local C = require('conf')
local D = require('down')
local J = require('job')
local N = require('net')
local R = require('reader')
local K = {}

-- shape names the fields of a table and what kind they are
local function shape(t)
  if type(t) ~= 'table' then return tostring(t) end
  local out = {}
  for k, v in pairs(t) do out[#out + 1] = tostring(k) .. '=' .. (type(v) == 'number' and math.type(v) or type(v)) end
  table.sort(out)
  return table.concat(out, ' ')
end
-- offers names what a part of the firmware has; some keep it in their metatable
local function offers(t)
  local m = getmetatable(t)
  m = type(m) == 'table' and m.__index
  return shape(type(t) == 'table' and next(t) ~= nil and t or type(m) == 'table' and m or t)
end
local function tried(fn)
  local ok, a, b = pcall(fn)
  if not ok then return 'fails: ' .. tostring(a) end
  if a == nil then return 'nothing' .. (b and ' (' .. tostring(b) .. ')' or '') end
  return a
end

-- text runs inside a job and rests between the steps: the reader closes an app that keeps it waiting
function K.text()
  local c, out = A.ctx, {}
  local function add(name, v)
    out[#out + 1] = name .. ': ' .. (type(v) == 'table' and shape(v) or tostring(v))
    J.pause()
    A.try(function() c.budget:extend() end)
  end
  add('firmware', tried(function() return c.device.firmware end))
  add('model', tried(function() return c.device.model end))
  add('api', tried(function() return c.api.major .. '.' .. c.api.minor end))
  add('integers up to', math.maxinteger)
  add('debug and xpcall', tried(function() return type(debug) .. ' and ' .. type(xpcall) end))
  add('clock', tried(function() return c.clock:now() end))
  add('storage', tried(function() return c.storage:usage() end))
  add('home screen', tried(function() return c.system:is_home() end))
  add('ctx', tried(function() return offers(c) end))
  add('sleep screen', tried(function() return c.lockscreen:is_default() end))
  for _, k in ipairs({ 'system', 'reader', 'files', 'storage', 'net', 'apps', 'launch', 'device', 'lockscreen', 'inbox', 'screen' }) do add('ctx.' .. k, tried(function() return offers(c[k]) end)) end
  for _, k in ipairs({ 'files', 'file', 'package', 'installer', 'shelf', 'apps', 'settings', 'sync' }) do add('can open ' .. k, tried(function() return c.system:can_open(k) end)) end
  add('can open an app file', tried(function()
    c.files:write('test.xtapp', 'XTAP')
    local yes, why = c.system:can_open('file', { name = 'test.xtapp' })
    c.files:remove('test.xtapp')
    return tostring(yes) .. (why and ' (' .. tostring(why) .. ')' or '')
  end))
  for _, g in pairs(D.got) do
    if g.folder ~= require('card').OWN then
      add('can open a file in a shared folder', tried(function() return c.system:can_open('file', { name = g.name, folder = g.folder }) end))
      add('and by its path', tried(function() return c.system:can_open('file', { name = g.folder .. '/' .. g.name }) end))
      break
    end
  end
  add('font', tried(function() return c.fonts.small:measure('NovelCheck') .. '/' .. c.fonts.medium:measure('NovelCheck') .. '/' .. c.fonts.large:measure('NovelCheck') end))
  add('reading now', tried(function() return c.reader:current() end))
  local today = A.day()
  for _, call in ipairs({ { '', 'books' }, { '', 'all_books' }, { '', 'summary' }, { ' of 7 days', 'days', A.date(today - 7), A.date(today) }, { ' of a year', 'book_days', A.date(today - 364), A.date(today) },
    { ' limit 100', 'library', { limit = 100 } }, { ' limit 50', 'library', { limit = 50 } }, { ' limit 20', 'library', { limit = 20 } }, { ' offset 1', 'library', { limit = 20, offset = 1 } },
    { ' sort added', 'library', { limit = 20, sort = 'added' } }, { ' unread', 'library', { limit = 20, status = 'unread' } }, { ' reading', 'library', { limit = 20, status = 'reading' } }, { ' finished', 'library', { limit = 20, status = 'finished' } } }) do
    local v = tried(function() return c.reader[call[2]](c.reader, call[3], call[4]) end)
    local list = type(v) == 'table' and (type(v.books) == 'table' and v.books or v)
    add(call[2] .. call[1], list and #list .. (v.total and ' of ' .. tostring(v.total) or '') .. ' × ' .. shape(list[1] or v) or v)
  end
  -- the last ones are guesses, to learn what else a backup could reach
  for _, name in ipairs({ 'Pushed Books', 'Downloads', 'Documents', 'Public', 'Pictures', 'Music', 'Pushed Images', 'Pushed Fonts', 'Fonts', 'Books', 'Comics', 'Notes', 'Screenshots', 'Wallpapers', 'Dictionaries' }) do
    local f = tried(function() return c.files:folder(name) end)
    local listed = type(f) ~= 'string' and tried(function()
      local l = f:list()
      if name == 'Downloads' then add('a file in ' .. name, l[1] or 'none') end
      return #l
    end)
    local wrote = type(f) ~= 'string' and tried(function()
      local ok, err = f:write('novelcheck-test.txt', 'ok')
      if ok then f:remove('novelcheck-test.txt') end
      return ok or nil, err
    end)
    add('folder ' .. name, listed and 'files ' .. tostring(listed) .. ', write ' .. tostring(wrote) or f)
  end
  add('downloads', #D.line .. ' waiting, books go to ' .. D.place()) -- which picks another one if apps can't write to the chosen one
  add('books', R.counts or 'not read yet')
  add('home address', C.v.home and C.v.home ~= '' and 'set' or 'none')
  return table.concat(out, '\n')
end

-- send runs inside a job
function K.send(text)
  A.at('a check')
  return require('sync').sendlog('a check', text or K.text())
end

-- open is the button: it sends the check and shows it too
function K.open()
  local M = require('menu')
  local s = M.page('A check of this reader', 'One moment…', 'More')
  A.go(s)
  J.go(function()
    J.pause(50)
    local text = K.text()
    s.text = text .. '\n\n' .. table.concat(A.lines, '\n', math.max(1, #A.lines - 20))
    A.redraw()
    local ok, err = K.send(text)
    s.text = (ok and "Sent to NovelCheck's bug log.\n\n" or 'Not sent: ' .. tostring(err) .. '\n\n') .. s.text
    A.redraw()
  end)
end

return K
