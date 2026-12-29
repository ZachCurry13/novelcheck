--[[
NovelCheck plugin: the lists in its window (lists.lua): the Nightstand, what is new, the search, Discover and the collections.
It adds its functions to the NovelCheck plugin class (see main.lua).
]]

local _ = require("gettext")
local util = require("util")

return function(NovelCheck)
    local given, many = NovelCheck.given, NovelCheck.many

    local function books(s, data)
        s.books = data.books or {}
    end

    function NovelCheck:nightstandScreen()
        return self:listScreen{ title = _("Nightstand"), tab = "nightstand", path = "/kosync/plugin/up-next?after=1", keep = "up-next.json", take = books,
            empty = _("Nothing here yet. Find a book under New or Search and add it to your Nightstand."),
            head = function(s)
                local away = {}
                for _i, b in ipairs(s.books) do
                    if given(b.url) and not b.on_device and not self.getting[b.id] and not self:pathOf(b) then
                        away[#away + 1] = b
                    end
                end
                if #away < 2 then
                    return many(#s.books)
                end
                return many(#s.books), string.format(_("Download all %d that are not here"), #away) .. " ›", function()
                    for _i, b in ipairs(away) do
                        self:getBook(b)
                    end
                end
            end }
    end

    function NovelCheck:newScreen()
        return self:listScreen{ title = _("New in the library"), tab = "new", path = "/kosync/plugin/new", keep = "new.json", take = books,
            empty = _("No books found."),
            head = function(s) return _("Latest arrivals"), many(#s.books) end }
    end

    function NovelCheck:searchScreen(q)
        return self:listScreen{ title = _("Search"), tab = "search", q = q, path = q and "/kosync/plugin/search?q=" .. util.urlEncode(q),
            empty = _("Type a title or an author to search your library. A book it does not have can be looked up, checked and asked for."),
            find = function()
                self:typeWords(_("Search"), q, 2, function(words) self:openTab("search", words) end)
            end,
            take = function(s, data)
                books(s, data)
                s.found = #s.books
                s.books[s.found + 1] = { title = _("Not here? Look it up online"), small = { _("Checks it, and you can ask for it") }, side = "›",
                    tap = function() self:lookupOnline(q) end }
            end,
            head = function(s)
                return s.found > 0 and _("In the library") or _("The library does not have it."), s.found > 0 and many(s.found)
            end }
    end

    -- shelf is a row that opens a list: its name, what is said of it, and the list
    local function shelf(self, name, about, list)
        return { title = name, small = { about }, side = "›", tap = function() self:go(self:listScreen(list)) end }
    end

    function NovelCheck:showDiscover()
        self:go(self:listScreen{ title = _("Discover"), path = "/kosync/plugin/discover", keep = "discover.json",
            empty = _("Nothing on Discover is in your library yet."),
            take = function(s, data)
                s.books = {}
                for i, row in ipairs(data.rows or {}) do
                    s.books[i] = shelf(self, row.title, many(#row.books), { title = _("Discover"), books = row.books,
                        head = function() return row.title, many(#row.books) end })
                end
            end })
    end

    function NovelCheck:showCollections()
        self:go(self:listScreen{ title = _("Collections"), path = "/kosync/plugin/collections", keep = "collections.json",
            empty = _("No collections yet."),
            take = function(s, data)
                s.books = {}
                for i, c in ipairs(data.collections or {}) do
                    s.books[i] = shelf(self, c.name, many(c.books) .. (given(c.about) and " · " .. c.about or c.ai and " · " .. _("made by AI") or ""),
                        { title = _("Collections"), path = "/kosync/plugin/collection/" .. c.id, take = books, empty = _("No books found."),
                            head = function(list) return c.name, many(#list.books) end })
                end
            end })
    end
end
