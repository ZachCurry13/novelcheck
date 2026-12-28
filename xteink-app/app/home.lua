-- The Nightstand tab. The Reading tab gets its books here too, and a book is taken off the Nightstand here.
local A = require('app')
local C = require('conf')
local D = require('down')
local N = require('net')
local L = require('lists')
local H = { off = {} } -- taken off since the list on the screen came from NovelCheck
local CACHE = 'c-nightstand.json'

-- remove takes a book off the Nightstand: in NovelCheck, in the list kept here and in the line of downloads. What is on the
-- reader stays there. done follows when that went well; a 404 says that it was not on it any more.
function H.remove(id, done)
  N.post('/kosync/plugin/nightstand/remove', { book_id = id }, function(_, err, status)
    if err and status ~= 404 then return A.say(err) end
    H.off[id] = true
    D.forget(id)
    local c = C.read(CACHE)
    if c and c.list then
      for i = #c.list, 1, -1 do if c.list[i].id == id then table.remove(c.list, i) end end
      C.write(CACHE, c)
    end
    done()
  end, true)
end
function H.added(id) H.off[id] = nil end

-- list is L.screen(o) with the books of the Nightstand; o.skip leaves out more than the ones taken off
function H.list(o)
  local skip = o.skip
  o.path, o.cache = '/kosync/plugin/up-next?after=1&' .. N.dev(), CACHE
  function o.pick(d)
    H.off = {}
    local list = L.slim(d.books)
    for _, b in ipairs(list) do b.queue = b.queue or 'queued' end -- its page then has the way off the Nightstand at once
    return list
  end
  function o.skip(b) return H.off[b.id] or skip ~= nil and skip(b) end
  return L.screen(o)
end

function H.screen()
  local o
  o = H.list({ title = 'Nightstand', back = 'Nightstand', heading = true, tab = 'Nightstand', empty = 'Nothing here yet. Find a book under New or Search and add it to your Nightstand.',
    remove = function(b)
      H.remove(b.id, function()
        o:see()
        A.say('“' .. b.title .. '” is off your Nightstand. It stays in your library.')
      end)
    end })
  return o
end

return H
