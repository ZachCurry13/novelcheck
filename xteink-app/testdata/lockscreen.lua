-- The stand-in reader's sleep screen: what the firmware gives an app for it, and the short sessions it runs it in.
local f = assert(io.open(debug.getinfo(1, 'S').source:match('^@(.*/)') .. '../manifest.json', 'rb'))
local LOCK = require('json'):decode(f:read('a')).lockscreen
f:close()

return function(Reader)
  -- sleeping adds the parts an app gets with "lockscreen" and "reader_actions" in its manifest
  function Reader:sleeping(ctx)
    local r = self
    ctx.screen = { gray_still = 4 }
    ctx.lockscreen = { is_default = function() return r.sleeps == true end, clear_default = function() r.sleeps = false return true end,
      set_default = function() -- the firmware asks the person, who says yes here
        r.sleeps = true
        ctx:after(1, function() r.app.on_resume(ctx) end)
        return true
      end }
    ctx.inbox = { list = function(_, most) return table.move(r.inbox, 1, math.min(most, #r.inbox), 1, {}) end,
      ack = function(_, seq)
        while r.inbox[1] and r.inbox[1].seq <= seq do table.remove(r.inbox, 1) end
        return true
      end }
  end

  -- sleep runs the sleep screen by itself: reason is 'first' when the reader locks and 'timer' later on. over is true once it
  -- says that it is done, dirty when it wants to be drawn again. The first session has the network, a later one only when the
  -- last that had it is net_interval_sec ago.
  function Reader:sleep(source, reason)
    local r, now = self, os.time() + self.later
    self.over, self.dirty = false, false
    if reason ~= 'timer' then self.every = LOCK.interval_sec end
    local net = reason ~= 'timer' or now - self.netted >= LOCK.net_interval_sec
    if net then self.netted = now end
    self:run(source, '@lockscreen.lua', function(ctx)
      if not net then ctx.net = nil end
      ctx.lock = { reason = reason or 'first', done = function() r.over = true end, set_interval = function(_, sec)
        assert(math.type(sec) == 'integer' and sec >= 30 and sec <= 3600, 'not an interval: ' .. tostring(sec))
        r.every = sec
        return true
      end }
      ctx.budget, ctx.system, ctx.lockscreen, ctx.input, ctx.inbox.ack = nil, nil, nil, nil, nil
    end)
  end

  -- sleeps_on lets the time pass until the reader wakes for the next session, when its clock shows a multiple of the interval, and
  -- says how many seconds that took
  function Reader:sleeps_on()
    local rest = self.every - (os.time() + self.later) % self.every
    self.later = self.later + rest
    return rest
  end
end
