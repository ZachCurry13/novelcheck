--[[
NovelCheck plugin: a series in the order to read it, with the novellas and sequel series that belong to it, and the next book
when one is finished: opened when it is on this device, downloaded when NovelCheck has it.
It adds its functions to the NovelCheck plugin class (see main.lua).
]]

local ConfirmBox = require("ui/widget/confirmbox")
local Device = require("device")
local InfoMessage = require("ui/widget/infomessage")
local Menu = require("ui/widget/menu")
local UIManager = require("ui/uimanager")
local _ = require("gettext")
local lfs = require("libs/libkoreader-lfs")
local util = require("util")

return function(NovelCheck)
    local function given(s)
        return type(s) == "string" and s ~= ""
    end

    -- pathOf is where a book NovelCheck names is on this device: under the name of its download, or of the file reported from here.
    function NovelCheck:pathOf(book)
        local paths = {}
        if given(book.url) then
            paths[1] = self:bookPath(book)
        end
        if given(book.filename) then
            paths[#paths + 1] = self:downloadDir() .. "/" .. book.filename
            paths[#paths + 1] = self:libraryDir() .. "/" .. book.filename
        end
        for _i, path in ipairs(paths) do
            if lfs.attributes(path, "mode") == "file" then
                return path
            end
        end
    end

    function NovelCheck:openPath(path)
        if self.ui.document and self.ui.switchDocument then
            self.ui:switchDocument(path)
        else
            require("apps/reader/readerui"):showReader(path)
        end
    end

    -- offerNext names the book to read next, after what is said about the one before.
    function NovelCheck:offerNext(book, said)
        local text = said .. "\n\n" .. _("Read next:") .. (given(book.place) and (" " .. book.place) or "") .. "\n" .. (book.short or book.title)
        local function offer(question, ok_text, callback)
            UIManager:show(ConfirmBox:new{ text = text .. "\n\n" .. question, ok_text = ok_text, cancel_text = _("Not now"), ok_callback = callback })
        end
        local path = self:pathOf(book)
        if path then
            offer(_("Open it now?"), _("Open"), function() self:openPath(path) end)
        elseif given(book.filename) then
            UIManager:show(InfoMessage:new{ text = text .. "\n\n" .. _("It is on this device:") .. " " .. book.filename })
        elseif book.have and given(book.url) then
            offer(_("Download it now?"), _("Download"), function()
                UIManager:show(InfoMessage:new{ text = _("Downloading..."), timeout = 1 })
                UIManager:nextTick(function()
                    local ok, code = self:fetchBook(book)
                    if not ok then
                        UIManager:show(InfoMessage:new{ text = _("The download failed.") .. "\n" .. tostring(code) })
                        return
                    end
                    self:offerNext(book, _("Downloaded."))
                end)
            end)
        else
            UIManager:show(InfoMessage:new{ text = text .. "\n" .. (book.missing or _("(NovelCheck has no file of it yet.)")) })
        end
    end

    -- showSeries lists the series of a book, with the numbers nobody knows a book for (gaps). The list opens at the next one to
    -- read; a tap shows a book's page.
    function NovelCheck:showSeries(id)
        local data, err = self:getJSON("/kosync/plugin/series/" .. tostring(id) .. "?device=" .. util.urlEncode(self:deviceName()))
        if not data then
            UIManager:show(InfoMessage:new{ text = err })
            return
        end
        local list, items = data.books or {}, {}
        for _i, g in ipairs(data.gaps or {}) do
            table.insert(list, math.min(g.at, #list + 1), g)
        end
        for i, b in ipairs(list) do
            local next_one = b.id == data.next
            if next_one then
                items.current = i -- marked, on the page that shows first
            end
            table.insert(items, {
                text = b.order .. "  " .. (b.short or b.title or b.place) .. (given(b.also) and ("  ·  " .. b.also) or ""),
                mandatory = b.mine == "finished" and _("read") or b.mine == "reading" and _("reading") or b.missing or next_one and _("read next")
                    or b.on_device and _("on this device") or b.no_file and _("no file") or nil,
                dim = b.missing ~= nil,
                callback = function()
                    if b.id then
                        self:showBookInfo(b)
                    else
                        UIManager:show(InfoMessage:new{ text = _("Look for it in NovelCheck on your phone or computer.") })
                    end
                end,
            })
        end
        self.seriesmenu = Menu:new{
            title = data.name,
            item_table = items,
            is_borderless = true,
            is_popout = false,
            covers_fullscreen = true,
            width = Device.screen:getWidth(),
            height = Device.screen:getHeight(),
            close_callback = function() self.seriesmenu = nil end,
        }
        if self.addBack then
            self:addBack(self.seriesmenu)
        end
        UIManager:show(self.seriesmenu)
    end
end
