--[[
NovelCheck plugin: updating itself. It asks NovelCheck and GitHub for the newest version, brings it into a folder of its own, checks
every file and tries whether it loads, all in the background. The new version runs from the next start of KOReader on; which one
runs, and what happens when it doesn't work, is in versions.lua.
It adds its functions to the NovelCheck plugin class (see main.lua).
]]

local DataStorage = require("datastorage")
local FFIUtil = require("ffi/util")
local NetworkMgr = require("ui/network/manager")
local UIManager = require("ui/uimanager")
local _ = require("gettext")
local json = require("json")
local lfs = require("libs/libkoreader-lfs")
local sha256 = require("ffi/sha2").sha256

return function(NovelCheck, ctx)
    local VERSION, BASE_DIR, Versions = ctx.VERSION, ctx.BASE_DIR, ctx.Versions
    local BIGGEST = 300000 -- no file of the plugin comes near this many bytes

    -- The newest release on GitHub carries the plugin's files too, so the plugin can be newer than the person's NovelCheck
    -- server. It is read with the Kindle's own curl (no sign-in), and taken only when the server is at least the version the
    -- release says it needs.
    local GH = "https://github.com/ZachCurry13/novelcheck/releases/"

    local function shq(s)
        return "'" .. (tostring(s):gsub("'", "'\\''")) .. "'"
    end

    local function curl(url, dest, seconds)
        local ok = os.execute("curl -sfL --max-filesize " .. BIGGEST .. " -m " .. seconds .. " -o " .. shq(dest) .. " " .. shq(url) .. " 2>/dev/null")
        return ok == true or ok == 0
    end

    local function contents(path)
        local f = io.open(path, "rb")
        local text = f and f:read("*a")
        if f then
            f:close()
        end
        return text
    end

    local function isVersion(v)
        return type(v) == "string" and v:match("^%d+%.%d+%.%d+$") ~= nil -- it becomes the name of a folder
    end

    function NovelCheck:githubInfo()
        local tmp = DataStorage:getDataDir() .. "/novelcheck-gh.json"
        os.remove(tmp)
        local got = curl(GH .. "latest/download/kindle-plugin.json", tmp, 8)
        local ok, g = pcall(json.decode, got and contents(tmp) or "")
        os.remove(tmp)
        if ok and type(g) == "table" and type(g.files) == "table" and #g.files > 0
            and isVersion(g.version) and tostring(g.min_server):match("^[%d%.]+$")
            and g.prefix == "kindle-plugin-" and type(g.base) == "string"
            and g.base:sub(1, #GH + 9) == GH .. "download/" and g.base:match("^[%w%._/:%-]+$") then
            return g
        end
        return nil
    end

    -- latestVersion asks NovelCheck which plugin version it has, and its files, and GitHub for its own (the newer wins).
    function NovelCheck:latestVersion()
        local code, body = self:request("/kosync/plugin/version")
        local data = code == 200 and self:decode(body)
        if not data or not isVersion(data.version) or type(data.files) ~= "table" then
            return nil
        end
        local g = self:githubInfo()
        if g and Versions.less(data.version, g.version) and data.server
            and (data.server == "dev" or not Versions.less(data.server, g.min_server)) then
            return { version = g.version, files = g.files, sha256 = g.sha256, from = "github", base = g.base, prefix = g.prefix }
        end
        return data
    end

    -- bring fetches a version and tries it: nothing when it is ready to start, else "failed" (this time) or "broken" and why.
    local function bring(self, info)
        local new = BASE_DIR .. "/new"
        FFIUtil.purgeDir(new) -- what an interrupted try left
        if not lfs.mkdir(new) then
            return "failed", "no folder can be made in the plugin folder"
        end
        for _i, name in ipairs(info.files) do
            name = tostring(name)
            if not name:match("^[%w_]+%.lua$") then
                return "failed", "a file with a strange name"
            end
            local path, got = new .. "/" .. name, nil
            if info.from == "github" then
                got = curl(info.base .. info.prefix .. name, path, 120)
            else
                got = self:request("/kosync/plugin/file/" .. name, path) == 200
            end
            local sum = type(info.sha256) == "table" and info.sha256[name]
            if not got or (lfs.attributes(path, "size") or 0) > BIGGEST or not sum or sha256(contents(path) or "") ~= sum then
                return "failed", name .. " did not arrive whole"
            end
        end
        local plugin, wrong = Versions.load(new)
        if not plugin or plugin.VERSION ~= info.version then
            Versions.giveUp(BASE_DIR, info.version)
            return "broken", wrong or "it says it is " .. tostring(plugin.VERSION)
        end
        os.execute("sync") -- a power cut must not leave half a version behind one that is on trial
        FFIUtil.purgeDir(BASE_DIR .. "/" .. info.version)
        if not os.rename(new, BASE_DIR .. "/" .. info.version) or not Versions.try(BASE_DIR, info.version, 0) then
            return "failed", "it can't be put in its place"
        end
    end

    -- look runs in the background: what there is, as "word version what". want: bring a newer one. again: one that failed here too.
    local function look(self, want, again)
        local info = self:latestVersion()
        if not info then
            return ""
        end
        Versions.works(BASE_DIR, VERSION) -- it can bring its successor: that is what a version has to show
        local try, failed = Versions.trial(BASE_DIR)
        if not Versions.less(VERSION, info.version) then
            return "none " .. VERSION
        elseif try == info.version and not failed then
            return "ready " .. try
        elseif try == info.version and not again then
            return "broken " .. try
        elseif not want then
            return "newer " .. info.version
        end
        local word, wrong = bring(self, info)
        return (word or "ready") .. " " .. info.version .. " " .. (wrong or "")
    end

    -- once says whether this was not told of the version yet
    local function once(self, key, version)
        if self.settings:readSetting(key) == version then
            return false
        end
        self.settings:saveSetting(key, version)
        self.settings:flush()
        return true
    end

    -- fetchUpdate brings a newer version when there is one, then tells done(word, version, what went wrong).
    function NovelCheck:fetchUpdate(want, again, done)
        if NovelCheck._updating then
            return done("busy", VERSION, "an update is on its way already")
        elseif not Versions then
            return done("failed", VERSION, "versions.lua does not load")
        end
        NovelCheck._updating = true
        self:inBackground(function() return look(self, want, again) end, function(text)
            NovelCheck._updating = nil
            local word, version, wrong = text:match("^(%a+) (%S+) ?(.*)$")
            if word == "broken" and once(self, "update_failed", version) then -- an error sends the log to NovelCheck
                self:dlog("error", "version " .. version .. " does not work here, so " .. VERSION .. " runs on. " .. wrong)
            elseif word == "failed" then
                self:dlog("info", "update to " .. version .. ": " .. wrong)
            end
            done(word, version, wrong)
        end)
    end

    -- updateQuietly is the automatic job: a new version is brought and starts with KOReader, or only mentioned once when the person
    -- turned "Install updates" off.
    local function updateQuietly(self)
        self:fetchUpdate(self:autoEnabled("auto_update", true), false, function(word, version)
            if word == "newer" and once(self, "update_notified", version) then
                self:say(_("A NovelCheck plugin update is available:") .. " " .. version .. "\n" .. _("Open NovelCheck icon > More > Settings > Update."))
            end
        end)
    end

    local function askForRestart(self, version)
        local text = version .. " " .. _("is on this device.") .. " " .. _("Restart KOReader to use it.")
        if UIManager.askForRestart then
            UIManager:askForRestart(text)
        else
            self:say(text)
        end
    end

    -- checkUpdate brings a newer version and asks to restart; quiet is the automatic job.
    function NovelCheck:checkUpdate(quiet)
        if not self:isConnected() then
            return not quiet and self:connectDialog()
        elseif quiet then
            return NetworkMgr:runWhenOnline(function() updateQuietly(self) end)
        end
        NetworkMgr:runWhenOnline(function()
            self:say(_("Looking for an update…"), 3)
            self:fetchUpdate(true, true, function(word, version)
                if word == "ready" then
                    askForRestart(self, version)
                elseif word == "none" then
                    self:say(_("The plugin is up to date.") .. " (" .. VERSION .. ")")
                elseif word == "busy" then
                    self:say(_("An update is on its way already."))
                elseif word then
                    self:say(_("The update failed. Nothing was changed."))
                else
                    self:say(_("Could not check for a plugin update."))
                end
            end)
        end)
    end

    -- updateText is the line under "Update": this version, and the one that waits for the next start.
    function NovelCheck:updateText()
        local try, failed
        if Versions then
            try, failed = Versions.trial(BASE_DIR)
        end
        if try and not failed and Versions.less(VERSION, try) then
            return try .. " " .. _("starts when KOReader starts again")
        end
        return _("Version") .. " " .. VERSION
    end

    -- sayUpdated says once that a new version took over.
    function NovelCheck:sayUpdated()
        if Versions and Versions.trial(BASE_DIR) == VERSION and once(self, "update_started", VERSION) then
            UIManager:scheduleIn(4, function() self:say(_("NovelCheck was updated to") .. " " .. VERSION .. ".", 4) end)
        end
    end
end
