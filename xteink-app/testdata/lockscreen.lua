-- The stand-in reader's sleep screen: what the firmware gives an app for it, and the short sessions it runs it in.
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
  -- says that it is done, every is how many seconds it wants until the next time.
  function Reader:sleep(source, reason)
    local r = self
    self.over, self.every = false, nil
    self:run(source, '@lockscreen.lua', function(ctx)
      ctx.lock = { reason = reason or 'first', done = function() r.over = true end, set_interval = function(_, sec)
        assert(math.type(sec) == 'integer' and sec >= 30 and sec <= 3600, 'not an interval: ' .. tostring(sec))
        r.every = sec
        return true
      end }
      ctx.budget, ctx.system, ctx.lockscreen, ctx.input, ctx.inbox.ack = nil, nil, nil, nil, nil
    end)
  end
end
