-- Drawing. A screen is drawn from scratch each time, and everything that can be tapped is noted while it is drawn.
-- Nothing is filled black over a large area: that leaves shadows on this kind of screen.
local A = require('app')
local U = { W = 480, H = 800, M = 20, TOP = 58, BOTTOM = 700, LINE = { small = 20, medium = 24, large = 30 } }
local hits = {}

function U.begin(g)
  U.g, hits = g, {}
  g:clear(0)
end
function U.hit(x, y, w, h, fn) hits[#hits + 1] = { x, y, w, h, fn } end
-- tap runs what was drawn last at that place
function U.tap(x, y)
  for i = #hits, 1, -1 do
    local t = hits[i]
    if x >= t[1] and x < t[1] + t[3] and y >= t[2] and y < t[2] + t[4] then return t[5]() end
  end
end

function U.width(s, size, bold)
  local ok, w = pcall(function() return A.ctx.fonts[size]:measure(s) end)
  local n = utf8.len(s) or #s
  return (ok and tonumber(w) or n * 12) + (bold and n or 0) -- bold letters are a little wider than the font says
end
function U.text(x, y, s, size, bold) U.g:text(x, y, s, { font = A.ctx.fonts[size], bold = bold or nil }) end
function U.right(x, y, s, size, bold) U.text(x - U.width(s, size, bold) // 1, y, s, size, bold) end
function U.center(x, y, w, s, size, bold) U.text(x + (w - U.width(s, size, bold)) // 2, y, s, size, bold) end

local function shorter(s) -- without its last letter, however many bytes that has
  return s:sub(1, (utf8.offset(s, -1) or #s) - 1)
end
function U.fit(s, size, w, bold)
  s = tostring(s or '')
  if U.width(s, size, bold) <= w then return s end
  while s ~= '' and U.width(s .. '…', size, bold) > w do s = shorter(s) end
  return (s:gsub('[ ,:;-]+$', '')) .. '…'
end

-- wrap breaks text into lines of width w; past max lines the last one ends in "…".
function U.wrap(s, size, w, max, bold)
  local out, line = {}, ''
  for word in tostring(s or ''):gmatch('%S+') do
    local longer = line == '' and word or line .. ' ' .. word
    if line ~= '' and U.width(longer, size, bold) > w then
      out[#out + 1], line = line, word
    else
      line = longer
    end
  end
  if line ~= '' then out[#out + 1] = line end
  if max and #out > max then
    out[max] = U.fit(table.concat(out, ' ', max, #out), size, w, bold)
    for i = #out, max + 1, -1 do out[i] = nil end
  end
  for i = 1, #out do out[i] = U.fit(out[i], size, w, bold) end -- one word wider than the line
  return out
end
-- para writes wrapped text and gives the height it took
function U.para(x, y, w, s, size, max, bold)
  local lines = U.wrap(s, size, w, max, bold)
  for i = 1, #lines do U.text(x, y + (i - 1) * (U.LINE[size] + 3), lines[i], size, bold) end
  return #lines * (U.LINE[size] + 3)
end

function U.line(y) U.g:line(U.M, y, U.W - U.M, y) end
function U.box(x, y, w, h, thick) U.g:rect(x, y, w, h, { line_width = thick or 2, radius = 10 }) end
-- button: strong ones have a thick frame and bold words; without fn it is only a frame (something already done)
function U.button(x, y, w, h, label, fn, strong, size)
  size = size or 'medium'
  U.box(x, y, w, h, strong and 4 or 2)
  U.center(x, y + (h - U.LINE[size]) // 2, w, U.fit(label, size, w - 12, strong), size, strong)
  if fn then U.hit(x, y, w, h, fn) end
end

function U.bar(x, y, w, h, part)
  U.g:rect(x, y, w, h, { line_width = 2, radius = h // 2 })
  local full = math.floor((w - 6) * math.max(0, math.min(1, part)))
  if full > 4 then U.g:rect(x + 3, y + 3, full, h - 6, { fill = true, radius = (h - 6) // 2 }) end
end

-- star with its middle at x, y
function U.star(x, y, r, full)
  local p = {}
  for i = 0, 9 do
    local a, d = math.pi * (i / 5 - 0.5), i % 2 == 0 and r or r * 0.42
    p[#p + 1], p[#p + 2] = math.floor(x + d * math.cos(a) + 0.5), math.floor(y + d * math.sin(a) + 0.5)
  end
  U.g:polygon(p, { fill = full or nil, line_width = 2 })
end

-- cover draws a picture inside a box, or the title in a frame when there is none
function U.cover(img, x, y, w, h, title)
  if img then
    local iw, ih = img.width, img.height
    local dw = math.min(w, h * iw // ih)
    local dh = dw * ih // iw
    local dark = A.try(function() return A.ctx.device:display().dark end)
    U.g:image(img, x + (w - dw) // 2, y + (h - dh) // 2, { w = dw, h = dh, invert = dark or nil })
    return
  end
  local rim = w < 120 and 5 or 9
  U.g:rect(x, y, w, h, { line_width = 2 })
  U.g:rect(x + rim, y + rim, w - 2 * rim, h - 2 * rim, { line_width = 1 })
  local lines = U.wrap(title, 'small', w - 2 * rim - 6, 4, true)
  for i = 1, #lines do U.center(x, y + (h - #lines * 23) // 2 + (i - 1) * 23, w, lines[i], 'small', true) end
end

-- header: the name of the screen, the time and, where there is room, the battery; back shows an arrow that goes back. When this app
-- is the home screen, three lines in the corner of the first screens open the reader's own menu.
function U.header(title, back)
  local x, edge = U.M, U.W - U.M
  if back then
    for i = 0, 2 do
      U.g:line(x + 10 + i, 23, x + 2 + i, 33)
      U.g:line(x + 2 + i, 33, x + 10 + i, 43)
    end
    U.hit(0, 0, 330, 66, A.back)
    x = x + 26
  elseif A.try(function() return A.ctx.system:is_home() end) == true then
    edge = 412
    U.box(424, 11, 40, 36, 2)
    for i = 0, 8 do U.g:line(433, 20 + i % 3 * 8 + i // 3, 455, 20 + i % 3 * 8 + i // 3) end
    U.hit(412, 0, 68, 62, function() if not require('reader').leave('menu') then A.say('The reader did not open it.') end end)
  end
  local b = A.try(function() return A.ctx.device:battery().percent end)
  local time = A.clock(A.now().here)
  local right = time .. (b and '   ' .. b .. '%' or '')
  local function room() return edge - x - U.width(right, 'small') - 16 end
  if U.width(title, 'large', true) > room() then right = time end
  U.right(edge, 24, right, 'small')
  U.text(x, 17, U.fit(title, 'large', room(), true), 'large', true)
  U.line(U.TOP)
end

-- the tabs at the bottom, as wide as their words need; the one we are in has a thick frame
local TABS = { 'Reading', 'Nightstand', 'New', 'Search', 'More' }
function U.tabs(active)
  local x, pad = 8, 464 - 4 * (#TABS - 1)
  for _, t in ipairs(TABS) do pad = pad - U.width(t, 'small') end
  for _, t in ipairs(TABS) do
    local w = math.floor(U.width(t, 'small') + pad / #TABS)
    U.box(x, 738, w, 50, t == active and 4 or 2)
    U.center(x, 753, w, t, 'small')
    U.hit(x, 738, w, 62, function() A.tab(t) end)
    x = x + w + 4
  end
end

-- strip is the space between the page and the tabs: a message when there is one, else what is going on (state) and which page
-- this is. A white box over the page is no option: some firmware versions fill every box black.
function U.strip(state, n, of)
  if A.note then
    local lines = U.wrap(A.note, 'small', U.W - 2 * U.M, 2, true)
    for i = 1, #lines do U.text(U.M, 697 + (i - 1) * 18 + (#lines == 1 and 12 or 0), lines[i], 'small', true) end
    return
  end
  if state then U.text(U.M, 709, U.fit(state, 'small', (of or 1) < 2 and 440 or 290), 'small') end
  if (of or 1) < 2 then return end
  U.center(330, 709, 130, n .. ' of ' .. of, 'small')
  if n > 1 then U.text(336, 709, '<', 'small', true) end
  if n < of then U.right(456, 709, '>', 'small', true) end
  U.hit(310, 700, 85, 38, function() A.turn(-1) end)
  U.hit(395, 700, 85, 38, function() A.turn(1) end)
end

return U
