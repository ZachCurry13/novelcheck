-- The stand-in reader's screen. It keeps what was drawn, finds what a person would call wrong with it (words outside the
-- screen or on top of other words, more drawing than the firmware carries out), and saves it as an SVG picture.
local Canvas = {}
Canvas.__index = Canvas

-- Letter widths of Noto Sans in thousandths of its size, from the space on. The reader's own font is not public; the sizes below
-- make a line as wide as it was measured on a photo of the app on an X4 Pro (firmware 26122502).
local REGULAR = { 260,269,408,646,572,831,732,225,300,300,551,572,268,322,268,372,572,572,572,572,572,572,572,572,572,572,268,268,572,572,572,434,899,639,650,632,730,556,519,728,741,339,273,619,524,907,760,781,605,781,622,549,556,731,600,930,586,566,572,329,372,329,572,444,281,561,615,480,615,564,344,615,618,258,258,534,258,935,618,605,615,615,413,479,361,618,508,786,529,510,470,380,551,380,572 }
local BOLD = { 260,282,479,646,572,902,750,266,339,339,542,572,285,320,281,415,572,572,572,572,572,572,572,572,572,572,281,285,572,572,572,477,898,692,665,642,732,560,549,724,765,389,331,664,559,943,813,791,621,791,656,551,577,756,650,967,670,626,579,331,415,331,572,411,365,599,632,516,632,597,387,632,650,299,298,620,298,975,650,625,632,632,447,502,434,650,571,856,578,571,493,394,551,394,572 }
local FONTS = { small = { 21, 20 }, medium = { 25.2, 24 }, large = { 30, 30 } } -- size of the letters, height of a line
Canvas.FONTS = FONTS

function Canvas.width(s, font, bold)
  local w = 0
  for _, c in utf8.codes(s) do w = w + ((bold and BOLD or REGULAR)[c - 31] or 572) end
  return w * FONTS[font][1] / 1000
end

function Canvas.new() return setmetatable({ svg = {}, texts = {}, images = 0, count = 0, wrong = {} }, Canvas) end

local function esc(s) return (s:gsub('[&<>"]', { ['&'] = '&amp;', ['<'] = '&lt;', ['>'] = '&gt;', ['"'] = '&quot;' })) end
function Canvas:add(fmt, ...)
  self.count = self.count + 1
  self.svg[#self.svg + 1] = fmt:format(...)
end
local function num(...)
  for i = 1, select('#', ...) do assert(math.type((select(i, ...))), 'a number was expected, got ' .. tostring((select(i, ...)))) end
end

function Canvas:clear() self.svg, self.texts, self.count = {}, {}, 0 end
function Canvas:text(x, y, s, o)
  num(x, y)
  assert(type(s) == 'string', 'text must be a string, got ' .. type(s))
  assert(utf8.len(s), 'text is not UTF-8')
  assert(o and o.font and o.font.name, 'text without a font')
  local size, high = FONTS[o.font.name][1], FONTS[o.font.name][2]
  local w = Canvas.width(s, o.font.name, o.bold)
  if s ~= '' then self.texts[#self.texts + 1] = { x = x, y = y, w = w, h = high, s = s } end
  self:add('<text x="%.1f" y="%.1f" font-size="%g"%s>%s</text>', x, y + high * 0.79, size, o.bold and ' font-weight="700"' or '', esc(s))
end
function Canvas:line(x1, y1, x2, y2)
  num(x1, y1, x2, y2)
  self:add('<path d="M%d %dL%d %d" stroke="#111"/>', x1, y1, x2, y2)
end
function Canvas:rect(x, y, w, h, o)
  num(x, y, w, h)
  assert(w > 0 and h > 0, 'a box without size')
  if x < 0 or y < 0 or x + w > 480 or y + h > 800 then self.wrong[#self.wrong + 1] = ('box outside the screen: %d %d %d %d'):format(x, y, w, h) end
  if o and o.fill then self:add('<rect x="%d" y="%d" width="%d" height="%d" rx="%d" fill="%s"/>', x, y, w, h, o.radius or 0, o.color == 0 and '#fbfaf6' or '#111')
  else self:add('<rect x="%d" y="%d" width="%d" height="%d" rx="%d" fill="none" stroke="#111" stroke-width="%s"/>', x, y, w, h, o and o.radius or 0, o and o.line_width or 1) end
end
function Canvas:polygon(p, o)
  num(table.unpack(p))
  self:add('<polygon points="%s" fill="%s" stroke="#111" stroke-width="%s"/>', table.concat(p, ' '), o and o.fill and '#111' or 'none', o and o.line_width or 1)
end
function Canvas:image(img, x, y, o)
  num(x, y, o.w, o.h)
  assert(img.data, 'a picture that was released')
  self.images = self.images + 1
  self:add('<image x="%d" y="%d" width="%d" height="%d" href="data:image/jpeg;base64,%s"/>', x, y, o.w, o.h, img.data)
end

-- check gives what is wrong with the screen as it was drawn
function Canvas:check()
  local wrong = self.wrong
  local function add(...) wrong[#wrong + 1] = string.format(...) end
  if self.count > 900 then add('%d drawing commands', self.count) end
  for i, t in ipairs(self.texts) do
    if t.x < 0 or t.y < 0 or t.x + t.w > 480 or t.y + t.h > 800 then add('outside the screen: “%s”', t.s) end
    for j = i + 1, #self.texts do
      local o = self.texts[j]
      if t.x < o.x + o.w and o.x < t.x + t.w and t.y + 3 < o.y + o.h and o.y + 3 < t.y + t.h then add('“%s” lies over “%s”', o.s, t.s) end
    end
  end
  return wrong
end

function Canvas:save(path)
  local f = assert(io.open(path, 'w'))
  f:write('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 480 800" width="480" height="800" font-family="Noto Sans, sans-serif"><rect width="480" height="800" fill="#fbfaf6"/>\n',
    table.concat(self.svg, '\n'), '\n</svg>\n')
  f:close()
end

return Canvas
