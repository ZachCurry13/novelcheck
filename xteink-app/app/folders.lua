-- Where new downloads go. The reader lets an app save only in a few shared folders, and in folders inside three of them.
local A = require('app')
local C = require('conf')
local D = require('down')
local M = require('menu')
local F = {}
local INSIDE = { Downloads = true, Documents = true, Public = true }

-- named makes a folder of what someone typed: "Novels" goes into top, "Documents/Novels" where it says
local function named(text, top)
  local parts = {}
  for p in text:gmatch('[^/\\]+') do if p:find('[^ .]') then parts[#parts + 1] = D.safe(p, '') end end
  if not parts[1] then return nil end
  local first = parts[1]:sub(1, 1):upper() .. parts[1]:sub(2):lower()
  if INSIDE[first] then parts[1] = first else table.insert(parts, 1, top) end
  return table.concat(parts, '/')
end

function F.screen()
  local list, seen, shared, top = {}, {}, {}, nil
  local function add(path)
    if not seen[path] and #list < 60 then seen[path], list[#list + 1] = true, path end
  end
  A.at('looking for folders')
  A.try(function() A.ctx.budget:extend() end)
  for _, name in ipairs(D.FOLDERS) do
    if D.takes(name) then
      shared[#shared + 1] = name
      top = top or INSIDE[name] and name
    end
  end
  if top then add(top .. '/NovelCheck') end
  for _, name in ipairs(shared) do add(name) end
  if C.v.folder ~= '' then add(C.v.folder) end
  for _, name in ipairs(shared) do
    local got = INSIDE[name] and A.try(function() return D.folder(name):list() end)
    for _, e in ipairs(type(got) == 'table' and got or {}) do
      if type(e) == 'table' and e.dir and type(e.name) == 'string' and not e.name:find('^%.') then add(name .. '/' .. e.name) end
    end
  end
  local function pick(path)
    if not D.takes(path) then return A.say('The reader does not let an app save there.') end
    add(path)
    C.set('folder', path)
    A.say('New books go to ' .. path .. '.')
  end
  return M.screen({ title = 'Books go to', tab = 'More', intro = 'New downloads go here; the books already here stay where they are. The reader lets an app save only in these folders and in folders inside them.', rows = function()
    local rows = {}
    for i, path in ipairs(list) do
      local where, inner = path:match('^([^/]+)/(.+)$')
      rows[i] = { inner or path, inner and (i == 1 and 'A folder of its own, in ' or 'In ') .. where, function() pick(path) end, mark = path == C.v.folder }
    end
    if top then
      rows[#rows + 1] = { 'Another folder', 'Type its name; it is made in ' .. top, function()
        A.typed('Name of the folder', '', function(text)
          local path = named(text, top)
          if path then pick(path) end
        end)
      end }
    end
    return rows
  end })
end

return F
