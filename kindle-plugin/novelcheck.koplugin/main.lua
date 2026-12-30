--[[
NovelCheck plugin for KOReader: connect to your NovelCheck, see what you are reading
and your Nightstand, get books, and report which books are on this device. Its window
is in window.lua, lists.lua, reading.lua and bookpage.lua.

It signs in the way KOReader's progress sync does: your NovelCheck username
and the sync code from Kindle -> Setup -> KOReader setup.
]]

local VERSION = "1.85.0"
local PLUGIN_DIR = (debug.getinfo(1, "S").source or ""):match("^@(.*)/[^/]*$") -- the folder this runs from
-- A newer version that the plugin fetched by itself runs instead of this one (versions.lua). That comes before anything else: what
-- follows here may not work any more with the KOReader of that day.
local okVersions, Versions = pcall(dofile, (PLUGIN_DIR or ".") .. "/versions.lua")
local okStart, newer = pcall(function() return Versions.start(PLUGIN_DIR, VERSION) end)
if okStart and newer then
    return newer
end
-- The folder the plugin was installed in: this one, or the one that this version's folder is in.
local BASE_DIR = PLUGIN_DIR and (PLUGIN_DIR:match("^(.*%.koplugin)/") or PLUGIN_DIR)

local DataStorage = require("datastorage")
local Device = require("device")
local InfoMessage = require("ui/widget/infomessage")
local LuaSettings = require("luasettings")
local MultiInputDialog = require("ui/widget/multiinputdialog")
local NetworkMgr = require("ui/network/manager")
local UIManager = require("ui/uimanager")
local WidgetContainer = require("ui/widget/container/widgetcontainer")
local _ = require("gettext")
local ltn12 = require("ltn12")
local socket = require("socket")
local socketutil = require("socketutil")
local http = require("socket.http")
local https = require("ssl.https")
local md5 = require("ffi/sha2").md5
local util = require("util")
local ConfirmBox = require("ui/widget/confirmbox")
-- A module that fails to load must not take the whole plugin with it: the error is kept
-- (shown by Developer tools, and written to LOAD_ERROR.txt in the plugin folder).
local load_errors = {}
-- The plugin's own files are loaded by path: KOReader has modules of its own with plain names
-- like "search" or "setup", and require() could hand back one of those instead.
local function loadOwn(name)
    if PLUGIN_DIR then
        local chunk, err = loadfile(PLUGIN_DIR .. "/" .. name .. ".lua")
        if not chunk then
            return false, err
        end
        return pcall(chunk)
    end
    return pcall(require, name)
end
if not okVersions then
    table.insert(load_errors, "versions: " .. tostring(Versions))
    Versions = nil
end
local okDB, DeviceBooks = loadOwn("devicebooks")
if not okDB then
    table.insert(load_errors, "devicebooks: " .. tostring(DeviceBooks))
    DeviceBooks = { show = function() end, removeFinished = function() end }
end

local NovelCheck = WidgetContainer:extend{
    name = "novelcheck",
    is_doc_only = false,
    VERSION = VERSION,
    load_errors = load_errors,
}

-- Until the developer tools load (debuglog.lua), logging does nothing.
function NovelCheck:dlog() end
function NovelCheck:trackMenu() end
function NovelCheck:developerMenu() return { text = _("Developer tools"), callback = function() end } end

local function trim(s)
    return ((s or ""):gsub("^%s+", ""):gsub("%s+$", ""))
end

