--[[
NovelCheck plugin: "On this Kindle". Lists the books on this e-reader with how
far you are in each, and lets you open one, delete one (asking first) or clear
all the finished ones.
]]

local ButtonDialog = require("ui/widget/buttondialog")
local ConfirmBox = require("ui/widget/confirmbox")
local InfoMessage = require("ui/widget/infomessage")
local UIManager = require("ui/uimanager")
local _ = require("gettext")

local DeviceBooks = {}

local FINISHED = 0.97

-- progress says how far a book is: its percent (0 to 1) and whether KOReader
-- marked it finished. nil when the book has never been opened.
local function progress(path)
    local ok, pct, done = pcall(function()
        local DocSettings = require("docsettings")
        local ds = DocSettings:open(path)
        local summary = ds:readSetting("summary")
        return ds:readSetting("percent_finished"), summary and summary.status == "complete"
    end)
    if not ok then
        return nil, false
    end
    return pct, done and true or false
end

local function isFinished(pct, done)
    return done or (pct ~= nil and pct >= FINISHED)
end

local function sizeText(bytes)
    if bytes >= 1048576 then
        return string.format("%.1f MB", bytes / 1048576)
    end
    return string.format("%d KB", math.max(1, math.floor(bytes / 1024)))
end

-- list reads the books under the download folder and their progress.
function DeviceBooks.list(plugin)
    local books = {}
    plugin:scanBooks(plugin:libraryDir(), books, 0, true)
    for _i, b in ipairs(books) do
        b.pct, b.done = progress(b.path)
        b.finished = isFinished(b.pct, b.done)
    end
    table.sort(books, function(a, b)
        return a.title:lower() < b.title:lower()
    end)
    return books
end

-- remove deletes a book file and what KOReader keeps about it.
function DeviceBooks.remove(book)
    pcall(function()
        local DocSettings = require("docsettings")
        DocSettings:open(book.path):purge()
    end)
    pcall(function()
        require("readhistory"):removeItemByPath(book.path)
    end)
    return os.remove(book.path)
end

local function status(b)
    if b.finished then
        return _("Finished")
    elseif b.pct then
        return string.format("%d%%", math.floor(b.pct * 100 + 0.5))
    end
    return _("New")
end

-- show opens the list; tapping a book offers to open or delete it.
function DeviceBooks.show(plugin, title)
    local s = plugin:listScreen{ title = title, empty = _("No books found in the library folder.") }
    local function read()
        s.books = {}
        for i, b in ipairs(DeviceBooks.list(plugin)) do
            s.books[i] = { title = b.title, small = { (b.author ~= "" and b.author .. " · " or "") .. sizeText(b.size) }, side = status(b),
                tap = function() DeviceBooks.ask(plugin, b, read) end }
        end
        plugin:redraw(s)
    end
    s.head = function() return plugin.many(#s.books) end
    read()
    plugin:go(s)
end

-- ask says what can be done with a book; changed is called after it was deleted.
function DeviceBooks.ask(plugin, b, changed)
    local dialog
    local function button(text, fn)
        return { text = text, callback = function()
            UIManager:close(dialog)
            if fn then
                plugin:run(text, fn)
            end
        end }
    end
    dialog = ButtonDialog:new{ title = b.title, buttons = {
        { button(_("Open"), function() plugin:openPath(b.path) end) },
        { button(_("Delete it from this device"), function()
            UIManager:show(ConfirmBox:new{
                text = _("Delete this book from the device?") .. "\n\n" .. b.title,
                ok_text = _("Delete"),
                ok_callback = function()
                    if DeviceBooks.remove(b) then
                        plugin:reportQuietly()
                        changed()
                    else
                        UIManager:show(InfoMessage:new{ text = _("Could not delete the file.") })
                    end
                end,
            })
        end) },
        { button(_("Cancel")) },
    } }
    UIManager:show(dialog)
end

-- removeFinished deletes every finished book, after listing them.
function DeviceBooks.removeFinished(plugin)
    local finished = {}
    for _i, b in ipairs(DeviceBooks.list(plugin)) do
        if b.finished then
            table.insert(finished, b)
        end
    end
    if #finished == 0 then
        UIManager:show(InfoMessage:new{ text = _("No finished books on this device.") })
        return
    end
    local lines = {}
    for i, b in ipairs(finished) do
        if i > 8 then
            table.insert(lines, "...")
            break
        end
        table.insert(lines, b.title)
    end
    UIManager:show(ConfirmBox:new{
        text = _("Delete these finished books from the device?") .. " (" .. tostring(#finished) .. ")\n\n" .. table.concat(lines, "\n"),
        ok_text = _("Delete"),
        ok_callback = function()
            local gone = 0
            for _i, b in ipairs(finished) do
                if DeviceBooks.remove(b) then
                    gone = gone + 1
                end
            end
            plugin:reportQuietly()
            UIManager:show(InfoMessage:new{ text = tostring(gone) .. " " .. _("books deleted.") })
        end,
    })
end

return DeviceBooks
