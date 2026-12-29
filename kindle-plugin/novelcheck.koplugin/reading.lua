--[[
NovelCheck plugin: the first screen of its window. The books being read on any reader, what comes next in the series and, in the room
that is left, the first books of the Nightstand. It adds its functions to the NovelCheck plugin class (see main.lua).
]]

local _ = require("gettext")

return function(NovelCheck)
    local P, many = NovelCheck.pieces, NovelCheck.many
    local MOST, CARD = 3, 200 -- the most cards on a page, and the height of the highest

    -- cardsOf sorts the Nightstand's books: the ones being read, the last one read first, with what comes next in the series of the
    -- first that has a next, and all the others
    local function cardsOf(plugin, books)
        local cards, rest, after, over = {}, {}, nil, nil
        for i, b in ipairs(books) do
            if b.status == "reading" then
                cards[#cards + 1] = { book = b, place = plugin:placeOf(b), nr = i }
            end
        end
        table.sort(cards, function(x, y)
            if x.place.at ~= y.place.at then
                return x.place.at > y.place.at
            end
            return x.nr < y.nr
        end)
        for i, c in ipairs(cards) do
            if c.book.after and not after then
                after, over = c.book.after, i == 1 and _("Next in the series") or _("Next after") .. " " .. (c.book.short or c.book.title)
            end
        end
        for _i, b in ipairs(books) do
            if b.status ~= "reading" and not (after and after.id == b.id) then
                rest[#rest + 1] = b
            end
        end
        return cards, rest, after, over
    end

    local function fillReading(s, body, w, room, plugin)
        if not s.books[1] then
            return plugin:sayWhy(s, body, w)
        end
        local function add(...) -- all of these, or none when there is no room for them
            local pieces, h = { ... }, 0
            for _i, piece in ipairs(pieces) do
                h = h + piece:getSize().h
            end
            if h > room then
                return P.free(pieces)
            end
            for _i, piece in ipairs(pieces) do
                body[#body + 1] = piece
            end
            room = room - h
            return true
        end
        plugin:lookAtHistory()
        local cards, rest, after, over = cardsOf(plugin, s.books)
        local per, covers = math.max(1, math.min(MOST, math.floor(room / P.px(CARD)))), {}
        s.pages = math.max(1, math.ceil(#cards / per))
        s.page = math.min(s.page or 1, s.pages)
        for i = (s.page - 1) * per + 1, math.min(#cards, s.page * per) do
            local b, place = cards[i].book, cards[i].place
            local function page()
                plugin:showBook(b)
            end
            covers[#covers + 1] = b.id
            add(P.card(w, { title = b.short or b.title, author = b.author, series = plugin.given(b.series) and b.series or nil, lines = { place.line },
                percent = place.percent, cover = plugin:coverOf(b.id), hold = page, on_series = function() plugin:showSeries(b.id) end,
                tap = place.path and function() plugin:openPath(place.path) end or page }))
        end
        plugin:getCovers(covers)
        if not cards[1] then
            add(P.gap(16), P.para(_("You are not reading a book right now."), 20, w), P.gap(8))
        end
        if s.page > 1 then
            return
        end
        local function row(b)
            return P.row(w, plugin:addSide(plugin:row(b), b))
        end
        if after then
            add(P.heading(w, over, after.of and after.n .. " " .. _("of") .. " " .. after.of), row(after))
        end
        if rest[1] and add(P.heading(w, _("Your Nightstand"), many(#s.books), function() plugin:openTab("nightstand") end), row(rest[1])) then
            for i = 2, #rest do
                if not add(row(rest[i])) then
                    break
                end
            end
        end
    end

    -- sentText says when NovelCheck heard last what is on this device
    function NovelCheck:sentText()
        local at = tonumber(self.settings:readSetting("reported_at"))
        return at and _("Sent to NovelCheck") .. " " .. self:timeText(at) or _("Not sent to NovelCheck yet")
    end

    function NovelCheck:readingScreen()
        local s = self:nightstandScreen()
        s.title, s.tab, s.fill = _("Reading"), "reading", fillReading
        s.note = function() return self:pausedUntil() and _("Automatic jobs are paused: see More > Settings") or self:sentText() end
        return s
    end
end
