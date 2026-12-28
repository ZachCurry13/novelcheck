--[[
NovelCheck plugin: reporting the books on this device (names, formats, sizes and fingerprints; never folder names).
It adds its functions to the NovelCheck plugin class (see main.lua).
]]

local ConfirmBox = require("ui/widget/confirmbox")
local DataStorage = require("datastorage")
local LuaSettings = require("luasettings")
local Device = require("device")
local InfoMessage = require("ui/widget/infomessage")
local NetworkMgr = require("ui/network/manager")
local UIManager = require("ui/uimanager")
local _ = require("gettext")
local json = require("json")
local lfs = require("libs/libkoreader-lfs")
local util = require("util")

local function trim(s)
    return ((s or ""):gsub("^%s+", ""):gsub("%s+$", ""))
end

return function(NovelCheck, ctx)
    local VERSION, PLUGIN_DIR = ctx.VERSION, ctx.PLUGIN_DIR
    local _unused = { Device, ConfirmBox, NetworkMgr, lfs, util, json, trim, VERSION, PLUGIN_DIR }

    -- deviceName is what NovelCheck calls this e-reader (the model, unless set).
    function NovelCheck:deviceName()
        local name = trim(self.settings:readSetting("device_name"))
        if name == "" then
            name = (Device.model or "KOReader device")
        end
        return name
    end

    function NovelCheck:deviceNameDialog()
        local InputDialog = require("ui/widget/inputdialog")
        local dialog
        dialog = InputDialog:new{
            title = _("Name of this device"),
            input = self:deviceName(),
            buttons = { {
                { text = _("Cancel"), callback = function() UIManager:close(dialog) end },
                { text = _("Save"), is_enter_default = true, callback = function()
                    self.settings:saveSetting("device_name", trim(dialog:getInputText()))
                    self.settings:flush()
                    UIManager:close(dialog)
                end },
            } },
        }
        UIManager:show(dialog)
        dialog:onShowKeyboard()
    end

    local BOOK_EXT = { epub = true, pdf = true, mobi = true, azw3 = true, azw = true, fb2 = true, cbz = true, txt = true, djvu = true }
    local MAX_BOOKS = 500

    -- scanBooks lists the books under dir (without folder names): file name,
    -- format, size and KOReader's fingerprint of the file.
    -- bookProps is a book's own title and author. It asks KOReader's book info
    -- (which knows opened books and cached ones) and, for up to PROPS_OPENS books
    -- per scan, opens the book itself. Answers are kept in a small cache file
    -- (by fingerprint), so after a few reports every book is known.
    local PROPS_OPENS = 100 -- per scan; the scan goes a few books at a time, so the screen stays free

    function NovelCheck:bookProps(path, md5)
        if not self.props_cache then
            self.props_cache = LuaSettings:open(DataStorage:getSettingsDir() .. "/novelcheck_props.lua")
        end
        local cached = md5 ~= "" and self.props_cache:readSetting(md5) or nil
        if cached then
            return cached.t, cached.a
        end
        local info = self.ui and self.ui.bookinfo
        if not info then
            return nil
        end
        -- only formats KOReader reads safely are opened for a title (never a Kindle-store or PDF file)
        local ext = (path:match("%.([^./]+)$") or ""):lower()
        local safe = ext == "epub" or ext == "fb2" or ext == "txt"
        local may_open = safe and (self.props_opens or 0) < PROPS_OPENS
        local ok, props = pcall(info.getDocProps, info, path, nil, not may_open)
        if may_open then
            self.props_opens = (self.props_opens or 0) + 1
        end
        if ok and type(props) == "table" and type(props.title) == "string" and props.title ~= "" then
            local author = tostring(props.authors or ""):match("([^\n]+)") or ""
            if author == "N/A" then
                author = ""
            end
            if md5 ~= "" then
                self.props_cache:saveSetting(md5, { t = props.title, a = author })
            end
            return props.title, author
        end
        return nil
    end

    -- finishedOnDevice says whether KOReader marked the book finished ("complete" in its sidecar), and
    -- on which day. Many books end with excerpts and back matter, so the last page is often short of
    -- 100%, and NovelCheck's own "97% counts as finished" is not enough.
    function NovelCheck:finishedOnDevice(path)
        local ok, done, day = pcall(function()
            local DocSettings = require("docsettings")
            if not DocSettings:hasSidecarFile(path) then
                return false
            end
            local summary = DocSettings:open(path):readSetting("summary")
            if type(summary) == "table" and summary.status == "complete" then
                return true, type(summary.modified) == "string" and summary.modified or nil
            end
            return false
        end)
        return ok and done == true, ok and done == true and day or nil
    end

    -- KOReader's cover browser keeps every book's real title and author (read from inside the book) in a small
    -- database. Reading that is instant and needs no book to be opened, so a book's real name is known even when its
    -- file is named "Fall of Five, The - Pittacus Lore (4006).epub". Loaded once per scan; nothing if it isn't there.
    local function bookInfoCache()
        local out = {}
        pcall(function()
            local SQ3 = require("lua-ljsqlite3/init")
            local path = DataStorage:getSettingsDir() .. "/bookinfo_cache.sqlite3"
            if lfs.attributes(path, "mode") ~= "file" then
                return
            end
            local db = SQ3.open(path, "ro")
            local stmt = db:prepare("SELECT directory, filename, title, authors FROM bookinfo WHERE title IS NOT NULL AND title != ''")
            local row = stmt:step()
            while row do
                local dir, name, title, authors = row[1], row[2], row[3], row[4]
                if dir and name and title then
                    out[tostring(dir):gsub("/+$", "") .. "/" .. tostring(name)] = { t = tostring(title), a = tostring(authors or ""):match("([^\n]+)") or "" }
                end
                row = stmt:step()
            end
            stmt:close()
            db:close()
        end)
        return out
    end

    -- bookEntry describes one book file (name, format, size, fingerprint, title and author, finished mark).
    local function bookEntry(self, path, entry, attr, no_md5)
        local ext = entry:match("%.([^.]+)$")
        local sum = ""
        if not no_md5 then
            local ok, got = pcall(util.partialMD5, path)
            sum = ok and got or ""
        end
        local ptitle, pauthor
        local known = self.book_info and self.book_info[path] -- the cover browser's record of the real title
        if known then
            ptitle, pauthor = known.t, known.a
        elseif not no_md5 then
            ptitle, pauthor = self:bookProps(path, sum)
        end
        local finished, finished_on = self:finishedOnDevice(path)
        local percent = 0 -- how far KOReader is in it, so NovelCheck can tell which copy of a book to keep
        pcall(function()
            local DocSettings = require("docsettings")
            if DocSettings:hasSidecarFile(path) then
                percent = tonumber(DocSettings:open(path):readSetting("percent_finished")) or 0
            end
        end)
        return {
            percent = percent,
            finished = finished or nil,
            finished_on = finished_on,
            filename = entry,
            path = path,
            title = ptitle or (entry:gsub("%.[^.]+$", ""):gsub("[-_]", " ")),
            author = pauthor or "",
            format = ext:lower(),
            size = attr.size,
            md5 = sum,
        }
    end

    function NovelCheck:scanBooks(dir, books, depth, no_md5)
        if #books >= MAX_BOOKS or depth > 4 then return end
        if depth == 0 then
            self.props_opens = 0
            self.book_info = bookInfoCache()
        end
        for entry in lfs.dir(dir) do
            if entry:sub(1, 1) ~= "." and not entry:match("%.sdr$") then
                local path = dir .. "/" .. entry
                local attr = lfs.attributes(path)
                if attr and attr.mode == "directory" then
                    self:scanBooks(path, books, depth + 1, no_md5)
                elseif attr and attr.mode == "file" then
                    local ext = entry:match("%.([^.]+)$")
                    if ext and BOOK_EXT[ext:lower()] then
                        table.insert(books, bookEntry(self, path, entry, attr, no_md5))
                    end
                end
                if #books >= MAX_BOOKS then return end
            end
        end
    end

    -- scanBooksAsync is scanBooks that keeps the Kindle answering: the folders are listed first (quick), then the
    -- books are described a few at a time (the slow part: fingerprints, titles, finished marks), with the screen free
    -- between turns. done(books, stopped) is called at the end. It can be stopped (NovelCheck icon > More > Settings > Stop current job).
    function NovelCheck:scanBooksAsync(done, opts)
        local found = {}
        local function list(dir, depth)
            if #found >= MAX_BOOKS or depth > 4 then return end
            local ok, iter, state = pcall(lfs.dir, dir)
            if not ok then return end
            for entry in iter, state do
                if entry:sub(1, 1) ~= "." and not entry:match("%.sdr$") then
                    local path = dir .. "/" .. entry
                    local attr = lfs.attributes(path)
                    if attr and attr.mode == "directory" then
                        list(path, depth + 1)
                    elseif attr and attr.mode == "file" then
                        local ext = entry:match("%.([^.]+)$")
                        if ext and BOOK_EXT[ext:lower()] then
                            found[#found + 1] = { path = path, entry = entry, attr = attr }
                        end
                    end
                    if #found >= MAX_BOOKS then return end
                end
            end
        end
        self.props_opens = 0
        self.book_info = bookInfoCache()
        list(self:libraryDir(), 0)
        local books = {}
        self:runSteps((opts and opts.label) or _("Reading your books"), found, function(f)
            books[#books + 1] = bookEntry(self, f.path, f.entry, f.attr, false)
        end, { batch = 3, quiet = opts and opts.quiet }, function(info)
            done(books, info.stopped)
        end)
    end

    -- withoutPaths drops the folder of each book: NovelCheck is told file names only.
    function NovelCheck:withoutPaths(books)
        local out = {}
        for _i, b in ipairs(books) do
            table.insert(out, { filename = b.filename, title = b.title, author = b.author, format = b.format, size = b.size, md5 = b.md5,
                finished = b.finished, finished_on = b.finished_on, percent = b.percent })
        end
        if self.props_cache then
            self.props_cache:flush()
        end
        return out
    end

    -- reportQuietly tells NovelCheck what is on the device now, without messages
    -- (after books were deleted). It does nothing when not connected or offline.
    function NovelCheck:reportQuietly()
        if not self:isConnected() then return end
        self:scanBooksAsync(function(books, stopped)
            if stopped then return end
            pcall(function()
                local code, answer = self:request("/kosync/plugin/device", nil, json.encode{ device = self:deviceName(), plugin_version = VERSION, books = self:withoutPaths(books) })
                self:noteReported(code)
                if code == 200 and self.noteEnds then
                    self:noteEnds(answer) -- where the stories of these books end
                end
                if code == 200 and self.askLeft then
                    self:askLeft(answer) -- books that left the device: keep or remove them
                end
                if code == 200 and self.refreshNext then
                    self:refreshNext() -- what is next on the Nightstand, for the launcher card
                end
            end)
        end, { quiet = true })
    end

    -- noteReported remembers which plugin version NovelCheck last heard of, so
    -- a freshly updated plugin reports again at once (the Profile page shows it).
    function NovelCheck:noteReported(code)
        if code == 200 then
            self.settings:saveSetting("reported_version", VERSION)
            self.settings:flush()
        end
    end

    function NovelCheck:reportDevice()
        if not self:isConnected() then
            self:connectDialog()
            return
        end
        NetworkMgr:runWhenOnline(function()
            UIManager:show(InfoMessage:new{ text = _("Listing the books on this device..."), timeout = 1 })
            self:scanBooksAsync(function(books, stopped)
                if stopped then
                    UIManager:show(InfoMessage:new{ text = _("Stopped. Nothing was reported.") })
                    return
                end
                local body = json.encode{ device = self:deviceName(), plugin_version = VERSION, books = self:withoutPaths(books) }
                local code, answer = self:request("/kosync/plugin/device", nil, body)
                self:noteReported(code)
                if code == 200 then
                    if self.noteEnds then
                        self:noteEnds(answer)
                    end
                    local good, data = pcall(json.decode, answer)
                    local text = _("Reported to NovelCheck:") .. " " .. tostring(#books) .. " " .. _("books")
                    if good and type(data) == "table" and data.matched then
                        text = text .. "\n" .. tostring(data.matched) .. " " .. _("are in your NovelCheck library.")
                    end
                    if good and type(data) == "table" and data.added and data.added > 0 then
                        text = text .. "\n" .. tostring(data.added) .. " " .. _("added to your Nightstand.")
                    end
                    if #books >= MAX_BOOKS then
                        text = text .. "\n" .. _("(Only the first 500 books are listed.)")
                    end
                    UIManager:show(InfoMessage:new{ text = text })
                    if self.askLeft then
                        UIManager:scheduleIn(2, function() self:askLeft(answer) end)
                    end
                elseif code == 401 then
                    UIManager:show(InfoMessage:new{ text = _("Wrong username or sync code.") })
                else
                    UIManager:show(InfoMessage:new{ text = _("Could not report to NovelCheck.") .. "\n" .. tostring(code or answer) })
                end
            end)
        end)
    end

    -- libraryDir is where your books live on this device: KOReader's home folder.
    function NovelCheck:libraryDir()
        local candidates = {
            G_reader_settings:readSetting("home_dir"),
            Device.home_dir,
            G_reader_settings:readSetting("download_dir"),
        }
        for _i, dir in ipairs(candidates) do
            if type(dir) == "string" and dir ~= "" and lfs.attributes(dir, "mode") == "directory" then
                return (dir:gsub("/+$", ""))
            end
        end
        return DataStorage:getDataDir()
    end

    -- downloadDir is where NovelCheck's books are saved: a NovelCheck folder inside
    -- the library folder, so they sit with your other books (and are found by scans).
    function NovelCheck:downloadDir()
        local dir = self:libraryDir() .. "/NovelCheck"
        if lfs.attributes(dir, "mode") ~= "directory" then
            lfs.mkdir(dir)
        end
        if lfs.attributes(dir, "mode") == "directory" then
            return dir
        end
        return self:libraryDir()
    end
end
