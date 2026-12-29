-- Covers. The reader holds only a few pictures at once, so three are kept and the one not shown for longest gives way.
local A = require('app')
local C = require('conf')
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

-- still keeps the cover of the book being read for the sleep screen (lock.lua), made for this screen by NovelCheck, and asks for it
-- once a day: the one inside the book takes the reader about a second, at every lock. Without a title it is for a book whose cover
-- was changed. The file is named by the book, so that one that comes only half in is never shown for another.
local looked
function P.still(id, title)
  if title and looked == title then return end
  looked = title or looked
  A.after(1, function() -- in a step of its own: the one before has just gone through the reader's lists
    local old = (C.read('lock.json') or {}).cover or {}
    if title and old.title == title and old.day == A.today() or not title and old.id ~= id then return end
    local file = 'still-' .. id .. '.jpg'
    N.call({ path = '/kosync/plugin/cover/' .. id .. '?size=still', save = { to = 'files', name = file }, done = function(got)
      if not got then
        looked = nil
        return
      end
      if old.file and old.file ~= file then A.try(function() A.ctx.files:remove(old.file) end) end
      local k = C.read('lock.json') or {}
      k.cover = { id = id, title = title or old.title, file = file, day = A.today() }
      C.write('lock.json', k)
    end })
  end)
end

return P
