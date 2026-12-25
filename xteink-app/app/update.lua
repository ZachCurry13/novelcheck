-- A newer version of this app. The reader installs app files itself and asks the person first, so a sync fetches the new one and the
-- Nightstand shows a button: straight to the installer if the firmware opens an app file for an app (nobody has written down
-- whether it does, so it is asked), else the steps by hand. Settings and downloads stay when it is installed over this one.
local A = require('app')
local C = require('conf')
local D = require('down')
local J = require('job')
local N = require('net')
local M = require('menu')
local X = {}
local OWN = 'novelcheck.xtapp' -- an app's own files take small letters only

local function older(a, b)
  local x, y = {}, {}
  for n in a:gmatch('%d+') do x[#x + 1] = tonumber(n) end
  for n in b:gmatch('%d+') do y[#y + 1] = tonumber(n) end
  for i = 1, 3 do if (x[i] or 0) ~= (y[i] or 0) then return (x[i] or 0) < (y[i] or 0) end end
  return false
end

-- new is the version that waits, or nil
function X.new()
  local v = require('sync').v.newest
  return v and older(A.version, v) and v or nil
end

-- here is the file of the version that waits, once it is on this reader: { folder, name, version, direct: worth opening from here }
function X.here()
  local f = require('sync').v.fetched
  return f and f.version == X.new() and f or nil
end

-- check asks for the newest version, inside a job. A NovelCheck from before this app answers with its web page, which is fine.
function X.check()
  local S = require('sync')
  local r, err, status = S.ask({ path = '/kosync/plugin/xteink-app', raw = true })
  S.v.newest = r and r.version or S.v.newest
  return r ~= nil or status == 404, err
end

-- tidy deletes the app file that was fetched, once the version in it runs
function X.tidy()
  local S = require('sync')
  local f = S.v.fetched
  if not f or older(A.version, f.version) then return end
  A.try(function() D.folder(f.folder):remove(f.name) end)
  A.try(function() A.ctx.files:remove(OWN) end)
  S.v.fetched = nil
  S.save()
end

-- own puts a copy into this app's own files, the only ones an app can have opened, and asks whether the reader would open it
local function own(f, name)
  local to, off, s = A.ctx.files, 0, nil
  repeat
    s = A.try(function() return f:read(name, off, 65536) end) or ''
    if not A.try(function() if off == 0 then return to:write(OWN, s) end return to:append(OWN, s) end) then off = 0 break end
    off = off + #s
    J.pause()
  until #s < 65536
  local yes = off > 0 and A.try(function() return A.ctx.system:can_open('file', { name = OWN }) end) == true
  if not yes then A.try(function() to:remove(OWN) end) end
  A.log('the new version is here; the reader ' .. (yes and 'may open' or 'does not open') .. ' it from the app')
  return yes
end

-- fetch brings the version that waits into a folder, inside a job: true, or nil and why not
function X.fetch()
  local S, v = require('sync'), X.new()
  if not v or X.here() then return true end
  local old = S.v.fetched
  if old then A.try(function() D.folder(old.folder):remove(old.name) end) end
  local name, folder = 'NovelCheck-' .. v:gsub('[^%d.]', '') .. '.xtapp', nil
  for _, f in ipairs({ 'Downloads', 'Documents', 'Public' }) do
    local d = not folder and D.folder(f)
    if d and A.try(function() return d:write(name, 'x') end) then folder = f end
  end
  if not folder then return nil, 'No folder on this reader takes the file. Download it in NovelCheck and copy it over by USB.' end
  local path = '/kosync/plugin/xteink-app.xtapp?name=' .. N.enc(C.v.device) .. '&server=' .. N.enc(C.v.server)
  local ok, err = D.save(path, 0, folder, name)
  local f = D.folder(folder)
  -- the reader checks the file again when it installs it; this catches an error page or a cut-off download
  local head = ok and A.try(function() return f:read(name, 0, 12) end) or ''
  if ok and (head:sub(1, 4) ~= 'XTAP' or #head < 12 or string.unpack('<i4', head, 9) ~= A.try(function() return f:size(name) end)) then ok, err = nil, 'The file did not arrive whole. Try again.' end
  if not ok then
    A.try(function() f:remove(name) end)
    if not N.offline then A.problem('the new version was not fetched: ' .. tostring(err)) end
    return nil, err
  end
  S.v.fetched = { folder = folder, name = name, version = v, direct = own(f, name) }
  S.save()
  return true
end

local STEPS = [[
The new version is on this reader. The reader installs it itself:

1. Open All Files and set the filter to All.
2. Open the folder %s.
3. Tap %s, then OK.
4. Open NovelCheck again.

Your settings and downloads stay. NovelCheck deletes the file after that. Don't give it to anyone: it holds your sign-in.]]

-- leave opens a page of the reader's own, which closes this app; it answers only when it refuses
local function leave(what, o)
  A.at(nil)
  local went, why = A.try(function() local _, no = A.ctx.system:open(what, o) return true, no end)
  if why then A.log('the reader did not open ' .. what .. ': ' .. tostring(why)) end
  return went and not why
end

local function steps(f)
  M.ask('Update NovelCheck', STEPS:format(f.folder, f.name), { { 'Open All Files', function()
    if not leave('files') then A.say("Open All Files from the reader's own menu.") end
  end }, { 'Later' } })
end

-- get is the button: the installer or the steps, after fetching the file if it isn't here (any more)
function X.get()
  local f, S = X.here(), require('sync')
  if f and A.try(function() return D.folder(f.folder):exists(f.name) end) then
    if f.direct then
      f.direct = false -- once: if it wasn't the installer that came up, the next tap shows the steps
      S.save()
      if leave('file', { name = OWN }) then return end
    end
    return steps(f)
  end
  S.v.fetched = nil
  A.say('Fetching version ' .. X.new() .. '…')
  J.go(function()
    local ok, err = X.fetch()
    if not ok then return A.say(err) end
    A.note = nil
    X.get()
  end)
end

return X
