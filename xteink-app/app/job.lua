-- Long work written as one line of steps: J.go starts it, J.wait stops it until an answer comes back, and the screen keeps
-- working in between.
local A = require('app')
local J = {}
local current

local function step(co, ...)
  local before = current
  current = co
  local ok, err = coroutine.resume(co, ...)
  current = before
  if not ok then A.wrong(err) end
end

-- go runs fn; last runs when it has ended, well or not
function J.go(fn, last)
  step(coroutine.create(function()
    local ok, err = A.run(fn)
    if last then last() end
    if not ok then error(err, 0) end
  end))
end

-- wait calls start with a function to hand the answer to, and gives that answer back
function J.wait(start)
  local co, answer, waiting = current, nil, false
  start(function(...)
    if waiting then step(co, ...) else answer = table.pack(...) end
  end)
  if answer then return table.unpack(answer, 1, answer.n) end
  waiting = true
  return coroutine.yield()
end

function J.pause(ms) J.wait(function(done) A.after(ms or 1, done) end) end
-- rest is a pause inside a job and nothing outside of one, for work that is done both ways
function J.rest() if current then J.pause() end end

return J
