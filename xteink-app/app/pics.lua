-- Covers. The reader holds only a few pictures at once, so three are kept and the one not shown for longest gives way.
local A = require('app')
local N = require('net')
local R = require('reader')
local P = {}
local kept = {}
local coming, left, fresh = {}, { r = 0, b = 0 }, {} -- what was asked for: the reader's own covers (r) and NovelCheck's (b)

function P.get(key)
  for i, p in ipairs(kept) do
    if p.key == key then
      table.insert(kept, table.remove(kept, i))
      return p.img
    end
  end
end
local function drop()
  local old = table.remove(kept, 1)
  A.try(function() old.img:release() end)
end
function P.clear() while kept[1] do drop() end end

-- ask says whether a cover still has to be fetched. came takes the answer, which may be none: when the last one of its kind is
-- here, the page is drawn once with all of them, as each drawing makes the screen flash.
local function ask(kind, id)
  local key = kind .. tostring(id)
  if not id or coming[key] or P.get(key) then return false end
  coming[key], left[kind] = true, left[kind] + 1
  return true
end
local function came(kind, id, img)
  local key = kind .. tostring(id)
  coming[key], left[kind] = nil, left[kind] - 1
  if img then
    kept[#kept + 1], fresh[kind] = { key = key, img = img }, true
    if #kept > 3 then drop() end
  end
  if fresh[kind] and left[kind] == 0 then
    fresh[kind] = nil
    A.redraw()
  end
end

-- decode makes a picture of a file's bytes. Only JPEG is handed to the reader: a PNG closed the app on some firmware versions.
function P.decode(s)
  if type(s) ~= 'string' or s:sub(1, 3) ~= '\xFF\xD8\xFF' then return nil end
  return A.try(function() return A.ctx.image:decode(s, { max_w = 140, max_h = 210, gray = true }) end)
end

-- reader loads the reader's own cover of a book, after the page has been drawn once, or NovelCheck's (of its book) when it has none
function P.reader(id, book)
  if not ask('r', id) then return end
  A.after(1, function()
    A.at("the reader's cover of book " .. id)
    A.try(function() A.ctx.budget:extend() end)
    local img = R.cover(id)
    came('r', id, img)
    if not img then P.book(book) end
  end)
end

-- book fetches NovelCheck's cover
function P.book(id)
  if not ask('b', id) then return end
  N.call({ path = '/kosync/plugin/cover/' .. id, raw = true, done = function(_, err, _, r) came('b', id, not err and P.decode(r.body) or nil) end })
end

return P
