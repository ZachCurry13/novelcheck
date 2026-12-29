--[[
NovelCheck plugin: More in its window, with three tabs at the top: the plugin's menu items (main.lua) as rows. An item can have:
about = the line under it (words, or a function that gives them), tab = it is one of the five buttons and not listed, reading = only
listed while a book is open. It adds its functions to the NovelCheck plugin class (see main.lua).
]]

local _ = require("gettext")

return function(NovelCheck)
    local P = NovelCheck.pieces

    local function rowOf(plugin, s, item)
        local about = item.about
        if type(about) == "function" then
            about = about()
        end
        local row = { title = item.text, small = { about }, side = "›", low = true, tap = item.callback }
        if item.sub_item_table then
            row.tap = function() plugin:go(plugin:menuScreen(item.text, item.sub_item_table)) end
        elseif item.checked_func then
            row.side = item.checked_func() and _("On") or _("Off")
            row.tap = function()
                item.callback()
                plugin:redraw(s)
            end
        end
        return row
    end

    -- menuScreen shows a list of menu items; they are looked at anew each time it is drawn.
    function NovelCheck:menuScreen(title, items)
        local s = self:listScreen{ title = title, items = items }
        local fill = s.fill
        function s.fill(_s, body, w, room, plugin)
            s.books = {}
            for _i, item in ipairs(s.items) do
                if self.ui.document or not item.reading then
                    s.books[#s.books + 1] = rowOf(self, s, item)
                end
            end
            if s.parts then
                body[1] = s.parts(w)
                room = room - body[1]:getSize().h
            end
            fill(s, body, w, room, plugin)
        end
        return s
    end

    -- moreScreen has a tab for each of the menu's lists
    function NovelCheck:moreScreen()
        local names, lists, at = {}, {}, 1
        for _i, item in ipairs(self:menuItems()) do
            if not item.tab then
                names[#names + 1], lists[#lists + 1] = item.text, item.sub_item_table
            end
        end
        local s = self:menuScreen(_("More"), lists[1])
        s.tab = "more"
        function s.parts(w)
            return P.tabs(w, names, at, function(i)
                at, s.items, s.page = i, lists[i], 1
                self:redraw(s)
            end)
        end
        return s
    end
end
