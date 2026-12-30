--[[
NovelCheck plugin: a book's page in its window: the cover, the spice level, what can be done with the book, then why it has that
level, what it is about and what it contains. What the list knew shows at once, the rest once NovelCheck has answered (lists.lua
asks). What the buttons do is in lookup.lua. It adds its functions to the NovelCheck plugin class (see main.lua).
]]

local HorizontalGroup = require("ui/widget/horizontalgroup")
local HorizontalSpan = require("ui/widget/horizontalspan")
local VerticalGroup = require("ui/widget/verticalgroup")
local _ = require("gettext")

return function(NovelCheck)
    local P, given = NovelCheck.pieces, NovelCheck.given
    local px = P.px
    NovelCheck.SPICE = { [0] = _("No Romance"), _("Sweet Romance"), _("Romantic"), _("Steamy Closed-Door"), _("Explicit / Open Door"), _("Very Explicit / Erotica-Level") }
    local FORMAT = { ebook = _("ebook"), audio = _("audiobook") }
    local SIZE = 18 -- of the text

    -- factsOf is all there is to read about a book, as one text
    local function factsOf(b)
        local out = {}
        local function add(before, text)
            if given(text) then
                out[#out + 1] = before .. text
            end
        end
        add(_("Why this level:") .. " ", b.reason)
        add("", b.verdict)
        add("", b.summary)
        add(_("Has:") .. " ", table.concat(b.flags or {}, ", "))
        for _i, g in ipairs(b.content or {}) do
            add(g.group .. ": ", table.concat(g.items or {}, ", "))
        end
        add(_("Genres:") .. " ", table.concat(b.genres or {}, ", "))
        if (b.hc_rating or 0) > 0 then
            add("★ ", string.format("%.1f %s %d %s", b.hc_rating, _("from"), b.hc_ratings or 0, _("Hardcover readers")))
        end
        if (b.my_stars or 0) > 0 then
            add(_("You gave it") .. " ", b.my_stars .. " ★")
        end
        return table.concat(out, "\n\n")
    end

    -- inLibrary: a list only has books of the library, but for the ones it says are missing
    local function inLibrary(b)
        if b.in_library == nil then
            return given(b.url) and not given(b.missing)
        end
        return b.in_library
    end

    -- buttonsOf is what can be done with the book: {{words, what it does (nil: nothing)}, …}
    local function buttonsOf(plugin, s)
        local b, out = s.book, {}
        local function add(words, fn)
            out[#out + 1] = { words, fn }
        end
        if b.blocked then
            add(s.asked and _("Asked") or _("Ask a parent for access"), not s.asked and function() plugin:askAccess(s) end)
            return out
        end
        local path = plugin:pathOf(b)
        if path then
            add(_("Open"), function() plugin:openPath(path) end)
        elseif plugin.getting[b.id] then
            add(_("Downloading…"))
        elseif b.on_device then
            add(plugin:hereText())
        elseif given(b.url) then
            add(_("Download"), function() plugin:getBook(b) end)
        end
        if inLibrary(b) then
            local on = given(b.queue)
            add(on and _("Remove from Nightstand") or _("Add to Nightstand"), function() plugin:putOnNightstand(s, not on) end)
        elseif (b.free or s.free) and not given(b.url) then
            add(_("Add to NovelCheck (free)"), function() plugin:addFreeCopy(b.title, b.author) end)
        end
        for _i, f in ipairs(b.request or {}) do
            add(_("Request the") .. " " .. FORMAT[f], function() plugin:requestFormat(s, f) end)
        end
        for _i, f in ipairs(b.wished or {}) do
            add(_("Asked for the") .. " " .. FORMAT[f])
        end
        return out
    end

    -- top is the cover with the title and what else is said in a line
    local function top(plugin, b, w)
        local cover = P.cover(b.id and plugin:coverOf(b.id), b.title, px(130))
        local wide = w - cover:getSize().w - px(16)
        local words, series = VerticalGroup:new{ align = "left", P.para(b.title, 26, wide, { bold = true, lines = 3 }) }, nil
        local function say(text, lines)
            words[#words + 1] = P.gap(3)
            words[#words + 1] = P.para(text, SIZE, wide, { lines = lines or 1 })
        end
        if given(b.author) then
            say(b.author, 2)
        end
        if given(b.series) then
            words[#words + 1] = P.gap(3)
            words[#words + 1] = P.named(b.series .. (inLibrary(b) and " ›" or ""), SIZE, { w = wide })
            if inLibrary(b) then
                series = P.tap(words[#words], function() plugin:showSeries(b.id) end, { what = "series", grow = px(6) })
                words[#words] = series
            end
        end
        if not b.blocked then
            say((b.level and _("Spice level") .. " " .. b.level .. ": " .. plugin.SPICE[b.level] or _("Not rated yet")) .. (b.old_rules and " " .. _("(older)") or ""), 2)
        end
        local place = b.id and plugin:placeOf(b)
        if place and place.percent > 0 then
            say(place.away and place.line or _("You are at") .. " " .. place.percent .. "%" .. (place.line and " · " .. place.line or ""), 2)
        end
        return VerticalGroup:new{ align = "left", taps = series and { series },
            HorizontalGroup:new{ align = "top", cover, HorizontalSpan:new{ width = px(16) }, words } }
    end

    local function fillBook(s, body, w, room, plugin)
        local b = s.book
        local parts, used = {}, 0
        local function add(gap, piece)
            parts[#parts + 1], parts[#parts + 2] = P.gap(gap), piece
            used = used + px(gap) + piece:getSize().h
        end
        add(12, top(plugin, b, w))
        if b.heads_up and b.heads_up[1] then
            add(8, P.para(_("Heads-up:") .. " " .. table.concat(b.heads_up, " · "), SIZE, w, { bold = true }))
        end
        local words = given(b.message) and b.message or s.text and not b.pending and not given(b.url)
            and (inLibrary(b) and _("In the library, but not as an ebook.") or given(b.missing) and b.missing .. "." or _("Not available in the library yet."))
        if words then
            add(8, P.para(words .. (s.free and " " .. _("A free copy is available") .. " (" .. s.free .. ")." or ""), SIZE, w, { bold = true }))
        end
        local buttons = buttonsOf(plugin, s)
        for i = 1, #buttons, 2 do -- two next to each other
            local pair = HorizontalGroup:new{ taps = {} }
            for n = i, math.min(i + 1, #buttons) do
                local wide = buttons[i + 1] and math.floor((w - px(10)) / 2) or w
                local button = P.button(buttons[n][1], buttons[n][2], { w = wide, frame = n == 1 and 4 or 2, thin = n > 1, wide = 4, off = not buttons[n][2] })
                pair.taps[#pair.taps + 1] = button
                pair[#pair + 1] = button
                pair[#pair + 1] = n == i and buttons[i + 1] and HorizontalSpan:new{ width = px(10) } or nil
            end
            add(10, pair)
        end

        local text = factsOf(b)
        if s.checking or b.pending then
            text = s.checking and _("Checking this book. It can take a minute.") or _("Still being checked. Try again in a minute.")
        elseif not s.text then
            text = s.err or s.offline and _("There is no Wi-Fi, so this is all for now.") or _("One moment…")
        end
        -- the text begins under the buttons and goes on over as many pages as it needs
        local line, all = P.lineHeight(SIZE), text == "" and 0 or P.lineCount(text, SIZE, w)
        local first, per = math.floor((room - used - px(12)) / line), math.floor((room - px(12)) / line)
        first = first < 2 and 0 or first
        s.pages = 1 + math.max(0, math.ceil((all - first) / per))
        s.page = math.min(s.page or 1, s.pages)
        local from, lines = 1, first
        if s.page > 1 then
            from, lines = first + (s.page - 2) * per + 1, per
            P.free(parts)
        else
            for i, piece in ipairs(parts) do
                body[i] = piece
            end
        end
        if lines > 0 and from <= all then
            body[#body + 1] = P.gap(12)
            body[#body + 1] = P.para(text, SIZE, w, { from = from, lines = math.min(lines, all - from + 1) })
        end
        if b.id then
            plugin:getCovers({ b.id })
        end
    end

    -- bookScreen is the page of a book from a list; one that was looked up online has no id yet.
    function NovelCheck:bookScreen(known)
        local s = { fill = fillBook, quiet = true, path = known.id and "/kosync/plugin/info/" .. known.id, keep = known.id and "book-" .. known.id .. ".json", book = {} }
        for k, v in pairs(known) do
            s.book[k] = v
        end
        if known.status == "reading" or known.status == "queued" then
            s.book.queue, s.book.status = known.status, nil
        end
        function s.take(_s, info)
            local n = tonumber(info.series_index) or 0
            info.series = given(info.series) and info.series .. (n > 0 and string.format(" #%g", n) or "") or known.series
            info.title, info.author, info.missing = info.title or known.title, info.author or known.author, known.missing
            s.book = info
            self:lookForFree(s)
        end
        return self:listScreen(s)
    end

    function NovelCheck:showBook(b)
        self:go(self:bookScreen(b))
    end
end
