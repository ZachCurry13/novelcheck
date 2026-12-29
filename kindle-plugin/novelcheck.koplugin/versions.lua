--[[
NovelCheck plugin: which version of it runs. An update that the plugin fetched by itself (updater.lua) stands complete in a folder of
its own, named after its version, inside the plugin folder: novelcheck.koplugin/1.85.0. The plugin folder's own files are never
touched. They are loaded first, find out here which version is to run, and are the way back. Two small files say it:
    try    "1.85.0 20": a new version on trial, and its points: 10 for every start, and 9 less when KOReader is closed the usual way.
           With 30 the version before it runs again: after three crashes, or when it never got an answer about the next version.
    use    "1.85.0": the version that has shown that it works.
The plugin folder stays as it was installed, so later versions have to keep to these names.
To go back by hand, delete the version's folder.
]]

local FFIUtil = require("ffi/util")
local lfs = require("libs/libkoreader-lfs")

local START, CLOSED, TOO_MANY = 10, 9, 30

local V = {}

-- less says whether version a (like "1.38.0") is older than b.
function V.less(a, b)
    local function parts(v)
        local t = {}
        for n in tostring(v or ""):gmatch("%d+") do
            t[#t + 1] = tonumber(n)
        end
        return t
    end
    local x, y = parts(a), parts(b)
    for i = 1, 3 do
        local p, q = x[i] or 0, y[i] or 0
        if p ~= q then
            return p < q
        end
    end
    return false
end

local function read(dir, name)
    local f = io.open(dir .. "/" .. name, "rb")
    local text = f and f:read("*a") or ""
    if f then
        f:close()
    end
    local version, points = text:match("^(%d+%.%d+%.%d+) ?(%d*)")
    return version, tonumber(points) or 0
end

-- try puts a version on trial with these points; true when that is written down for good.
function V.try(dir, version, points)
    local f = io.open(dir .. "/try", "wb")
    if not f then
        return false
    end
    local ok = f:write(version, " ", points)
    ok = ok and f:flush()
    pcall(FFIUtil.fsyncOpenedFile, f) -- a freeze must not take the count back
    return f:close() and ok and true or false
end

-- trial is the version on trial, and whether it was given up.
function V.trial(dir)
    local version, points = read(dir, "try")
    return version, points >= TOO_MANY
end

function V.giveUp(dir, version)
    return V.try(dir, version, TOO_MANY)
end

-- load runs the plugin that is complete in a folder: it, or nil and what is wrong with it.
function V.load(folder)
    local ok, plugin = pcall(dofile, folder .. "/main.lua")
    if not ok or type(plugin) ~= "table" then
        return nil, tostring(plugin)
    end
    local wrong = plugin.load_errors or {}
    if #wrong > 0 then
        return nil, table.concat(wrong, " ; ")
    end
    return plugin
end

-- start gives the plugin of the version that is to run instead of the one in this folder; nil when that is the one to run (a version
-- in its own folder has no try and no use beside it).
function V.start(dir, own)
    local new, points = read(dir, "try")
    if new and V.less(own, new) and points < TOO_MANY and V.try(dir, new, points + START) then
        local plugin = V.load(dir .. "/" .. new)
        if plugin then
            return plugin
        end
        V.giveUp(dir, new)
    end
    local good = read(dir, "use")
    if good and V.less(own, good) then
        return (V.load(dir .. "/" .. good))
    end
    return nil
end

-- closed is told when KOReader is closed the usual way: that start ended well.
function V.closed(dir, running)
    local version, points = read(dir, "try")
    if version == running then
        V.try(dir, version, math.max(0, points - CLOSED))
    end
end

-- works is told when the running version was able to ask for the next one: that ends its trial. Folders of others go.
function V.works(dir, running)
    if read(dir, "try") == running then
        os.rename(dir .. "/try", dir .. "/use")
    end
    local try, failed = V.trial(dir)
    local keep = { [read(dir, "use") or ""] = true, [not failed and try or ""] = true }
    local old = {}
    for name in lfs.dir(dir) do
        if name:match("^%d+%.%d+%.%d+$") and not keep[name] then
            old[#old + 1] = dir .. "/" .. name
        end
    end
    for _i, folder in ipairs(old) do
        FFIUtil.purgeDir(folder)
    end
end

return V
