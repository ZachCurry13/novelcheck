-- NovelCheck on an Xteink e-reader: the five functions its firmware calls.
local A = require('app')
local U = require('ui')
local C = require('conf')
local N = require('net')
local R = require('reader')
local D = require('down')
local J = require('job')
local S = require('sync')
local T = require('trouble')

local ROOTS = {
  Reading = function() return require('reading').screen() end,
  Nightstand = function() return require('home').screen() end,
  New = function() return require('find').new() end,
  Search = function() return require('find').search() end,
  More = function() return require('more').screen() end,
}
function A.tab(name) if C.signed() then A.root(ROOTS[name]()) end end

-- start opens the first screen; the reader's own lists and the sync come after it has been drawn once, in steps with a pause
-- after each: on a real reader they took two seconds together, in which no touch came through
function A.start()
  if not C.signed() then return A.root(require('signin').screen()) end
  A.tab('Reading')
  A.after(30, function() J.go(function()
    R.load()
    J.pause()
    A.at('looking for the downloads')
    D.check()
    require('update').tidy()
    J.pause()
    local s = A.top()
    if s.again then s:again() end
    J.pause()
    if not require('finish').check() then
      if D.line[1] then D.run() end
      require('settings').offer()
    end
    if S.due() then S.run() end
  end) end)
end

function on_load(ctx)
  A.ctx = ctx
  A.guard(function()
    local stuck = T.load()
    C.load()
    D.load()
    S.load()
    if stuck then A.broken = stuck else A.start() end
  end)
end

local function trouble(why)
  U.header('NovelCheck')
  local y = 80 + U.para(U.M, 80, 440, 'Something went wrong here.', 'medium', 2, true) + 10
  y = y + U.para(U.M, y, 440, why, 'small', 10) + 14
  y = y + U.para(U.M, y, 440, 'Your NovelCheck gets a note about this by itself, so it can be fixed. There is nothing to send.', 'small', 4) + 20
  U.button(U.M, y, 440, 60, 'Go on', function()
    A.broken = nil
    A.start()
  end, true)
end

function on_draw(ctx, g)
  A.ctx = ctx
  U.begin(g)
  if not A.broken then
    local began = A.ms()
    local ok, err = A.run(function() A.top():draw() end)
    if A.ms() - began > 800 then A.log('slow: drawing ' .. (A.top().title or '?') .. ' took ' .. A.ms() - began .. ' ms') end
    if ok then
      A.drawn = true
      return
    end
    A.broken = A.failed(err)
    U.begin(g)
  end
  pcall(trouble, A.broken)
end

-- A side button sends more than one event for a press: the release and a repeat within a quarter second don't count.
local last, at = nil, 0
local function pressed(ev)
  local phase = ev.phase or ev.action or ev.state
  if phase == 'up' or phase == 'release' or phase == 'released' or ev.pressed == false or ev.down == false then return false end
  local now = tonumber(ev.time_ms) or tonumber(A.try(function() return A.ctx.clock:millis() end)) or 0
  if last == ev.key and now - at >= 0 and now - at < 250 then return false end
  last, at = ev.key, now
  return true
end

function on_input(ctx, ev)
  A.ctx = ctx
  if ev.type == 'key' then
    if ev.key == 'back' then
      if #A.stack < 2 and not A.broken then return false end -- leave; from the home screen this opens the reader's own menu
      if pressed(ev) then A.guard(A.back) end
      return true
    end
    if ev.key == 'left' or ev.key == 'up' or ev.key == 'right' or ev.key == 'down' then
      if pressed(ev) then A.guard(A.turn, (ev.key == 'left' or ev.key == 'up') and -1 or 1) end
      return true
    end
    return false
  end
  if ev.type ~= 'pointer' then return false end
  if ev.phase ~= 'up' then return true end
  A.guard(function()
    local g = ev.gesture
    local said = A.note
    if g == 'swipe_left' or g == 'swipe_up' then A.turn(1)
    elseif g == 'swipe_right' or g == 'swipe_down' then A.turn(-1, g == 'swipe_right')
    else U.tap(ev.x, ev.y) end
    if said and A.note == said then A.say(nil) end -- a message goes away with the next touch
  end)
  return true
end

-- back from one of the reader's own dialogs, or from sleep
function on_resume(ctx)
  A.ctx = ctx
  if not A.drawn then return end
  A.guard(function()
    A.log('on the screen again, counter ' .. A.ms() // 1000)
    S.asleep()
    if S.due() then S.run() end
    A.redraw()
  end)
end

function on_leave(ctx)
  A.ctx = ctx
  pcall(function()
    S.save()
    T.close()
    ctx.net:keep_wifi(1)
  end)
end
