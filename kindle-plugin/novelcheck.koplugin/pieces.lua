--[[
NovelCheck plugin: the pieces its window (window.lua) is put together from: words, buttons, headings, the rows of a list and the
card of a book being read. Sizes are for a screen 600 wide; px makes them larger for this one. What can be tapped in a piece is in
its field taps, so that a reader with keys can go to it.
It adds its functions to the NovelCheck plugin class (see main.lua).
]]

local Blitbuffer = require("ffi/blitbuffer")
local Button = require("ui/widget/button")
local CenterContainer = require("ui/widget/container/centercontainer")
local Font = require("ui/font")
local FrameContainer = require("ui/widget/container/framecontainer")
local Geom = require("ui/geometry")
local HorizontalGroup = require("ui/widget/horizontalgroup")
local HorizontalSpan = require("ui/widget/horizontalspan")
local ImageWidget = require("ui/widget/imagewidget")
local LeftContainer = require("ui/widget/container/leftcontainer")
local LineWidget = require("ui/widget/linewidget")
local ProgressWidget = require("ui/widget/progresswidget")
local RightContainer = require("ui/widget/container/rightcontainer")
local Screen = require("device").screen
local TextBoxWidget = require("ui/widget/textboxwidget")
local TextWidget = require("ui/widget/textwidget")
local UIManager = require("ui/uimanager")
local VerticalGroup = require("ui/widget/verticalgroup")
local VerticalSpan = require("ui/widget/verticalspan")
local WidgetContainer = require("ui/widget/container/widgetcontainer")

