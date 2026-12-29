--[[
NovelCheck plugin: a series in the order to read it, with the novellas and sequel series that belong to it, and the next book
when one is finished: opened when it is on this device, downloaded when NovelCheck has it, asked for when it does not.
It adds its functions to the NovelCheck plugin class (see main.lua).
]]

local ConfirmBox = require("ui/widget/confirmbox")
local InfoMessage = require("ui/widget/infomessage")
local UIManager = require("ui/uimanager")
local _ = require("gettext")

return function(NovelCheck)
    local given = NovelCheck.given

    -- openPath opens a book on this device, unless it is the one that is open already.
    function NovelCheck:openPath(path)
        self:closeWindow()
        local open = self.ui.document
        if open and open.file == path then
            return
        elseif open and self.ui.switchDocument then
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
        elseif given(book.missing) and book.id and not book.asked then
            offer(book.missing .. ". " .. _("Ask for it?"), _("Request"), function() self:requestBook(book) end)
        else
            UIManager:show(InfoMessage:new{ text = text .. "\n" .. (given(book.missing) and book.missing .. (book.asked and ". " .. _("You asked for it.") or "")
                or _("(NovelCheck has no file of it yet.)")) })
        end
    end

    -- showSeries lists the series of a book in the order to read it, with the numbers nobody knows a book for (gaps), open at the next
    -- one to read.
    function NovelCheck:showSeries(id)
        self:go(self:listScreen{ title = _("The series in order"), path = "/kosync/plugin/series/" .. id, keep = "series-" .. id .. ".json",
            empty = _("No books found."),
            take = function(s, data)
                local list, read = data.books or {}, 0
                for _i, g in ipairs(data.gaps or {}) do
                    table.insert(list, math.min(g.at, #list + 1), { title = g.place, order = g.order, missing = g.missing })
                end
                for i, b in ipairs(list) do
                    read = read + (b.mine == "finished" and 1 or 0)
                    b.is_next = b.id ~= nil and b.id == data.next
                    if b.is_next and not s.books[1] then
                        s.start = i
                    end
                end
                s.books = list
                s.head = function() return data.name, read .. " " .. _("of") .. " " .. #list .. " " .. _("read") end
            end })
    end
end
