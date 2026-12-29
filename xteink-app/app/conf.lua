-- What the app remembers on the reader: the sign-in, the settings, and small lists (JSON files in its own storage, which
-- stay when a newer version is installed).
local A = require('app')
local P = require('package')
local C = { v = {} }

-- JSON's null is a value of its own here: those go, so a missing thing is simply nil. Whole numbers become integers, so
-- they are written "3" and not "3.0".
local function clean(t)
  for k, v in pairs(t) do
    if v == A.ctx.json.null then t[k] = nil
    elseif type(v) == 'table' then clean(v)
    elseif math.type(v) == 'float' then t[k] = math.tointeger(v) or v end
  end
  return t
end
function C.decode(s)
  if type(s) ~= 'string' or s == '' then return nil end
  local ok, t = pcall(function() return A.ctx.json:decode(s) end)
  return ok and type(t) == 'table' and clean(t) or nil
end

function C.read(name) return C.decode(A.try(function() return A.ctx.storage:read(name) end)) end
function C.write(name, t)
  local ok = A.try(function() return A.ctx.storage:write(name, A.ctx.json:encode(t)) end)
  if not ok then A.problem('could not save ' .. name) end
  return ok
end
-- file reads one of the app's own files, of which the reader gives 64 KB at a time
function C.file(name)
  local parts, off = {}, 0
  while true do
    local s = A.try(function() return A.ctx.files:read(name, off, 65536) end) or ''
    parts[#parts + 1], off = s, off + #s
    if #s < 65536 then return table.concat(parts) end
  end
end
function C.drop(name) A.try(function() A.ctx.storage:remove(name) end) end

-- folder: "" until the first download finds out which one this firmware lets apps write to
local DEFAULTS = { device = 'Xteink', folder = '', every = 180, nightstand = false, stars = true, backup = true, sort = 'recent', show = 'all', levels = {} }

function C.load()
  C.v = C.read('settings.json') or {}
  for k, d in pairs(DEFAULTS) do if C.v[k] == nil then C.v[k] = d end end
  -- a file made for this person brings the sign-in with it; a newer one (another address or code) counts again
  local mine = P.server .. '|' .. P.user .. '|' .. P.key
  if P.key ~= '' and C.v.from ~= mine then
    C.v.from, C.v.server, C.v.user, C.v.key = mine, P.server, P.user, P.key
    if P.device ~= '' then C.v.device = P.device end
    C.save()
  end
end
function C.save() return C.write('settings.json', C.v) end
function C.set(k, v)
  C.v[k] = v
  C.save()
end
-- name makes a reader's name NovelCheck accepts: no slashes or quotes, 40 letters at most
function C.name(s)
  s = s:gsub('[/\\"%c]', ' '):match('^%s*(.-)%s*$')
  while (utf8.len(s) or #s) > 40 do s = s:sub(1, (utf8.offset(s, -1) or #s) - 1) end
  return s ~= '' and s or 'Xteink'
end
function C.signed() return (C.v.server or '') ~= '' and (C.v.key or '') ~= '' end

return C
