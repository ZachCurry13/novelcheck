-- Covers. The reader holds only a few pictures at once, so three are kept and the oldest gives way.
local A = require('app')
local N = require('net')
local R = require('reader')
local P = {}
local kept = {}

function P.get(key)
  for _, p in ipairs(kept) do if p.key == key then return p.img end end
end
local function drop()
  local old = table.remove(kept, 1)
  A.try(function() old.img:release() end)
end
function P.clear() while kept[1] do drop() end end
local function keep(key, img)
  if not img then return end
  kept[#kept + 1] = { key = key, img = img }
  if #kept > 3 then drop() end
  A.redraw()
end

-- decode makes a picture of a file's bytes. Only JPEG is handed to the reader: a PNG closed the app on some firmware versions.
function P.decode(s)
  if type(s) ~= 'string' or s:sub(1, 3) ~= '\xFF\xD8\xFF' then return nil end
  return A.try(function() return A.ctx.image:decode(s, { max_w = 140, max_h = 210, gray = true }) end)
end

-- reader loads the reader's own cover of a book, after the page has been drawn once
function P.reader(id)
  if not id or P.get('r' .. id) then return end
  A.after(1, function()
    A.at("the reader's cover of book " .. id)
    A.try(function() A.ctx.budget:extend() end)
    keep('r' .. id, R.cover(id))
  end)
end

-- book fetches NovelCheck's cover
function P.book(id)
  if not id or P.get('b' .. id) then return end
  N.call({ path = '/kosync/plugin/cover/' .. id, raw = true, done = function(_, err, _, r)
    if not err then keep('b' .. id, P.decode(r.body)) end
  end })
end

return P
