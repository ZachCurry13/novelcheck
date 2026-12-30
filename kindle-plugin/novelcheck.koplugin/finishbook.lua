--[[
NovelCheck plugin: finishing a book. At the end of a book (or of its story, when a sample of another book follows, or from
NovelCheck icon > More > Finish this book…) a small window asks for stars (they go to your NovelCheck, and from there to Hardcover),
marks the book finished in NovelCheck and in KOReader, asks a parent whether its spice level was right, and offers the next book of
the series (series.lua).
It adds its functions to the NovelCheck plugin class (see main.lua).
]]

local ButtonDialog = require("ui/widget/buttondialog")
local InfoMessage = require("ui/widget/infomessage")
local NetworkMgr = require("ui/network/manager")
local UIManager = require("ui/uimanager")
local _ = require("gettext")
local json = require("json")
local util = require("util")

return function(NovelCheck, ctx)
    local _unused = { ctx }

    -- openBook is the book that is open now: its file, fingerprint, title and author (nil when none is open).
    function NovelCheck:openBook()
        local doc = self.ui and self.ui.document
        local path = doc and doc.file
        if type(path) ~= "string" or path == "" then
            return nil
        end
        local okm, md5 = pcall(util.partialMD5, path)
        md5 = okm and md5 or ""
        local title, author = self:bookProps(path, md5)
        local filename = path:match("([^/]+)$") or path
        return { path = path, md5 = md5, filename = filename, title = title or (filename:gsub("%.[^.]+$", "")), author = author or "" }
    end

    -- markFinishedHere sets KOReader's own "finished" mark, like its book status screen does.
    function NovelCheck:markFinishedHere()
        pcall(function()
            local settings = self.ui and self.ui.doc_settings
            if not settings then
                return
            end
            local summary = settings:readSetting("summary") or {}
            summary.status = "complete"
            summary.modified = os.date("%Y-%m-%d")
            settings:saveSetting("summary", summary)
            settings:flush()
        end)
    end

    -- finishBookDialog asks for stars, then tells NovelCheck. From the menu the book must be open.
    function NovelCheck:finishBookDialog()
        if not self:isConnected() then
            self:connectDialog()
            return
        end
        local book = self:openBook()
        if not book then
            UIManager:show(InfoMessage:new{ text = _("Open the book you finished first.") })
            return
        end
        local dialog
        local function pick(stars)
            return function()
                UIManager:close(dialog)
                self:finishBook(book, stars)
            end
        end
        local row = {}
        for n = 1, 5 do
            table.insert(row, { text = tostring(n) .. " ★", callback = pick(n) })
        end
        dialog = ButtonDialog:new{
            title = _("Finished") .. " “" .. book.title .. "”\n" .. _("How many stars?"),
            title_align = "center",
            buttons = {
                row,
                { { text = _("Finished, no stars"), callback = pick(0) },
                  { text = _("Not now"), callback = function() UIManager:close(dialog) end } },
            },
        }
        UIManager:show(dialog)
    end

    -- finishBook sends the end of the book to NovelCheck (stars 0 = none) and shows what came back.
    function NovelCheck:finishBook(book, stars)
        self:markFinishedHere()
        NetworkMgr:runWhenOnline(function()
            local body = json.encode{
                device = self:deviceName(), md5 = book.md5, filename = book.filename, title = book.title, author = book.author,
                stars = stars, day = os.date("%Y-%m-%d"), open = true,
            }
            local code, answer = self:request("/kosync/plugin/finish", nil, body)
            local ok, data = pcall(json.decode, answer or "")
            if code == 404 then
                UIManager:show(InfoMessage:new{ text = _("This book isn't in your NovelCheck library, so nothing was sent.") })
                return
            elseif code ~= 200 or not ok or type(data) ~= "table" then
                self:dlog("error", "finish: " .. tostring(code))
                UIManager:show(InfoMessage:new{ text = (code == 401) and _("Wrong username or sync code.")
                    or (_("Could not reach NovelCheck.") .. "\n" .. tostring(code or answer)) })
                return
            end
            local text = _("Marked finished in NovelCheck.")
            if (data.stars or 0) > 0 then
                text = text .. "\n" .. tostring(data.stars) .. " ★"
            end
            local function goOn(said)
                if type(data.next) == "table" and data.next.title and self.offerNext then
                    self:offerNext(data.next, said)
                    return
                end
                UIManager:show(InfoMessage:new{ text = said })
            end
            if type(data.ask_level) == "table" and data.ask_level.level then
                self:askLevel(data.ask_level, text, goOn)
                return
            end
            goOn(text)
        end)
    end

    -- askLevel asks whether the spice level that the AI gave a book was right (NovelCheck asks parents only). The book keeps its
    -- level: the answers show how far the AI can be trusted.
    function NovelCheck:askLevel(book, said, goOn)
        local dialog
        local function answer(text, level)
            return { text = text, callback = function()
                UIManager:close(dialog)
                local code = self:request("/kosync/plugin/level", nil, json.encode{ id = book.id, level = level, skip = level == nil })
                if code ~= 200 then
                    self:dlog("error", "spice level: " .. tostring(code))
                end
                goOn(code ~= 200 and _("Could not reach NovelCheck.") or level and _("Thanks, that is noted.") or said)
            end }
        end
        local others = {}
        for n = 0, 5 do
            if n ~= book.level then
                table.insert(others, answer(tostring(n), n))
            end
        end
        dialog = ButtonDialog:new{
            title = said .. "\n\n" .. _("Was the spice level right?") .. "\n" .. _("The AI said") .. " " .. book.level .. ": " .. self.SPICE[book.level],
            title_align = "center",
            buttons = { { answer(_("Yes, it was"), book.level) }, others, { answer(_("Skip")) } },
            tap_close_callback = function() goOn(said) end, -- a tap beside the window: not answered, asked again elsewhere
        }
        UIManager:show(dialog)
    end

    -- askAtEnd shows the stars window by itself (switch it off under NovelCheck icon > More > Settings > Automatic jobs). A book is asked about once a day
    -- at most, so paging back and forth near the end doesn't ask again.
    function NovelCheck:askAtEnd()
        if not (self:isConnected() and self:autoEnabled("auto_finish", true)) then
            return
        end
        local book = self:openBook()
        local asked = self.settings:readSetting("finish_asked") or {}
        local key = book and (book.md5 ~= "" and book.md5 or book.filename)
        if key and os.time() - (tonumber(asked[key]) or 0) > 24 * 3600 then
            asked[key] = os.time()
            self.settings:saveSetting("finish_asked", asked)
            self.settings:flush()
            UIManager:scheduleIn(1, function() self:finishBookDialog() end)
        end
    end

    -- noteEnds keeps where the stories of this device's books end, from the answer to a report: a novella is often followed by a
    -- sample of the next book, and its last page is never reached.
    function NovelCheck:noteEnds(answer)
        local ok, data = pcall(json.decode, answer or "")
        if ok and type(data) == "table" and type(data.ends) == "table" then
            self.settings:saveSetting("story_ends", data.ends)
            self.settings:flush()
            self.story_end = nil -- of the open book: looked up at the next page
        end
    end

    -- onPageUpdate asks when a page turn (not a jump) passes the end of the story.
    function NovelCheck:onPageUpdate()
        if self.story_end == nil then
            local file = self.ui.document and tostring(self.ui.document.file):match("([^/]+)$")
            self.story_end = tonumber((self.settings:readSetting("story_ends") or {})[file or ""]) or false
        end
        if not self.story_end then
            return
        end
        local ok, at = pcall(function()
            return (self.ui.document.info.has_pages and self.ui.paging or self.ui.rolling):getLastPercent()
        end)
        if not ok or type(at) ~= "number" then
            return
        end
        local before = self.story_at or 1
        self.story_at = at
        if before < self.story_end and at >= self.story_end and at - before < 0.05 then
            pcall(self.askAtEnd, self)
        end
    end
    NovelCheck.onPosUpdate = NovelCheck.onPageUpdate -- scrolling instead of turning pages

    -- hookEndOfBook asks when KOReader reaches the end of a book. KOReader's own end-of-book action still runs after it.
    function NovelCheck:hookEndOfBook()
        local status = self.ui and self.ui.status
        if not status or status.novelcheck_hooked or type(status.onEndOfBook) ~= "function" then
            return
        end
        status.novelcheck_hooked = true
        local original = status.onEndOfBook
        local plugin = self
        status.onEndOfBook = function(this, ...)
            pcall(plugin.askAtEnd, plugin)
            return original(this, ...)
        end
    end
end