function NovelCheck:init()
    self.settings = LuaSettings:open(DataStorage:getSettingsDir() .. "/novelcheck.lua")
    self:importConfig()
    self.ui.menu:registerToMainMenu(self)
    -- Kindle-store books KOReader cannot open are moved out of its library folder first (locked.lua): opening one
    -- for a cover or a title can make KOReader stop. Once per start, quick (file names and a few header bytes).
    if not NovelCheck._rescued and self.rescueLockedBooks then
        NovelCheck._rescued = true
        pcall(self.rescueLockedBooks, self)
    end
    -- A shelf for the Bookshelf plugin, if it is installed (bookshelfsrc.lua); never allowed to stop the plugin.
    pcall(function() if self.offerBookshelf then self:offerBookshelf() end end)
    -- The stars window at the end of a book (finishbook.lua); never allowed to stop the plugin either.
    pcall(function() if self.hookEndOfBook then self:hookEndOfBook() end end)
    if self.settings:readSetting("offer_setup") and self:isConnected() then
        -- First start after installing the downloaded plugin: offer the one-tap setup once.
        self.settings:saveSetting("offer_setup", nil)
        self.settings:flush()
        UIManager:scheduleIn(4, function() self:easySetup() end)
    end
    if self.sayUpdated then
        self:sayUpdated()
    end
    if self:isConnected() and self.settings:readSetting("reported_version") ~= VERSION then
        -- A new plugin version: tell NovelCheck once Wi-Fi is up (it shows the version in Profile).
        UIManager:scheduleIn(10, function()
            if NetworkMgr:isConnected() and self:autoEnabled("auto_report", true) then
                self:reportQuietly()
            end
        end)
    end
end

-- importConfig connects the plugin from the config.lua that NovelCheck puts in
-- its download (server, username and sync code), so nothing is typed here.
function NovelCheck:importConfig()
    if self:isConnected() or not BASE_DIR then
        return
    end
    local ok, cfg = pcall(dofile, BASE_DIR .. "/config.lua")
    if ok and type(cfg) == "table" and cfg.server and cfg.user and cfg.code then
        self.settings:saveSetting("server", (trim(cfg.server):gsub("/+$", "")))
        self.settings:saveSetting("user", trim(cfg.user))
        self.settings:saveSetting("code", trim(cfg.code))
        self.settings:saveSetting("offer_setup", true)
        self.settings:flush()
    end
end

