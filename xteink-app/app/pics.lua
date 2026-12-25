-- Covers. The reader holds only a few pictures at once, so three are kept and the oldest gives way.
local A = require('app')
local N = require('net')
local R = require('reader')
local P = {}
local kept = {}

function P.get(key)
  for _, p in ipairs(kept) do if p.key == key then return p.img end end
end
local function keep(key, img)
  if not img then return end
  kept[#kept + 1] = { key = key, img = img }
  if #kept > 3 then
    local old = table.remove(kept, 1)
    A.try(function() old.img:release() end)
  end
  A.redraw()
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

-- book fetches NovelCheck's cover. Only JPEG is handed to the reader: a PNG closed the app on some firmware versions.
function P.book(id)
  if not id or P.get('b' .. id) then return end
  N.call({ path = '/kosync/plugin/cover/' .. id, raw = true, done = function(_, err, _, r)
    if err or type(r.body) ~= 'string' or r.body:sub(1, 3) ~= '\xFF\xD8\xFF' then return end
    keep('b' .. id, A.try(function() return A.ctx.image:decode(r.body, { max_w = 140, max_h = 210, gray = true }) end))
  end })
end

return P
