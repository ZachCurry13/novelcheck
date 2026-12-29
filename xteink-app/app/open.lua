-- Opening a book. The reader opens a book of its library by a number, but that library has a book only once it was opened there.
-- So a new download is opened by the name of its file: where it lies if this firmware can do that, and else from this app's own
-- folder, which it is moved to first.
local A = require('app')
local J = require('job')
local K = require('card')
local D = require('down')
local R = require('reader')

-- can asks before a file is opened: the reader closes this app for it
local function can(file)
  local ok, yes = pcall(function() return A.ctx.system:can_open('file', file) end)
  return ok and yes == true
end

local function open(b)
  local function listed(id)
    local r = D.of(b)
    id = id or r and r.id
    if not id then return false end
    A.log('open ' .. b.title)
    if R.leave('book', { id = id }) then return true end
    if r then r.id, r.here = nil, false end -- its file was moved or deleted
  end
  if listed(b.reader) then return true end
  local g = b.id and D.there(b.id)
  if g then
    A.log('open the file ' .. g.name)
    for _, file in ipairs(g.folder == K.OWN and { { name = g.name } } or { { name = g.name, folder = g.folder }, { name = g.folder .. '/' .. g.name } }) do
      if can(file) and R.leave('file', file) then return true end
    end
    local name, why
    if can() and g.folder ~= K.OWN then
      A.say('Opening it for the first time. This takes a moment…')
      D.now, D.part = b.id, 0
      name, why = D.own(b.id, function(part)
        D.part = part
        A.redraw()
      end)
      D.now = nil
      if name and can({ name = name }) and R.leave('file', { name = name }) then return true end
    end
    return false, 'The device did not open it from here. It is in ' .. g.folder .. ', in All Files.', why
  end
  R.load()
  return listed(), 'Open it from your library: this app could not.'
end

local busy = false
local function go(b)
  busy = true
  J.go(function()
    local ok, said, why = open(b)
    if ok then return end
    A.problem('“' .. b.title .. '” did not open' .. (why and ': ' .. why or ''))
    A.say(said)
  end, function() busy = false end)
end

-- b is a book with its title and author: id is NovelCheck's number, reader the reader's own, when they are known. An app can't
-- turn to a page, so someone who is further on another reader is told where that is, once for each place.
return function(b)
  if busy or D.now then return A.say(D.now and 'One moment: a book is coming in.') end
  local S, r = require('sync'), D.of(b)
  local here = math.floor(tonumber(b.percent or r and r.percent) or 0)
  local far = R.further(b.there, here)
  local place = far and R.key(b.title) .. ' ' .. far.percent
  if not far or S.v.told == place then return go(b) end
  require('menu').ask('Your place', 'On ' .. far.device .. ' you are at ' .. far.percent .. '%, here at ' .. here ..
    "%.\n\nThis app can't turn to a page. With Wi-Fi on, the device may go there by itself. If it doesn't: in the book, open Progress, then Jump to, and pick " .. far.percent .. '%.', {
    { 'Open the book', function()
      S.v.told = place
      S.save()
      go(b)
    end }, { 'Not now' } })
end
