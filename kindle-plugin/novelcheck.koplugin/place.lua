--[[
NovelCheck plugin: where a book is on this device, and how far it is read: here in KOReader, or further on another reader, as
NovelCheck says. It adds its functions to the NovelCheck plugin class (see main.lua).
]]

local DataStorage = require("datastorage")
local Device = require("device")
local _ = require("gettext")
local lfs = require("libs/libkoreader-lfs")

return function(NovelCheck)
    local function given(s)
        return type(s) == "string" and s ~= ""
    end
    NovelCheck.given = given

    -- bookPath is where a book from NovelCheck is saved on this device.
    function NovelCheck:bookPath(book)
        return self:downloadDir() .. "/" .. (book.url:match("([^/]+)$") or ("book-" .. tostring(book.id) .. "." .. tostring(book.format)))
    end

    -- pathOf is where a book NovelCheck names is on this device: under the name of its download, or of the file reported from here,
    -- in NovelCheck's folder, in the library folder, or where the last look through the folders found it.
    function NovelCheck:pathOf(book)
        local paths = { given(book.url) and self:bookPath(book) or nil }
        if given(book.filename) then
            paths[#paths + 1] = self:downloadDir() .. "/" .. book.filename
            paths[#paths + 1] = self:libraryDir() .. "/" .. book.filename
            paths[#paths + 1] = ((self:propsCache():readSetting("files") or {})[book.filename] or {}).path
        end
        for _i, path in ipairs(paths) do
            if lfs.attributes(path, "mode") == "file" then
                return path
            end
        end
    end

    -- hereText is what a list says of a book that is on this device
    function NovelCheck:hereText()
        return Device:isKindle() and _("On Kindle") or _("On this device")
    end

    -- readToday is how long each book was read today, in seconds, by KOReader's fingerprint of the file.
    local function readToday()
        local out = {}
        pcall(function()
            local path = DataStorage:getSettingsDir() .. "/statistics.sqlite3"
            if lfs.attributes(path, "mode") ~= "file" then
                return
            end
            local t = os.date("*t")
            local db = require("lua-ljsqlite3/init").open(path, "ro")
            local rows = db:exec(string.format("SELECT book.md5, SUM(page_stat_data.duration) FROM page_stat_data JOIN book ON book.id = page_stat_data.id_book WHERE page_stat_data.start_time >= %d GROUP BY book.md5",
                os.time{ year = t.year, month = t.month, day = t.day, hour = 0 }))
            db:close()
            for i, md5 in ipairs(rows and rows[1] or {}) do
                out[md5] = tonumber(rows[2][i])
            end
        end)
        return out
    end

    -- lookAtHistory notes when each file was opened last, and the time read today; the window does it once for a screen.
    function NovelCheck:lookAtHistory()
        local seen = { today = readToday(), at = {}, last = nil }
        for _i, h in ipairs(require("readhistory").hist) do -- the newest first
            seen.last = seen.last or h.file
            seen.at[h.file] = seen.at[h.file] or h.time
            seen.at[h.text] = seen.at[h.text] or h.time -- the folder may be known under two names
        end
        self.seen = seen
        return seen
    end

    -- placeHere is how far a file is read in KOReader, nil when it was never opened: {percent, at = when, today = seconds}
    function NovelCheck:placeHere(path)
        local DocSettings = require("docsettings")
        if not path or not DocSettings:hasSidecarFile(path) then
            return nil
        end
        local kept, seen = DocSettings:open(path), self.seen or self:lookAtHistory()
        local open = self.ui.document and self.ui.document.file == path
        return { percent = math.floor((tonumber(kept:readSetting("percent_finished")) or 0) * 100 + 0.5), at = open and os.time() or seen.at[path] or seen.at[path:match("[^/]+$")] or 0,
            today = seen.today[kept:readSetting("partial_md5_checksum") or ""] or 0 }
    end

    local function day(at)
        return os.date("%Y-%m-%d", at)
    end

    -- dayText is a day before today
    local function dayText(at)
        local t = os.date("*t")
        if day(at) == day(os.time{ year = t.year, month = t.month, day = t.day - 1, hour = 12 }) then
            return _("yesterday")
        end
        return os.date("%b ", at) .. os.date("*t", at).day
    end

    -- timeText is the time of today, "yesterday", or a day like Mar 5
    function NovelCheck:timeText(at)
        if day(at) ~= day() then
            return dayText(at)
        end
        local ok, text = pcall(function()
            return require("datetime").secondsToHour(at, G_reader_settings:isTrue("twelve_hour_clock"))
        end)
        return ok and text or os.date("%H:%M", at)
    end

    -- placeOf is the newest place in a book, read here or elsewhere: {path = its file here, percent, at = when it was read last,
    -- away = that was on another reader, line = the words for it}
    function NovelCheck:placeOf(book)
        local path, there = self:pathOf(book), book.there
        local here = self:placeHere(path)
        local p = { path = path, percent = here and here.percent or 0, at = here and here.at or 0 }
        local words = {}
        if here and here.today >= 60 then
            local min = math.floor(here.today / 60)
            words[1] = (min >= 60 and math.floor(min / 60) .. " h " or "") .. min % 60 .. " min " .. _("today")
        end
        if there then
            local y, m, d = tostring(there.day):match("^(%d+)-(%d+)-(%d+)") -- an older NovelCheck only says which day
            local at = there.at or y and os.time{ year = tonumber(y), month = tonumber(m), day = tonumber(d), hour = 12 } or 0
            if at > p.at then
                p.at = at
                if not here or math.abs(there.percent - here.percent) > 1 then
                    p.percent = there.percent
                    if not there.here then
                        p.away, words[2] = true, there.percent .. "% " .. _("on") .. " " .. tostring(there.device)
                    end
                end
            end
        end
        words[1] = words[1] or p.at > 0 and (day(p.at) == day() and _("Read today") or _("Last read") .. " " .. dayText(p.at)) or not path and (Device:isKindle() and _("Not on this Kindle") or _("Not on this reader")) or nil
        p.line = words[1] and words[2] and words[1] .. " · " .. words[2] or words[1] or words[2]
        return p
    end
end
