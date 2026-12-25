# The NovelCheck app for Xteink readers

An "Ink App" for the reader's own firmware. NovelCheck builds it as one `.xtapp` file per person, with the sign-in inside (`Package` in `embed.go`), so keep such a file private. `go run ./cmd/xteinkpack <folder>` writes a general copy that asks for the address, name and password once.

- `app/` is the app, in Lua. `embed.go` joins the files into two: the app (`main.lua` and everything else), and its sleep screen (`lock.lua` with the few modules it needs). The reader runs the sleep screen without the app around it.
- `pack.go` writes the package. The format, and what an app may call, come from open-source projects: the maker's own documents are by invitation only. Nothing here is copied from the maker.
- **Raise `Version` in `embed.go` whenever a file here changes** after a release, and set `appHash` in `embed_test.go`. A reader is only offered a higher version.

## What to know about the firmware

- An app runs only while it is open, or as the sleep screen. It gets about 1 MB of memory, 32-bit whole numbers, one request at a time, and is closed when it keeps the reader waiting for more than about a second and a half.
- **The sleep screen** runs in sessions of some 15 seconds: one when the reader goes to sleep, then one an hour at most. A session may end at any moment, so `lock.lua` writes down what matters before it asks the server, and asks before it gets the cover ready: that takes seconds, in which Wi-Fi wakes up. The reader shows it only if the person agreed, and if its own setting Display → Off wallpaper is on Default, which an app can't see.
- **Folders:** an app gets the reader's shared folders by name. By other projects' notes, only Downloads, Documents and Public can have folders inside them, and Pushed Books can be read but not written. `folders.lua` offers what takes a file.
- **Pictures:** JPEG only, to be safe. A few may be held at once, so lists show no covers and `covers.lua` lets go of its pictures when it closes.
- **The home screen** opens when the reader starts, wakes or leaves a book. There, Back is the reader's own menu if the app doesn't use it.
- Only GET and POST are used: one firmware never answered a PUT.
- `api` in `manifest.json` is the oldest app interface that will do. The sleep screen (`lockscreen`) and the button in a book's menu (`reader_actions`) need the one written there. A reader with an older firmware refuses the file, and the version it has goes on working.
- An app can't install a package. A sync fetches a new version (`update.lua`), and a button hands it to the reader if `can_open` says that the firmware opens an app file for an app. If not, or if that didn't lead to the installer, it shows the steps by hand: All Files, the folder, the file, OK.
- The firmware tells an app how far a book is in whole percent, how long it was read on which day, and which day it was last read. The exact page, bookmarks and what is marked in the book itself only travel with the reader's own sync (`internal/api/readersync.go`), which an app can't start.

## Problems

`trouble.lua` keeps what went wrong and sends it with the next sync: the error, what the app was doing, its last steps, the app and firmware version. `check.lua` tests the reader once for every app and firmware version, and when someone asks for it. Both arrive as e-reader reports in NovelCheck (`/plugin/debug`), with the last lines of the sleep screen, and what the reader's own sync asks for is noted by `internal/api/synctrace.go`. An access key that may read the server's errors gets all of it with `GET /api/admin/diagnostics?logs=1`.

## Tests

`go test ./xteink-app` checks the package. `go test ./internal/api -run Xteink` uses the app like a person would, against a real NovelCheck test server: `testdata/reader.lua` stands in for the reader (`canvas.lua` for its screen, `lockscreen.lua` for a sleep session), and the other scripts there tap through the screens. It needs Linux with Lua 5.5 (it also takes 5.4, not tried) and is skipped without it, so also on GitHub. Set `XTEINK_PICS` to a folder to get a picture (SVG) of each screen.

The stand-in only does what is publicly known about the firmware, so a pass doesn't prove that a real reader takes it. Its letters are as wide as they were measured on a photo of a real one; a text that fits there should fit on the reader.
