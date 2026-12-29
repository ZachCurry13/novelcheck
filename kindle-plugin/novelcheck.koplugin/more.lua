--[[
NovelCheck plugin: More and the settings in its window: the plugin's menu items (main.lua) as rows. An item can have: about = the
line under it (words, or a function that gives them), tab = it is one of the five buttons and not listed, reading = only listed
while a book is open. It adds its functions to the NovelCheck plugin class (see main.lua).
]]

local _ = require("gettext")

return function(NovelCheck)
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
    function NovelCheck:menuScreen(title, items, tab)
        local s = self:listScreen{ title = title, tab = tab }
        local fill = s.fill
        function s.fill(...)
            s.books = {}
            for _i, item in ipairs(items) do
                if not item.tab and (self.ui.document or not item.reading) then
                    s.books[#s.books + 1] = rowOf(self, s, item)
                end
            end
            fill(...)
        end
        return s
    end

    function NovelCheck:moreScreen()
        return self:menuScreen(_("More"), self:menuItems(), "more")
    end
end
