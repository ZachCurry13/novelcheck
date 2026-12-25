-- Signing in: once, with the NovelCheck name and password; the reader keeps only the sync key it gets back.
local A = require('app')
local U = require('ui')
local C = require('conf')
local N = require('net')
local I = {}

-- address makes a full address out of what was typed: https, or http for a number, a port or a name on the home network
function I.address(s)
  s = s:gsub('%s', ''):gsub('/+$', '')
  local scheme, host = s:match('^(%a+)://([^/]+)')
  if not scheme then
    host = s:match('^[^/]+') or ''
    scheme = (host:match('^%d+%.%d+%.%d+%.%d+') or host:match(':%d+$') or host:match('%.local$') or not host:find('.', 1, true)) and 'http' or 'https'
  end
  scheme = scheme:lower()
  if host == '' or (scheme ~= 'http' and scheme ~= 'https') then return nil end
  return scheme .. '://' .. host
end

function I.screen()
  local s = { title = 'Sign in', server = C.v.server or '', user = C.v.user or '', device = C.v.device, password = '' }
  local FIELDS = { { 'server', 'Address of NovelCheck', 'https://books.example.com' }, { 'user', 'Your name in NovelCheck', '' }, { 'password', 'Password', '' },
    { 'device', 'What to call this reader', '' } }
  local function go()
    local server = I.address(s.server)
    if not server then return A.say('Type the address you open NovelCheck with.') end
    if s.user == '' or s.password == '' then return A.say('Type your name and your password.') end
    s.busy = true
    A.redraw()
    N.call({ method = 'POST', base = server, path = '/kosync/plugin/app-signin', body = { username = s.user, password = s.password }, first = true, done = function(r, err, status)
      s.busy = false
      if err or not r.key then
        return A.say(status == 0 and "Can't reach " .. server .. '. Check the address and Wi-Fi.' or status == 404 and 'That is not a NovelCheck address.' or err or 'NovelCheck sent something unexpected.')
      end
      C.v.server, C.v.user, C.v.key, s.password = server, r.user, r.key, ''
      C.set('device', C.name(s.device))
      A.log('signed in')
      A.start()
    end })
  end
  function s:draw()
    U.header('NovelCheck', #A.stack > 1)
    local y = 74 + U.para(U.M, 74, 440, 'Sign in once with your NovelCheck name and password. The password is not kept on this reader.', 'small', 3) + 10
    for _, f in ipairs(FIELDS) do
      local k = f[1]
      U.text(U.M, y, f[2], 'small')
      U.box(U.M, y + 24, 440, 52, 2)
      local v = k == 'password' and ('*'):rep(#s[k]) or s[k]
      U.text(U.M + 14, y + 38, U.fit(v ~= '' and v or f[3], 'medium', 412), 'medium', v ~= '')
      U.hit(U.M, y, 440, 78, function() A.typed(f[2], s[k], function(t) s[k] = k == 'device' and C.name(t) or t end, k == 'password') end)
      y = y + 92
    end
    U.button(U.M, y + 12, 440, 62, s.busy and 'Signing in…' or 'Sign in', not s.busy and go or nil, true)
    U.para(U.M, y + 92, 440, 'Easier: NovelCheck makes an app file that is signed in already. Open it on a phone or computer: Kindle, Setup, Xteink app.', 'small', 3)
    U.strip()
  end
  return s
end

return I
