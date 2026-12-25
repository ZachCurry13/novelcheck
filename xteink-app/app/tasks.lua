-- What someone asked this reader to do from NovelCheck (Kindle, Remote). Only these things can be asked for.
local A = require('app')
local C = require('conf')
local D = require('down')
local J = require('job')
local N = require('net')
local T = {}

local function fetch(list)
  local n = 0
  for _, b in ipairs(list) do
    if not D.opens(b.format) then return 'failed', '“' .. b.title .. '” is a ' .. tostring(b.format):upper() .. ', which this reader does not open.' end
    if D.add(b) then n = n + 1 end
  end
  if n == 0 then return 'done', 'Already here.' end
  local got, bad = J.wait(function(done) D.run(done) end)
  if bad then return 'failed', got .. ' of ' .. n .. ' came. ' .. bad end
  return 'done', A.count(got, 'book') .. ' downloaded.'
end

local DO = {
  report = function() return 'done', 'Reported.' end, -- every sync does this
  download_books = function(args) return fetch(args.books or {}) end,
  download_nightstand = function()
    local up, err = require('sync').ask({ path = '/kosync/plugin/up-next', big = true })
    if not up then return 'failed', err end
    local list = {}
    for _, b in ipairs(up.books or {}) do if D.opens(b.format) then list[#list + 1] = b end end
    return fetch(list)
  end,
  delete_books = function(args) -- only books this app downloaded, which NovelCheck has as well
    local n = 0
    for _, x in ipairs(args.items or {}) do
      for id, g in pairs(D.got) do
        if g.name == x.filename and D.remove(id) then
          n = n + 1
          break
        end
      end
    end
    D.fresh = D.fresh or n > 0 -- so that this sync also reports them as gone
    return n > 0 and 'done' or 'failed', n > 0 and A.count(n, 'book') .. ' deleted.' or 'The reader does not have them any more.'
  end,
  backup = function()
    local ok, err = require('backup').run('asked')
    return ok and 'done' or 'failed', ok or err
  end,
  set_home = function(args)
    C.set('home', args.address or '')
    return 'done', 'The home address is noted.'
  end,
  selftest = function()
    local ok, err = require('check').send()
    return ok and 'done' or 'failed', ok and "The result is in NovelCheck's bug log." or err
  end,
}

-- run does the waiting tasks in turn, inside the sync, and says how each went. One this reader doesn't know stays waiting: it
-- may be meant for a Kindle.
function T.run(list)
  for _, t in ipairs(list) do
    if DO[t.kind] then
      local status, note = DO[t.kind](type(t.args) == 'table' and t.args or {})
      A.log('asked for ' .. t.kind .. ': ' .. status .. ', ' .. tostring(note))
      require('sync').post('tasks/result', { id = t.id, status = status, note = note or '' })
    end
  end
end

return T
