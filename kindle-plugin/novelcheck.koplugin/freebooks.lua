--[[
NovelCheck plugin: Free books. Search the public-domain books of Project Gutenberg (empty search lists the popular classics),
tap one and add it to the family library; it shows up in the library a minute later, ready to download.
It adds its functions to the NovelCheck plugin class (see main.lua).
]]

local ButtonDialog = require("ui/widget/buttondialog")
local Device = require("device")
local InfoMessage = require("ui/widget/infomessage")
local InputDialog = require("ui/widget/inputdialog")
local Menu = require("ui/widget/menu")
local NetworkMgr = require("ui/network/manager")
local UIManager = require("ui/uimanager")
local _ = require("gettext")
local json = require("json")
local util = require("util")

return function(NovelCheck, ctx)
    local _unused = { ctx }

    function NovelCheck:freeBooks()
        if not self:isConnected() then
            self:connectDialog()
            return
        end
        local dialog
        dialog = InputDialog:new{
            title = _("Free books"),
            input = "",
            input_hint = _("Title or author (empty: popular classics)"),
            buttons = { {
                { text = _("Cancel"), callback = function() UIManager:close(dialog) end },
                { text = _("Search"), is_enter_default = true, callback = function()
                    local q = (dialog:getInputText() or ""):gsub("^%s+", ""):gsub("%s+$", "")
                    UIManager:close(dialog)
                    self:freeResults(q)
                end },
            } },
        }
        UIManager:show(dialog)
        dialog:onShowKeyboard()
    end

    function NovelCheck:freeResults(q)
        NetworkMgr:runWhenOnline(function()
            local code, body = self:request("/kosync/plugin/free-search?q=" .. util.urlEncode(q))
            local ok, data = pcall(json.decode, body or "")
            if not ok or type(data) ~= "table" then
                data = {}
            end
            if code ~= 200 then
                UIManager:show(InfoMessage:new{ text = data.message or (_("Could not reach NovelCheck.") .. "\n" .. tostring(code)) })
                return
            end
            local items = {}
            for _i, b in ipairs(data.books or {}) do
                table.insert(items, {
                    text = b.title .. ((b.author or "") ~= "" and (" - " .. b.author) or ""),
                    callback = function() self:freePick(b, data.can_add) end,
                })
            end
            if #items == 0 then
                UIManager:show(InfoMessage:new{ text = _("No free books found.") })
                return
            end
            if self.freemenu then
                UIManager:close(self.freemenu)
            end
            self.freemenu = Menu:new{
                title = _("Free books") .. (q ~= "" and (": " .. q) or ""),
                item_table = items,
                is_borderless = true,
                is_popout = false,
                covers_fullscreen = true,
                width = Device.screen:getWidth(),
                height = Device.screen:getHeight(),
                close_callback = function() self.freemenu = nil end,
            }
            if self.addBack then
                self:addBack(self.freemenu)
            end
            UIManager:show(self.freemenu)
        end)
    end

    function NovelCheck:freePick(b, can_add)
        if not can_add then
            UIManager:show(InfoMessage:new{ text = _("An admin has to switch on adding books for you.") })
            return
        end
        local dialog
        dialog = ButtonDialog:new{
            title = b.title .. "\n" .. (b.author or ""),
            buttons = { {
                { text = _("Cancel"), callback = function() UIManager:close(dialog) end },
                { text = _("Add to the library"), callback = function()
                    UIManager:close(dialog)
                    self:addFreeCopy(b.title, b.author)
                end },
            } },
        }
        UIManager:show(dialog)
    end
end
