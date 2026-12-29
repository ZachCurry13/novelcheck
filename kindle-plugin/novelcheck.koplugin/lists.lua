--[[
NovelCheck plugin: lists of books in its window. What NovelCheck said the last time shows at once, then the newest. A list is a
screen (window.lua) with: path = what to ask NovelCheck for, keep = the file its answer is kept in, take(s, data) = puts the books of
an answer into s.books, head(s) = words over them, left and right, and what a tap on those does, empty = what to say without books,
find = opens the keyboard. What is in s.books may also be a finished row for pieces.lua: it has the field small.
It adds its functions to the NovelCheck plugin class (see main.lua).
]]

local InputDialog = require("ui/widget/inputdialog")
local NetworkMgr = require("ui/network/manager")
local UIManager = require("ui/uimanager")
local VerticalGroup = require("ui/widget/verticalgroup")
local _ = require("gettext")
local util = require("util")

return function(NovelCheck)
    local P, given = NovelCheck.pieces, NovelCheck.given

    -- many is a number of books in words
    local function many(n)
        return n .. " " .. (n == 1 and _("book") or _("books"))
    end
    NovelCheck.many = many

    local function spice(b)
        if b.status == "pending" or b.status == "processing" then
            return _("Being rated…")
        end
        return (b.level and _("Spice level") .. " " .. b.level or _("Not rated yet")) .. (b.old_rules and " " .. _("(older)") or "")
    end

    -- row is a book as P.row draws it, but for its right side. In the list of a series its number is on the left; one without an id
    -- is a number nobody knows a book for.
    function NovelCheck:row(b)
        if b.small then
            return b
        end
        local words, missing, reading = {}, given(b.missing), b.mine == "reading"
        if reading then
            words[1] = _("Reading") .. " · " .. self:placeOf(b).percent .. "%"
        elseif b.is_next then
            words[1] = _("Read next")
        end
        if not b.order and given(b.author) then -- a series mostly has one
            words[#words + 1] = b.author
        end
        if missing or not reading then
            words[#words + 1] = missing and b.missing or spice(b)
        end
        local series = b.series
        if b.order then
            series = b.also
        elseif given(b.place) then
            series = b.place
        end
        return { num = b.order, title = b.short or b.title, gray = missing, small = { table.concat(words, " · "), given(series) and series or nil },
            tap = b.id and function() self:showBook(b) end }
    end

    -- addSide puts on the right of a row what can be done with the book, or where it is
    function NovelCheck:addSide(it, b)
        if b.small then
            return it
        elseif given(b.missing) then
            if b.asked then
                it.side = _("Requested")
            elseif b.id then
                it.button, it.on_button = _("Request"), function() self:requestBook(b) end
            end
        elseif b.mine == "finished" then
            it.side = _("Finished")
        elseif self.getting[b.id] then
            it.side = _("Downloading…")
        elseif b.on_device or self:pathOf(b) then
            it.side = self:hereText()
        elseif given(b.url) then
            it.button, it.on_button = _("Download"), function() self:getBook(b) end
        else
            it.side = _("No file") -- its page says why, and offers to ask for it
        end
        return it
    end

    -- sayWhy fills a screen without books: what is going on, and a button when something can be done about it
    function NovelCheck:sayWhy(s, body, w)
        local words, button, fn = s.empty
        if not self:isConnected() then
            words, button, fn = _("This device is not connected to NovelCheck yet."), _("Connect…"), function() self:connectDialog() end
        elseif s.path and not s.text then
            words = s.err or s.offline and _("There is no Wi-Fi.") or _("One moment…")
            if s.err or s.offline then
                button, fn = _("Try again"), function()
                    s.err, s.offline = nil, nil
                    self:redraw(s)
                    self:load(s)
                end
            end
        end
        body[#body + 1] = P.gap(16)
        body[#body + 1] = P.para(words, 20, w)
        if button then
            local b = P.button(button, fn, { w = w, frame = 4 })
            body[#body + 1] = P.gap(16)
            body[#body + 1] = VerticalGroup:new{ taps = { b }, b }
        end
    end

    local function fillList(s, body, w, room, plugin)
        local function add(piece)
            body[#body + 1] = piece
            room = room - piece:getSize().h
        end
        if s.find then
            add(P.box(w, given(s.q) and s.q or _("Title or author"), not given(s.q), s.find))
        end
        if not s.books[1] then
            return plugin:sayWhy(s, body, w)
        end
        if s.head then
            local left, right, tap = s:head()
            add(P.heading(w, left, right, tap))
        end
        local rows, heights = {}, {}
        for i, b in ipairs(s.books) do
            rows[i] = plugin:row(b)
            heights[i] = P.rowHeight(rows[i])
        end
        local starts = P.pages(heights, room)
        s.pages = #starts
        for page, first in ipairs(starts) do
            if s.start and first <= s.start then
                s.page = page -- open where this row is
            end
        end
        s.start, s.page = nil, math.min(s.page or 1, s.pages)
        for i = starts[s.page], (starts[s.page + 1] or #rows + 1) - 1 do
            body[#body + 1] = P.row(w, plugin:addSide(rows[i], s.books[i]))
        end
    end

    function NovelCheck:listScreen(s)
        s.books, s.fill = s.books or {}, s.fill or fillList
        if s.keep then
            local text, at = self:kept(s.keep)
            local data = text and self:decode(text)
            if data then
                s.text, s.at = text, at
                s:take(data)
            end
        end
        return s
    end

    -- load asks NovelCheck for what is on a screen, and draws it again when there is something new. Wi-Fi is only turned on for it
    -- when there is nothing to show yet.
    function NovelCheck:load(s)
        if not s.path or s.busy or not self:isConnected() then
            return
        end
        local function ask()
            local before = tostring(s.text) .. tostring(s.err) .. tostring(s.offline)
            s.busy = true
            self:ask(s.path .. (s.path:find("?", 1, true) and "&" or "?") .. "device=" .. util.urlEncode(self:deviceName()), function(data, err, text, code)
                s.busy, s.err, s.offline = false, err, not code or nil
                if data then
                    if text ~= s.text then
                        s:take(data)
                    end
                    s.text, s.at = text, os.time()
                    if s.keep then
                        self:keep(s.keep, text)
                    end
                end
                if before ~= tostring(s.text) .. tostring(s.err) .. tostring(s.offline) then
                    self:redraw(s)
                end
            end)
        end
        if NetworkMgr:isConnected() then
            return ask()
        end
        s.offline = true
        self:redraw(s)
        if not s.text and not s.quiet then
            self:online(ask)
        end
    end

    -- typeWords asks for words with the keyboard: done(words), when there are at least so many letters
    function NovelCheck:typeWords(title, words, least, done)
        local dialog
        dialog = InputDialog:new{
            title = title,
            input = words or "",
            input_hint = _("Title or author"),
            buttons = { {
                { text = _("Cancel"), id = "close", callback = function() UIManager:close(dialog) end },
                { text = _("Search"), is_enter_default = true, callback = function()
                    local q = (dialog:getInputText() or ""):gsub("^%s+", ""):gsub("%s+$", "")
                    UIManager:close(dialog)
                    if #q >= least then
                        done(q)
                    end
                end },
            } },
        }
        UIManager:show(dialog)
        dialog:onShowKeyboard()
    end
end