return function(NovelCheck)
    local BLACK, GRAY, WHITE = Blitbuffer.COLOR_BLACK, Blitbuffer.COLOR_GRAY_5, Blitbuffer.COLOR_WHITE
    local P = {}
    NovelCheck.pieces = P

    local function px(n)
        return Screen:scaleBySize(n)
    end
    P.px = px

    local function area(w, h)
        return Geom:new{ w = w, h = h }
    end

    -- P.run does what a tap asks for; window.lua replaces it by one that logs, and says what goes wrong
    function P.run(_what, fn)
        fn()
    end

    -- Tap is a piece that does something when it is tapped or held: {the piece, tap = fn, hold = fn, what = its name in the log}. The
    -- piece inside it is asked first, so a button in a row works. grow: how far the finger may be over or under it.
    local Tap = WidgetContainer:extend{ grow = 0 }

    function Tap:getSize()
        return self[1]:getSize()
    end

    function Tap:paintTo(bb, x, y)
        local size = self[1]:getSize()
        self.dimen = Geom:new{ x = x, y = y, w = size.w, h = size.h }
        self[1]:paintTo(bb, x, y)
        if self.focused then
            bb:paintBorder(x, y, size.w, size.h, px(3), BLACK)
        end
    end

    function Tap:onGesture(ev)
        local fn, d = ev.ges == "tap" and self.tap or ev.ges == "hold" and self.hold, self.dimen
        if not fn or not d or not Geom:new{ x = d.x, y = d.y - self.grow, w = d.w, h = d.h + 2 * self.grow }:contains(ev.pos) then
            return
        end
        if not G_reader_settings:isFalse("flash_ui") then -- shown inverted for a moment, like KOReader's own lists
            UIManager:widgetInvert(self, d.x, d.y)
            UIManager:setDirty(nil, "fast", d)
            UIManager:forceRePaint()
            UIManager:yieldToEPDC()
            UIManager:widgetInvert(self, d.x, d.y)
            UIManager:setDirty(nil, "ui", d)
        end
        P.run(self.what or "row", fn)
        return true
    end

    function Tap:onFocus()
        self.focused = true
        return true
    end

    function Tap:onUnfocus()
        self.focused = false
        return true
    end

    function P.tap(piece, fn, o)
        o = o or {}
        return Tap:new{ tap = fn, hold = o.hold, what = o.what, grow = o.grow, piece }
    end

    -- P.text is one line: {w = how wide it may be, bold, gray}
    function P.text(s, size, o)
        o = o or {}
        return TextWidget:new{ text = s, face = Font:getFace("cfont", size), bold = o.bold, max_width = o.w, padding = 0,
            fgcolor = o.gray and GRAY or BLACK }
    end

    -- P.named is a line that may end in a number, "The Lost Logs #11": without room for all of it the name is cut, not the number.
    function P.named(s, size, o)
        local whole = P.text(s, size, o)
        local name, number = s:match("^(.+)( #%d[^#]*)$")
        if not number or not whole:isTruncated() then
            return whole
        end
        number = P.text(number, size, { gray = o.gray })
        return HorizontalGroup:new{ P.text(name, size, { w = o.w - number:getSize().w, gray = o.gray }), number }
    end

    -- P.para is text over several lines: {bold, align, h = how high it may be, or lines = how many, from = the line to begin with}
    function P.para(s, size, w, o)
        o = o or {}
        local h = o.h or o.lines and o.lines * P.lineHeight(size)
        return TextBoxWidget:new{ text = s, face = Font:getFace("cfont", size), bold = o.bold, width = w, alignment = o.align or "left",
            height = h, height_adjust = h and true, height_overflow_show_ellipsis = h and not o.from, virtual_line_num = o.from or 1 }
    end

    function P.lineHeight(size)
        return math.floor(1.3 * Font:getFace("cfont", size).size + 0.5) -- as TextBoxWidget has it
    end

    -- P.lineCount says how many lines a text takes
    function P.lineCount(s, size, w)
        return TextBoxWidget:new{ text = s, face = Font:getFace("cfont", size), width = w, for_measurement_only = true }:getAllLineCount()
    end

    -- P.button: {w = its width, frame, high and wide = the room around the word, thin = not bold, off = it does nothing}
    function P.button(text, fn, o)
        o = o or {}
        local frame, round = px(o.frame or 2), px(9)
        -- the frame is a black piece with a white one on it: the inside corners of KOReader's own thick frames are ragged
        return FrameContainer:new{ bordersize = 0, padding = frame, radius = round, background = BLACK,
            Button:new{ text = text, callback = function() P.run(text, fn) end, enabled = not o.off, width = o.w and o.w - 2 * frame, bordersize = 0,
                radius = round - frame, padding_h = px(o.wide or 14), padding_v = px(o.high or 13) - frame, text_font_size = 20, text_font_bold = not o.thin } }
    end

    function P.line(w, thick, color)
        return LineWidget:new{ background = color or BLACK, dimen = area(w, px(thick)) }
    end

    -- P.spread puts one piece at the left end of a strip and one at the right end
    function P.spread(w, h, left, right)
        local rw = right:getSize().w
        return HorizontalGroup:new{ LeftContainer:new{ dimen = area(w - rw, h), left }, LeftContainer:new{ dimen = area(rw, h), right } }
    end

    function P.gap(h)
        return VerticalSpan:new{ width = px(h) }
    end

    -- P.heading is a line of words over rows; tap: what a tap on it does
    function P.heading(w, left, right, tap)
        right = P.text(right or "", 18)
        local size = right:getSize()
        local all = VerticalGroup:new{ P.gap(8), P.spread(w, size.h, P.text(left, 18, { w = w - size.w - px(14) }), right), P.gap(5), P.line(w, 1.5) }
        if tap then
            all = P.tap(all, tap, { what = left })
            return VerticalGroup:new{ taps = { all }, all }
        end
        return all
    end

    -- P.tabs is a strip of words, the one at place at with a thick line under it; pick(i) is for a tap on one
    function P.tabs(w, names, at, pick)
        local row, taps = HorizontalGroup:new{}, {}
        for i, name in ipairs(names) do
            local wide = math.floor(w * i / #names) - math.floor(w * (i - 1) / #names)
            taps[i] = P.tap(VerticalGroup:new{ CenterContainer:new{ dimen = area(wide, px(48)), P.text(name, 21, { bold = i == at, w = wide - px(8) }) },
                P.line(wide, 5, i == at and BLACK or WHITE) }, function() pick(i) end, { what = name })
            row[i] = taps[i]
        end
        return VerticalGroup:new{ taps = taps, row, P.line(w, 2) }
    end

    -- P.box is a place to type in: tapping it opens the keyboard
    function P.box(w, words, gray, fn)
        local box = P.tap(FrameContainer:new{ bordersize = px(2), radius = px(9), padding = px(10), background = WHITE,
            LeftContainer:new{ dimen = area(w - 2 * px(12), px(28)), P.text(words, 20, { w = w - 2 * px(12), gray = gray }) } }, fn, { what = "search box" })
        return VerticalGroup:new{ taps = { box }, P.gap(10), box }
    end

    -- P.row is one row of a list: {num, title, small = the lines under it, side = words on the right, or button and on_button, tap,
    -- gray, low = it may be less high than a book's}
    local line_height = {}
    local function high(size)
        line_height[size] = line_height[size] or P.text("A", size):getSize().h
        return line_height[size]
    end

    function P.rowHeight(it)
        return math.max(px(it.low and 62 or 76), high(22) + #it.small * high(17) + px(8)) + px(1.5)
    end

    function P.row(w, it)
        local gray, h = it.gray, P.rowHeight(it) - px(1.5)
        local side = it.button and P.button(it.button, it.on_button, { frame = 3, high = 10, wide = 12 }) or P.text(it.side or "", it.side == "›" and 30 or 18, { gray = gray })
        local sw, nw = side:getSize().w, it.num and px(62) or 0
        local tw = w - nw - sw - (sw > 0 and px(14) or 0)
        local words = VerticalGroup:new{ align = "left", P.text(it.title, 22, { w = tw, bold = not gray, gray = gray }) }
        for _i, s in ipairs(it.small) do
            words[#words + 1] = P.named(s, 17, { w = tw, gray = gray })
        end
        if it.num then
            words = HorizontalGroup:new{ align = "top", LeftContainer:new{ dimen = area(nw, high(22)), P.text(it.num, 23, { bold = not gray, gray = gray }) }, words }
        end
        local row = P.tap(P.spread(w, h, words, side), it.tap, { what = it.title })
        return VerticalGroup:new{ taps = { row, it.button and side }, row, P.line(w, 1.5, Blitbuffer.COLOR_GRAY_9) }
    end

    -- P.cover is a cover, or the title in its place while there is none
    function P.cover(path, title, w)
        local h = math.floor(w * 1.5)
        return FrameContainer:new{ bordersize = px(1), padding = 0,
            path and ImageWidget:new{ file = path, width = w, height = h, stretch_limit_percentage = 20 }
                or CenterContainer:new{ dimen = area(w, h), P.para(title, 14, w - px(8), { bold = true, align = "center", h = h - px(8) }) } }
    end

    -- P.card is a book being read: {title, author, series, on_series, lines, percent, cover = a picture file, tap, hold}
    function P.card(w, c)
        local cover = P.cover(c.cover, c.title, px(96))
        local wide = w - 2 * px(2) - px(10) - cover:getSize().w - px(16) - px(14)
        local title = P.text(c.title, 26, { bold = true, w = wide })
        if title:isTruncated() then
            title = P.para(c.title, 22, wide, { bold = true, lines = 2 })
        end
        local words = VerticalGroup:new{ align = "left", HorizontalSpan:new{ width = wide }, title, P.text(c.author, 20, { w = wide }) }
        local series
        if c.series then
            series = P.tap(P.named(c.series .. " ›", 18, { w = wide }), c.on_series, { what = "series", grow = px(5) }) -- only the words: the rest of the card opens the book
            words[#words + 1] = series
        end
        for _i, s in ipairs(c.lines) do
            words[#words + 1] = P.text(s, 18, { w = wide })
        end
        local percent = P.text(c.percent .. "%", 21, { bold = true })
        words[#words + 1] = P.gap(3)
        words[#words + 1] = HorizontalGroup:new{
            ProgressWidget:new{ width = wide - px(66), height = px(14), percentage = c.percent / 100, bordersize = px(2), radius = px(8),
                margin_h = px(2), margin_v = px(2), fillcolor = BLACK, bgcolor = WHITE },
            RightContainer:new{ dimen = area(px(66), percent:getSize().h), percent },
        }
        local card = P.tap(FrameContainer:new{ bordersize = px(2), radius = px(10), padding = px(10), padding_right = px(14), background = WHITE,
            HorizontalGroup:new{ align = "top", cover, HorizontalSpan:new{ width = px(16) }, words } }, c.tap, { hold = c.hold, what = c.title })
        return VerticalGroup:new{ taps = { card, series }, P.gap(10), card }
    end

    -- P.free is for pieces that are not drawn after all
    function P.free(pieces)
        for _i, piece in ipairs(pieces) do
            if piece.free then -- a gap has nothing to give back
                piece:free()
            end
        end
    end

    -- P.pages says with which piece each page starts when as many as there is room for go on one
    function P.pages(heights, room)
        local starts, used = { 1 }, 0
        for i, h in ipairs(heights) do
            if used > 0 and used + h > room then
                starts[#starts + 1], used = i, 0
            end
            used = used + h
        end
        return starts
    end
end
