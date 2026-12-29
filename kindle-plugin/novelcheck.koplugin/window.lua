--[[
NovelCheck plugin: its window, which looks and works like NovelCheck on the other readers. It is full screen: the name of the
screen, the clock and ✕ on top, a page of it in the middle, and five buttons at the bottom. Screens lie on a stack; ‹ takes the top
one off. A screen is a table: {title, tab, fill(s, body, w, room, plugin), note() = words at the bottom left}; fill puts the pieces of
page s.page into body and says how many pages there are (s.pages). A swipe or the page keys turn the page, a swipe down closes the window.
What opens it and moves between its screens is in screens.lua. It adds its functions to the NovelCheck plugin class (see main.lua).
]]

local Blitbuffer = require("ffi/blitbuffer")
local BD = require("ui/bidi")
local Device = require("device")
local FocusManager = require("ui/widget/focusmanager")
local FrameContainer = require("ui/widget/container/framecontainer")
local Geom = require("ui/geometry")
local GestureRange = require("ui/gesturerange")
local HorizontalGroup = require("ui/widget/horizontalgroup")
local HorizontalSpan = require("ui/widget/horizontalspan")
local RightContainer = require("ui/widget/container/rightcontainer")
local UIManager = require("ui/uimanager")
local VerticalGroup = require("ui/widget/verticalgroup")
local _ = require("gettext")
local bit = require("bit")
local Screen = Device.screen

