--[[
NovelCheck plugin: the note of the last backup, a hidden file in KOReader's settings folder: every file NovelCheck has, with the
size and change time it had then. A backup asks only about what is new or changed since. Every file is asked about once a week, and
with another server, account or device name. It adds its function to the NovelCheck plugin class (see main.lua).
]]

local DataStorage = require("datastorage")
local LuaSettings = require("luasettings")

local WEEK = 7 * 24 * 3600

return function(NovelCheck)
    -- stamp is how a file is told from an older one of the same name.
    function NovelCheck:backupStamp(size, mtime)
        return size .. "/" .. mtime
    end

    -- sinceBackup is what a backup has to ask about: the files that are new or changed, all of them when all is set. held is the
    -- note itself, to write in what NovelCheck has: path -> stamp; save keeps it.
    function NovelCheck:sinceBackup(files, all)
        local note = LuaSettings:open(DataStorage:getSettingsDir() .. "/.novelcheck_backup.lua")
        local who = tostring(self.settings:readSetting("server")) .. "|" .. tostring(self.settings:readSetting("user")) .. "|" .. self:deviceName()
        local held, age = note:readSetting("files"), os.time() - (tonumber(note:readSetting("at")) or 0)
        if all or type(held) ~= "table" or note:readSetting("who") ~= who or age < 0 or age > WEEK then
            held = {}
            note:saveSetting("files", held):saveSetting("who", who):saveSetting("at", os.time())
        end
        local new, here = {}, {}
        for _i, f in ipairs(files) do
            here[f.path] = true
            if held[f.path] ~= self:backupStamp(f.size, f.mtime) then
                held[f.path] = nil
                new[#new + 1] = f
            end
        end
        for path in pairs(held) do
            if not here[path] then
                held[path] = nil
            end
        end
        return { new = new, noted = #files - #new, held = held, save = function() note:flush() end }
    end
end
