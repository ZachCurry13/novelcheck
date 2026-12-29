--[[
NovelCheck plugin: asking NovelCheck without holding up the reader. A request runs in a process of its own (KOReader's way for
things that take long), so the screen and the buttons keep working while a list, a cover or a book is on its way. Lists and covers
are kept in KOReader's cache folder: what was there the last time shows at once, also without Wi-Fi.
It adds its functions to the NovelCheck plugin class (see main.lua).
]]

local DataStorage = require("datastorage")
local FFIUtil = require("ffi/util")
local InfoMessage = require("ui/widget/infomessage")
local NetworkMgr = require("ui/network/manager")
local UIManager = require("ui/uimanager")
local _ = require("gettext")
local json = require("json")
local lfs = require("libs/libkoreader-lfs")

return function(NovelCheck)
    local CACHE = DataStorage:getDataDir() .. "/cache/novelcheck"
    local COVER_DAYS = 30 -- then a cover is asked for again: it may have been changed

    -- online runs fn when there is Wi-Fi, after KOReader turned it on or asked to. NovelCheck may be in the house: no internet needed.
    function NovelCheck:online(fn)
        NetworkMgr:runWhenConnected(function() self:run(_("Asking NovelCheck"), fn) end)
    end

    -- inBackground runs task(), which gives a text, and then done(text) here; the text is empty when the task failed. What the task
    -- changes in the plugin's own data is lost, but for whether the home address answered (homeaddr.lua); files it writes stay.
    function NovelCheck:inBackground(task, done)
        local function finish(text)
            local at, good, base, rest = text:match("^(%d+) (%a+) ([^\n]+)\n(.*)$")
            if at then
                self.home_seen = { base = base, at = tonumber(at), ok = good == "true" }
            end
            self:run(_("Asking NovelCheck"), done, rest or text)
        end
        local pid, pipe = FFIUtil.runInSubProcess(function(_pid, out)
            local ok, text = pcall(task)
            local home = self.home_seen
            FFIUtil.writeToFD(out, (home and home.at .. " " .. tostring(home.ok) .. " " .. home.base .. "\n" or "") .. (ok and text or ""), true)
        end, true)
        if not pid then -- this reader can't: do it here
            local ok, text = pcall(task)
            return UIManager:nextTick(function() finish(ok and text or "") end)
        end
        local function gone() -- an ended process has to be collected
            if not FFIUtil.isSubProcessDone(pid) then
                UIManager:scheduleIn(2, gone)
            end
        end
        local wait = 0.1
        local function look()
            if FFIUtil.getNonBlockingReadSize(pipe) ~= 0 then
                local text = FFIUtil.readAllFromFD(pipe)
                gone()
                finish(text)
            elseif FFIUtil.isSubProcessDone(pid) then
                FFIUtil.readAllFromFD(pipe)
                finish("")
            else
                wait = math.min(1, wait * 1.3)
                UIManager:scheduleIn(wait, look)
            end
        end
        UIManager:scheduleIn(wait, look)
    end

    -- decode reads JSON: a table, or nil. What is null is left out (otherwise KOReader's reader puts a function there).
    function NovelCheck:decode(text)
        local ok, data = pcall(json.decode, text or "", json.decode.simple)
        return ok and type(data) == "table" and data or nil
    end

    -- answer reads what NovelCheck answered: the data, or nil and what to say.
    function NovelCheck:answer(code, body)
        local data = self:decode(body)
        if code == 200 then
            return data, not data and _("NovelCheck answered something unexpected.") or nil
        elseif code == 401 then
            return nil, _("Wrong username or sync code.")
        end
        return nil, data and data.message or (_("Could not reach NovelCheck.") .. "\n" .. tostring(code or body))
    end

    -- ask sends a request (post: a table, for a change) in the background: done(data, what to say when it failed, the answer's text, its code)
    function NovelCheck:ask(path, done, post)
        self:inBackground(function()
            local code, body = self:request(path, nil, post and json.encode(post))
            return tostring(code) .. "\n" .. tostring(body)
        end, function(text)
            local code, body = text:match("^([^\n]*)\n(.*)$")
            code = tonumber(code)
            local data, err = self:answer(code, body)
            done(data, err, body, code)
        end)
    end

    function NovelCheck:say(text, seconds)
        UIManager:show(InfoMessage:new{ text = text, timeout = seconds })
    end

    local function file(name)
        return CACHE .. "/" .. name
    end

    local function makeFolder()
        lfs.mkdir(DataStorage:getDataDir() .. "/cache")
        lfs.mkdir(CACHE)
    end

    -- keep writes a list for the next time; kept gives it back, with when that was.
    function NovelCheck:keep(name, text)
        makeFolder()
        local f = io.open(file(name .. ".new"), "wb")
        if f then
            f:write(text)
            f:close()
            os.rename(file(name .. ".new"), file(name))
        end
    end

    function NovelCheck:kept(name)
        local f = io.open(file(name), "rb")
        if f then
            local text = f:read("*a")
            f:close()
            return text, lfs.attributes(file(name), "modification")
        end
    end

    -- forgetKept is for when the plugin is connected as somebody else
    function NovelCheck:forgetKept()
        if lfs.attributes(CACHE, "mode") == "directory" then
            FFIUtil.purgeDir(CACHE)
        end
        NovelCheck.cover_tried = {}
    end

    -- coverOf is the picture file of a book's cover, nil while there is none here.
    function NovelCheck:coverOf(id)
        local path = id and file("cover-" .. id .. ".jpg")
        return path and lfs.attributes(path, "mode") == "file" and path or nil
    end

    NovelCheck.cover_tried = {} -- the covers asked for since KOReader started, and when: one that isn't there isn't asked for all the time

    -- getCovers fetches the covers of these books that are not here, then draws the screen again.
    -- shortcut: covers and lists are never deleted; one cover is about 30 KB, so clear old ones only if that ever adds up
    function NovelCheck:getCovers(ids)
        if not self:isConnected() or not NetworkMgr:isConnected() then
            return
        end
        local missing, now = {}, os.time()
        for _i, id in ipairs(ids) do
            local at = lfs.attributes(file("cover-" .. id .. ".jpg"), "modification")
            if (not at or now - at > COVER_DAYS * 86400) and now - (self.cover_tried[id] or 0) > 3600 then
                self.cover_tried[id] = now
                missing[#missing + 1] = id
            end
        end
        if #missing == 0 then
            return
        end
        makeFolder()
        self:inBackground(function()
            local got = 0
            for _i, id in ipairs(missing) do
                local path = file("cover-" .. id .. ".jpg")
                local code = self:request("/kosync/plugin/cover/" .. id .. "?size=s", path .. ".new")
                if code == 200 then
                    os.rename(path .. ".new", path)
                    got = got + 1
                else
                    os.remove(path .. ".new")
                    if not code then
                        break -- no answer at all: the others would only wait for nothing too
                    end
                end
            end
            return tostring(got)
        end, function(got)
            if (tonumber(got) or 0) > 0 then
                self:redraw()
            end
        end)
    end

    -- getBook downloads a book in the background, one after another. getting: the ones on their way, by id.
    NovelCheck.getting = {}
    local waiting = {}

    -- stopGetting forgets the books that wait for their turn; the one on its way still comes.
    function NovelCheck:stopGetting()
        local any = #waiting > 0
        for i = #waiting, 2, -1 do
            self.getting[table.remove(waiting, i).id] = nil
        end
        return any
    end

    local function nextBook(self)
        local b = waiting[1]
        if not b then
            return self:reportQuietly() -- NovelCheck hears what is on this device now
        end
        self:inBackground(function()
            local ok, code = self:fetchBook(b)
            return ok and "ok" or tostring(code)
        end, function(result)
            if result ~= "ok" then
                if not tonumber(result) then
                    self:stopGetting() -- no answer at all: the others would only wait for nothing too
                end
                self:dlog("error", "download of book " .. tostring(b.id) .. " failed: " .. result)
                self:say(_("The download failed.") .. "\n" .. tostring(b.title))
            end
            table.remove(waiting, 1)
            self.getting[b.id] = nil
            self:redraw()
            local s = self:topScreen()
            if s and s.book and s.book.id == b.id then
                self:load(s) -- NovelCheck has put it on the Nightstand
            end
            nextBook(self)
        end)
    end

    function NovelCheck:getBook(b)
        self:online(function()
            if not self.getting[b.id] then
                self.getting[b.id] = true
                waiting[#waiting + 1] = b
                if #waiting == 1 then
                    nextBook(self)
                end
            end
            self:redraw()
        end)
    end
end
