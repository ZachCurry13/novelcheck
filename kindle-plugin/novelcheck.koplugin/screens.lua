--[[
NovelCheck plugin: opening its window (window.lua) and going from one screen to another in it.
It adds its functions to the NovelCheck plugin class (see main.lua).
]]

local InfoMessage = require("ui/widget/infomessage")
local UIManager = require("ui/uimanager")
local _ = require("gettext")

return function(NovelCheck)
    local P = NovelCheck.pieces

    -- run does something and keeps what goes wrong from stopping KOReader: it is logged, and said.
    function NovelCheck:run(what, fn, ...)
        local ok, err = pcall(fn, ...)
        if not ok then
            self:dlog("error", what .. ": " .. tostring(err))
            UIManager:show(InfoMessage:new{ text = _("Something went wrong:") .. " " .. what .. "\n" .. tostring(err):sub(1, 300) })
        end
        return ok
    end

    -- go shows a screen over the one that is there, and asks NovelCheck for what is on it; without a window it opens one.
    function NovelCheck:go(s)
        local win = self.window
        if win then
            local under = self:topScreen()
            s.tab = s.tab or under and under.tab
            table.insert(win.screens, s)
            self:redraw()
        else
            P.run = function(what, fn)
                self:dlog("tap", what)
                self:run(what, fn)
            end
            win = self.Window:new{ plugin = self, screens = { s } }
            NovelCheck.window = win -- of the class: a download asked for in the file manager may end when a book is open
            UIManager:show(win)
        end
        self:load(s)
    end

    -- topScreen is the screen that shows, nil without a window
    function NovelCheck:topScreen()
        return self.window and self.window.screens[#self.window.screens]
    end

    function NovelCheck:back()
        local screens = self.window.screens
        if #screens == 1 then
            return self:closeWindow()
        end
        table.remove(screens)
        self:redraw()
        self:load(self:topScreen()) -- what was done on the other screen may have changed this one
    end

    -- redraw draws the top screen again; with a screen given only when that is the one on top.
    function NovelCheck:redraw(s)
        local win = self.window
        if not win or s and s ~= self:topScreen() then
            return
        end
        if self:run(_("Drawing the screen"), win.build, win) then
            UIManager:setDirty(win, "ui")
        end
    end

    function NovelCheck:turnPage(by)
        local s = self:topScreen()
        local page = math.max(1, math.min(s.pages, s.page + by))
        if page ~= s.page then
            s.page = page
            self:redraw()
        end
    end

    function NovelCheck:closeWindow()
        if self.window then
            UIManager:close(self.window)
        end
    end

    -- openTab shows one of the five; openWindow, what NovelCheck's icon does, the first of them.
    function NovelCheck:openTab(tab, ...)
        local s = self[tab .. "Screen"](self, ...)
        if self.window then
            self.window.screens = {}
        end
        self:go(s)
        if s.find and not s.q then
            s.find()
        end
    end

    function NovelCheck:openWindow()
        if self.ui.document then
            pcall(self.ui.saveSettings, self.ui) -- the place in the open book, and the time spent in it
        end
        self:openTab("reading")
    end
end
