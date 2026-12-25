-- JSON the way the firmware does it: null is a value of its own, wrong text gives nil and a reason.
local J = { null = io.stderr } -- a userdata, as on the reader

local function quote(s)
  return '"' .. s:gsub('[%c"\\]', function(c) return ('\\u%04x'):format(c:byte()) end) .. '"'
end
function J:encode(v)
  local t = type(v)
  if v == J.null then return 'null'
  elseif t == 'table' then
    local out = {}
    if #v > 0 then
      for i, x in ipairs(v) do out[i] = J:encode(x) end
      return '[' .. table.concat(out, ',') .. ']'
    end
    for k, x in pairs(v) do out[#out + 1] = quote(tostring(k)) .. ':' .. J:encode(x) end
    return '{' .. table.concat(out, ',') .. '}'
  elseif t == 'string' then return quote(v)
  elseif t == 'number' or t == 'boolean' then return tostring(v) end
  error('JSON can not hold a ' .. t)
end

local ESC = { b = '\b', f = '\f', n = '\n', r = '\r', t = '\t' }
local value
local function space(s, i) return s:match('^[ \t\r\n]*()', i) end
local function str(s, i)
  local out = {}
  while true do
    local a, b = s:match('^([^"\\]*)()', i)
    out[#out + 1] = a
    if s:sub(b, b) == '"' then return table.concat(out), b + 1 end
    local c = s:sub(b + 1, b + 1)
    if c == 'u' then
      local n = tonumber(s:sub(b + 2, b + 5), 16)
      i = b + 6
      if n >= 0xD800 and n < 0xDC00 then
        n = 0x10000 + (n - 0xD800) * 1024 + tonumber(s:sub(i + 2, i + 5), 16) - 0xDC00
        i = i + 6
      end
      out[#out + 1] = utf8.char(n)
    elseif c == '' then error('cut off')
    else
      out[#out + 1] = ESC[c] or c
      i = b + 2
    end
  end
end
function value(s, i)
  i = space(s, i)
  local c = s:sub(i, i)
  if c == '"' then return str(s, i + 1) end
  if c == '{' or c == '[' then
    local out, close = {}, c == '{' and '}' or ']'
    i = space(s, i + 1)
    while s:sub(i, i) ~= close do
      local k, v = #out + 1, nil
      if c == '{' then
        k, i = str(s, i + 1)
        i = space(s, i) + 1
      end
      v, i = value(s, i)
      out[k] = v
      i = space(s, i)
      if s:sub(i, i) == ',' then i = space(s, i + 1) elseif s:sub(i, i) ~= close then error('unexpected') end
    end
    return out, i + 1
  end
  for word, v in pairs({ ['true'] = true, ['false'] = false, null = J.null }) do if s:sub(i, i + #word - 1) == word then return v, i + #word end end
  local n, e = s:match('^(-?[%d.eE+-]+)()', i)
  return tonumber(n) or error('unexpected'), e
end
function J:decode(s)
  local ok, v = pcall(value, s, 1)
  if not ok then return nil, 'invalid_argument' end
  return v
end

return J
