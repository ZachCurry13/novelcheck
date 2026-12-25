-- A screen made of rows to tap (the More tab, the settings, a choice to make), a question, and a page of text.
local A = require('app')
local U = require('ui')
local M = {}
local ROW = 66

local function tick(x, y, on)
  U.g:rect(x, y, 28, 28, { line_width = 2, radius = 5 })
  if on then
    for i = 0, 3 do
      U.g:line(x + 5, y + 13 + i, x + 11, y + 19 + i)
      U.g:line(x + 11, y + 19 + i, x + 23, y + 5 + i)
    end
  end
end

-- screen takes {title, tab, intro, rows}; rows() gives { {text, second line, fn, mark = true or false for a tick box}, … }
function M.screen(o)
  o.at = 1
  function o:draw()
    U.header(o.title, #A.stack > 1)
    local y = U.TOP + 4
    if o.intro then y = y + U.para(U.M, y + 10, U.W - 2 * U.M, o.intro, 'small', 9) + 14 end
    local rows, per = o.rows(), (U.BOTTOM - y) // ROW
    o.pages = math.max(1, (#rows + per - 1) // per)
    o.at = math.min(o.at, o.pages)
    for i = 1, per do
      local r = rows[(o.at - 1) * per + i]
      if not r then break end
      local top, w = y + (i - 1) * ROW, U.W - 2 * U.M - 40
      U.text(U.M, r[2] and top + 9 or top + 21, U.fit(r[1], 'medium', w, true), 'medium', true)
      if r[2] then U.text(U.M, top + 37, U.fit(r[2], 'small', w), 'small') end
      if r.mark ~= nil then tick(U.W - U.M - 30, top + 19, r.mark)
      elseif r[3] then U.right(U.W - U.M, top + 21, '>', 'medium') end
      U.line(top + ROW - 1)
      if r[3] then U.hit(0, top, U.W, ROW, r[3]) end
    end
    if #rows == 0 then U.para(U.M, y + 20, U.W - 2 * U.M, o.busy and 'One moment…' or o.empty or 'Nothing here.', 'medium') end
    U.strip(nil, o.at, o.pages)
    U.tabs(o.tab)
  end
  return o
end

-- choose shows values to pick one from: list is { {value, label, second line}, … }
function M.choose(title, intro, list, now, fn)
  A.go(M.screen({ title = title, intro = intro, rows = function()
    local rows = {}
    for i, v in ipairs(list) do
      rows[i] = { v[2], v[3], function()
        now = v[1]
        fn(v[1])
        A.redraw()
      end, mark = v[1] == now }
    end
    return rows
  end }))
end

-- ask puts a question: choices are { {label, fn}, … }, the first in a thick frame; each one closes the question first
function M.ask(title, text, choices)
  A.go({ title = title, draw = function()
    U.header(title, true)
    local y = 82
    for line in (text .. '\n'):gmatch('(.-)\n') do y = y + (line == '' and 12 or U.para(U.M, y, U.W - 2 * U.M, line, 'medium', 14)) end
    y = y + 20
    for i, c in ipairs(choices) do
      U.button(U.M, y, U.W - 2 * U.M, 60, c[1], function()
        A.back()
        if c[2] then c[2]() end
      end, i == 1)
      y = y + 72
    end
    U.strip()
    U.tabs()
  end })
end

-- page shows text, a page at a time; an empty line in it stays empty
function M.page(title, text, tab)
  local s = { at = 1, title = title, text = text }
  function s:draw()
    U.header(title, true)
    if self.was ~= self.text then
      self.was, self.lines = self.text, {}
      for part in (self.text .. '\n'):gmatch('(.-)\n') do
        local lines = U.wrap(part, 'small', U.W - 2 * U.M)
        for _, l in ipairs(lines) do self.lines[#self.lines + 1] = l end
        if #lines == 0 then self.lines[#self.lines + 1] = '' end
      end
    end
    local pitch, per = 25, 24
    self.pages = math.max(1, (#self.lines + per - 1) // per)
    self.at = math.min(self.at, self.pages)
    for i = 1, per do
      local l = self.lines[(self.at - 1) * per + i]
      if l and l ~= '' then U.text(U.M, 76 + (i - 1) * pitch, l, 'small') end
    end
    U.strip(nil, self.at, self.pages)
    U.tabs(tab)
  end
  return s
end

return M