return function(NovelCheck)
    local P = NovelCheck.pieces
    local px = P.px
    -- the five buttons; each has a function that makes its screen: readingScreen, nightstandScreen, …
    local TABS = { { "reading", _("Reading") }, { "nightstand", _("Nightstand") }, { "new", _("New") }, { "search", _("Search") }, { "more", _("More") } }

    local function clock()
        local now = NovelCheck:timeText(os.time())
        if Device:hasBattery() then
            now = now .. "   " .. Device:getPowerDevice():getCapacity() .. "%"
        end
        return now
    end

    local Window = FocusManager:extend{ name = "novelcheck_window", covers_fullscreen = true }

    function Window:init()
        if Device:hasKeys() then
            self.key_events.Back = { { Device.input.group.Back } }
            self.key_events.NextPage = { { Device.input.group.PgFwd } }
            self.key_events.PreviousPage = { { Device.input.group.PgBack } }
        end
        self.ges_events.Swipe = { GestureRange:new{ ges = "swipe", range = function() return self.dimen end } }
        self.tick = function() -- the clock, once a minute
            self.clock:setText(clock())
            UIManager:setDirty(self, function() return "ui", Geom:new{ x = 0, y = 0, w = self.dimen.w, h = self.top } end)
            UIManager:scheduleIn(61 - os.date("*t").sec, self.tick)
        end
        self:build()
        UIManager:scheduleIn(61 - os.date("*t").sec, self.tick)
    end

    function Window:head(s, w)
        local plugin, under = self.plugin, self.screens[#self.screens - 1]
        local back, title = under ~= nil, s.title or under and (under.title or under.book.title) or "" -- a book's page says where ‹ goes
        self.clock = P.text(clock(), 19)
        local room = P.text("12:59 PM   100%", 19):getSize()
        local close = P.tap(HorizontalGroup:new{ HorizontalSpan:new{ width = px(16) }, P.text("✕", 26, { bold = true }), HorizontalSpan:new{ width = px(4) } },
            function() plugin:closeWindow() end, { what = "close", grow = px(14) })
        local right = HorizontalGroup:new{ RightContainer:new{ dimen = Geom:new{ w = room.w, h = room.h }, self.clock }, close }
        local left = P.text((back and "‹ " or "") .. title, 31, { bold = true, w = w - right:getSize().w - px(10) })
        if back then
            left = P.tap(left, function() plugin:back() end, { what = "back", grow = px(8) })
        end
        return VerticalGroup:new{ taps = { back and left or close, back and close or nil }, P.spread(w, px(62), left, right), P.line(w, 2) }
    end

    function Window:tabs(s, w)
        local row, spare = HorizontalGroup:new{ taps = {} }, w - 4 * px(5)
        local widths = {}
        for i, t in ipairs(TABS) do
            widths[i] = P.text(t[2], 20, { bold = true }):getSize().w
            spare = spare - widths[i]
        end
        for i, t in ipairs(TABS) do
            local here = s.tab == t[1]
            local b = P.button(t[2], function() self.plugin:openTab(t[1]) end, { w = widths[i] + math.floor(spare / 5) + (i == 5 and spare % 5 or 0), frame = here and 4 or 2, thin = not here, wide = 2 })
            row.taps[i] = b
            row[#row + 1] = b
            row[#row + 1] = t[1] ~= "more" and HorizontalSpan:new{ width = px(5) } or nil
        end
        return row
    end

    function Window:foot(s, w)
        local plugin, h = self.plugin, px(38)
        local turn = HorizontalGroup:new{ taps = {} }
        local function arrow(sign, by)
            local b = P.tap(HorizontalGroup:new{ HorizontalSpan:new{ width = px(16) }, P.text(sign, 28, { bold = true }), HorizontalSpan:new{ width = px(16) } },
                function() plugin:turnPage(by) end, { what = "page" })
            turn.taps[#turn.taps + 1] = b
            return b
        end
        if s.pages > 1 then
            if s.page > 1 then
                turn[1] = arrow("‹", -1)
            end
            turn[#turn + 1] = P.text(s.page .. " " .. _("of") .. " " .. s.pages, 17)
            if s.page < s.pages then
                turn[#turn + 1] = arrow("›", 1)
            end
        end
        local words = s.note and s.note() or ""
        if s.at and (s.offline or s.err) then
            words = s.offline and _("Offline: this is from") .. " " .. plugin:timeText(s.at) or s.err:match("[^\n]+")
        end
        local note = P.text(words, 17, { w = w - turn:getSize().w - px(10) })
        local foot = P.spread(w, h, note, turn)
        foot.taps = turn.taps[1] and turn.taps
        return foot
    end

    -- build puts the top screen together
    function Window:build()
        local s = self.screens[#self.screens]
        local W, H = Screen:getWidth(), Screen:getHeight()
        local w = W - 2 * px(20)
        self.dimen = Geom:new{ x = 0, y = 0, w = W, h = H }
        local head, tabs, body = self:head(s, w), self:tabs(s, w), VerticalGroup:new{ align = "left" }
        self.top = head:getSize().h
        local room = H - self.top - px(38) - tabs:getSize().h - px(10)
        s.pages = 1
        s:fill(body, w, room, self.plugin)
        s.page = s.page or 1
        local pieces = VerticalGroup:new{ align = "left", head, body, P.gap(0), self:foot(s, w), tabs }
        pieces[3].width = math.max(0, room - body:getSize().h)
        self.layout = {}
        local function reach(piece)
            if piece.taps then
                self.layout[#self.layout + 1] = piece.taps
            end
        end
        for _i, piece in ipairs(body) do
            reach(piece)
        end
        reach(pieces[4])
        reach(tabs)
        reach(head)
        if self[1] then
            self[1]:free()
        end
        self[1] = FrameContainer:new{ background = Blitbuffer.COLOR_WHITE, bordersize = 0, padding = 0, padding_left = px(20), width = W, height = H, pieces }
        local at, row = self.selected, self.layout[self.selected.y]
        if s ~= self.drawn or s.page ~= self.drawn_page or not (row and row[at.x]) then
            at = { x = 1, y = 1 } -- another page: the keys start at its first piece
        end
        self.drawn, self.drawn_page = s, s.page
        self:moveFocusTo(at.x, at.y, bit.bor(FocusManager.FOCUS_ONLY_ON_NT, FocusManager.NOT_UNFOCUS))
    end

    -- paintTo also notices that the reader was turned on its side
    function Window:paintTo(bb, x, y)
        if self.dimen.w ~= Screen:getWidth() or self.dimen.h ~= Screen:getHeight() then
            self:build()
        end
        local ok, err = pcall(FocusManager.paintTo, self, bb, x, y)
        if not ok then
            self.plugin:dlog("error", "drawing " .. tostring(self.screens[#self.screens].title) .. ": " .. tostring(err))
        end
    end

    function Window:onSwipe(_arg, ges)
        local direction = BD.flipDirectionIfMirroredUILayout(ges.direction)
        if direction == "west" then
            self.plugin:turnPage(1)
        elseif direction == "east" then
            self.plugin:turnPage(-1)
        elseif direction == "south" then
            self.plugin:closeWindow()
        elseif direction ~= "north" then
            UIManager:setDirty(nil, "full") -- a diagonal one cleans the screen, as everywhere in KOReader
        end
        return true
    end

    function Window:onNextPage()
        self.plugin:turnPage(1)
        return true
    end

    function Window:onPreviousPage()
        self.plugin:turnPage(-1)
        return true
    end

    function Window:onBack()
        self.plugin:back()
        return true
    end

    function Window:onResume()
        self.plugin:redraw()
    end

    function Window:onNetworkConnected()
        self.plugin:load(self.plugin:topScreen())
    end

    function Window:onCloseWidget()
        UIManager:unschedule(self.tick)
        NovelCheck.window = nil
        UIManager:setDirty(nil, "ui")
    end
    NovelCheck.Window = Window
end
