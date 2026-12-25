-- A book on the reader that NovelCheck takes for another one, or doesn't know: which one it is can be said here. NovelCheck
-- goes by title and author for a file it did not send itself.
local A = require('app')
local C = require('conf')
local N = require('net')
local R = require('reader')
local L = require('lists')
local M = require('menu')
local T = {}

-- tell says that the reader's book b is the library book x, or (without one) only not the one it was taken for
local function tell(b, x)
  N.post('/kosync/plugin/match', { device = C.v.device, filename = b.own.filename, md5 = b.own.md5, title = b.own.title, author = b.own.author, was = b.id, book_id = x and x.id }, function(_, err)
    if err then return A.say(err) end
    local S = require('sync')
    S.v.days = nil -- the next sync sends all its reading time again, for the right book
    S.save()
    A.root(require('more').screen())
    A.go(require('find').mine())
    A.say(x and '“' .. b.own.title .. '” is “' .. x.title .. '”.' or 'NovelCheck no longer takes it for that book.')
  end, true)
end

function T.find(b)
  A.typed('Title or author', b.own.title, function(q)
    if q == '' then return end
    A.go(L.screen({ title = 'Which one is it?', tab = 'More', heading = 'In the library', path = '/kosync/plugin/search?q=' .. N.enc(q) .. '&' .. N.dev(),
      empty = 'The library does not have it. Search can look it up online.', side = function() return 'This one' end, tap = function(x) tell(b, x) end }))
  end)
end

function T.wrong(b)
  M.ask('Wrong book?', 'The reader has “' .. b.own.title .. '”' .. (b.own.author ~= '' and ' by ' .. b.own.author or '') .. '. NovelCheck takes it for “' .. b.title .. '”' .. ((b.author or '') ~= '' and ' by ' .. b.author or '') .. '.', {
    { 'Find the right one', function() T.find(b) end }, { 'It is not in my library', function() tell(b) end }, { 'It is this book' } })
end

function T.unknown(b)
  M.ask(b.title, 'NovelCheck does not know this book on your reader, so it has no spice level here.', {
    { 'Read it', function() if not R.open(b.title, b.author) then A.say('Open it from your library: this app could not.') end end },
    { 'Find it in NovelCheck', function() T.find(b) end }, { 'Look it up online', function() require('find').lookup(b.title) end } })
end

return T