-- menuItems is all there is to do: in the window under More, a tab for each of the three lists (more.lua, which says what the fields
-- other than KOReader's mean), and as KOReader's own list in the plugin's tab (tab.lua), or in a NovelCheck entry of the Tools tab when
-- the tab cannot be added.
function NovelCheck:menuItems()
    local kindle = Device:isKindle()
    local here = kindle and _("On this Kindle") or _("On this device")
    return {
        { text = _("Open NovelCheck"), tab = true, callback = function() self:openWindow() end },
        { text = _("Nightstand"), tab = true, callback = function() self:openTab("nightstand") end },
        { text = _("New in the library"), tab = true, callback = function() self:openTab("new") end },
        { text = _("Search"), tab = true, callback = function() self:openTab("search") end },
        { text = _("Device"), sub_item_table = {
            { text = _("Finish this book…"), about = _("Give it stars, and see what comes next"), reading = true, callback = function() self:finishBookDialog() end },
            { text = here, about = _("Open or delete your books here"), callback = function() DeviceBooks.show(self, here) end },
            { text = _("Sync now"), about = function() return self:sentText() end, callback = function() self:syncNow() end },
            { text = _("Back up now"), about = function()
                local at = tonumber(self.settings:readSetting("last_backup"))
                return at and _("Last backup:") .. " " .. self:timeText(at) or _("Not backed up yet")
            end, callback = function() self:backupKindle(false) end },
            { text = _("Restore from NovelCheck…"), about = _("Books from its backup of this device"), callback = function() self:restoreKindle() end },
            { text = _("Organize"), about = _("One folder, real titles"), sub_item_table = {
                { text = _("Move my books into one folder…"), callback = function() self:tidyBooks() end },
                { text = _("Show real titles (display only)"), callback = function() self:tidyNames() end },
                { text = _("Undo the last move"), callback = function() self:undoTidy() end },
            } },
            { text = _("Free up space"), about = _("Finished books, crash logs"), sub_item_table = {
                { text = _("Delete finished books…"), callback = function() DeviceBooks.removeFinished(self) end },
                { text = _("Delete crash logs…"), callback = function() self:cleanCrashLogs() end },
            } },
        } },
        { text = _("Books"), sub_item_table = {
            { text = _("Discover"), about = _("Picked for you from the library"), callback = function() self:showDiscover() end },
            { text = _("Collections"), about = _("Books that belong together"), callback = function() self:showCollections() end },
            { text = _("Want to read"), about = _("Your Hardcover shelf"), callback = function() self:showWant() end },
            { text = _("Free books"), about = _("Classics, free to add"), callback = function() self:showFree("") end },
        } },
        { text = _("Settings"), sub_item_table = {
            { text = _("Set up"), about = _("Your place and reading statistics go to NovelCheck"), callback = function() self:easySetup() end },
            { text = _("Connect…"), about = trim(self.settings:readSetting("user")), keep_menu_open = true, callback = function() self:connectDialog() end },
            { text = _("Device name…"), about = function() return self:deviceName() end, keep_menu_open = true, callback = function() self:deviceNameDialog() end },
            { text = _("Automatic jobs"), about = function()
                local till = self:pausedUntil()
                return till and _("Paused until") .. " " .. self:timeText(till) or _("What it does by itself when it is online")
            end, sub_item_table = {
                self:autoItem(_("Report books"), "auto_report", true),
                self:autoItem(_("Download Nightstand"), "auto_download", false),
                self:autoItem(_("Reading stats"), "auto_stats", false),
                self:autoItem(_("Highlights"), "auto_highlights", true),
                self:autoItem(_("Daily backup (on the charger)"), "auto_backup", true),
                self:autoItem(_("Delete crash logs"), "auto_crashlogs", true),
                self:autoItem(_("Ask for stars at the end"), "auto_finish", true),
                self:autoItem(_("Install updates"), "auto_update", true),
                self:pausedUntil() and { text = _("Resume now"), callback = function() self:resumeAutomatic() end } or nil,
            } },
            { text = _("Update"), about = function() return self:updateText() end, callback = function() self:checkUpdate(false) end },
            { text = _("Install the Kindle app"), about = _("NovelCheck without KOReader"), callback = function() self:installKindleApp() end },
            { text = _("Stop current job"), callback = function() self:stopJob() end },
            self:developerMenu(),
            { text = _("About"), keep_menu_open = true, callback = function() self:showAbout() end },
        } },
    }
end

function NovelCheck:addToMainMenu(menu_items)
    local items = self:menuItems()
    self:trackMenu(items)
    if self.addTab and self:addTab(menu_items, items) then
        return -- NovelCheck has its own icon in the top bar
    end
    menu_items.novelcheck = { text = _("NovelCheck"), sorting_hint = "tools", sub_item_table = items }
end

-- About: the version, which NovelCheck this is connected to, and the project
-- on GitHub (KOReader has no browser, so the link is shown as a QR code).
local GITHUB_URL = "https://github.com/ZachCurry13/novelcheck/tree/main/kindle-plugin"

function NovelCheck:showAbout()
    local ButtonDialog = require("ui/widget/buttondialog")
    local dialog
    dialog = ButtonDialog:new{
        title = "NovelCheck plugin " .. VERSION .. "\n" .. tostring(self.settings:readSetting("server") or _("Not connected"))
            .. "\n\n" .. GITHUB_URL,
        buttons = { {
            { text = _("GitHub (QR code)"), callback = function()
                UIManager:close(dialog)
                local ok, QRMessage = pcall(require, "ui/widget/qrmessage")
                if ok then
                    local shown = pcall(function()
                        UIManager:show(QRMessage:new{
                            text = GITHUB_URL,
                            width = Device.screen:getWidth() * 0.8,
                            height = Device.screen:getHeight() * 0.8,
                        })
                    end)
                    if shown then
                        return
                    end
                end
                UIManager:show(InfoMessage:new{ text = GITHUB_URL })
            end },
            { text = _("Close"), callback = function() UIManager:close(dialog) end },
        } },
    }
    UIManager:show(dialog)
end

-- Automatic work: KOReader tells plugins when the device goes online. At most
-- every few hours the plugin then reports what is on the device (NovelCheck adds
-- those books to your Nightstand) and, if switched on, downloads new Nightstand books.
local AUTO_INTERVAL = 6 * 3600
local AUTO_PAUSE = 7 * 24 * 3600

function NovelCheck:autoEnabled(key, default)
    local v = self.settings:readSetting(key)
    if v == nil then
        return default
    end
    return v and true or false
end

function NovelCheck:toggleAuto(key, default)
    self.settings:saveSetting(key, not self:autoEnabled(key, default))
    self.settings:flush()
end

function NovelCheck:onNetworkConnected()
    if not self:isConnected() then
        return
    end
    -- tasks asked for in NovelCheck are looked at on every connection (at most every 15 minutes): it is one small request
    local t = os.time()
    if self.runKindleTasks and t - (self._tasks_last or 0) > 900 then
        self._tasks_last = t
        UIManager:scheduleIn(8, function() pcall(self.runKindleTasks, self, true) end)
    end
    if not (self:autoEnabled("auto_report", true) or self:autoEnabled("auto_download", false) or self:autoEnabled("auto_stats", false)
        or self:autoEnabled("auto_highlights", true) or self:autoEnabled("auto_backup", true) or self:autoEnabled("auto_crashlogs", true)
        or self:autoEnabled("auto_update", true)) then
        return
    end
    local now = os.time()
    local updated = self:autoEnabled("auto_report", true) and self.settings:readSetting("reported_version") ~= VERSION
    if not updated and now - (tonumber(self.settings:readSetting("last_auto")) or 0) < AUTO_INTERVAL then
        return
    end
    self.settings:saveSetting("last_auto", now)
    self.settings:flush()
    UIManager:scheduleIn(5, function() self:autoRun() end)
end

-- pausedUntil is when paused automatic jobs begin again by themselves, nil when they aren't paused. A new version of the plugin
-- starts afresh: what froze may be fixed, and the versions before 1.83.0 took it for a freeze when KOReader was closed meanwhile.
function NovelCheck:pausedUntil()
    local at = self.settings:readSetting("auto_version") == VERSION and tonumber(self.settings:readSetting("auto_paused"))
    return at and at + AUTO_PAUSE > os.time() and at + AUTO_PAUSE or nil
end

function NovelCheck:autoRun()
    if NovelCheck._auto then
        return -- they run already: after an update every "connected" starts them, and KOReader can say that twice within seconds
    end
    local till = self:pausedUntil()
    if till then
        self:dlog("info", "the automatic jobs are paused until " .. os.date("!%Y-%m-%d", till))
        return
    end
    -- A run that never finished (the Kindle froze) pauses the automatic jobs for a week, so a job that freezes the Kindle can't
    -- freeze it again at every start. The error sends the log, whose last "automatic job" line names the job.
    if self.settings:readSetting("auto_version") == VERSION and (tonumber(self.settings:readSetting("auto_inflight")) or 0) > 0 then
        self.settings:saveSetting("auto_paused", os.time())
        self.settings:saveSetting("auto_inflight", 0)
        self.settings:flush()
        self:dlog("error", "the automatic jobs stopped early last time, so they are paused for a week")
        UIManager:show(InfoMessage:new{ text = _("The automatic jobs stopped early last time, so they're paused for a week.") .. "\n"
            .. _("Turn them back on with NovelCheck icon > More > Settings > Automatic jobs > Resume now."), timeout = 15 })
        return
    end
    NovelCheck._auto = true
    self.settings:saveSetting("auto_version", VERSION)
    self.settings:saveSetting("auto_paused", false)
    self.settings:saveSetting("auto_inflight", os.time())
    self.settings:flush()
    local day = 22 * 3600
    -- the jobs start a little apart (each one works a few items at a time), the quick ones first
    local jobs = {
        { 5, function() if self.runKindleTasks then self:runKindleTasks(true) end end }, -- what was asked for in NovelCheck
        { 10, function() if self.deleteCrashLogsQuietly and self:autoEnabled("auto_crashlogs", true) then self:deleteCrashLogsQuietly() end end },
        { 20, function() if self:autoEnabled("auto_report", true) then self:reportQuietly() end end },
        { 70, function() if self.sendHighlights and self:autoEnabled("auto_highlights", true) then self:sendHighlights(true) end end },
        { 100, function() if self:autoEnabled("auto_stats", false) then self:syncStats() end end },
        { 130, function() if self:autoEnabled("auto_download", false) then self:downloadAll() end end },
        { 160, function()
            local charging = true -- the automatic backup only runs on the charger (a long job)
            pcall(function()
                if Device.powerd and Device.powerd.isCharging then
                    charging = Device.powerd:isCharging() and true or false
                end
            end)
            if self.backupKindle and self:autoEnabled("auto_backup", true) and charging and os.time() - (tonumber(self.settings:readSetting("last_backup")) or 0) > day then
                self:backupKindle(true)
            end
        end },
        { 190, function() self:checkUpdate(true) end },
    }
    for n, j in ipairs(jobs) do
        UIManager:scheduleIn(j[1], function()
            self:dlog("step", "automatic job " .. n .. " starts") -- the last such line before a freeze names the job
            local ok, err = pcall(j[2])
            if not ok then
                self:dlog("error", "automatic job: " .. tostring(err))
            end
        end)
    end
    -- the Kindle answered for five minutes after the jobs began: the run did not freeze it
    UIManager:scheduleIn(300, function()
        NovelCheck._auto = nil
        self.settings:saveSetting("auto_inflight", 0)
        self.settings:flush()
    end)
end

-- KOReader is closed on purpose: jobs that were still running did not freeze it, and a version on trial did not either
function NovelCheck:onExit()
    if Versions then
        Versions.closed(BASE_DIR, VERSION)
    end
    if (tonumber(self.settings:readSetting("auto_inflight")) or 0) > 0 then
        self.settings:saveSetting("auto_inflight", 0)
        self.settings:flush()
    end
end
NovelCheck.onRestart, NovelCheck.onPowerOff, NovelCheck.onReboot = NovelCheck.onExit, NovelCheck.onExit, NovelCheck.onExit

-- autoItem is one switch of the Automatic menu (done when the Kindle is online).
function NovelCheck:autoItem(text, key, default)
    return { text = text, keep_menu_open = true,
        checked_func = function() return self:autoEnabled(key, default) end,
        callback = function() self:toggleAuto(key, default) end }
end

-- syncNow does at once what the automatic jobs do when online, except the backup: the tasks asked for in NovelCheck,
-- the book report, highlights and reading statistics. Each works quietly and logs its own trouble.
function NovelCheck:syncNow()
    if not self:isConnected() then
        UIManager:show(InfoMessage:new{ text = _("Not connected. Open NovelCheck icon > More > Settings > Connect.") })
        return
    end
    UIManager:show(InfoMessage:new{ text = _("Syncing with NovelCheck…"), timeout = 3 })
    local jobs = {
        function() if self.runKindleTasks then self:runKindleTasks(true) end end,
        function() self:reportQuietly() end,
        function() if self.sendHighlights then self:sendHighlights(true) end end,
        function() self:syncStats() end,
    }
    for n, job in ipairs(jobs) do
        UIManager:scheduleIn(n * 4, function()
            local ok, err = pcall(job)
            if not ok then
                self:dlog("error", "sync now: " .. tostring(err))
            end
        end)
    end
end

function NovelCheck:resumeAutomatic()
    self.settings:saveSetting("auto_paused", false)
    self.settings:saveSetting("auto_inflight", 0)
    self.settings:flush()
    UIManager:show(InfoMessage:new{ text = _("The automatic jobs are on again."), timeout = 3 })
end

function NovelCheck:isConnected()
    return trim(self.settings:readSetting("server")) ~= ""
        and trim(self.settings:readSetting("user")) ~= ""
        and trim(self.settings:readSetting("code")) ~= ""
end

function NovelCheck:connectDialog()
    local dialog
    dialog = MultiInputDialog:new{
        title = _("Connect to NovelCheck"),
        fields = {
            { text = self.settings:readSetting("server") or "", hint = _("Address, like https://novelcheck.example.com") },
            { text = self.settings:readSetting("user") or "", hint = _("Your NovelCheck username") },
            { text = self.settings:readSetting("code") or "", hint = _("Sync code (NovelCheck: Kindle > Setup > KOReader setup)") },
            { text = self.settings:readSetting("server_alt") or "", hint = _("Backup address (optional): tried when the first can't be reached") },
            { text = self.settings:readSetting("server_home") or "", hint = _("Home address (optional), like http://192.168.1.20:8080: used first when the Kindle is home") },
        },
        buttons = { {
            { text = _("Cancel"), callback = function() UIManager:close(dialog) end },
            { text = _("Save"), is_enter_default = true, callback = function()
                local f = dialog:getFields()
                self.settings:saveSetting("server", (trim(f[1]):gsub("/+$", "")))
                self.settings:saveSetting("user", trim(f[2]))
                self.settings:saveSetting("code", trim(f[3]))
                self.settings:saveSetting("server_alt", (trim(f[4]):gsub("/+$", "")))
                self.settings:saveSetting("server_home", (trim(f[5] or ""):gsub("/+$", "")))
                self.home_seen = nil
                self.settings:delSetting("reported_version") -- it may be somebody else now: what is here is sent again, at once
                self.settings:delSetting("reported_at")
                self.settings:flush()
                self:forgetKept()
                UIManager:close(dialog)
                self:openTab("reading")
                if NetworkMgr:isConnected() then
                    self:onNetworkConnected()
                end
            end },
        } },
    }
    UIManager:show(dialog)
    dialog:onShowKeyboard()
end

-- request fetches path from NovelCheck. With file, the body is saved there;
-- otherwise it is returned as text. It returns the HTTP code and the body.
function NovelCheck:request(path, file, post_body)
    -- The home address first when it answers (homeaddr.lua), then the main address, then the backup address.
    local list = self.addresses and self:addresses() or { self.settings:readSetting("server"), trim(self.settings:readSetting("server_alt")) }
    local code, body
    for i, base in ipairs(list) do
        if base and base ~= "" then
            code, body = self:requestAt(base, path, file, post_body)
            -- "cannot assign requested address" and "network is unreachable" mean Wi-Fi had no address yet (the Kindle
            -- just woke or is still joining): wait a moment and try once more before giving up.
            if type(code) ~= "number" and (tostring(body):find("assign requested address", 1, true) or tostring(body):find("unreachable", 1, true)) then
                socket.sleep(4)
                code, body = self:requestAt(base, path, file, post_body)
            end
            if type(code) == "number" then
                return code, body
            end
            if i == 1 and self.homeFailed and (base == trim(self.settings:readSetting("server_home")) or base == trim(self.settings:readSetting("server_home_auto"))) then
                self:homeFailed()
            end
        end
    end
    return code, body
end

function NovelCheck:requestAt(base, path, file, post_body)
    local url = base .. path
    local fetch = url:match("^https") and https.request or http.request
    local chunks = {}
    local sink
    if file then
        sink = socketutil.file_sink(io.open(file, "wb"))
    else
        sink = socketutil.table_sink(chunks)
    end
    socketutil:set_timeout(15, file and 300 or 30)
    local ok, code = pcall(function()
        local headers = {
            ["x-auth-user"] = trim(self.settings:readSetting("user")),
            ["x-auth-key"] = md5(trim(self.settings:readSetting("code"))),
            ["accept"] = "application/json",
        }
        local source
        if post_body then
            headers["content-type"] = "application/json"
            headers["content-length"] = tostring(#post_body)
            source = ltn12.source.string(post_body)
        end
        return socket.skip(1, fetch{
            url = url,
            method = post_body and "POST" or "GET",
            headers = headers,
            source = source,
            sink = sink,
        })
    end)
    socketutil:reset_timeout()
    if not ok then
        self:dlog("net", (post_body and "POST " or "GET ") .. path .. " failed: " .. tostring(code))
        return nil, tostring(code)
    end
    local text = table.concat(chunks)
    self:dlog("net", (post_body and "POST " or "GET ") .. path .. " -> " .. tostring(code)
        .. (((type(code) == "number" and code >= 400) or (self.verbose and self:verbose() and code ~= 200)) and (" " .. text:sub(1, 200)) or ""))
    return code, text
end

-- fetchBook downloads one book; it returns true, or false and the HTTP code.
function NovelCheck:fetchBook(book)
    local path = self:bookPath(book)
    local code = self:request(book.url, path .. ".part") -- under its own name only when all of it is here
    if code == 200 and os.rename(path .. ".part", path) then
        return true
    end
    os.remove(path .. ".part")
    return false, code
end

-- downloadAll gets every book on your Nightstand that is not on this device yet: the automatic job. In the window it is getBook.
function NovelCheck:downloadAll()
    if not self:isConnected() then
        return
    end
    NetworkMgr:runWhenOnline(function()
        local data = self:answer(self:request("/kosync/plugin/up-next"))
        local todo, got = {}, 0
        for _i, b in ipairs(data and data.books or {}) do
            if not b.on_device and not self:pathOf(b) then
                table.insert(todo, b)
            end
        end
        if #todo == 0 then
            return
        end
        self:runSteps(_("Downloading"), todo, function(b)
            got = got + (self:fetchBook(b) and 1 or 0)
        end, { quiet = true }, function()
            if got > 0 then
                self:reportQuietly()
                UIManager:show(InfoMessage:new{ text = tostring(got) .. " " .. _("books downloaded.") .. "\n" .. _("Saved in:") .. " " .. self:downloadDir() })
            end
        end)
    end)
end

for _i, name in ipairs{ "debuglog", "debugsend", "setup", "synccheck", "tidynames", "updater", "devicereport", "bookshelfsrc", "highlights", "finishbook", "backupnote", "kindlecopy",
    "tidybooks", "crashlogs", "kindletasks", "steps", "locked", "homeaddr", "leftbooks", "restore", "installapp",
    "background", "place", "pieces", "window", "screens", "lists", "library", "reading", "series", "bookpage", "lookup", "more", "tab" } do
    local ok, mod = loadOwn(name)
    if ok and type(mod) ~= "function" then
        ok, mod = false, "returned " .. type(mod) .. " instead of a function"
    end
    if ok then
        ok, mod = pcall(mod, NovelCheck, { VERSION = VERSION, PLUGIN_DIR = PLUGIN_DIR, BASE_DIR = BASE_DIR, Versions = Versions })
    end
    if not ok then
        table.insert(load_errors, name .. ": " .. tostring(mod))
    end
end
if #load_errors > 0 then
    pcall(function()
        local f = io.open((PLUGIN_DIR or ".") .. "/LOAD_ERROR.txt", "w")
        if f then
            f:write(table.concat(load_errors, "\n"), "\n")
            f:close()
        end
    end)
    NovelCheck:dlog("error", "load errors: " .. table.concat(load_errors, " ; "))
end

return NovelCheck
