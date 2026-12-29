--[[
NovelCheck plugin: developer tools. Keeps a small log of what the plugin does (menu taps, requests to
NovelCheck, errors), can run a self-test, show the log on the device, and send it to NovelCheck
(Settings > Developer > Bug reports) so a problem can be looked at. The log never holds your sync code.
It adds its functions to the NovelCheck plugin class (see main.lua).
]]

local ConfirmBox = require("ui/widget/confirmbox")
local DataStorage = require("datastorage")
local Device = require("device")
local InfoMessage = require("ui/widget/infomessage")
local NetworkMgr = require("ui/network/manager")
local UIManager = require("ui/uimanager")
local _ = require("gettext")
local json = require("json")
local socket = require("socket")
local lfs = require("libs/libkoreader-lfs")

local MAX_BYTES = 120 * 1024
local SHOW_CHARS = 6000

return function(NovelCheck, ctx)
    local VERSION, PLUGIN_DIR, BASE_DIR = ctx.VERSION, ctx.PLUGIN_DIR, ctx.BASE_DIR
    local LOG = DataStorage:getSettingsDir() .. "/novelcheck-debug.log"
    local TEST_PATHS = { "/kosync/plugin/version", "/kosync/plugin/up-next", "/kosync/plugin/names" }

    local function stamp()
        return os.date("!%Y-%m-%d %H:%M:%S") -- UTC, like the server's report
    end

    -- dlog adds one line to the log. It never raises: logging must not break the plugin.
    function NovelCheck:dlog(kind, msg)
        pcall(function()
            local f = io.open(LOG, "a")
            if not f then
                return
            end
            f:write(stamp(), " [", tostring(kind), "] ", (tostring(msg):gsub("[\r\n]+", " | ")), "\n")
            f:close()
            if kind == "error" and self.autoSend then
                pcall(self.autoSend, self, tostring(msg)) -- an error sends the log by itself (debugsend.lua)
            end
            local size = lfs.attributes(LOG, "size") or 0
            if size > MAX_BYTES then
                local r = io.open(LOG, "rb")
                if r then
                    r:seek("set", size - MAX_BYTES / 2)
                    local rest = r:read("*a") or ""
                    r:close()
                    local w = io.open(LOG, "wb")
                    if w then
                        w:write("-- older lines trimmed --\n", (rest:gsub("^[^\n]*\n", "", 1)))
                        w:close()
                    end
                end
            end
        end)
    end

    function NovelCheck:readLog()
        local f = io.open(LOG, "rb")
        if not f then
            return ""
        end
        local s = f:read("*a") or ""
        f:close()
        return s
    end

    function NovelCheck:verbose()
        return self.settings:readSetting("debug_verbose") and true or false
    end

    -- trackMenu wraps every menu action so each tap is logged and an error is
    -- shown (and logged) instead of silently failing.
    function NovelCheck:trackMenu(items)
        for _i, it in ipairs(items or {}) do
            local cb = it.callback
            if cb then
                local name = type(it.text) == "string" and it.text or "menu item"
                it.callback = function(...)
                    self:dlog("tap", name)
                    local ok, err = pcall(cb, ...)
                    if not ok then
                        self:dlog("error", name .. ": " .. tostring(err))
                        UIManager:show(InfoMessage:new{ text = _("Something went wrong:") .. " " .. name .. "\n" .. tostring(err):sub(1, 300)
                            .. "\n" .. _("NovelCheck icon > More > Settings > Developer tools > Send log to NovelCheck.") })
                    end
                end
            end
            if it.sub_item_table then
                self:trackMenu(it.sub_item_table)
            end
        end
    end

    local function listFiles(dir)
        local out = {}
        if not dir then
            return "(plugin folder unknown)"
        end
        local ok = pcall(function()
            for name in lfs.dir(dir) do
                if name ~= "." and name ~= ".." then
                    table.insert(out, name .. " " .. tostring(lfs.attributes(dir .. "/" .. name, "size") or "?"))
                end
            end
        end)
        table.sort(out)
        return ok and table.concat(out, ", ") or "(could not read the folder)"
    end

    -- selfTest checks the connection and the plugin's own files and writes the result to the log.
    function NovelCheck:selfTest()
        local function put(msg)
            self:dlog("test", msg)
        end
        put("self-test, plugin " .. VERSION .. ", KOReader " .. tostring((pcall(require, "version") and require("version"):getCurrentRevision()) or "?")
            .. ", device " .. tostring(Device.model))
        put("time now (UTC) " .. os.date("!%Y-%m-%d %H:%M:%S") .. ", all times in this log are UTC")
        local lib = self.libraryDir and self:libraryDir() or "?"
        put("folders: home " .. tostring(G_reader_settings:readSetting("home_dir")) .. ", download " .. tostring(G_reader_settings:readSetting("download_dir"))
            .. ", library " .. tostring(lib) .. ", NovelCheck books go to " .. tostring(lib) .. "/NovelCheck")
        local okd, du = pcall(function() return require("util").diskUsage(lib) end)
        if okd and type(du) == "table" then
            put("disk: available " .. tostring(du.available) .. ", total " .. tostring(du.total))
        end
        put("plugin folder " .. tostring(PLUGIN_DIR) .. ": " .. listFiles(PLUGIN_DIR))
        if ctx.Versions then
            local try, failed = ctx.Versions.trial(BASE_DIR)
            put("version on trial: " .. tostring(try) .. (failed and " (given up)" or "") .. (PLUGIN_DIR ~= BASE_DIR and "; the plugin was installed in " .. BASE_DIR or ""))
        end
        if self.load_errors and #self.load_errors > 0 then
            put("LOAD ERRORS: " .. table.concat(self.load_errors, " ; "))
        end
        put("connected settings: " .. tostring(self:isConnected()) .. ", server " .. tostring(self.settings:readSetting("server"))
            .. ", user " .. tostring(self.settings:readSetting("user")) .. ", backup " .. tostring(self.settings:readSetting("server_alt")) .. ", home " .. tostring(self.settings:readSetting("server_home")))
        put("wifi: " .. tostring(NetworkMgr:isConnected()))
        local till = self:pausedUntil()
        put("automatic jobs: " .. (till and "paused until " .. os.date("!%Y-%m-%d", till) or "not paused")
            .. ", last due " .. os.date("!%Y-%m-%d %H:%M", tonumber(self.settings:readSetting("last_auto")) or 0))
        if self.syncCheck then
            self:syncCheck(put)
        end
        if not self._selftest_async then
            for _i, p in ipairs(TEST_PATHS) do
                local code, body = self:request(p)
                put(p .. " -> " .. tostring(code) .. " " .. tostring(code == 200 and #body .. " bytes" or body))
            end
        end
    end

    -- selfTestAsync is the self-test from the menu: each check is one step with a message saying which, so the
    -- Kindle never sits silent; then the log is sent (a failed send is tried again a few seconds later, without
    -- blocking the screen meanwhile), and the log is shown.
    function NovelCheck:selfTestAsync(note)
        local function say(text)
            UIManager:show(InfoMessage:new{ text = text, timeout = 3 })
        end
        local function put(msg)
            self:dlog("test", msg)
        end
        say(_("Self-test: checking this Kindle..."))
        UIManager:scheduleIn(0.3, function()
            self._selftest_async = true
            pcall(self.selfTest, self) -- the checks on this Kindle (quick)
            self._selftest_async = false
            local i = 0
            local function sendLog(try)
                say(_("Self-test: sending the log to NovelCheck...") .. (try > 1 and (" (" .. _("again") .. ")") or ""))
                UIManager:scheduleIn(0.3, function()
                    local text = self:readLog()
                    if note and note ~= "" then
                        text = "NOTE: " .. note .. "\n\n" .. text
                    end
                    if #text > 100 * 1024 then
                        text = text:sub(-100 * 1024)
                    end
                    local body = json.encode{ device = self.settings:readSetting("device_name") or Device.model or "device", version = VERSION, text = text }
                    local code, resp = self:request("/kosync/plugin/debug", nil, body)
                    if code == 200 then
                        put("result sent to NovelCheck")
                        return self:showLog()
                    end
                    self:dlog("error", "sending the log failed: " .. tostring(code) .. " " .. tostring(resp))
                    if try < 2 then
                        return UIManager:scheduleIn(8, function() sendLog(try + 1) end)
                    end
                    put("result NOT sent to NovelCheck: " .. tostring(code or resp))
                    self:showLog()
                end)
            end
            local function nextCheck()
                i = i + 1
                local p = TEST_PATHS[i]
                if not p then
                    if self:isConnected() then
                        return sendLog(1)
                    end
                    put("result not sent: not connected to NovelCheck")
                    return self:showLog()
                end
                say(_("Self-test: asking NovelCheck") .. " (" .. i .. "/" .. #TEST_PATHS .. ")...")
                UIManager:scheduleIn(0.3, function()
                    local code, body = self:request(p)
                    put(p .. " -> " .. tostring(code) .. " " .. tostring(code == 200 and #body .. " bytes" or body))
                    nextCheck()
                end)
            end
            nextCheck()
        end)
    end

    function NovelCheck:showLog()
        local TextViewer = require("ui/widget/textviewer")
        local text = self:readLog()
        if text == "" then
            text = _("The log is empty. Use the plugin, then look again.")
        elseif #text > SHOW_CHARS then
            text = "...\n" .. text:sub(-SHOW_CHARS)
        end
        UIManager:show(TextViewer:new{ title = _("NovelCheck log (newest last)"), text = text })
    end

    -- uploadLog runs the self-test and sends the log to NovelCheck (Settings > Developer >
    -- Bug reports). It returns true when NovelCheck took it.
    function NovelCheck:uploadLog(note)
        self:selfTest()
        local text = self:readLog()
        if note and note ~= "" then
            text = "NOTE: " .. note .. "\n\n" .. text
        end
        if #text > 100 * 1024 then
            text = text:sub(-100 * 1024)
        end
        local body = json.encode{ device = self.settings:readSetting("device_name") or Device.model or "device", version = VERSION, text = text }
        local code, resp = self:request("/kosync/plugin/debug", nil, body)
        if code == 200 then
            return true
        end
        self:dlog("error", "sending the log failed: " .. tostring(code) .. " " .. tostring(resp))
        return false, code or resp
    end

    function NovelCheck:sendDebugLog()
        if not self:isConnected() then
            self:connectDialog()
            return
        end
        NetworkMgr:runWhenOnline(function() self:selfTestAsync() end)
    end

    -- developerMenu is the "Developer tools" submenu.
    function NovelCheck:developerMenu()
        return { text = _("Developer tools"), sub_item_table = {
            { text = _("Run self-test"), callback = function()
                NetworkMgr:runWhenOnline(function() self:selfTestAsync() end)
            end },
            { text = _("View log"), callback = function() self:showLog() end },
            { text = _("Send log to NovelCheck"), callback = function() self:sendDebugLog() end },
            { text = _("Send log with a note..."), callback = function() self:sendWithNote() end },
            { text = _("Send errors automatically"), keep_menu_open = true,
              checked_func = function() return self:autoSendOn() end,
              callback = function()
                  self.settings:saveSetting("auto_send", not self:autoSendOn())
                  self.settings:flush()
              end },
            { text = _("Log more detail"), keep_menu_open = true,
              checked_func = function() return self:verbose() end,
              callback = function()
                  self.settings:saveSetting("debug_verbose", not self:verbose())
                  self.settings:flush()
              end },
            { text = _("Clear log"), callback = function()
                UIManager:show(ConfirmBox:new{ text = _("Clear the log?"), ok_callback = function() os.remove(LOG) end })
            end },
        } }
    end
end
