--[[
NovelCheck plugin: books the library does not have, and what the buttons of a book's page do. A book can be looked up online (as Check
a book does on the web), rated, and asked for as an ebook or audiobook; a free copy can be added to the library. Also the lists of
the Hardcover Want to read shelf and of free books. It adds its functions to the NovelCheck plugin class (see main.lua).
]]

local UIManager = require("ui/uimanager")
local _ = require("gettext")
local util = require("util")

return function(NovelCheck)
    local given = NovelCheck.given

    -- send asks NovelCheck to do something and says when that did not work
    local function send(self, path, what, done)
        self:online(function()
            self:ask("/kosync/plugin/" .. path, function(data, err, _text, code)
                -- 404: it wasn't on it any more; 409: it was asked for before
                if data or code == 404 and path == "nightstand/remove" or code == 409 and path == "wish" then
                    return done(data or {})
                end
                self:say(err)
            end, what)
        end)
    end

    -- replace shows a screen in place of the top one
    local function replace(self, s)
        table.remove(self.window.screens)
        self:go(s)
    end

    -- lookupOnline lists the books a typed name could mean; when it is clear which one, that one is picked.
    function NovelCheck:lookupOnline(q)
        self:go(self:listScreen{ title = _("Which book?"), path = "/kosync/plugin/lookup?q=" .. util.urlEncode(q), empty = _("No books found."),
            take = function(s, data)
                s.books = {}
                for i, c in ipairs(data.choices or {}) do
                    s.books[i] = { title = c.title, small = { (c.author or "") .. ((c.year or 0) > 0 and " · " .. c.year or "") }, side = "›",
                        tap = function() self:checkPick(c) end }
                end
                if data.sure and s.books[1] then
                    UIManager:nextTick(function()
                        if self:topScreen() == s then
                            replace(self, self:pickScreen(data.choices[1]))
                        end
                    end)
                end
            end })
    end

    -- pickScreen has a book saved and rated, and is its page. The page is asked for every few seconds until the rating is there,
    -- about three minutes at most.
    function NovelCheck:pickScreen(c)
        local s = self:bookScreen{ title = c.title, author = c.author }
        s.checking = 45
        local function look()
            if self:topScreen() ~= s then
                return
            end
            s.checking = s.checking > 1 and s.book.status ~= "analyzed" and s.checking - 1
            if s.checking then
                self:load(s)
                return UIManager:scheduleIn(4, look)
            end
            self:redraw(s)
        end
        self:online(function()
            self:ask("/kosync/plugin/check", function(data, err)
                if not data or not data.id then
                    s.checking, s.err = nil, err or _("Could not check it.")
                    return self:redraw(s)
                end
                s.book.id, s.path = data.id, "/kosync/plugin/info/" .. data.id
                look()
            end, { title = c.title, author = c.author, isbn = c.isbn })
        end)
        return s
    end

    function NovelCheck:checkPick(c)
        self:go(self:pickScreen(c))
    end

    -- ----- the buttons of a book's page, s
    function NovelCheck:putOnNightstand(s, on)
        send(self, on and "nightstand" or "nightstand/remove", { book_id = s.book.id }, function()
            self:say(on and _("Added to your Nightstand.") or _("Taken off your Nightstand."), 2)
            self:load(s)
        end)
    end

    function NovelCheck:requestFormat(s, format)
        send(self, "wish", { book_id = s.book.id, format = format }, function()
            self:say(_("Asked for it. It is on the wishlist now."), 3)
            self:load(s)
        end)
    end

    -- requestBook asks for a book that a list, or the end of the one before, says is missing
    function NovelCheck:requestBook(b)
        send(self, "wish", { book_id = b.id, format = "ebook" }, function()
            b.asked = true
            self:say(_("Asked for it. It is on the wishlist now."), 3)
            self:redraw()
        end)
    end

    function NovelCheck:askAccess(s)
        send(self, "access-request", { book_id = s.book.id }, function()
            s.asked = true
            self:say(_("Asked. A parent will look at it."), 3)
            self:redraw(s)
        end)
    end

    -- lookForFree looks once whether there is a free copy (public domain) of a book the library does not have.
    function NovelCheck:lookForFree(s)
        local b = s.book
        if s.free ~= nil or b.in_library ~= false or given(b.url) or given(b.message) or b.pending then
            return
        end
        s.free = false
        self:ask("/kosync/plugin/free?title=" .. util.urlEncode(b.title or "") .. "&author=" .. util.urlEncode(b.author or ""), function(r)
            if r and r.free and r.can_add ~= false then
                s.free = r.from or _("free")
                self:redraw(s)
            end
        end)
    end

    -- addFreeCopy puts the free copy of a book in the library, where it shows a minute later.
    function NovelCheck:addFreeCopy(title, author)
        send(self, "free-add", { title = title, author = author }, function(data)
            if (data.book_id or 0) > 0 then -- the library has it already
                return self:showBook{ id = data.book_id, title = data.title or title, author = author }
            end
            self:say(_("Added to the library. Check this book again in a minute to put it on your Nightstand."))
        end)
    end

    -- ----- lists
    -- showWant lists the books on the person's Hardcover shelf against the library.
    function NovelCheck:showWant()
        self:go(self:listScreen{ title = _("Want to read"), path = "/kosync/plugin/want", keep = "want.json",
            take = function(s, data)
                s.books = {}
                s.empty = data.connected and _("Nothing on your Want to read shelf.")
                    or _("Connect Hardcover in NovelCheck (Settings, Connections) to see your Want to read list here.")
                for i, b in ipairs(data.books or {}) do
                    local what = b.in_library and (b.downloadable and _("ready to download") or _("in the library")) or b.free and _("free (public domain)")
                    local row = { title = b.title, small = { (b.author or "") .. (what and " · " .. what or "") }, side = "›" }
                    if b.in_library and b.id then
                        row.tap = function() self:showBook{ id = b.id, title = b.title, author = b.author } end
                    else
                        row.tap = function() self:checkPick(b) end
                    end
                    s.books[i] = row
                end
            end })
    end

    -- showFree lists the public-domain books of Project Gutenberg, the popular classics when nothing was typed.
    function NovelCheck:showFree(q)
        self:go(self:listScreen{ title = _("Free books"), q = q, path = "/kosync/plugin/free-search?q=" .. util.urlEncode(q), empty = _("No free books found."),
            find = function()
                self:typeWords(_("Free books"), q, 0, function(words)
                    table.remove(self.window.screens)
                    self:showFree(words)
                end)
            end,
            take = function(s, data)
                s.books, s.note = {}, function() return not data.can_add and _("An admin has to switch on adding books for you.") or "" end
                for i, b in ipairs(data.books or {}) do
                    s.books[i] = { title = b.title, small = { b.author }, side = not data.can_add and _("Free"), button = data.can_add and _("Add"),
                        on_button = function() self:addFreeCopy(b.title, b.author) end }
                end
            end })
    end
end
