-- Change cover: the ones NovelCheck finds for a book, with a picture of each. The one picked shows here and in NovelCheck; the
-- reader's own library goes on showing the cover inside the book's file.
local A = require('app')
local U = require('ui')
local N = require('net')
local P = require('pics')
local V = {}

function V.open(b)
  local s = { title = 'Change cover', list = {}, busy = true }
  P.clear() -- the reader holds only a few pictures at once, and up to six come now
  local function picture(i) -- one after another, as long as this page is open
    local c = s.list[i]
    if not c or A.top() ~= s then return end
    N.call({ path = '/kosync/plugin/cover-preview?w=140&u=' .. N.enc(c.url), raw = true, done = function(_, _, _, r)
      if A.top() ~= s then return end
      c.img = P.decode(r and r.body)
      c.none = not c.img
      A.redraw()
      picture(i + 1)
    end })
  end
  local function pick(c) -- without one: back to the usual cover
    if s.asked then return end
    s.asked = true
    A.say('One moment…')
    N.call({ method = 'POST', path = '/kosync/plugin/cover', body = { book_id = b.id, url = c and c.url, reset = not c or nil }, timeout = 40000, first = true, done = function(_, err)
      s.asked = false
      if err then return A.say(err) end
      P.still(b.id)
      if A.top() == s then A.back() else
        P.clear()
        P.book(b.id)
      end
      A.say(c and 'Cover changed.' or 'The usual cover is back.')
    end })
  end
  function s:open()
    N.call({ path = '/kosync/plugin/cover-options/' .. b.id, timeout = 40000, first = true, done = function(d, err)
      s.busy, s.err = false, err
      for i, c in ipairs(d and d.candidates or {}) do if i <= 6 and type(c.url) == 'string' then s.list[#s.list + 1] = { url = c.url } end end
      A.redraw()
      picture(1)
    end })
  end
  function s:close()
    for _, c in ipairs(self.list) do if c.img then A.try(function() c.img:release() end) end end
    self.list = {}
    P.book(b.id)
  end
  function s:draw()
    U.header(self.title, true)
    local y = 74
    for i, c in ipairs(self.list) do
      local x = 20 + (i - 1) % 3 * 150
      y = 74 + (i - 1) // 3 * 222
      if c.img then
        U.cover(c.img, x, y, 140, 210)
        U.hit(x, y, 140, 210, function() pick(c) end)
      else
        U.g:rect(x, y, 140, 210, { line_width = 2 })
        U.center(x, y + 94, 140, c.none and 'No picture' or '…', 'small')
      end
    end
    if self.list[1] then y = y + 222
    else y = y + U.para(U.M, y + 6, U.W - 2 * U.M, self.busy and 'Looking for covers…' or self.err or 'No other cover was found for this book.', 'medium') + 20 end
    y = y + U.para(U.M, y, U.W - 2 * U.M, "Tap one to see it here and in NovelCheck. The device's own library keeps the cover inside the file.", 'small') + 12
    U.button(U.M, y, U.W - 2 * U.M, 52, 'Back to the usual cover', function() pick() end)
    U.strip()
    U.tabs()
  end
  A.go(s)
end

return V
